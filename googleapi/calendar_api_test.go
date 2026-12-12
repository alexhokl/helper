package googleapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func newTestCalendarService(t *testing.T, server *httptest.Server) *calendar.Service {
	t.Helper()
	srv, err := NewCalendarServiceFromHttpClient(context.Background(), server.Client(), option.WithEndpoint(server.URL+"/"))
	if err != nil {
		t.Fatalf("NewCalendarServiceFromHttpClient() error = %v", err)
	}
	return srv
}

func writeJSON(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprint(w, body)
}

func TestNewCalendarService(t *testing.T) {
	config := &oauth2.Config{ClientID: "id", ClientSecret: "secret"}
	token := &oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}
	srv, err := NewCalendarService(context.Background(), config, token)
	if err != nil {
		t.Fatalf("NewCalendarService() error = %v", err)
	}
	if srv == nil {
		t.Fatal("NewCalendarService() returned nil service")
	}
}

func TestGetEvents(t *testing.T) {
	var queries []string
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/calendars/cal/events" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/calendars/cal/events")
		}
		queries = append(queries, r.URL.RawQuery)
		q := r.URL.Query()
		switch q.Get("pageToken") {
		case "":
			writeJSON(t, w, `{"items":[{"id":"e1"},{"id":"e2"}],"nextPageToken":"p2"}`)
		case "p2":
			writeJSON(t, w, `{"items":[{"id":"e3"}]}`)
		default:
			t.Errorf("unexpected pageToken %q", q.Get("pageToken"))
		}
	})

	events, err := GetEvents(newTestCalendarService(t, server), "cal", "2023-01-01T00:00:00Z", "2023-02-01T00:00:00Z", "standup", 10, "startTime")
	if err != nil {
		t.Fatalf("GetEvents() error = %v", err)
	}
	if len(events) != 3 || events[0].Id != "e1" || events[2].Id != "e3" {
		t.Errorf("GetEvents() returned %d events", len(events))
	}
	if len(queries) != 2 {
		t.Fatalf("requests = %d, want 2", len(queries))
	}
	for _, want := range []string{"singleEvents=true", "timeMin=", "timeMax=", "orderBy=startTime", "q=standup", "maxResults=10"} {
		if !strings.Contains(queries[0], want) {
			t.Errorf("query %q does not contain %q", queries[0], want)
		}
	}
	if !strings.Contains(queries[1], "maxResults=8") {
		t.Errorf("second query %q does not ask for the remaining 8 events", queries[1])
	}
}

func TestGetEventsLimitAboveDefaultMax(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("maxResults") {
			t.Errorf("maxResults should not be set when limit >= %d", listDefaultMax)
		}
		if r.URL.Query().Has("timeMin") || r.URL.Query().Has("q") {
			t.Errorf("unexpected optional parameters in %q", r.URL.RawQuery)
		}
		writeJSON(t, w, `{"items":[{"id":"e1"}]}`)
	})

	events, err := GetEvents(newTestCalendarService(t, server), "cal", "", "", "", 500, "")
	if err != nil {
		t.Fatalf("GetEvents() error = %v", err)
	}
	if len(events) != 1 {
		t.Errorf("GetEvents() returned %d events, want 1", len(events))
	}
}

func TestGetEventsErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		wantMsg string
	}{
		{
			name: "unauthorized",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, `{"error":{"code":401,"message":"Invalid Credentials"}}`, http.StatusUnauthorized)
			},
			wantMsg: "unauthorized",
		},
		{
			name: "server error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, `{"error":{"code":500,"message":"boom"}}`, http.StatusInternalServerError)
			},
			wantMsg: "boom",
		},
		{
			name: "next page fails",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("pageToken") == "" {
					writeJSON(t, w, `{"items":[{"id":"e1"}],"nextPageToken":"p2"}`)
					return
				}
				http.Error(w, `{"error":{"code":500,"message":"boom"}}`, http.StatusInternalServerError)
			},
			wantMsg: "next page [p2]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestCalendarService(t, newTestServer(t, tt.handler))
			_, err := GetEvents(srv, "cal", "", "", "", 10, "")
			if err == nil {
				t.Fatal("GetEvents() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("GetEvents() error = %q, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}

func TestGetCalendars(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me/calendarList" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/users/me/calendarList")
		}
		if r.URL.Query().Get("pageToken") == "" {
			writeJSON(t, w, `{"items":[{"id":"c1"}],"nextPageToken":"p2"}`)
			return
		}
		writeJSON(t, w, `{"items":[{"id":"c2"}]}`)
	})

	calendars, err := GetCalendars(newTestCalendarService(t, server))
	if err != nil {
		t.Fatalf("GetCalendars() error = %v", err)
	}
	if len(calendars) != 2 || calendars[0].Id != "c1" || calendars[1].Id != "c2" {
		t.Errorf("GetCalendars() = %v", calendars)
	}
}

func TestGetCalendarsErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "first page fails",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			},
		},
		{
			name: "next page fails",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("pageToken") == "" {
					writeJSON(t, w, `{"items":[{"id":"c1"}],"nextPageToken":"p2"}`)
					return
				}
				http.Error(w, "boom", http.StatusInternalServerError)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GetCalendars(newTestCalendarService(t, newTestServer(t, tt.handler))); err == nil {
				t.Error("GetCalendars() error = nil, want error")
			}
		})
	}
}

func TestGetCalendar(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me/calendarList/cal" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/users/me/calendarList/cal")
		}
		writeJSON(t, w, `{"id":"cal","summary":"Work"}`)
	})

	entry, err := GetCalendar(newTestCalendarService(t, server), "cal")
	if err != nil {
		t.Fatalf("GetCalendar() error = %v", err)
	}
	if entry.Summary != "Work" {
		t.Errorf("GetCalendar().Summary = %q, want %q", entry.Summary, "Work")
	}
}

func TestCreateEvent(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/calendars/cal/events" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		var event calendar.Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if event.Summary != "summary" || event.Description != "description" ||
			event.Start.DateTime != "2023-01-01T00:00:00Z" || event.End.DateTime != "2023-01-01T01:00:00Z" {
			t.Errorf("event = %+v", event)
		}
		writeJSON(t, w, `{"id":"new","summary":"summary"}`)
	})

	event, err := CreateEvent(newTestCalendarService(t, server), "cal", "summary", "description", "2023-01-01T00:00:00Z", "2023-01-01T01:00:00Z")
	if err != nil {
		t.Fatalf("CreateEvent() error = %v", err)
	}
	if event.Id != "new" {
		t.Errorf("CreateEvent().Id = %q, want %q", event.Id, "new")
	}
}

func TestCreateEventServerError(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	if _, err := CreateEvent(newTestCalendarService(t, server), "cal", "s", "d", "", ""); err == nil {
		t.Error("CreateEvent() error = nil, want error")
	}
}

func TestDeleteEvents(t *testing.T) {
	var deleted []string
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/calendars/cal/events/"))
		w.WriteHeader(http.StatusNoContent)
	})

	if err := DeleteEvents(newTestCalendarService(t, server), "cal", []string{"e1", "e2"}); err != nil {
		t.Fatalf("DeleteEvents() error = %v", err)
	}
	if strings.Join(deleted, ",") != "e1,e2" {
		t.Errorf("deleted = %v, want [e1 e2]", deleted)
	}
}

func TestDeleteEventsStopsOnError(t *testing.T) {
	requests := 0
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	if err := DeleteEvents(newTestCalendarService(t, server), "cal", []string{"e1", "e2"}); err == nil {
		t.Fatal("DeleteEvents() error = nil, want error")
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1", requests)
	}
}

func TestGetCalendarTimeZone(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/calendars/cal" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/calendars/cal")
		}
		writeJSON(t, w, `{"id":"cal","timeZone":"Asia/Hong_Kong"}`)
	})

	location, err := GetCalendarTimeZone(newTestCalendarService(t, server), "cal")
	if err != nil {
		t.Fatalf("GetCalendarTimeZone() error = %v", err)
	}
	if location.String() != "Asia/Hong_Kong" {
		t.Errorf("GetCalendarTimeZone() = %q, want %q", location, "Asia/Hong_Kong")
	}
}

func TestGetCalendarTimeZoneErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "server error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			},
		},
		{
			name: "unknown time zone",
			handler: func(w http.ResponseWriter, r *http.Request) {
				writeJSON(t, w, `{"id":"cal","timeZone":"Nowhere/Unknown"}`)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GetCalendarTimeZone(newTestCalendarService(t, newTestServer(t, tt.handler)), "cal"); err == nil {
				t.Error("GetCalendarTimeZone() error = nil, want error")
			}
		})
	}
}

func TestPatchEventDates(t *testing.T) {
	start := time.Date(2023, 6, 15, 9, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/calendars/cal/events/ev" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		var event calendar.Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if event.Start.DateTime != "2023-06-15T09:00:00Z" || event.End.DateTime != "2023-06-15T10:00:00Z" {
			t.Errorf("event dates = %s - %s", event.Start.DateTime, event.End.DateTime)
		}
		writeJSON(t, w, `{"id":"ev"}`)
	})

	event, err := PatchEventDates(newTestCalendarService(t, server), "cal", "ev", start, end)
	if err != nil {
		t.Fatalf("PatchEventDates() error = %v", err)
	}
	if event.Id != "ev" {
		t.Errorf("PatchEventDates().Id = %q, want %q", event.Id, "ev")
	}
}
