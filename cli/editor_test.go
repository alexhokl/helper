package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestResolveEditor(t *testing.T) {
	tests := []struct {
		name    string
		editor  string
		want    string
		wantErr bool
	}{
		{"bare name", "nvim", "nvim", false},
		{"absolute path", "/opt/homebrew/bin/nvim", "nvim", false},
		{"debian alternative", "/usr/bin/editor", "editor", false},
		{"unset", "", "", true},
		{"unsupported program", "/tmp/evil", "", true},
		{"shell command", "vim; rm -rf ~", "", true},
		{"editor with arguments", "code --wait", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveEditor(tt.editor)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ResolveEditor(%q) error = %v, wantErr %v", tt.editor, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ResolveEditor(%q) = %q, want %q", tt.editor, got, tt.want)
			}
		})
	}
}

func TestResolveEditorErrorListsSupportedEditors(t *testing.T) {
	_, err := ResolveEditor("/tmp/evil")
	if err == nil || !strings.Contains(err.Error(), "nano, nvim") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSupportedEditorsSorted(t *testing.T) {
	names := SupportedEditors()
	if !sort.StringsAreSorted(names) {
		t.Errorf("SupportedEditors() is not sorted: %v", names)
	}
}

func TestEditFile(t *testing.T) {
	// Put a fake "vi" on PATH that appends a line to the file it is given.
	binDir := t.TempDir()
	script := "#!/bin/sh\necho edited >> \"$1\"\n"
	if err := os.WriteFile(filepath.Join(binDir, "vi"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	t.Setenv(EditorEnvironmentVariable, "/usr/bin/vi")

	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte("original\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EditFile(path); err != nil {
		t.Fatalf("EditFile() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original\nedited\n" {
		t.Errorf("file content = %q", got)
	}
}

func TestEditFileUnsupportedEditor(t *testing.T) {
	t.Setenv(EditorEnvironmentVariable, "/tmp/evil")
	if err := EditFile(filepath.Join(t.TempDir(), "x")); err == nil {
		t.Error("EditFile() with an unsupported editor returned no error")
	}
}
