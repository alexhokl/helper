package googleapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

// newTestStorageClient returns a storage client sending JSON API requests to
// the test server.
func newTestStorageClient(t *testing.T, server *httptest.Server) *storage.Client {
	t.Helper()
	client, err := storage.NewClient(
		context.Background(),
		option.WithEndpoint(server.URL+"/storage/v1/"),
		option.WithoutAuthentication(),
		option.WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("storage.NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func statusHandler(t *testing.T, wantPath string, status int, body string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != wantPath {
			t.Errorf("path = %q, want %q", r.URL.Path, wantPath)
		}
		if status != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
		}
		writeJSON(t, w, body)
	}
}

func TestIsBucketAccessible(t *testing.T) {
	const path = "/storage/v1/b/my-bucket"
	tests := []struct {
		name    string
		status  int
		body    string
		want    bool
		wantErr bool
	}{
		{name: "accessible", status: http.StatusOK, body: `{"name":"my-bucket"}`, want: true},
		{name: "not exist", status: http.StatusNotFound, body: `{"error":{"code":404,"message":"Not Found"}}`},
		{name: "forbidden", status: http.StatusForbidden, body: `{"error":{"code":403,"message":"Forbidden"}}`},
		{name: "other error", status: http.StatusBadRequest, body: `{"error":{"code":400,"message":"Bad"}}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestStorageClient(t, newTestServer(t, statusHandler(t, path, tt.status, tt.body)))
			got, err := IsBucketAccessible(context.Background(), client, "my-bucket")
			if (err != nil) != tt.wantErr {
				t.Fatalf("IsBucketAccessible() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("IsBucketAccessible() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsBucketObjectExist(t *testing.T) {
	const path = "/storage/v1/b/my-bucket/o/dir/file.txt"
	tests := []struct {
		name    string
		status  int
		body    string
		want    bool
		wantErr bool
	}{
		{name: "exists", status: http.StatusOK, body: `{"name":"dir/file.txt","bucket":"my-bucket"}`, want: true},
		{name: "not exist", status: http.StatusNotFound, body: `{"error":{"code":404,"message":"Not Found"}}`},
		{name: "other error", status: http.StatusBadRequest, body: `{"error":{"code":400,"message":"Bad"}}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestStorageClient(t, newTestServer(t, statusHandler(t, path, tt.status, tt.body)))
			got, err := IsBucketObjectExist(context.Background(), client, "my-bucket", "dir/file.txt")
			if (err != nil) != tt.wantErr {
				t.Fatalf("IsBucketObjectExist() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("IsBucketObjectExist() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetBucketObjectChecksum(t *testing.T) {
	const path = "/storage/v1/b/my-bucket/o/file.txt"
	tests := []struct {
		name    string
		status  int
		body    string
		want    uint32
		wantErr bool
	}{
		// "AAAAKg==" is the base64 big-endian encoding of 42.
		{name: "exists", status: http.StatusOK, body: `{"name":"file.txt","bucket":"my-bucket","crc32c":"AAAAKg=="}`, want: 42},
		{name: "not exist", status: http.StatusNotFound, body: `{"error":{"code":404,"message":"Not Found"}}`, wantErr: true},
		{name: "other error", status: http.StatusBadRequest, body: `{"error":{"code":400,"message":"Bad"}}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestStorageClient(t, newTestServer(t, statusHandler(t, path, tt.status, tt.body)))
			got, err := GetBucketObjectChecksum(context.Background(), client, "my-bucket", "file.txt")
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetBucketObjectChecksum() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("GetBucketObjectChecksum() = %d, want %d", got, tt.want)
			}
		})
	}
}
