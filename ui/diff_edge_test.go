package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/esclient"
)

// Edge cases of the comparison: tables whose rows move, several connections,
// the bound of the memory.

func TestDiffCatTableRowsSwapped(t *testing.T) {
	url := newReplyServer(t,
		diffReply{200, "health index docs\ngreen alpha 10\ngreen beta 20\ngreen gamma 30\n"},
		diffReply{200, "health index docs\ngreen beta 20\ngreen alpha 10\ngreen gamma 31\ngreen delta 40\n"})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	twoRuns(t, app, screen, "GET _cat/indices?v")
	ctrlD(t, app, screen)
	got := strings.Join(marked(app), "|")
	if strings.Contains(got, "alpha") || strings.Contains(got, "beta") {
		t.Errorf("a moved row is marked: %q", got)
	}
	if !strings.Contains(got, "31") || !strings.Contains(got, "delta") {
		t.Errorf("the changed cell or the new row is not marked: %q", got)
	}
	if msg := statusMessage(app); !strings.Contains(msg, "changements : 2, disparus : 0") {
		t.Errorf("status %q", msg)
	}
}

// echoServer answers every request with the same JSON body, counting those
// that are not the detection one.
func echoServer(t *testing.T, body string) *testCluster {
	t.Helper()
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte(`{"version": {"number": "9.5.4"}, "tagline": "You Know, for Search"}`))
			return
		}
		atomic.AddInt32(&n, 1)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &testCluster{name: "c" + srv.URL, url: srv.URL}
}

func TestDiffAcrossConnections(t *testing.T) {
	a := &testCluster{name: "alpha", url: newScriptServer(t, func(n int, w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"a":1,"b":%d}`, n)
	}).url}
	b := &testCluster{name: "beta", url: newScriptServer(t, statusAnswers(200)).url}
	h := newSessionsHarness(t, a, b)

	appA := h.connectTo(t, a)
	twoRuns(t, appA, h.screen, "GET idx/_count")
	h.key(t, tcell.KeyCtrlO)
	appB := h.connectTo(t, b)
	// The second connection has its own memory: the first run there has
	// nothing to compare with.
	execute(t, appB, h.screen, "GET idx/_count")
	waitAnswered(t, appB, 1)
	if diffState(appB).hasPrev {
		t.Error("the second connection offers to compare with the first one's run")
	}
	ctrlD(t, appB, h.screen)
	if msg := statusMessage(appB); msg != appB.msgs.DiffNothing {
		t.Errorf("status %q", msg)
	}

	// Back on the first: still comparable.
	h.key(t, tcell.KeyCtrlO)
	h.choose(t, h.indexOf(a.url))
	h.waitFor(t, a)
	ctrlD(t, appA, h.screen)
	if got := marked(appA); len(got) != 1 {
		t.Errorf("marked = %q after the round trip", got)
	}
	if title := titleOf(appA); !strings.Contains(title, "comparé à ") {
		t.Errorf("title %q", title)
	}
}

func TestDiffMemoryForgetsBeyondFiftyRequests(t *testing.T) {
	c := echoServer(t, `{"a":1}`)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: c.url})
	execute(t, app, screen, "GET first/_count")
	waitAnswered(t, app, 1)
	for i := 0; i < diffMemoryKeys; i++ {
		execute(t, app, screen, fmt.Sprintf("GET other%d/_count", i))
		want := i + 2
		eventually(t, "the answer", func() bool {
			return uiValue(app, func() bool { return app.running == nil && app.diffs.answers != nil }) &&
				uiValue(app, func() int { return len(app.diffs.order) }) == min(want, diffMemoryKeys) &&
				strings.HasPrefix(statusMessage(app), "HTTP ")
		})
		time.Sleep(5 * time.Millisecond)
	}
	if _, ok := diffLast(app, "first/_count"); ok {
		t.Fatal("the first request is still remembered")
	}
	execute(t, app, screen, "GET first/_count")
	eventually(t, "the rerun", func() bool {
		_, ok := diffLast(app, "first/_count")
		return ok && uiValue(app, func() bool { return app.running == nil })
	})
	if diffState(app).hasPrev {
		t.Error("the forgotten request offers a comparison")
	}
	if msg := statusMessage(app); strings.Contains(msg, "Ctrl+D") {
		t.Errorf("status offers a comparison: %q", msg)
	}
	ctrlD(t, app, screen)
	if msg := statusMessage(app); msg != app.msgs.DiffNothing {
		t.Errorf("status %q", msg)
	}
}

// A compact JSON answer under the limit can grow beyond it once indented: the
// limit is on the answer as received, so it is still compared.
func TestDiffPrepareLimitIsOnTheRawAnswer(t *testing.T) {
	prev := diffAnswer{body: strings.Repeat("x", watchCompareLimit+1), isJSON: false}
	result := &esclient.Result{StatusCode: 200, Body: []byte("y")}
	d := diffPrepare("k", prev, true, "_cat/indices", result, renderResult("GET", "_cat/indices", nil, result.Body))
	if d.tooBig || !d.compared {
		t.Errorf("tooBig %v, compared %v: want a comparison", d.tooBig, d.compared)
	}
}

// A watch started on a compared result, then stopped before its first pass,
// leaves the plain answer on screen: nothing stays marked, and Ctrl+D keeps it.
func TestDiffWatchStoppedBeforeItsFirstPass(t *testing.T) {
	url, _ := newDiffServer(t, map[int32]bool{3: true}, 0)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	twoRuns(t, app, screen, "GET idx/_count")
	ctrlD(t, app, screen)
	if !uiValue(app, func() bool { return app.result.diffing }) {
		t.Fatal("not compared")
	}
	raw := uiValue(app, func() string { return app.result.PlainText() })
	onUI(app, func() { app.startWatch(readyRequest{method: "GET", path: "idx/_count"}, 5) })
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if isWatching(app) {
		t.Fatal("still watching")
	}
	ctrlD(t, app, screen)
	if got := marked(app); len(got) != 0 {
		t.Errorf("marked: %q", got)
	}
	if title := titleOf(app); strings.Contains(title, "comparé") {
		t.Errorf("title %q", title)
	}
	if got := uiValue(app, func() string { return app.result.PlainText() }); got != raw {
		t.Errorf("result changed: %q", got)
	}
	if msg := statusMessage(app); msg != app.msgs.DiffNothing {
		t.Errorf("status %q", msg)
	}
}

// Criterion 3: another value of a variable is another request; Ctrl+D leaves
// the result as it is.
func TestDiffOtherVariableValue(t *testing.T) {
	url, _ := newDiffServer(t, nil, 0)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	onUI(app, func() { app.variables = map[string]string{"index": "a"} })
	execute(t, app, screen, "GET ${index}/_count")
	waitAnswered(t, app, 1)
	onUI(app, func() { app.variables = map[string]string{"index": "b"} })
	execute(t, app, screen, "GET ${index}/_count")
	waitAnswered(t, app, 2)
	raw := uiValue(app, func() string { return app.result.displayedText })
	ctrlD(t, app, screen)
	if msg := statusMessage(app); msg != app.msgs.DiffNothing {
		t.Errorf("status %q", msg)
	}
	if got := uiValue(app, func() string { return app.result.displayedText }); got != raw {
		t.Errorf("result changed by Ctrl+D")
	}
}
