package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/config"
	"github.com/gnocent/termdevtools/history"
)

const historyTestURL = "http://127.0.0.1:1"

// historyView is what the history window shows at one instant.
type historyView struct {
	visible bool
	labels  []string // as listed, color tags stripped
	current int
	title   string
	preview string
}

func readHistory(app *App) historyView {
	var v historyView
	onUI(app, func() {
		h := app.hist
		v.visible = app.historyVisible
		for i := 0; i < h.list.GetItemCount(); i++ {
			label, _ := h.list.GetItemText(i)
			v.labels = append(v.labels, plainText(label))
		}
		v.current = h.list.GetCurrentItem()
		v.title = h.frame.GetTitle()
		v.preview = h.preview.GetText(true)
	})
	return v
}

// ownHistory gives the history file of historyTestURL under a configuration
// directory of its own, to be passed to the app as testAppOptions.configHome.
func ownHistory(t *testing.T) (history.Log, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	path, err := config.HistoryPathForURL(historyTestURL)
	if err != nil {
		t.Fatal(err)
	}
	return history.Log{Path: path}, home
}

// record writes an execution and, if done, its outcome.
func record(t *testing.T, log history.Log, e history.Entry, done bool, status int, d time.Duration) {
	t.Helper()
	if err := log.Start(e); err != nil {
		t.Fatal(err)
	}
	if done {
		if err := log.Finish(e.At, status, d); err != nil {
			t.Fatal(err)
		}
	}
}

func openHistory(t *testing.T, app *App, screen tcell.SimulationScreen) historyView {
	t.Helper()
	screen.InjectKey(tcell.KeyCtrlP, 0, tcell.ModNone)
	eventually(t, "the history to open", func() bool { return readHistory(app).visible })
	return readHistory(app)
}

func TestHistoryListsExecutionsMostRecentFirst(t *testing.T) {
	log, home := ownHistory(t)
	base := time.Date(2026, 1, 2, 15, 4, 5, 0, time.Local)
	record(t, log, history.Entry{At: base, Method: "GET", Path: "_cluster/health"}, true, 200, 9*time.Millisecond)
	record(t, log, history.Entry{At: base.Add(time.Minute), Method: "DELETE", Path: "${index}", Sent: "logs-2025"}, true, 404, 214*time.Millisecond)
	record(t, log, history.Entry{At: base.Add(2 * time.Minute), Method: "GET", Path: "_cat/shards", Watch: 5}, true, 0, 30*time.Second)
	record(t, log, history.Entry{At: base.Add(3 * time.Minute), Method: "POST", Path: "_reindex", Body: "{}"}, false, 0, 0)

	for _, lang := range []string{"fr", "en"} {
		app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home, lang: lang})
		v := openHistory(t, app, screen)
		d := func(m int) string {
			return base.Add(time.Duration(m) * time.Minute).Format(map[string]string{"fr": "02/01 15:04:05", "en": "01-02 15:04:05"}[lang])
		}
		watched, failed := "(suivi 5 s)", "échec"
		if lang == "en" {
			watched, failed = "(watched 5 s)", "failed"
		}
		if len(v.labels) != 4 || v.current != 0 {
			t.Fatalf("%s: expected 4 rows, the first selected, got %d (current %d)", lang, len(v.labels), v.current)
		}
		want := []string{
			d(3) + "     —" + "          POST _reindex",
			d(2) + " " + failed + "     30s  GET _cat/shards " + watched,
			d(1) + "   404   214ms  DELETE logs-2025",
			d(0) + "   200     9ms  GET _cluster/health",
		}
		for i, w := range want {
			if v.labels[i] != w {
				t.Errorf("%s: row %d is %q, want %q", lang, i, v.labels[i], w)
			}
		}
		if !strings.Contains(v.title, "(4)") {
			t.Errorf("%s: title %q", lang, v.title)
		}
		if lang == "fr" && !strings.Contains(v.title, "Historique (4) — Entrée: aller à la requête, Echap: fermer") {
			t.Errorf("unexpected title %q", v.title)
		}
	}
}

