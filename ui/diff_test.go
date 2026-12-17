package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Tests of what the App keeps of the answers for the comparison (Ctrl+D):
// the memory, and the offer on the status line.

// diffServer answers {"n":<request number>}; the requests whose number is in
// hang wait until the client gives up. size, if set, is the length of the
// padding it adds to the answer.
func newDiffServer(t *testing.T, hang map[int32]bool, size int) (url string, requests *int32) {
	t.Helper()
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := atomic.AddInt32(&n, 1)
		if hang[i] {
			<-r.Context().Done()
			return
		}
		_, _ = w.Write([]byte(`{"v":1,"pad":"` + strings.Repeat("x", size) + `"}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &n
}

func diffLast(app *App, path string) (diffAnswer, bool) {
	var a diffAnswer
	var ok bool
	onUI(app, func() { a, ok = app.diffs.last(newDiffKey("GET", path, "")) })
	return a, ok
}

func diffState(app *App) diffShown { return uiValue(app, func() diffShown { return app.diffShown }) }

func waitAnswered(t *testing.T, app *App, n int) {
	t.Helper()
	eventually(t, "the answer", func() bool {
		return strings.HasPrefix(statusMessage(app), "HTTP ") && uiValue(app, func() bool { return app.running == nil }) &&
			uiValue(app, func() int { return len(app.diffs.answers) }) >= n
	})
}

func TestDiffOfferAfterSecondRun(t *testing.T) {
	url, _ := newDiffServer(t, nil, 0)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	onUI(app, func() { app.variables = map[string]string{"index": "a"} })

	execute(t, app, screen, "GET ${index}/_count")
	waitAnswered(t, app, 1)
	if msg := statusMessage(app); strings.Contains(msg, "Ctrl+D") {
		t.Errorf("first run: unexpected offer %q", msg)
	}
	first, ok := diffLast(app, "a/_count")
	if !ok {
		t.Fatal("first answer not remembered")
	}

	onUI(app, func() { app.variables = map[string]string{"index": "b"} })
	execute(t, app, screen, "GET ${index}/_count")
	waitAnswered(t, app, 2)
	if msg := statusMessage(app); strings.Contains(msg, "Ctrl+D") {
		t.Errorf("other variable value: unexpected offer %q", msg)
	}

	onUI(app, func() { app.variables = map[string]string{"index": "a"} })
	execute(t, app, screen, "GET ${index}/_count")
	eventually(t, "the offer", func() bool { return strings.Contains(statusMessage(app), "Ctrl+D") })
	if msg, want := statusMessage(app), "Ctrl+D : comparer à "+first.at.Format("15:04:05"); !strings.Contains(msg, want) {
		t.Errorf("status %q does not contain %q", msg, want)
	}
	if d := diffState(app); d.key == "" || !d.hasPrev || !d.compared || d.prev.at != first.at {
		t.Errorf("state: %+v", d)
	}
}

func TestDiffAbandonedRunIsNotRemembered(t *testing.T) {
	url, _ := newDiffServer(t, map[int32]bool{2: true}, 0)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})

	execute(t, app, screen, "GET idx/_count")
	waitAnswered(t, app, 1)
	first, _ := diffLast(app, "idx/_count")

	execute(t, app, screen, "GET idx/_count")
	eventually(t, "the run in flight", func() bool { return uiValue(app, func() bool { return app.running != nil }) })
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	eventually(t, "the run abandoned", func() bool { return uiValue(app, func() bool { return app.running == nil }) })
	time.Sleep(100 * time.Millisecond)
	if got, _ := diffLast(app, "idx/_count"); got.at != first.at {
		t.Errorf("the abandoned run was remembered: %v instead of %v", got.at, first.at)
	}

	time.Sleep(10 * time.Millisecond)
	execute(t, app, screen, "GET idx/_count")
	eventually(t, "the offer", func() bool { return strings.Contains(statusMessage(app), "Ctrl+D") })
	if msg, want := statusMessage(app), "comparer à "+first.at.Format("15:04:05"); !strings.Contains(msg, want) {
		t.Errorf("status %q does not contain %q", msg, want)
	}
}

func TestDiffStoppedWatchHasNoState(t *testing.T) {
	url, _ := newDiffServer(t, nil, 0)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	execute(t, app, screen, "GET idx/_count")
	waitAnswered(t, app, 1)
	if diffState(app).key == "" {
		t.Fatal("no state after a run")
	}
	startWatching(t, app, screen, 30*time.Millisecond, "GET idx/_count")
	eventually(t, "a watch pass", func() bool { return strings.Contains(resultTitle(app), "suivi") })
	if diffState(app).key != "" {
		t.Error("state kept while watching")
	}
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if isWatching(app) || diffState(app).key != "" {
		t.Errorf("after the stop: watching %v, state %+v", isWatching(app), diffState(app))
	}
}

func TestDiffTooBigIsNotKept(t *testing.T) {
	url, _ := newDiffServer(t, nil, watchCompareLimit+10)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	for range 2 {
		execute(t, app, screen, "GET idx/_count")
		// Formatting a megabyte takes a while under the race detector.
		deadline := time.Now().Add(60 * time.Second)
		for !strings.HasPrefix(statusMessage(app), "HTTP ") && time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
		}
		if !strings.HasPrefix(statusMessage(app), "HTTP ") {
			t.Fatalf("no answer: %q", statusMessage(app))
		}
		if _, ok := diffLast(app, "idx/_count"); ok {
			t.Error("a too big answer was kept")
		}
		if msg := statusMessage(app); strings.Contains(msg, "Ctrl+D") {
			t.Errorf("offer for a too big answer: %q", msg)
		}
	}
	if d := diffState(app); !d.tooBig {
		t.Errorf("state: %+v", d)
	}
}
