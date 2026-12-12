package database

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
)

// fakeDriver is a minimal database/sql driver serving canned query results,
// so GetData can be tested without a database server. The query text picks
// the result: "error" fails the query, "badscan" fails while reading a row,
// "empty" returns no rows, anything else returns fakeColumnNames and
// fakeRowValues.
type fakeDriver struct{}

type fakeConn struct{}

type fakeStmt struct{ query string }

type fakeRows struct {
	columns []string
	rows    [][]driver.Value
	next    int
}

var (
	fakeColumnNames = []string{"id", "name"}
	fakeRowValues   = [][]driver.Value{{int64(1), "alice"}, {int64(2), nil}}
)

func init() {
	sql.Register("helper-fake", fakeDriver{})
}

func (fakeDriver) Open(string) (driver.Conn, error) { return fakeConn{}, nil }

func (fakeConn) Prepare(query string) (driver.Stmt, error) { return &fakeStmt{query: query}, nil }
func (fakeConn) Close() error                              { return nil }
func (fakeConn) Begin() (driver.Tx, error)                 { return nil, errors.New("not supported") }

func (s *fakeStmt) Close() error  { return nil }
func (s *fakeStmt) NumInput() int { return 0 }
func (s *fakeStmt) Exec([]driver.Value) (driver.Result, error) {
	return nil, errors.New("not supported")
}

func (s *fakeStmt) Query([]driver.Value) (driver.Rows, error) {
	switch s.query {
	case "error":
		return nil, errors.New("query failed")
	case "badscan":
		return &fakeRows{columns: fakeColumnNames, rows: [][]driver.Value{{int64(1)}}}, nil
	case "empty":
		return &fakeRows{columns: fakeColumnNames}, nil
	default:
		return &fakeRows{columns: fakeColumnNames, rows: fakeRowValues}, nil
	}
}

func (r *fakeRows) Columns() []string { return r.columns }
func (r *fakeRows) Close() error      { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.next >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.next]
	r.next++
	if len(row) != len(dest) {
		return errors.New("row has fewer values than columns")
	}
	copy(dest, row)
	return nil
}

func openFakeDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("helper-fake", "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestGetData(t *testing.T) {
	data, err := GetData(openFakeDB(t), "select")
	if err != nil {
		t.Fatalf("GetData() error = %v", err)
	}
	if len(data.Columns) != 2 || data.Columns[0] != "id" || data.Columns[1] != "name" {
		t.Errorf("Columns = %v, want [id name]", data.Columns)
	}
	if len(data.Rows) != 2 {
		t.Fatalf("Rows = %d, want 2", len(data.Rows))
	}
	want := [][]string{{"1", "alice"}, {"2", "NULL"}}
	for i, row := range data.Rows {
		for j, cell := range row {
			if got := GetValue(cell.(*interface{})); got != want[i][j] {
				t.Errorf("Rows[%d][%d] = %q, want %q", i, j, got, want[i][j])
			}
		}
	}
}

func TestGetDataNoRows(t *testing.T) {
	data, err := GetData(openFakeDB(t), "empty")
	if err != nil {
		t.Fatalf("GetData() error = %v", err)
	}
	if len(data.Columns) != 2 || len(data.Rows) != 0 {
		t.Errorf("GetData() = %+v, want columns and no rows", data)
	}
}

func TestGetDataErrors(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "query fails", query: "error"},
		{name: "row cannot be read", query: "badscan"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GetData(openFakeDB(t), tt.query); err == nil {
				t.Error("GetData() error = nil, want error")
			}
		})
	}
}