// TestHistorySelectedRowStaysReadable: the selected row carries no color tag
// (they would fight the selection's own colors), the others do.
func TestHistorySelectedRowStaysReadable(t *testing.T) {
	log, home := ownHistory(t)
	base := time.Now().Add(-time.Hour)
	record(t, log, history.Entry{At: base, Method: "GET", Path: "a"}, true, 200, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(time.Second), Method: "GET", Path: "b"}, true, 200, time.Millisecond)
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	openHistory(t, app, screen)
	var first, second string
	onUI(app, func() {
		first, _ = app.hist.list.GetItemText(0)
		second, _ = app.hist.list.GetItemText(1)
	})
	if strings.Contains(first, "[") || !strings.Contains(second, "[") {
		t.Errorf("selected row %q should be plain, the other %q colored", first, second)
	}
	screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	eventually(t, "the selection to move", func() bool { return readHistory(app).current == 1 })
	onUI(app, func() {
		first, _ = app.hist.list.GetItemText(0)
		second, _ = app.hist.list.GetItemText(1)
	})
	if !strings.Contains(first, "[") || strings.Contains(second, "[") {
		t.Errorf("after moving: first %q should be colored, second %q plain", first, second)
	}
}

func TestHistoryIsSharedPerClusterAndFolder(t *testing.T) {
	log, home := ownHistory(t)
	record(t, log, history.Entry{At: time.Now(), Method: "GET", Path: "_cluster/health"}, true, 200, time.Millisecond)

	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	if v := openHistory(t, app, screen); len(v.labels) != 1 {
		t.Errorf("expected the row, got %v", v.labels)
	}
	other, otherScreen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	if v := openHistory(t, other, otherScreen); len(v.labels) != 1 {
		t.Errorf("a second app on the same cluster and folder should see the row, got %v", v.labels)
	}
	// Another cluster has its own file.
	elsewhere, elsewhereScreen := newTestAppWith(t, testAppOptions{history: true, configHome: home, clusterURL: "http://127.0.0.1:2"})
	v := openHistory(t, elsewhere, elsewhereScreen)
	if len(v.labels) != 0 || !strings.Contains(v.preview, "aucune requête exécutée sur ce cluster pour l'instant") {
		t.Errorf("expected an empty history with its message, got %v / %q", v.labels, v.preview)
	}
	if !strings.Contains(v.title, "(0)") {
		t.Errorf("title %q", v.title)
	}
}

func TestHistoryPreview(t *testing.T) {
	log, home := ownHistory(t)
	base := time.Now().Add(-time.Hour)
	record(t, log, history.Entry{At: base, Method: "POST", Path: "_security/user/bob", NoBody: history.NoBodySecret}, true, 200, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(1 * time.Second), Method: "POST", Path: "_bulk", NoBody: history.NoBodySize}, true, 200, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(2 * time.Second), Method: "GET", Path: "_cat/health"}, false, 0, 0)
	record(t, log, history.Entry{At: base.Add(3 * time.Second), Method: "POST", Path: "_reindex?wait_for_completion=true", Body: "{\n  \"a\": 1\n}"}, false, 0, 0)
	record(t, log, history.Entry{At: base.Add(4 * time.Second), Method: "DELETE", Path: "${index}", Sent: "logs-2025"}, true, 200, time.Millisecond)

	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	v := openHistory(t, app, screen)
	if want := "# envoyée : DELETE logs-2025\nDELETE ${index}"; v.preview != want {
		t.Errorf("sent path: got %q, want %q", v.preview, want)
	}
	cases := []struct {
		down int
		want string
	}{
		{1, "# sans réponse : le cluster a pu l'exécuter quand même\nPOST _reindex?wait_for_completion=true\n{\n  \"a\": 1\n}"},
		{1, "# sans réponse\nGET _cat/health"},
		{1, "# corps non gardé : plus de 16 Kio\nPOST _bulk"},
		{1, "# corps non gardé : il peut contenir un secret\nPOST _security/user/bob"},
	}
	for i, c := range cases {
		screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
		eventually(t, "the selection to move", func() bool { return readHistory(app).current == i+c.down })
		if got := readHistory(app).preview; got != c.want {
			t.Errorf("row %d: got %q, want %q", i+1, got, c.want)
		}
	}
}

