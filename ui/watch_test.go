package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Tests of the watch cycle: passes, marks, stop (Ctrl+R, Esc), failures.

// sequenceServer answers its bodies in turn, the last one for ever, and
// counts the requests it gets and how many ran at once.
type sequenceServer struct {
	bodies  []string
	delay   time.Duration
	status  func(n int) int
	mu      sync.Mutex
	paths   []string
	current int32
	maxSeen int32
}

func newSequenceServer(t *testing.T, delay time.Duration, bodies ...string) (*sequenceServer, string) {
	t.Helper()
	s := &sequenceServer{bodies: bodies, delay: delay}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := atomic.AddInt32(&s.current, 1)
		defer atomic.AddInt32(&s.current, -1)
		s.mu.Lock()
		if now > s.maxSeen {
			s.maxSeen = now
		}
		n := len(s.paths)
		s.paths = append(s.paths, r.URL.Path)
		s.mu.Unlock()
		if s.delay > 0 {
			time.Sleep(s.delay)
		}
		if s.status != nil {
			w.WriteHeader(s.status(n))
		}
		_, _ = w.Write([]byte(s.bodies[min(n, len(s.bodies)-1)]))
	}))
	t.Cleanup(srv.Close)
	return s, srv.URL
}

func (s *sequenceServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.paths)
}

func (s *sequenceServer) concurrent() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.maxSeen
}

// startWatching shortens the second to unit, then Ctrl+R, interval "1", Enter.
func startWatching(t *testing.T, app *App, screen tcell.SimulationScreen, unit time.Duration, request string) {
	t.Helper()
	onUI(app, func() { app.watchUnit = unit })
	ctrlR(t, app, screen, request)
	onUI(app, func() { app.watch.field.SetText("1") })
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitForDraw(t, screen)
}

func isWatching(app *App) bool {
	return uiValue(app, func() bool { return app.watching != nil })
}

func resultTitle(app *App) string {
	return uiValue(app, func() string { return app.result.view.GetTitle() })
}

func displayedMarked(app *App) bool {
	return uiValue(app, func() bool { return strings.Contains(app.result.displayedText, "[::r]") })
}

func TestWatchRunRepeatsThenStops(t *testing.T) {
	for name, stop := range map[string]tcell.Key{"Esc": tcell.KeyEscape, "Ctrl+R": tcell.KeyCtrlR} {
		t.Run(name, func(t *testing.T) {
			server, url := newSequenceServer(t, 0, `{"a":1}`)
			app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
			startWatching(t, app, screen, 30*time.Millisecond, "GET _cluster/health")
			eventually(t, "several passes", func() bool { return server.count() >= 3 })
			if got := resultTitle(app); !strings.Contains(got, "suivi 1 s") {
				t.Errorf("title while watching: %q", got)
			}
			screen.InjectKey(stop, 0, tcell.ModNone)
			waitForDraw(t, screen)
			eventually(t, "the watch to stop", func() bool { return !isWatching(app) })
			time.Sleep(100 * time.Millisecond) // a request may still be on its way
			n := server.count()
			time.Sleep(300 * time.Millisecond)
			if got := server.count(); got != n {
				t.Errorf("requests went on after the stop: %d then %d", n, got)
			}
			if got := resultTitle(app); got != " Résultat " && !strings.HasPrefix(got, " Résultat") || strings.Contains(got, "suivi") {
				t.Errorf("title after the stop: %q", got)
			}
			if msg := statusMessage(app); !strings.HasPrefix(msg, "suivi arrêté après ") {
				t.Errorf("status after the stop: %q", msg)
			}
			if !strings.Contains(resultPlainText(app), `"a": 1`) {
				t.Errorf("the last result was lost: %q", resultPlainText(app))
			}
		})
	}
}

func TestWatchRunMarksAndCounts(t *testing.T) {
	first := "index shard prirep state\nlogs-a 0 p STARTED\nlogs-b 0 p STARTED\n"
	second := "index shard prirep state\nlogs-a 0 p RELOCATING\nlogs-b 0 p STARTED\n"
	server, url := newSequenceServer(t, 0, first, second, second)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 400*time.Millisecond, "GET _cat/shards?v")
	eventually(t, "the first pass", func() bool { return strings.Contains(statusMessage(app), "HTTP 200") })
	if msg := statusMessage(app); !strings.HasSuffix(msg, "— Echap : arrêter le suivi") || strings.Contains(msg, "changement") {
		t.Errorf("first status: %q", msg)
	}
	if displayedMarked(app) {
		t.Error("marks on the first pass")
	}
	eventually(t, "the second pass", func() bool { return strings.Contains(statusMessage(app), "changements : 1, ") })
	if !displayedMarked(app) {
		t.Error("no mark on the second pass")
	}
	if strings.Contains(resultPlainText(app), "[::r]") {
		t.Error("marks in the plain text")
	}
	eventually(t, "the third pass", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
	if displayedMarked(app) {
		t.Error("marks stayed after an identical pass")
	}
	if server.count() < 3 {
		t.Errorf("expected 3 requests, got %d", server.count())
	}
}

