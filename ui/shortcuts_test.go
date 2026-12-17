package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// editorFocused tells which panel the application considers focused, and
// leftWeight how the two share the width — both read from the application's
// own goroutine (see uiValue).
func editorFocused(app *App) bool {
	return uiValue(app, func() bool { return app.focusedIsEditor })
}

func leftWeight(app *App) int {
	return uiValue(app, func() int { return app.leftWeight })
}

// TestOptionAltFocusSwitch checks that Option/Alt+←/→ switches panel focus
// just like Ctrl+←/→ — added for macOS, where Ctrl+←/→ is intercepted at
// the OS level by default (Mission Control desktop switching, see
// hasShortcutModifier in app.go).
func TestOptionAltFocusSwitch(t *testing.T) {
	app, screen := newTestApp(t)

	if !editorFocused(app) {
		t.Fatal("expected the editor to be focused initially")
	}

	screen.InjectKey(tcell.KeyRight, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
	if editorFocused(app) {
		t.Fatal("expected Ctrl+Right to switch focus to the result panel")
	}

	screen.InjectKey(tcell.KeyLeft, 0, tcell.ModAlt)
	waitForDraw(t, screen)
	if !editorFocused(app) {
		t.Fatal("expected Option/Alt+Left to switch focus back to the editor, like Ctrl+Left")
	}

	screen.InjectKey(tcell.KeyRight, 0, tcell.ModAlt)
	waitForDraw(t, screen)
	if editorFocused(app) {
		t.Fatal("expected Option/Alt+Right to switch focus to the result panel, like Ctrl+Right")
	}
}

// TestAltWordNavigationSwitchesFocus checks the Meta-b/Meta-f rune encoding
// (ESC b / ESC f) confirmed, in a dump of a real macOS terminal's key events, to
// be what that terminal actually sends for Option/Alt+Left and
// Option/Alt+Right — not a modified KeyLeft/KeyRight at all, but a plain
// KeyRune event with Rune 'b'/'f' and only ModAlt set (see
// isAltWordBack/isAltWordForward in app.go). Without this, the
// hasShortcutModifier-based fallback tested by TestOptionAltFocusSwitch
// never fires on that terminal, because its events don't even look like
// arrow keys to begin with.
func TestAltWordNavigationSwitchesFocus(t *testing.T) {
	app, screen := newTestApp(t)

	screen.InjectKey(tcell.KeyRune, 'f', tcell.ModAlt)
	waitForDraw(t, screen)
	if editorFocused(app) {
		t.Fatal("expected Option/Alt+Right (reported as rune 'f'+Alt) to switch focus to the result panel")
	}

	screen.InjectKey(tcell.KeyRune, 'b', tcell.ModAlt)
	waitForDraw(t, screen)
	if !editorFocused(app) {
		t.Fatal("expected Option/Alt+Left (reported as rune 'b'+Alt) to switch focus back to the editor")
	}
}

// TestF5F6ResizeSplit checks that F5/F6 — the primary, guaranteed-reliable
// resize shortcuts — shrink/grow the left panel. Added after confirming,
// in a dump of a real macOS terminal's key events, that Shift+Alt+←/→ arrives
// there as a plain KeyLeft/KeyRight with zero modifiers, indistinguishable
// from an unmodified arrow key press (see isShrinkShortcut/isGrowShortcut).
func TestF5F6ResizeSplit(t *testing.T) {
	app, screen := newTestApp(t)
	initial := leftWeight(app)

	screen.InjectKey(tcell.KeyF6, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if leftWeight(app) != initial+1 {
		t.Fatalf("expected F6 to grow the left panel by 1, got leftWeight=%d (was %d)", leftWeight(app), initial)
	}

	screen.InjectKey(tcell.KeyF5, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if leftWeight(app) != initial {
		t.Fatalf("expected F5 to shrink the left panel back by 1, got leftWeight=%d (want %d)", leftWeight(app), initial)
	}
}

// TestOptionAltResizeSplit checks that Ctrl/Option/Alt+Shift+←/→ still
// resizes the split as a best-effort fallback, on terminals that do report
// Shift+Alt+arrow with modifiers — F5/F6 (TestF5F6ResizeSplit) are the
// recommended, guaranteed-reliable shortcuts; this path isn't (see
// isShrinkShortcut/isGrowShortcut).
func TestOptionAltResizeSplit(t *testing.T) {
	app, screen := newTestApp(t)
	initial := leftWeight(app)

	screen.InjectKey(tcell.KeyRight, 0, tcell.ModCtrl|tcell.ModShift)
	waitForDraw(t, screen)
	if leftWeight(app) != initial+1 {
		t.Fatalf("expected Ctrl+Shift+Right to grow the left panel by 1, got leftWeight=%d (was %d)", leftWeight(app), initial)
	}

	screen.InjectKey(tcell.KeyLeft, 0, tcell.ModAlt|tcell.ModShift)
	waitForDraw(t, screen)
	if leftWeight(app) != initial {
		t.Fatalf("expected Option/Alt+Shift+Left to shrink the left panel back by 1, got leftWeight=%d (want %d)", leftWeight(app), initial)
	}

	screen.InjectKey(tcell.KeyLeft, 0, tcell.ModAlt|tcell.ModShift)
	waitForDraw(t, screen)
	if leftWeight(app) != initial-1 {
		t.Fatalf("expected a second Option/Alt+Shift+Left to shrink further, got leftWeight=%d (want %d)", leftWeight(app), initial-1)
	}
}

// TestCtrlEExecutes checks that Ctrl+E — the primary, always-reliable
// execute shortcut (a raw control byte, like Ctrl+F/Ctrl+S) — triggers
// request execution. Added after confirming, in a dump of a real macOS
// terminal's key events, that Ctrl+Enter/Option+Enter/Alt+Enter are all reported
// identically to plain Enter (Ctrl+M *is* Enter's control byte, and that
// terminal attaches no modifier information to it at all).
func TestCtrlEExecutes(t *testing.T) {
	app, screen := newTestApp(t)

	injectText(screen, "GET _cat/health")
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
	waitForDraw(t, screen)

	text := screenText(screen)
	if strings.Contains(text, app.msgs.StatusIdle) {
		t.Errorf("expected Ctrl+E to trigger execution (status bar no longer idle), got:\n%s", text)
	}
}

// TestOptionAltEnterExecutes checks that Option/Alt+Enter still triggers
// request execution as a best-effort fallback, on terminals that do report
// Enter with a modifier — Ctrl+E (TestCtrlEExecutes) is the recommended,
// guaranteed-reliable shortcut; this path isn't (see isExecuteShortcut).
func TestOptionAltEnterExecutes(t *testing.T) {
	app, screen := newTestApp(t)

	injectText(screen, "GET _cat/health")
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModAlt)
	waitForDraw(t, screen)

	// executeCurrent() calls status.SetRunning() synchronously before the
	// (here unreachable, 127.0.0.1:1) HTTP call runs in a goroutine — so the
	// status bar switching away from "ready"/"prêt" is proof the shortcut
	// fired, independent of how the network call itself resolves.
	text := screenText(screen)
	if strings.Contains(text, app.msgs.StatusIdle) {
		t.Errorf("expected Option/Alt+Enter to trigger execution (status bar no longer idle), got:\n%s", text)
	}
}

// TestF4ReformatsBodyUnderCursor checks the F4 shortcut end-to-end (SPEC.md
// §7 backlog #1): re-indents the compact JSON body of the request under the
// cursor, only when the editor is focused.
func TestF4ReformatsBodyUnderCursor(t *testing.T) {
	app, screen := newTestApp(t)

	injectText(screen, `POST _search`)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	injectText(screen, `{"query":{"match_all":{}}}`)
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyF4, 0, tcell.ModNone)
	waitForDraw(t, screen)

	got := editorText(app)
	want := "POST _search\n{\n  \"query\": {\n    \"match_all\": {}\n  }\n}"
	if got != want {
		t.Errorf("expected the body to be reindented, got:\n%s\nwant:\n%s", got, want)
	}
}

// TestF4DoesNothingWhenResultPanelFocused checks that F4 only acts on the
// editor, like Ctrl+E and Tab/F10 — no effect when the right panel has
// focus.
func TestF4DoesNothingWhenResultPanelFocused(t *testing.T) {
	app, screen := newTestApp(t)

	injectText(screen, `POST _search`)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	injectText(screen, `{"query":{"match_all":{}}}`)
	waitForDraw(t, screen)
	want := editorText(app)

	onUI(app, app.focusResultPanel)
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyF4, 0, tcell.ModNone)
	waitForDraw(t, screen)

	if got := editorText(app); got != want {
		t.Errorf("expected F4 to have no effect while the result panel is focused, got:\n%s", got)
	}
}

