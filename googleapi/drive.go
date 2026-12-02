package googleapi

import (
	"context"
	"fmt"
	"io"
	"net/http"

	drive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// MIME types of Google Workspace files and of common export formats.
const (
	MimeTypeGoogleDocument    = "application/vnd.google-apps.document"
	MimeTypeGoogleSpreadsheet = "application/vnd.google-apps.spreadsheet"
	MimeTypeMarkdown          = "text/markdown"
	MimeTypeCSV               = "text/csv"
)

// NewDriveService returns a Google Drive service using the given HTTP client.
func NewDriveService(ctx context.Context, client *http.Client, opts ...option.ClientOption) (*drive.Service, error) {
	return drive.NewService(
		ctx,
		append([]option.ClientOption{option.WithHTTPClient(client)}, opts...)...,
	)
}

// GetFileMetadata returns the ID, name and MIME type of a file in Google
// Drive, including files on shared drives.
func GetFileMetadata(srv *drive.Service, fileID string) (*drive.File, error) {
	if fileID == "" {
		return nil, fmt.Errorf("file ID cannot be empty")
	}
	file, err := srv.Files.Get(fileID).
		Fields("id", "name", "mimeType").
		SupportsAllDrives(true).
		Do()
	if err != nil {
		return nil, fmt.Errorf("unable to get metadata of file %s: %w", fileID, err)
	}
	return file, nil
}

// ExportFile exports a Google Workspace file (such as a Google Doc) to the
// given MIME type. The caller must close the returned reader.
func ExportFile(srv *drive.Service, fileID, mimeType string) (io.ReadCloser, error) {
	if fileID == "" {
		return nil, fmt.Errorf("file ID cannot be empty")
	}
	if mimeType == "" {
		return nil, fmt.Errorf("MIME type cannot be empty")
	}
	resp, err := srv.Files.Export(fileID, mimeType).Download()
	if err != nil {
		return nil, fmt.Errorf("unable to export file %s as %s: %w", fileID, mimeType, err)
	}
	return resp.Body, nil
}
