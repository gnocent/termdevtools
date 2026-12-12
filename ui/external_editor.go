package ui

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
)

// externalEditorCommand returns the command (program and leading arguments)
// to edit a file with: $VISUAL, else $EDITOR, else a platform default.
// No shell involved: a value naming an existing program as a whole is taken
// as is (a Windows path with spaces, quoted or not), otherwise it is split on
// whitespace, so "code -w" works. Quotes inside arguments aren't parsed.
func externalEditorCommand() []string {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		value := strings.TrimSpace(os.Getenv(name))
		if unquoted := strings.Trim(value, `"`); unquoted != "" {
			if _, err := exec.LookPath(unquoted); err == nil {
				return []string{unquoted}
			}
		}
		if fields := strings.Fields(value); len(fields) > 0 {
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
	argv := externalEditorCommand()

	f, err := os.CreateTemp("", "termdevtools-*.txt")
	if err != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorFmt, argv[0], err))
		return
	}
	path := f.Name()
	defer os.Remove(path)
	_, werr := f.WriteString(original)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorFmt, argv[0], werr))
		return
	}

	cmd := exec.Command(argv[0], append(argv[1:], path)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	var runErr error
	suspended := a.tapp.Suspend(func() {
		// The terminal is back in its normal mode: Ctrl+C sends SIGINT to
		// the whole process group, which would kill this program without
		// saving. Caught here for the editor's time only (the editor itself
		// still gets the default behavior: a caught signal isn't inherited).
		interrupts := make(chan os.Signal, 1)
		signal.Notify(interrupts, os.Interrupt)
		defer signal.Stop(interrupts)
		runErr = cmd.Run()
	})
	if !suspended && runErr == nil {
		runErr = fmt.Errorf("terminal not suspended")
	}
	if runErr != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorFmt, argv[0], runErr))
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrExternalEditorReadFmt, err))
		return
	}
	// Notepad and other Windows editors may save CRLF line endings, and a
	// UTF-8 byte order mark that would glue itself to the first method.
	edited := strings.TrimPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\ufeff")
	// Editors such as vim add a final newline the content didn't have.
	if !strings.HasSuffix(original, "\n") {
		edited = strings.TrimSuffix(edited, "\n")
	}
	// The status bar is left alone: it may be counting the seconds of a
	// request still running, or holding a warning.
	if edited != original {
		a.editor.ReplaceAll(edited)
	}
}