func TestHistoryEscapesAndCutsLongPaths(t *testing.T) {
	log, home := ownHistory(t)
	long := "logs-application-frontend-*/_count?ignore_unavailable=true&" + strings.Repeat("x", 80)
	record(t, log, history.Entry{At: time.Now().Add(-time.Minute), Method: "GET", Path: long}, true, 200, time.Millisecond)
	record(t, log, history.Entry{At: time.Now(), Method: "GET", Path: "[red]boom[/]"}, true, 200, time.Millisecond)

	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	v := openHistory(t, app, screen)
	if !strings.HasSuffix(v.labels[0], "GET [red]boom[/]") {
		t.Errorf("expected the path shown as is, got %q", v.labels[0])
	}
	if !strings.HasSuffix(v.labels[1], "…") || len([]rune(v.labels[1])) > historyRowWidth {
		t.Errorf("expected a cut row of at most %d columns, got %q", historyRowWidth, v.labels[1])
	}
	if !strings.Contains(screenText(screen), "[red]boom[/]") {
		t.Errorf("expected the path on screen as is")
	}
	// The row is drawn whole, in 80 columns.
	if !strings.Contains(screenText(screen), "…") {
		t.Errorf("expected the cut mark on screen")
	}
}

func TestHistoryLongWatchedPathKeepsItsMention(t *testing.T) {
	log, home := ownHistory(t)
	record(t, log, history.Entry{At: time.Now(), Method: "GET", Path: "_cat/shards/" + strings.Repeat("x", 80), Watch: 5}, true, 200, time.Millisecond)

	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	v := openHistory(t, app, screen)
	if !strings.HasSuffix(v.labels[0], "x… (suivi 5 s)") || len([]rune(v.labels[0])) != historyRowWidth {
		t.Errorf("expected the path cut and the mention whole in %d columns, got %q", historyRowWidth, v.labels[0])
	}
	if !strings.Contains(screenText(screen), " Aperçu ") {
		t.Error("expected the preview to be titled")
	}
}

func TestHistoryOffAndUnreadable(t *testing.T) {
	app, screen := newTestApp(t) // history off
	screen.InjectKey(tcell.KeyCtrlP, 0, tcell.ModNone)
	eventually(t, "the warning", func() bool {
		return strings.Contains(statusText(app), "historique désactivé (history: false dans config.yaml)")
	})
	if readHistory(app).visible {
		t.Error("the window must not open")
	}
	path, _ := config.HistoryPathForURL(historyTestURL)
	if _, err := os.Stat(path); err == nil {
		t.Errorf("no history file should be created: %s", path)
	}

	log, home := ownHistory(t)
	if err := os.MkdirAll(log.Path, 0o700); err != nil { // a directory where the file should be
		t.Fatal(err)
	}
	app, screen = newTestAppWith(t, testAppOptions{history: true, configHome: home})
	screen.InjectKey(tcell.KeyCtrlP, 0, tcell.ModNone)
	eventually(t, "the error", func() bool { return strings.Contains(statusText(app), "historique illisible") })
	if readHistory(app).visible {
		t.Error("the window must not open")
	}
}

func TestHistoryEscapeReturnsFocusAndCtrlPYieldsToPopups(t *testing.T) {
	for _, onEditor := range []bool{true, false} {
		app, screen := newTestAppWith(t, testAppOptions{history: true})
		if !onEditor {
			screen.InjectKey(tcell.KeyRight, 0, tcell.ModCtrl)
			eventually(t, "the result panel focus", func() bool {
				var focused bool
				onUI(app, func() { focused = !app.focusedIsEditor })
				return focused
			})
		}
		openHistory(t, app, screen)
		screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
		eventually(t, "the window to close", func() bool { return !readHistory(app).visible })
		var back bool
		onUI(app, func() {
			if onEditor {
				back = app.tapp.GetFocus() == app.editor.Primitive()
			} else {
				back = !app.focusedIsEditor
			}
		})
		if !back {
			t.Errorf("onEditor=%v: the focus did not come back", onEditor)
		}
	}

	for name, open := range map[string]tcell.Key{"recipes": tcell.KeyF8, "help": tcell.KeyF1} {
		app, screen := newTestAppWith(t, testAppOptions{history: true})
		screen.InjectKey(open, 0, tcell.ModNone)
		eventually(t, name+" to open", func() bool {
			var shown bool
			onUI(app, func() { shown = app.recipesVisible || app.helpVisible })
			return shown
		})
		screen.InjectKey(tcell.KeyCtrlP, 0, tcell.ModNone)
		screen.InjectKey(tcell.KeyF64, 0, tcell.ModNone)
		time.Sleep(50 * time.Millisecond)
		if readHistory(app).visible {
			t.Errorf("Ctrl+P must not open the history over %s", name)
		}
	}
}
