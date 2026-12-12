package googleapi

import (
	"encoding/json"
	"net/http"
	"testing"

	sheets "google.golang.org/api/sheets/v4"
)

func TestCreateSpreadSheet(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v4/spreadsheets" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		var s sheets.Spreadsheet
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if s.Properties == nil || s.Properties.Title != "Report" {
			t.Errorf("spreadsheet = %+v", s)
		}
		writeJSON(t, w, `{"spreadsheetId":"sid","properties":{"title":"Report"}}`)
	})

	created, err := CreateSpreadSheet(newTestSheetsService(t, server), "Report")
	if err != nil {
		t.Fatalf("CreateSpreadSheet() error = %v", err)
	}
	if created.SpreadsheetId != "sid" {
		t.Errorf("CreateSpreadSheet().SpreadsheetId = %q, want %q", created.SpreadsheetId, "sid")
	}
}

func TestCreateSpreadSheetServerError(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	if _, err := CreateSpreadSheet(newTestSheetsService(t, server), "Report"); err == nil {
		t.Error("CreateSpreadSheet() error = nil, want error")
	}
}

func TestCreateSheet(t *testing.T) {
	tests := []struct {
		name     string
		sheetNo  int
		response string
		wantID   int64
	}{
		{
			name:     "first sheet is renamed",
			sheetNo:  0,
			response: `{"spreadsheetId":"sid","replies":[{}]}`,
			wantID:   0,
		},
		{
			name:     "later sheet is added",
			sheetNo:  1,
			response: `{"spreadsheetId":"sid","replies":[{"addSheet":{"properties":{"sheetId":42}}}]}`,
			wantID:   42,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v4/spreadsheets/sid:batchUpdate" {
					t.Errorf("path = %q", r.URL.Path)
				}
				var req sheets.BatchUpdateSpreadsheetRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if len(req.Requests) != 1 {
					t.Fatalf("requests = %d, want 1", len(req.Requests))
				}
				if (tt.sheetNo == 0) != (req.Requests[0].UpdateSheetProperties != nil) {
					t.Errorf("request = %+v", req.Requests[0])
				}
				writeJSON(t, w, tt.response)
			})

			doc := &sheets.Spreadsheet{SpreadsheetId: "sid"}
			id, err := CreateSheet(newTestSheetsService(t, server), doc, tt.sheetNo, "Data", [][]interface{}{{"a"}}, []string{"col"})
			if err != nil {
				t.Fatalf("CreateSheet() error = %v", err)
			}
			if id != tt.wantID {
				t.Errorf("CreateSheet() = %d, want %d", id, tt.wantID)
			}
		})
	}
}

func TestCreateSheetServerError(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	doc := &sheets.Spreadsheet{SpreadsheetId: "sid"}
	id, err := CreateSheet(newTestSheetsService(t, server), doc, 1, "Data", nil, nil)
	if err == nil {
		t.Fatal("CreateSheet() error = nil, want error")
	}
	if id != -1 {
		t.Errorf("CreateSheet() = %d, want -1", id)
	}
}

func TestUpdateColumnHeadersAndRows(t *testing.T) {
	var cell interface{} = "x"
	tests := []struct {
		name      string
		wantRange string
		call      func(*sheets.Service, *sheets.Spreadsheet) error
	}{
		{
			name:      "headers",
			wantRange: "Data!A1",
			call: func(srv *sheets.Service, doc *sheets.Spreadsheet) error {
				return UpdateColumnHeaders(srv, doc, "Data", []string{"a", "b"})
			},
		},
		{
			name:      "rows",
			wantRange: "Data!A2",
			call: func(srv *sheets.Service, doc *sheets.Spreadsheet) error {
				return UpdateRows(srv, doc, "Data", [][]interface{}{{&cell}})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut || r.URL.Path != "/v4/spreadsheets/sid/values/"+tt.wantRange {
					t.Errorf("request = %s %s", r.Method, r.URL.Path)
				}
				if got := r.URL.Query().Get("valueInputOption"); got != "USER_ENTERED" {
					t.Errorf("valueInputOption = %q, want USER_ENTERED", got)
				}
				writeJSON(t, w, `{}`)
			})
			if err := tt.call(newTestSheetsService(t, server), &sheets.Spreadsheet{SpreadsheetId: "sid"}); err != nil {
				t.Errorf("error = %v", err)
			}
		})
		t.Run(tt.name+" server error", func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			})
			if err := tt.call(newTestSheetsService(t, server), &sheets.Spreadsheet{SpreadsheetId: "sid"}); err == nil {
				t.Error("error = nil, want error")
			}
		})
	}
}

func TestUpdateColumnStyles(t *testing.T) {
	columns := []ColumnFormatConfig{&mockColumnFormatConfig{index: 2, dataType: "money"}}
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v4/spreadsheets/sid:batchUpdate" {
			t.Errorf("path = %q", r.URL.Path)
		}
		var req sheets.BatchUpdateSpreadsheetRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if len(req.Requests) != 1 || req.Requests[0].RepeatCell.Range.SheetId != 7 {
			t.Errorf("request = %+v", req.Requests)
		}
		writeJSON(t, w, `{"spreadsheetId":"sid"}`)
	})

	if err := UpdateColumnStyles(newTestSheetsService(t, server), &sheets.Spreadsheet{SpreadsheetId: "sid"}, 7, columns); err != nil {
		t.Errorf("UpdateColumnStyles() error = %v", err)
	}
}

func TestUpdateColumnStylesServerError(t *testing.T) {
	columns := []ColumnFormatConfig{&mockColumnFormatConfig{index: 0, dataType: "date", format: "yyyy-mm-dd"}}
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	if err := UpdateColumnStyles(newTestSheetsService(t, server), &sheets.Spreadsheet{SpreadsheetId: "sid"}, 0, columns); err == nil {
		t.Error("UpdateColumnStyles() error = nil, want error")
	}
}

func TestGetSheetTitlesAndValuesErrors(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	srv := newTestSheetsService(t, server)

	if _, err := GetSheetTitles(srv, ""); err == nil {
		t.Error("GetSheetTitles() with empty ID: error = nil, want error")
	}
	if _, err := GetSheetTitles(srv, "sid"); err == nil {
		t.Error("GetSheetTitles() with server error: error = nil, want error")
	}

	tests := []struct {
		name          string
		spreadsheetID string
		sheetTitle    string
	}{
		{name: "empty spreadsheet ID", spreadsheetID: "", sheetTitle: "Data"},
		{name: "empty sheet title", spreadsheetID: "sid", sheetTitle: ""},
		{name: "server error", spreadsheetID: "sid", sheetTitle: "Data"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GetSheetValues(srv, tt.spreadsheetID, tt.sheetTitle); err == nil {
				t.Error("GetSheetValues() error = nil, want error")
			}
		})
	}
}

func TestToStringRowsNilAndNonStringCells(t *testing.T) {
	rows := toStringRows([][]interface{}{{nil, 1.5, true}})
	if len(rows) != 1 || rows[0][0] != "" || rows[0][1] != "1.5" || rows[0][2] != "true" {
		t.Errorf("toStringRows() = %q", rows)
	}
}
