package googleapi

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testServiceAccountToken = "test-service-account-token"

// newServiceAccountKeyJSON returns a service account key in JSON whose token
// endpoint is tokenURI. The private key is generated for the test.
func newServiceAccountKeyJSON(t *testing.T, tokenURI string) []byte {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("unable to generate RSA key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatalf("unable to marshal RSA key: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})

	key := map[string]string{
		"type":           "service_account",
		"project_id":     "test-project",
		"private_key_id": "test-key-id",
		"private_key":    string(keyPEM),
		"client_email":   "test@test-project.iam.gserviceaccount.com",
		"client_id":      "123456789",
		"token_uri":      tokenURI,
	}
	data, err := json.Marshal(key)
	if err != nil {
		t.Fatalf("unable to marshal key JSON: %v", err)
	}
	return data
}

func writeTestFile(t *testing.T, name string, data []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("unable to write %s: %v", path, err)
	}
	return path
}

// newTokenServer returns a test server acting as both the token endpoint
// (/token) and an API endpoint (/api). The JWT claims of the last token
// request are stored in claims, and the Authorization header of the last API
// request in authHeader.
func newTokenServer(t *testing.T, claims *map[string]any, authHeader *string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			parts := strings.Split(r.PostForm.Get("assertion"), ".")
			if len(parts) != 3 {
				http.Error(w, "invalid assertion", http.StatusBadRequest)
				return
			}
			payload, err := base64.RawURLEncoding.DecodeString(parts[1])
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := json.Unmarshal(payload, claims); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"` + testServiceAccountToken + `","token_type":"Bearer","expires_in":3600}`))
		case "/api":
			*authHeader = r.Header.Get("Authorization")
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestNewServiceAccountHttpClient(t *testing.T) {
	tests := []struct {
		name        string
		opts        []ServiceAccountOption
		wantSubject string
	}{
		{name: "without subject"},
		{name: "with subject", opts: []ServiceAccountOption{WithSubject("user@example.com")}, wantSubject: "user@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var claims map[string]any
			var authHeader string
			server := newTokenServer(t, &claims, &authHeader)
			keyPath := writeTestFile(t, "key.json", newServiceAccountKeyJSON(t, server.URL+"/token"))

			ctx := context.Background()
			client, err := NewServiceAccountHttpClient(ctx, keyPath, []string{"scope1", "scope2"}, tt.opts...)
			if err != nil {
				t.Fatalf("NewServiceAccountHttpClient() error: %v", err)
			}

			resp, err := client.Get(server.URL + "/api")
			if err != nil {
				t.Fatalf("request error: %v", err)
			}
			_ = resp.Body.Close()

			if want := "Bearer " + testServiceAccountToken; authHeader != want {
				t.Errorf("Authorization = %q, want %q", authHeader, want)
			}
			if got := claims["iss"]; got != "test@test-project.iam.gserviceaccount.com" {
				t.Errorf("iss = %v, want service account email", got)
			}
			if got := claims["scope"]; got != "scope1 scope2" {
				t.Errorf("scope = %v, want %q", got, "scope1 scope2")
			}
			gotSubject, _ := claims["sub"].(string)
			if gotSubject != tt.wantSubject {
				t.Errorf("sub = %q, want %q", gotSubject, tt.wantSubject)
			}
		})
	}
}

func TestNewServiceAccountHttpClientErrors(t *testing.T) {
	validKeyPath := writeTestFile(t, "key.json", newServiceAccountKeyJSON(t, "http://localhost/token"))
	clientSecretPath := writeTestFile(t, "client_secret.json", []byte(`{"installed":{"client_id":"id","client_secret":"secret","auth_uri":"https://accounts.google.com/o/oauth2/auth","token_uri":"https://oauth2.googleapis.com/token"}}`))
	authorizedUserPath := writeTestFile(t, "authorized_user.json", []byte(`{"type":"authorized_user","client_id":"id","client_secret":"secret","refresh_token":"token"}`))
	invalidJSONPath := writeTestFile(t, "invalid.json", []byte(`{not json`))
	emptyPath := writeTestFile(t, "empty.json", []byte{})

	tests := []struct {
		name    string
		path    string
		scopes  []string
		wantErr string
	}{
		{name: "empty path", path: "", scopes: []string{"scope"}, wantErr: "path cannot be empty"},
		{name: "missing file", path: filepath.Join(t.TempDir(), "missing.json"), scopes: []string{"scope"}, wantErr: "unable to open file"},
		{name: "empty scopes", path: validKeyPath, scopes: nil, wantErr: "scopes cannot be empty"},
		{name: "empty file", path: emptyPath, scopes: []string{"scope"}, wantErr: "key cannot be empty"},
		{name: "invalid JSON", path: invalidJSONPath, scopes: []string{"scope"}, wantErr: "unable to parse service account key"},
		{name: "OAuth client secret", path: clientSecretPath, scopes: []string{"scope"}, wantErr: "unable to parse service account key"},
		{name: "authorized user", path: authorizedUserPath, scopes: []string{"scope"}, wantErr: "unable to parse service account key"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewServiceAccountHttpClient(context.Background(), tt.path, tt.scopes)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tt.wantErr)
			}
			if client != nil {
				t.Error("expected nil client on error")
			}
		})
	}
}

func TestNewServiceAccountHttpClientFromJSON(t *testing.T) {
	keyJSON := newServiceAccountKeyJSON(t, "http://localhost/token")

	client, err := NewServiceAccountHttpClientFromJSON(context.Background(), keyJSON, []string{"scope"})
	if err != nil {
		t.Fatalf("NewServiceAccountHttpClientFromJSON() error: %v", err)
	}
	if client == nil {
		t.Fatal("NewServiceAccountHttpClientFromJSON() returned nil client")
	}
}

func TestNewDefaultHttpClient(t *testing.T) {
	var claims map[string]any
	var authHeader string
	server := newTokenServer(t, &claims, &authHeader)
	keyPath := writeTestFile(t, "key.json", newServiceAccountKeyJSON(t, server.URL+"/token"))
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", keyPath)

	client, err := NewDefaultHttpClient(context.Background(), []string{"scope"})
	if err != nil {
		t.Fatalf("NewDefaultHttpClient() error: %v", err)
	}

	resp, err := client.Get(server.URL + "/api")
	if err != nil {
		t.Fatalf("request error: %v", err)
	}
	_ = resp.Body.Close()

	if want := "Bearer " + testServiceAccountToken; authHeader != want {
		t.Errorf("Authorization = %q, want %q", authHeader, want)
	}
}

func TestNewDefaultHttpClientEmptyScopes(t *testing.T) {
	if _, err := NewDefaultHttpClient(context.Background(), nil); err == nil {
		t.Fatal("expected error for empty scopes, got nil")
	}
}

func TestNewCalendarServiceFromHttpClient(t *testing.T) {
	srv, err := NewCalendarServiceFromHttpClient(context.Background(), http.DefaultClient)
	if err != nil {
		t.Fatalf("NewCalendarServiceFromHttpClient() error: %v", err)
	}
	if srv == nil {
		t.Fatal("NewCalendarServiceFromHttpClient() returned nil service")
	}
}
