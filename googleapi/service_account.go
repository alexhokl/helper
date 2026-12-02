package googleapi

import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// ServiceAccountOption configures how service account credentials are
// created.
type ServiceAccountOption func(*google.CredentialsParams)

// WithSubject sets the email address of the Google Workspace user that the
// service account impersonates via domain-wide delegation. It applies to
// service account key credentials only.
//
// Without it, a service account can only access resources shared with its
// own email address.
func WithSubject(email string) ServiceAccountOption {
	return func(params *google.CredentialsParams) {
		params.Subject = email
	}
}

// NewServiceAccountHttpClient returns an HTTP client authenticated as the
// service account whose JSON key is stored in keyFilePath. The client can be
// passed to constructors such as NewSpreadsheetService and NewDriveService.
func NewServiceAccountHttpClient(ctx context.Context, keyFilePath string, scopes []string, opts ...ServiceAccountOption) (*http.Client, error) {
	if keyFilePath == "" {
		return nil, fmt.Errorf("service account key file path cannot be empty")
	}
	keyJSON, err := readFile(keyFilePath)
	if err != nil {
		return nil, err
	}
	return NewServiceAccountHttpClientFromJSON(ctx, keyJSON, scopes, opts...)
}

// NewServiceAccountHttpClientFromJSON returns an HTTP client authenticated as
// the service account of the given JSON key. Files of other credential types,
// such as OAuth client secrets or authorized users, are rejected.
func NewServiceAccountHttpClientFromJSON(ctx context.Context, keyJSON []byte, scopes []string, opts ...ServiceAccountOption) (*http.Client, error) {
	if len(keyJSON) == 0 {
		return nil, fmt.Errorf("service account key cannot be empty")
	}
	params, err := newCredentialsParams(scopes, opts)
	if err != nil {
		return nil, err
	}
	creds, err := google.CredentialsFromJSONWithTypeAndParams(ctx, keyJSON, google.ServiceAccount, params)
	if err != nil {
		return nil, fmt.Errorf("unable to parse service account key: %w", err)
	}
	return oauth2.NewClient(ctx, creds.TokenSource), nil
}

// NewDefaultHttpClient returns an HTTP client authenticated with Application
// Default Credentials: the file in GOOGLE_APPLICATION_CREDENTIALS, the
// credentials of `gcloud auth application-default login`, or the service
// account attached to the runtime (GCE, GKE Workload Identity, Cloud Run).
func NewDefaultHttpClient(ctx context.Context, scopes []string, opts ...ServiceAccountOption) (*http.Client, error) {
	params, err := newCredentialsParams(scopes, opts)
	if err != nil {
		return nil, err
	}
	creds, err := google.FindDefaultCredentialsWithParams(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("unable to find default credentials: %w", err)
	}
	return oauth2.NewClient(ctx, creds.TokenSource), nil
}

func newCredentialsParams(scopes []string, opts []ServiceAccountOption) (google.CredentialsParams, error) {
	if len(scopes) == 0 {
		return google.CredentialsParams{}, fmt.Errorf("scopes cannot be empty")
	}
	params := google.CredentialsParams{Scopes: scopes}
	for _, opt := range opts {
		opt(&params)
	}
	return params, nil
}
