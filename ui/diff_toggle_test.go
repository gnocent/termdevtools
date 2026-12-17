package ui

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Tests of the switch between the answer and its comparison (Ctrl+D).

type diffReply struct {
	status int
	body   string
}

// newReplyServer answers the requests in turn with replies, the last one
// again after that.
func newReplyServer(t *testing.T, replies ...diffReply) string {
	t.Helper()
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(atomic.AddInt32(&n, 1)) - 1
		rep := replies[min(i, len(replies)-1)]
		w.WriteHeader(rep.status)
		_, _ = w.Write([]byte(rep.body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

var markedParts = regexp.MustCompile(`\[::r\](.*?)\[::-\]`)

func marked(app *App) []string {
	text := uiValue(app, func() string { return app.result.displayedText })
	var parts []string
	for _, m := range markedParts.FindAllStringSubmatch(text, -1) {
		parts = append(parts, m[1])
	}
	return parts
}

func ctrlD(t *testing.T, app *App, screen tcell.SimulationScreen) {
	t.Helper()
	screen.InjectKey(tcell.KeyCtrlD, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
}

// twoRuns executes request twice against the server and returns the time of
// the first run.
func twoRuns(t *testing.T, app *App, screen tcell.SimulationScreen, request string) time.Time {
	t.Helper()
	execute(t, app, screen, request)
	waitAnswered(t, app, 1)
	first, ok := diffLast(app, strings.Fields(request)[1])
	if !ok {
		t.Fatal("first answer not remembered")
	}
	time.Sleep(10 * time.Millisecond)
	execute(t, app, screen, request)
	eventually(t, "the second answer", func() bool { return diffState(app).hasPrev })
	return first.at
}

func titleOf(app *App) string { return resultTitle(app) }

func TestDiffToggleMarksThenGoesBack(t *testing.T) {
	// The second answer drops "c": the first has three keys, the second two.
	url := newReplyServer(t,
		diffReply{200, `{"a":1,"b":2,"c":3}`},
		diffReply{200, `{"a":1,"b":20}`})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	at := twoRuns(t, app, screen, "GET _cluster/settings")
	raw := uiValue(app, func() string { return app.result.PlainText() })

	ctrlD(t, app, screen)
	if got := marked(app); len(got) != 1 || got[0] != "20" {
		t.Errorf("marked = %q, want only the changed value", got)
	}
	if msg := statusMessage(app); !strings.Contains(msg, "changements : 1, disparus : 1") {
		t.Errorf("status %q", msg)
	}
	if title := titleOf(app); !strings.Contains(title, "comparé à "+at.Format("15:04:05")) {
		t.Errorf("title %q", title)
	}
	if got := uiValue(app, func() string { return app.result.PlainText() }); got != raw {
		t.Errorf("PlainText of the comparison has marks or changed: %q", got)
	}

	ctrlD(t, app, screen)
	if got := marked(app); len(got) != 0 {
		t.Errorf("still marked: %q", got)
	}
	if title := titleOf(app); strings.Contains(title, "comparé") {
		t.Errorf("title %q", title)
	}
	if msg := statusMessage(app); !strings.Contains(msg, "Ctrl+D : comparer à "+at.Format("15:04:05")) {
		t.Errorf("status %q", msg)
	}

	// A new execution shows the plain answer again.
	ctrlD(t, app, screen)
	execute(t, app, screen, "GET _cluster/settings")
	eventually(t, "the new answer", func() bool {
		return strings.Contains(statusMessage(app), "Ctrl+D : comparer") && titleOf(app) == app.msgs.ResultTitle
	})
	if got := marked(app); len(got) != 0 {
		t.Errorf("marked after a new run: %q", got)
	}
}

func TestDiffToggleNoChange(t *testing.T) {
	url := newReplyServer(t, diffReply{200, `{"a":1}`})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	at := twoRuns(t, app, screen, "GET idx/_count")
	ctrlD(t, app, screen)
	if msg := statusMessage(app); !strings.Contains(msg, "aucun changement depuis "+at.Format("15:04:05")) {
		t.Errorf("status %q", msg)
	}
	if got := marked(app); len(got) != 0 {
		t.Errorf("marked: %q", got)
	}
}

func TestDiffToggleStatusChange(t *testing.T) {
	url := newReplyServer(t, diffReply{200, `{"a":1}`}, diffReply{404, `{"b":2}`})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	twoRuns(t, app, screen, "GET idx/_count")
	ctrlD(t, app, screen)
	if msg := statusMessage(app); !strings.Contains(msg, "HTTP 404, avant 200") {
		t.Errorf("status %q", msg)
	}
	if !uiValue(app, func() bool { return app.result.diffing }) {
		t.Error("bodies not compared")
	}
}

func TestDiffToggleTooBig(t *testing.T) {
	url, _ := newDiffServer(t, nil, watchCompareLimit+10)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	execute(t, app, screen, "GET idx/_count")
	// Formatting a megabyte takes a while under the race detector.
	for deadline := time.Now().Add(60 * time.Second); !diffState(app).tooBig; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no answer")
		}
	}
	ctrlD(t, app, screen)
	if msg := statusMessage(app); msg != app.msgs.DiffTooBig {
		t.Errorf("status %q", msg)
	}
}

func TestDiffToggleNothingAndFormats(t *testing.T) {
	url := newReplyServer(t, diffReply{200, `{"a":1}`}, diffReply{200, `plain text`})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	execute(t, app, screen, "GET idx/_count")
	waitAnswered(t, app, 1)
	ctrlD(t, app, screen)
	if msg := statusMessage(app); msg != app.msgs.DiffNothing {
		t.Errorf("status %q", msg)
	}
	time.Sleep(10 * time.Millisecond)
	execute(t, app, screen, "GET idx/_count")
	eventually(t, "the second answer", func() bool { return diffState(app).hasPrev })
	ctrlD(t, app, screen)
	if msg := statusMessage(app); msg != app.msgs.DiffFormats {
		t.Errorf("status %q", msg)
	}
	if uiValue(app, func() bool { return app.result.diffing }) {
		t.Error("compared although the formats differ")
	}
}

func TestDiffToggleWhileWatching(t *testing.T) {
	url := newReplyServer(t, diffReply{200, `{"a":1}`})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	execute(t, app, screen, "GET idx/_count")
	waitAnswered(t, app, 1)
	startWatching(t, app, screen, time.Hour, "GET idx/_count")
	before := uiValue(app, func() string { return app.result.displayedText })
	ctrlD(t, app, screen)
	if msg := statusMessage(app); msg != app.msgs.DiffWatching {
		t.Errorf("status %q", msg)
	}
	if got := uiValue(app, func() string { return app.result.displayedText }); got != before {
		t.Error("the result changed")
	}
}

func TestDiffEditorKeepsItsDeleteKey(t *testing.T) {
	app, screen := newTestApp(t)
	onUI(app, func() { app.editor.view.SetText("GET abc", false) })
	ctrlD(t, app, screen)
	if got := uiValue(app, func() string { return app.editor.view.GetText() }); got != "GET abc" {
		t.Errorf("Ctrl+D changed the editor: %q", got)
	}
	screen.InjectKey(tcell.KeyDelete, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if got := uiValue(app, func() string { return app.editor.view.GetText() }); got != "ET abc" {
		t.Errorf("Delete: %q", got)
	}
}
