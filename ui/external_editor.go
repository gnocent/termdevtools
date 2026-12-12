package ui

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// externalEditorCommand returns the command (program and leading arguments)
// to edit a file with: $VISUAL, else $EDITOR, else a platform default.
// Split on whitespace, no shell involved, so "code -w" works.
func externalEditorCommand() []string {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if fields := strings.Fields(os.Getenv(name)); len(fields) > 0 {
			return fields
		}
	}
	if runtime.GOOS == "windows" {
		return []string{"notepad"}
	}
	return []string{"vi"}
}

// editExternally implements F12 (issue #15): the editor's whole content goes
// to a temporary file, opened in the user's own editor while the TUI is
// suspended; what comes back replaces the content as one undoable change.
func (a *App) editExternally() {
	original := a.editor.Text()

	f, err := os.CreateTemp("", "termdevtools-*.txt")
	if err != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorFmt, "", err))
		return
	}
	path := f.Name()
	defer os.Remove(path)
	_, werr := f.WriteString(original)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorFmt, "", werr))
		return
	}

	argv := externalEditorCommand()
	cmd := exec.Command(argv[0], append(argv[1:], path)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	var runErr error
	a.tapp.Suspend(func() { runErr = cmd.Run() })
	if runErr != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorFmt, argv[0], runErr))
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorReadFmt, err))
		return
	}
	// Notepad and other Windows editors may save CRLF line endings.
	edited := strings.ReplaceAll(string(data), "\r\n", "\n")
	// Editors such as vim add a final newline the content didn't have.
	if !strings.HasSuffix(original, "\n") {
		edited = strings.TrimSuffix(edited, "\n")
	}
	if edited != original {
		a.editor.ReplaceAll(edited)
	}
	a.status.SetIdle()
}
