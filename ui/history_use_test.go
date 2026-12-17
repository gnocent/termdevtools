package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/config"
	"github.com/gnocent/termdevtools/history"
)

// Tests of the history window's filter and of what Enter does.

// setFilter types text in the window's filter.
func setFilter(app *App, text string) {
	onUI(app, func() { app.hist.filter.SetText(text) })
}

func editorHasFocus(app *App) bool {
	return uiValue(app, func() bool { return app.focusedIsEditor && app.tapp.GetFocus() == app.editor.Primitive() })
}

// useCluster gives a server's history its own configuration directory.
func useCluster(t *testing.T, url string) (history.Log, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	return historyLog(t, url), home
}

func TestHistoryFilter(t *testing.T) {
	log, home := ownHistory(t)
	base := time.Date(2026, 12, 16, 14, 0, 0, 0, time.Local)
	record(t, log, history.Entry{At: base, Method: "GET", Path: "_cluster/health"}, true, 200, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(time.Minute), Method: "DELETE", Path: "${index}", Sent: "logs-2025"}, true, 404, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(2 * time.Minute), Method: "POST", Path: "_search", Body: `{"query": {"match": {"Host": "web-7"}}}`}, true, 0, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(3 * time.Minute), Method: "GET", Path: "_cat/shards", Watch: 5}, true, 200, time.Millisecond)

	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	openHistory(t, app, screen)
	cases := []struct {
		filter string
		want   int
	}{
		{"", 4}, {"get", 2}, {"LOGS-2025", 1}, {"index", 1}, {"delete 404", 1}, {"404", 1},
		{"échec", 1}, {"web-7", 1}, {"suivi", 1}, {"get shards", 1}, {"get delete", 0},
	}
	for _, c := range cases {
		setFilter(app, c.filter)
		if got := len(readHistory(app).labels); got != c.want {
			t.Errorf("filter %q: %d rows, want %d", c.filter, got, c.want)
		}
	}
	// No match: message, Enter without effect, window still open.
	setFilter(app, "nothing-like-this")
	v := readHistory(app)
	if !strings.Contains(v.preview, "aucune exécution ne correspond") || !strings.Contains(v.title, "(0)") {
		t.Errorf("no match: %q / %q", v.preview, v.title)
	}
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	time.Sleep(50 * time.Millisecond)
	if !readHistory(app).visible || editorText(app) != "" {
		t.Errorf("Enter on an empty list must do nothing; editor %q", editorText(app))
	}
}

func TestHistoryEnterAddsTheRequest(t *testing.T) {
	server, url := newRecordingServer(t)
	log, home := useCluster(t, url)
	record(t, log, history.Entry{At: time.Date(2026, 12, 16, 14, 22, 47, 0, time.Local), Method: "DELETE", Path: "${index}", Sent: "logs-2025"}, true, 404, time.Millisecond)
	record(t, log, history.Entry{At: time.Date(2026, 12, 16, 14, 25, 0, 0, time.Local), Method: "GET", Path: "_cat/health"}, true, 200, time.Millisecond)

	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true, configHome: home, starter: "GET _cat/nodes"})
	openHistory(t, app, screen)
	setFilter(app, "logs-2025")
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the window to close", func() bool { return !readHistory(app).visible })

	if got, want := editorText(app), "GET _cat/nodes\n\nDELETE ${index}\n"; got != want {
		t.Errorf("editor %q, want %q", got, want)
	}
	if !editorHasFocus(app) {
		t.Error("the focus should be on the editor")
	}
	if line := uiValue(app, app.editor.CursorLine); line != 2 {
		t.Errorf("cursor on line %d, want 2", line)
	}
	if got := statusText(app); !strings.Contains(got, "requête du 16/12 14:22:47 ajoutée à l'éditeur") {
		t.Errorf("status %q", got)
	}
	// One Ctrl+Z removes it.
	screen.InjectKey(tcell.KeyCtrlZ, 0, tcell.ModNone)
	eventually(t, "undo", func() bool { return editorText(app) == "GET _cat/nodes" })
	time.Sleep(50 * time.Millisecond)
	if got := server.received(); len(got) != 0 {
		t.Errorf("nothing should be sent, got %v", got)
	}
}

func TestHistoryEnterFindsTheRequestAlreadyThere(t *testing.T) {
	log, home := ownHistory(t)
	at := time.Date(2026, 12, 16, 14, 31, 8, 0, time.Local)
	record(t, log, history.Entry{At: at, Method: "POST", Path: "idx/_search", Body: `{"size": 1}`}, true, 200, time.Millisecond)

	text := "# first\nPOST idx/_search\n{\"size\": 1}\n\nGET x\n\nPOST idx/_search\n\n  {\"size\": 1}  \n\nGET y"
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home, starter: text})
	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the window to close", func() bool { return !readHistory(app).visible })
	if editorText(app) != text {
		t.Errorf("the text must not change: %q", editorText(app))
	}
	// Two copies: the one closest to the end.
	if line := uiValue(app, app.editor.CursorLine); line != 6 {
		t.Errorf("cursor on line %d, want 6", line)
	}
	if got := statusText(app); !strings.Contains(got, "requête du 16/12 14:31:08 : déjà dans l'éditeur") {
		t.Errorf("status %q", got)
	}
	if !editorHasFocus(app) {
		t.Error("the focus should be on the editor")
	}
}

func TestHistoryEnterSameRequestOtherBody(t *testing.T) {
	log, home := ownHistory(t)
	record(t, log, history.Entry{At: time.Now(), Method: "POST", Path: "idx/_search", Body: `{"size": 1}`}, true, 200, time.Millisecond)
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home, starter: "POST idx/_search\n{\"size\": 2}"})
	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the request to be added", func() bool {
		return editorText(app) == "POST idx/_search\n{\"size\": 2}\n\nPOST idx/_search\n{\"size\": 1}\n"
	})
}

