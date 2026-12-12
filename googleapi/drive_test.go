package googleapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	drive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	sheets "google.golang.org/api/sheets/v4"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func newTestDriveService(t *testing.T, server *httptest.Server) *drive.Service {
	t.Helper()
	srv, err := NewDriveService(context.Background(), server.Client(), option.WithEndpoint(server.URL+"/"))
	if err != nil {
		t.Fatalf("NewDriveService() error = %v", err)
	}
	return srv
}

func newTestSheetsService(t *testing.T, server *httptest.Server) *sheets.Service {
	t.Helper()
	srv, err := NewSpreadsheetService(context.Background(), server.Client(), option.WithEndpoint(server.URL+"/"))
	if err != nil {
		t.Fatalf("NewSpreadsheetService() error = %v", err)
	}
	return srv
}

func TestGetFileMetadata(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/abc" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/files/abc")
		}
		if got := r.URL.Query().Get("supportsAllDrives"); got != "true" {
			t.Errorf("supportsAllDrives = %q, want %q", got, "true")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"id":"abc","name":"My Doc","mimeType":%q}`, MimeTypeGoogleDocument)
	})

	file, err := GetFileMetadata(newTestDriveService(t, server), "abc")
	if err != nil {
		t.Fatalf("GetFileMetadata() error = %v", err)
	}
	if file.Name != "My Doc" || file.MimeType != MimeTypeGoogleDocument {
		t.Errorf("GetFileMetadata() = %+v", file)
	}
}

func TestGetFileMetadataErrors(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"code":404,"message":"File not found"}}`, http.StatusNotFound)
	})
	srv := newTestDriveService(t, server)

	tests := []struct {
		name   string
		fileID string
	}{
		{name: "empty ID", fileID: ""},
		{name: "not found", fileID: "missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GetFileMetadata(srv, tt.fileID); err == nil {
				t.Error("GetFileMetadata() error = nil, want error")
			}
		})
	}
}

func TestExportFile(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/abc/export" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/files/abc/export")
		}
		if got := r.URL.Query().Get("mimeType"); got != MimeTypeMarkdown {
			t.Errorf("mimeType = %q, want %q", got, MimeTypeMarkdown)
		}
		_, _ = fmt.Fprint(w, "# Title\n")
	})

	body, err := ExportFile(newTestDriveService(t, server), "abc", MimeTypeMarkdown)
	if err != nil {
		t.Fatalf("ExportFile() error = %v", err)
	}
	defer func() { _ = body.Close() }()
	content, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(content) != "# Title\n" {
		t.Errorf("ExportFile() content = %q, want %q", content, "# Title\n")
	}
}

func TestExportFileEmptyArguments(t *testing.T) {
	srv := newTestDriveService(t, newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected request")
	}))
	if _, err := ExportFile(srv, "", MimeTypeMarkdown); err == nil {
		t.Error("ExportFile() with empty ID: error = nil, want error")
	}
	if _, err := ExportFile(srv, "abc", ""); err == nil {
		t.Error("ExportFile() with empty MIME type: error = nil, want error")
	}
}

func TestGetSheetTitles(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v4/spreadsheets/sid" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/v4/spreadsheets/sid")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"sheets":[{"properties":{"title":"First"}},{"properties":{"title":"Second"}}]}`)
	})

	titles, err := GetSheetTitles(newTestSheetsService(t, server), "sid")
	if err != nil {
		t.Fatalf("GetSheetTitles() error = %v", err)
	}
	if len(titles) != 2 || titles[0] != "First" || titles[1] != "Second" {
		t.Errorf("GetSheetTitles() = %v, want [First Second]", titles)
	}
}

func TestGetSheetValues(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v4/spreadsheets/sid/values/'Bob''s sheet'" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("valueRenderOption"); got != "FORMATTED_VALUE" {
			t.Errorf("valueRenderOption = %q, want FORMATTED_VALUE", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"values":[["a","b","c"],["1"],[]]}`)
	})

	rows, err := GetSheetValues(newTestSheetsService(t, server), "sid", "Bob's sheet")
	if err != nil {
		t.Fatalf("GetSheetValues() error = %v", err)
	}
	if len(rows) != 3 || len(rows[0]) != 3 || rows[0][2] != "c" || len(rows[1]) != 1 || rows[1][0] != "1" || len(rows[2]) != 0 {
		t.Errorf("GetSheetValues() = %v", rows)
	}
}

func TestQuoteSheetTitle(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{title: "Sheet1", want: "'Sheet1'"},
		{title: "My Sheet", want: "'My Sheet'"},
		{title: "Bob's", want: "'Bob''s'"},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			if got := quoteSheetTitle(tt.title); got != tt.want {
				t.Errorf("quoteSheetTitle(%q) = %q, want %q", tt.title, got, tt.want)
			}
		})
	}
}

func TestExportFileServerError(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	if _, err := ExportFile(newTestDriveService(t, server), "abc", MimeTypeMarkdown); err == nil {
		t.Error("ExportFile() error = nil, want error")
	}
}
