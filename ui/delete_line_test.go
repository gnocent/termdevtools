package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// TestCtrlUDeletesTheCurrentLine checks, through the whole app, that Ctrl+U
// (tview's TextArea binding, documented in F1 and the README since issue #16)
// reaches the editor and removes the line under the cursor, line break
// included, and that Ctrl+Z brings it back.
func TestCtrlUDeletesTheCurrentLine(t *testing.T) {
	app, screen := newTestApp(t)
	app.tapp.QueueUpdate(func() {
		app.editor.SetInitialText("GET _a\nGET _b\nGET _c")
	})
	waitForDraw(t, screen) // the TextArea lays its lines out on drawing
	app.tapp.QueueUpdateDraw(func() {
		app.editor.view.Select(len("GET _a\nGE"), len("GET _a\nGE")) // on "GET _b"
	})

	waitForDraw(t, screen)
	screen.InjectKey(tcell.KeyCtrlU, 0, tcell.ModCtrl)
	eventually(t, "the line under the cursor deleted", func() bool { return editorText(app) == "GET _a\nGET _c" })

	screen.InjectKey(tcell.KeyCtrlZ, 0, tcell.ModCtrl)
	eventually(t, "the line back with Ctrl+Z", func() bool { return editorText(app) == "GET _a\nGET _b\nGET _c" })
}