func TestHistoryEnterWithoutKeptBody(t *testing.T) {
	log, home := ownHistory(t)
	record(t, log, history.Entry{At: time.Date(2026, 12, 16, 14, 0, 1, 0, time.Local), Method: "PUT", Path: "_security/user/bob", NoBody: history.NoBodySecret}, true, 200, time.Millisecond)
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})

	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the request to be added", func() bool { return editorText(app) == "PUT _security/user/bob\n" })
	if got := statusText(app); !strings.Contains(got, "requête du 16/12 14:00:01 ajoutée à l'éditeur, sans son corps") {
		t.Errorf("status %q", got)
	}

	// The user types a body: the request is now there, whatever the body.
	onUI(app, func() { app.editor.view.SetText("PUT _security/user/bob\n{\"password\": \"x\"}", true) })
	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the notice", func() bool { return strings.Contains(statusText(app), "déjà dans l'éditeur") })
	if got := editorText(app); got != "PUT _security/user/bob\n{\"password\": \"x\"}" {
		t.Errorf("text changed: %q", got)
	}
}

func TestHistoryEnglishMessages(t *testing.T) {
	log, home := ownHistory(t)
	record(t, log, history.Entry{At: time.Date(2026, 12, 16, 14, 22, 47, 0, time.Local), Method: "GET", Path: "a"}, true, 200, time.Millisecond)
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home, lang: "en"})
	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the message", func() bool { return strings.Contains(statusText(app), "request of 12-16 14:22:47 added to the editor") })
	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the message", func() bool { return strings.Contains(statusText(app), "12-16 14:22:47: already in the editor") })
}

func TestHistoryEnterFromResultPanelAndClick(t *testing.T) {
	log, home := ownHistory(t)
	base := time.Now().Add(-time.Hour)
	record(t, log, history.Entry{At: base, Method: "GET", Path: "first"}, true, 200, time.Millisecond)
	record(t, log, history.Entry{At: base.Add(time.Second), Method: "GET", Path: "second"}, true, 200, time.Millisecond)
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home, mouse: true})

	screen.InjectKey(tcell.KeyRight, 0, tcell.ModCtrl)
	eventually(t, "the result panel focus", func() bool { return !uiValue(app, func() bool { return app.focusedIsEditor }) })
	openHistory(t, app, screen)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the request", func() bool { return editorText(app) == "GET second\n" })
	if !editorHasFocus(app) {
		t.Error("the focus should be on the editor")
	}

	openHistory(t, app, screen)
	var x, y int
	onUI(app, func() { x, y, _, _ = app.hist.list.GetInnerRect() })
	click(screen, x+3, y+1) // second row: the older execution
	eventually(t, "the clicked request", func() bool { return strings.HasSuffix(editorText(app), "GET first\n") })
	if readHistory(app).visible || !editorHasFocus(app) {
		t.Error("the window should be closed, the focus on the editor")
	}
}

func TestHistoryAddedRequestRunsAndRespectsProtection(t *testing.T) {
	for _, protection := range []string{"", config.ProtectionReadOnly} {
		server, url := newRecordingServer(t)
		log, home := useCluster(t, url)
		record(t, log, history.Entry{At: time.Now().Add(-time.Hour), Method: "DELETE", Path: "my-index"}, true, 200, time.Millisecond)
		app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true, configHome: home, protection: protection})
		openHistory(t, app, screen)
		screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
		eventually(t, "the request", func() bool { return editorText(app) == "DELETE my-index\n" })
		time.Sleep(50 * time.Millisecond)
		if got := server.received(); len(got) != 0 {
			t.Fatalf("%q: Enter must send nothing, got %v", protection, got)
		}

		screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
		if protection == "" {
			eventually(t, "the request to be sent", func() bool { return len(server.received()) == 1 })
			if got := server.received(); got[0] != "DELETE /my-index" {
				t.Errorf("sent %v", got)
			}
			continue
		}
		eventually(t, "the refusal", func() bool { return strings.Contains(statusText(app), "lecture seule : écriture non envoyée") })
		if got := server.received(); len(got) != 0 {
			t.Errorf("read_only: nothing should be sent, got %v", got)
		}
	}
}

func TestHistoryLongDurationsAndBigFilter(t *testing.T) {
	log, home := ownHistory(t)
	base := time.Now().Add(-48 * time.Hour)
	body := strings.Repeat("x", 16000)
	for i := 0; i < 1000; i++ {
		record(t, log, history.Entry{At: base.Add(time.Duration(i) * time.Second), Method: "POST", Path: fmt.Sprintf("idx-%d/_search", i), Body: body + fmt.Sprint(i)}, true, 200, 83*time.Second+400*time.Millisecond)
	}
	app, screen := newTestAppWith(t, testAppOptions{history: true, configHome: home})
	v := openHistory(t, app, screen)
	if len(v.labels) != 1000 || !strings.Contains(v.labels[0], "  200   1m23s  POST") {
		t.Fatalf("rows %d, first %q", len(v.labels), v.labels[0])
	}
	start := time.Now()
	for _, f := range []string{"idx-99", "idx-99 x", "zzz", ""} {
		setFilter(app, f)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("four filter changes took %v", d)
	}
	if got := len(readHistory(app).labels); got != 1000 {
		t.Errorf("empty filter: %d rows", got)
	}
	setFilter(app, "idx-99/")
	if got := len(readHistory(app).labels); got != 1 {
		t.Errorf("idx-99/: %d rows", got)
	}
}