// TestF4ReportsNoBodyToFormat checks the "nothing to reformat" case (a
// request with no JSON body) reports a clear status message instead of
// silently doing nothing.
func TestF4ReportsNoBodyToFormat(t *testing.T) {
	app, screen := newTestApp(t)

	injectText(screen, "GET _cat/health")
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyF4, 0, tcell.ModNone)
	waitForDraw(t, screen)

	// A short, stable prefix rather than the full message: the 80-column
	// simulated screen truncates the status bar before the end of the
	// (longer, French) message text.
	prefix := app.msgs.ErrNoBodyToFormat[:15]
	if text := screenText(screen); !strings.Contains(text, prefix) {
		t.Errorf("expected an error starting with %q, got:\n%s", prefix, text)
	}
}

// TestF9CopiesRequestAsCurl checks the F9 shortcut end-to-end (SPEC.md §7
// backlog #3): copies an equivalent curl command for the request under the
// cursor to the clipboard. Auth redaction itself is covered exhaustively by
// esclient's own CurlCommand tests — this just confirms the shortcut is
// wired up and actually reaches the clipboard.
func TestF9CopiesRequestAsCurl(t *testing.T) {
	_, screen := newTestApp(t)

	injectText(screen, "GET _cat/health?v")
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyF9, 0, tcell.ModNone)
	waitForDraw(t, screen)

	got := string(screen.GetClipboardData())
	// This test client uses HTTP, so the command needs no TLS options.
	want := "curl -X GET 'http://127.0.0.1:1/_cat/health?v'"
	if got != want {
		t.Errorf("expected the clipboard to contain %q, got %q", want, got)
	}
}

