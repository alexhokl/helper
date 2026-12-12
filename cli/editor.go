package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// EditorEnvironmentVariable is the environment variable naming the editor.
const EditorEnvironmentVariable = "EDITOR"

// supportedEditors maps the program name of $EDITOR to the command that is
// run. Only these fixed names are executed, so the environment cannot inject
// an arbitrary command (gosec G702); the program is found through PATH.
var supportedEditors = map[string]string{
	"editor": "editor",
	"emacs":  "emacs",
	"helix":  "helix",
	"hx":     "hx",
	"kak":    "kak",
	"micro":  "micro",
	"nano":   "nano",
	"nvim":   "nvim",
	"vi":     "vi",
	"vim":    "vim",
}

// SupportedEditors returns the program names accepted in $EDITOR, sorted.
func SupportedEditors() []string {
	names := make([]string, 0, len(supportedEditors))
	for name := range supportedEditors {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// ResolveEditor returns the command to run for the $EDITOR value editor, which
// may be a bare name or a path such as /opt/homebrew/bin/nvim. It returns an
// error if editor is empty or not one of SupportedEditors.
func ResolveEditor(editor string) (string, error) {
	if editor == "" {
		return "", fmt.Errorf("%s environment variable is not set", EditorEnvironmentVariable)
	}
	name, ok := supportedEditors[filepath.Base(editor)]
	if !ok {
		return "", fmt.Errorf(
			"unsupported %s [%s]: supported editors are %s",
			EditorEnvironmentVariable,
			editor,
			strings.Join(SupportedEditors(), ", "),
		)
	}
	return name, nil
}

// EditFile opens path in the editor named by $EDITOR, attached to the
// terminal, and waits for it to exit.
func EditFile(path string) error {
	editor, err := ResolveEditor(os.Getenv(EditorEnvironmentVariable))
	if err != nil {
		return err
	}
	cmd := exec.Command(editor, path) // #nosec G204 -- editor is restricted to supportedEditors by ResolveEditor
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("editor %s exited with error: %w", editor, err)
	}
	return nil
}
