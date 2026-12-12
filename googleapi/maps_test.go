package googleapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"googlemaps.github.io/maps"
)

func newTestMapClient(t *testing.T, server *httptest.Server) *maps.Client {
	t.Helper()
	client, err := maps.NewClient(
		maps.WithAPIKey("test-key"),
		maps.WithBaseURL(server.URL),
		maps.WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("maps.NewClient() error = %v", err)
	}
	return client
}

func TestGetCoordinatesFromStreetAddress(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/maps/api/geocode/json" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/maps/api/geocode/json")
		}
		if got := r.URL.Query().Get("address"); got != "1 Main St" {
			t.Errorf("address = %q, want %q", got, "1 Main St")
		}
		writeJSON(t, w, `{"status":"OK","results":[{"geometry":{"location":{"lat":22.3,"lng":114.2}}}]}`)
	})

	lng, lat, err := GetCoordinatesFromStreetAddress(newTestMapClient(t, server), "1 Main St")
	if err != nil {
		t.Fatalf("GetCoordinatesFromStreetAddress() error = %v", err)
	}
	if lng != 114.2 || lat != 22.3 {
		t.Errorf("GetCoordinatesFromStreetAddress() = (%v, %v), want (114.2, 22.3)", lng, lat)
	}
}

func TestGetCoordinatesFromStreetAddressErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "no results", body: `{"status":"OK","results":[]}`},
		{name: "API error", body: `{"status":"REQUEST_DENIED","error_message":"denied"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				writeJSON(t, w, tt.body)
			})
			if _, _, err := GetCoordinatesFromStreetAddress(newTestMapClient(t, server), "nowhere"); err == nil {
				t.Error("GetCoordinatesFromStreetAddress() error = nil, want error")
			}
		})
	}
}