// TestF9DoesNothingWhenResultPanelFocused checks that F9 only acts on the
// editor, like F4/Ctrl+E/Tab — no effect when the right panel has focus.
func TestF9DoesNothingWhenResultPanelFocused(t *testing.T) {
	app, screen := newTestApp(t)

	injectText(screen, "GET _cat/health?v")
	waitForDraw(t, screen)

	onUI(app, app.focusResultPanel)
	waitForDraw(t, screen)

	screen.InjectKey(tcell.KeyF9, 0, tcell.ModNone)
	waitForDraw(t, screen)

	if got := screen.GetClipboardData(); len(got) != 0 {
		t.Errorf("expected F9 to have no effect while the result panel is focused, got clipboard %q", got)
	}
}

// Closing a popup gives the keyboard back to the panel it was opened from.
func TestPopupsReturnFocusToTheirPanel(t *testing.T) {
	popups := []struct {
		name string
		key  tcell.Key
	}{{"help", tcell.KeyF1}, {"recipes", tcell.KeyF8}, {"history", tcell.KeyCtrlP}}
	for _, popup := range popups {
		for _, onEditor := range []bool{true, false} {
			app, screen := newTestAppWith(t, testAppOptions{history: true})
			visible := func() bool {
				return uiValue(app, func() bool { return app.helpVisible || app.recipesVisible || app.historyVisible })
			}
			panel := func() bool {
				return uiValue(app, func() bool {
					if onEditor {
						return app.focusedIsEditor && app.tapp.GetFocus() == app.editor.Primitive()
					}
					return !app.focusedIsEditor && app.tapp.GetFocus() == app.result.Primitive()
				})
			}
			if !onEditor {
				onUI(app, app.focusResultPanel)
			}
			if !panel() {
				t.Fatalf("%s, onEditor=%v: wrong panel at the start", popup.name, onEditor)
			}
			screen.InjectKey(popup.key, 0, tcell.ModNone)
			eventually(t, popup.name+" to open", visible)
			screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
			eventually(t, popup.name+" to close", func() bool { return !visible() })
			if !panel() {
				t.Errorf("%s, onEditor=%v: the focus did not come back", popup.name, onEditor)
			}
		}
	}
}