func TestWatchRunJSONMarksOnlyTheValue(t *testing.T) {
	server, url := newSequenceServer(t, 0, `{"status":"yellow","n":1}`, `{"status":"green","n":1}`, `{"status":"green","n":1}`)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 400*time.Millisecond, "GET _cluster/health")
	eventually(t, "the second pass", func() bool { return strings.Contains(statusMessage(app), "changements : 1, ") })
	text := uiValue(app, func() string { return app.result.displayedText })
	if !strings.Contains(text, "[::r]") || strings.Count(text, "[::r]") != 1 {
		t.Errorf("expected one mark, got %q", text)
	}
	eventually(t, "the third pass", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
	if displayedMarked(app) {
		t.Error("marks stayed after an identical pass")
	}
	_ = server
}

func TestWatchRunNeverTwoRequestsAtOnce(t *testing.T) {
	server, url := newSequenceServer(t, 120*time.Millisecond, `{"a":1}`)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 10*time.Millisecond, "GET _cluster/health")
	eventually(t, "several passes", func() bool { return server.count() >= 4 })
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if got := server.concurrent(); got != 1 {
		t.Errorf("%d requests at once", got)
	}
}

func TestWatchRunKeepsRequestAndCtrlEStopsIt(t *testing.T) {
	server, url := newSequenceServer(t, 0, `{"a":1}`)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 40*time.Millisecond, "GET watched")
	eventually(t, "a pass", func() bool { return server.count() >= 1 })
	onUI(app, func() { app.editor.view.SetText("GET other", true) })
	eventually(t, "more passes", func() bool { return server.count() >= 3 })
	server.mu.Lock()
	for _, p := range server.paths {
		if p != "/watched" {
			t.Errorf("a pass sent %q", p)
		}
	}
	server.mu.Unlock()
	screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
	if isWatching(app) {
		t.Error("Ctrl+E left the watch running")
	}
	eventually(t, "the new request", func() bool {
		server.mu.Lock()
		defer server.mu.Unlock()
		return server.paths[len(server.paths)-1] == "/other"
	})
	n := server.count()
	time.Sleep(250 * time.Millisecond)
	if got := server.count(); got != n {
		t.Errorf("requests went on after Ctrl+E: %d then %d", n, got)
	}
}

func TestWatchRunFailureStopsAndShows(t *testing.T) {
	server, url := newSequenceServer(t, 0, `{"a":1}`, `{"error":"down"}`)
	server.status = func(n int) int {
		if n >= 1 {
			return 503
		}
		return 200
	}
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 30*time.Millisecond, "GET _cluster/health")
	eventually(t, "the failure", func() bool { return strings.Contains(statusMessage(app), "HTTP 503") })
	if isWatching(app) {
		t.Error("the watch survived a failure")
	}
	if got := resultTitle(app); strings.Contains(got, "suivi") {
		t.Errorf("title after a failure: %q", got)
	}
	n := server.count()
	time.Sleep(200 * time.Millisecond)
	if got := server.count(); got != n {
		t.Errorf("requests went on after the failure: %d then %d", n, got)
	}
}

func TestWatchRunKeepsScrolling(t *testing.T) {
	var lines []string
	for i := 0; i < 300; i++ {
		lines = append(lines, "line "+strings.Repeat("x", i%7))
	}
	body := strings.Join(lines, "\n")
	server, url := newSequenceServer(t, 0, body)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 200*time.Millisecond, "GET _cat/thing")
	eventually(t, "the first pass", func() bool {
		return server.count() >= 1 && isWatching(app) && strings.Contains(statusMessage(app), "HTTP 200")
	})
	onUI(app, func() { app.result.view.ScrollTo(40, 0) })
	eventually(t, "the second pass", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
	row := uiValue(app, func() int { r, _ := app.result.view.GetScrollOffset(); return r })
	if row != 40 {
		t.Errorf("scroll row: expected 40, got %d", row)
	}
}

func TestWatchRunBigResponsesAreNotCompared(t *testing.T) {
	big := strings.Repeat("some line of text\n", (1<<20)/18+10)
	server, url := newSequenceServer(t, 0, "small\n", big, big)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	startWatching(t, app, screen, 400*time.Millisecond, "GET _cat/big")
	eventually(t, "the big pass", func() bool { return strings.Contains(statusMessage(app), "trop gros pour comparer") })
	if displayedMarked(app) {
		t.Error("marks on a response too big to compare")
	}
	if color := uiValue(app, func() string { return app.status.color }); color != "yellow" {
		t.Errorf("status color: %q", color)
	}
	// The pass after, the previous one is still big.
	eventually(t, "the next pass", func() bool { return server.count() >= 3 })
}

func TestWatchRunEscapeCancelsPassInFlight(t *testing.T) {
	slow := newSlowServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: slow.url})
	startWatching(t, app, screen, 30*time.Millisecond, "GET slow")
	slow.waitArrived(t)
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if got := slow.waitOutcome(t); got != "cancelled" {
		t.Errorf("the connection was %s", got)
	}
	slow.releaseAll()
	time.Sleep(150 * time.Millisecond)
	if got := resultPlainText(app); strings.Contains(got, "slow") {
		t.Errorf("something was displayed after the stop: %q", got)
	}
	if isWatching(app) {
		t.Error("still watching")
	}
	if got := resultTitle(app); strings.Contains(got, "suivi") {
		t.Errorf("title: %q", got)
	}
}
