package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// setupExternalEditorTest loads text in the editor, puts the cursor at its
// end and returns the app and screen, with $VISUAL set to visual.
func setupExternalEditorTest(t *testing.T, visual, text string) (*App, tcell.SimulationScreen) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}
	t.Setenv("VISUAL", visual)
	app, screen := newTestApp(t)
	app.tapp.QueueUpdate(func() { app.editor.SetInitialText(text) })
	waitForDraw(t, screen)
	app.tapp.QueueUpdateDraw(func() { app.editor.view.Select(len(text), len(text)) })
	waitForDraw(t, screen)
	return app, screen
}

func writeEditorScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-editor.sh")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExternalEditorReplacesTextAndUndoes(t *testing.T) {
	// Like vim, the fake editor ends the file with a newline the text lacked.
	script := writeEditorScript(t, `sed 's/_a/_z/' "$1" > "$1.new" && echo >> "$1.new" && mv "$1.new" "$1"`)
	app, screen := setupExternalEditorTest(t, script, "GET _a\nGET _b")

	screen.InjectKey(tcell.KeyF12, 0, tcell.ModNone)
	eventually(t, "the edited text loaded", func() bool { return editorText(app) == "GET _z\nGET _b" })

	screen.InjectKey(tcell.KeyCtrlZ, 0, tcell.ModCtrl)
	eventually(t, "the previous text back with Ctrl+Z", func() bool { return editorText(app) == "GET _a\nGET _b" })
}

func TestExternalEditorFailureLeavesTextUntouched(t *testing.T) {
	app, screen := setupExternalEditorTest(t, "false", "GET _a")

	screen.InjectKey(tcell.KeyF12, 0, tcell.ModNone)
	eventually(t, "an error in the status line", func() bool {
		return strings.Contains(statusText(app), "false")
	})
	if got := editorText(app); got != "GET _a" {
		t.Errorf("text changed to %q", got)
	}
}

func TestExternalEditorUnchangedContent(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	app, screen := setupExternalEditorTest(t, writeEditorScript(t, "touch '"+marker+"'"), "GET _a\n")

	screen.InjectKey(tcell.KeyF12, 0, tcell.ModNone)
	eventually(t, "the editor run", func() bool { _, err := os.Stat(marker); return err == nil })
	waitForDraw(t, screen)
	if got := editorText(app); got != "GET _a\n" {
		t.Errorf("text changed to %q", got)
	}
}

// TestExternalEditorWindowsEndings checks that a byte order mark and CRLF
// line endings, as Windows editors may save them, come back as plain text.
func TestExternalEditorWindowsEndings(t *testing.T) {
	app, screen := setupExternalEditorTest(t, writeEditorScript(t, `printf '\357\273\277GET _b\r\nGET _c\r\n' > "$1"`), "GET _a\n")

	screen.InjectKey(tcell.KeyF12, 0, tcell.ModNone)
	eventually(t, "the text read back", func() bool { return editorText(app) == "GET _b\nGET _c\n" })
}
