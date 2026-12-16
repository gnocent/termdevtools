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

	"github.com/gnocent/termdevtools/config"
)

// Tests of the watch's failures (a pass that fails after good ones, or at
// the first) and of its pause while the App is off screen (Ctrl+O).

// scriptServer lets each request's number (from 0, "/" excluded) decide what
// is answered. "/" always answers a version, so that a connection to it can
// be made.
type scriptServer struct {
	mu    sync.Mutex
	n     int
	times []time.Time
	max   int32
	cur   int32
	url   string
}

func newScriptServer(t *testing.T, answer func(n int, w http.ResponseWriter, r *http.Request)) *scriptServer {
	t.Helper()
	s := &scriptServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte(`{"version": {"number": "9.5.4"}, "tagline": "You Know, for Search"}`))
			return
		}
		now := atomic.AddInt32(&s.cur, 1)
		defer atomic.AddInt32(&s.cur, -1)
		s.mu.Lock()
		if now > s.max {
			s.max = now
		}
		n := s.n
		s.n++
		s.times = append(s.times, time.Now())
		s.mu.Unlock()
		answer(n, w, r)
	}))
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s
}

func (s *scriptServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func (s *scriptServer) concurrent() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.max
}

// statusAnswers answers statuses[n] (the last one for ever) with a body that
// says which request it is.
func statusAnswers(statuses ...int) func(int, http.ResponseWriter, *http.Request) {
	return func(n int, w http.ResponseWriter, r *http.Request) {
		status := statuses[min(n, len(statuses)-1)]
		w.WriteHeader(status)
		if status >= 400 {
			_, _ = w.Write([]byte(`{"error":"failure"}`))
			return
		}
		_, _ = w.Write([]byte(`{"n":` + string(rune('0'+min(n, 9))) + `}`))
	}
}

func statusColor(app *App) string {
	return uiValue(app, func() string { return app.status.color })
}

func TestWatchFailureKeepsTheLastGoodResult(t *testing.T) {
	// Passes 0 and 1 are good (the second one marks), the third fails, the
	// fourth is as the second.
	server := newScriptServer(t, func(n int, w http.ResponseWriter, r *http.Request) {
		switch n {
		case 0:
			_, _ = w.Write([]byte(`{"v":1}`))
		case 2:
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"v":99}`))
		default:
			_, _ = w.Write([]byte(`{"v":2}`))
		}
	})
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: server.url})
	startWatching(t, app, screen, 500*time.Millisecond, "GET _cluster/health")
	eventually(t, "the second pass", func() bool { return strings.Contains(statusMessage(app), "changements : 1, ") })
	title := resultTitle(app)
	eventually(t, "the failure", func() bool { return strings.Contains(statusMessage(app), "HTTP 503") })
	want := "HTTP 503 — nouvel essai dans 1 s — Echap : arrêter le suivi"
	if msg := statusMessage(app); msg != want {
		t.Errorf("status: %q, expected %q", msg, want)
	}
	if color := statusColor(app); color != "red" {
		t.Errorf("status color: %q", color)
	}
	if !isWatching(app) {
		t.Error("the watch stopped on a 503")
	}
	if got := resultTitle(app); got != title {
		t.Errorf("title changed on a failure: %q then %q", title, got)
	}
	if text := resultPlainText(app); !strings.Contains(text, `"v": 2`) || strings.Contains(text, "99") {
		t.Errorf("the last good result was not kept: %q", text)
	}
	if displayedMarked(app) {
		t.Error("marks stayed on the failed pass")
	}
	// The pass after compares with the last good result, not the failure.
	eventually(t, "the pass after the failure", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
	if displayedMarked(app) {
		t.Error("marks after the recovery")
	}
}

func TestWatchFailureNetworkErrorAndTimeout(t *testing.T) {
	for name, fail := range map[string]func(w http.ResponseWriter){
		"connection cut": func(w http.ResponseWriter) {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
		},
		"timeout": func(w http.ResponseWriter) { time.Sleep(400 * time.Millisecond) },
	} {
		t.Run(name, func(t *testing.T) {
			server := newScriptServer(t, func(n int, w http.ResponseWriter, r *http.Request) {
				// The transport retries a cut GET once: two requests fail.
				if n == 1 || (n == 2 && name == "connection cut") {
					fail(w)
					return
				}
				_, _ = w.Write([]byte(`{"v":1}`))
			})
			app, screen := newTestAppWith(t, testAppOptions{clusterURL: server.url})
			onUI(app, func() { app.timeout = 150 * time.Millisecond })
			startWatching(t, app, screen, 500*time.Millisecond, "GET _cluster/health")
			eventually(t, "the failure", func() bool { return strings.Contains(statusMessage(app), "nouvel essai dans 1 s") })
			msg := statusMessage(app)
			if strings.HasPrefix(msg, "HTTP 5") || !strings.HasSuffix(msg, " — nouvel essai dans 1 s — Echap : arrêter le suivi") {
				t.Errorf("status: %q", msg)
			}
			if !isWatching(app) || !strings.Contains(resultPlainText(app), `"v": 1`) {
				t.Error("the watch or its last result was lost")
			}
			eventually(t, "the next pass", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
		})
	}
}

func TestWatchFailureAuthStopsTheWatch(t *testing.T) {
	for _, code := range []int{401, 403} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			server := newScriptServer(t, statusAnswers(200, code))
			app, screen := newTestAppWith(t, testAppOptions{clusterURL: server.url})
			startWatching(t, app, screen, 30*time.Millisecond, "GET _cluster/health")
			want := "HTTP " + string(rune('0'+code/100)) + string(rune('0'+code/10%10)) + string(rune('0'+code%10)) + " — suivi arrêté"
			eventually(t, "the refusal", func() bool { return statusMessage(app) == want })
			if color := statusColor(app); color != "red" {
				t.Errorf("status color: %q", color)
			}
			if isWatching(app) {
				t.Error("the watch went on")
			}
			if got := resultTitle(app); strings.Contains(got, "suivi") {
				t.Errorf("title: %q", got)
			}
			if !strings.Contains(resultPlainText(app), `"n": 0`) {
				t.Errorf("the last good result was lost: %q", resultPlainText(app))
			}
			n := server.count()
			time.Sleep(200 * time.Millisecond)
			if got := server.count(); got != n {
				t.Errorf("requests went on: %d then %d", n, got)
			}
		})
	}
}

func TestWatchFailureAtTheFirstPassStops(t *testing.T) {
	server := newScriptServer(t, statusAnswers(400))
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: server.url})
	startWatching(t, app, screen, 30*time.Millisecond, "GET _cluster/health")
	eventually(t, "the failure", func() bool { return strings.HasPrefix(statusMessage(app), "HTTP 400") })
	if color := statusColor(app); color != "red" {
		t.Errorf("status color: %q", color)
	}
	if isWatching(app) {
		t.Error("the watch survived a failure at the first pass")
	}
	if got := resultTitle(app); strings.Contains(got, "suivi") {
		t.Errorf("title: %q", got)
	}
	if !strings.Contains(resultPlainText(app), "failure") {
		t.Errorf("the failure is not displayed: %q", resultPlainText(app))
	}
	n := server.count()
	time.Sleep(200 * time.Millisecond)
	if got := server.count(); got != n {
		t.Errorf("requests went on: %d then %d", n, got)
	}
}

func TestWatchFailureCancelledConfirmationLeavesNoHint(t *testing.T) {
	server := newScriptServer(t, statusAnswers(200))
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: server.url, protection: config.ProtectionConfirm})
	startWatching(t, app, screen, 100*time.Millisecond, "GET _cluster/health")
	eventually(t, "a pass", func() bool { return strings.Contains(statusMessage(app), "Echap : arrêter le suivi") })
	onUI(app, func() { app.editor.view.SetText("DELETE logs-2025", true) })
	screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
	if !uiValue(app, func() bool { return app.confirmVisible }) {
		t.Fatal("the confirmation did not open")
	}
	if isWatching(app) {
		t.Error("the watch went on behind the confirmation")
	}
	if msg := statusMessage(app); strings.Contains(msg, "arrêter le suivi") {
		t.Errorf("status while confirming: %q", msg)
	}
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if msg := statusMessage(app); strings.Contains(msg, "arrêter le suivi") {
		t.Errorf("status after cancelling: %q", msg)
	}
}

func TestWatchFailureLanguageSwitchRetitles(t *testing.T) {
	server := newScriptServer(t, statusAnswers(200))
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: server.url})
	startWatching(t, app, screen, 400*time.Millisecond, "GET _cluster/health")
	eventually(t, "a pass", func() bool { return strings.Contains(resultTitle(app), "suivi 1 s") })
	at := resultTitle(app)[strings.LastIndex(resultTitle(app), "— ")+len("— "):]
	screen.InjectKey(tcell.KeyF3, 0, tcell.ModNone)
	waitForDraw(t, screen)
	got := resultTitle(app)
	if !strings.Contains(got, "Result — watch 1 s — ") || !strings.HasSuffix(got, at) {
		t.Errorf("title after F3: %q (time was %q)", got, at)
	}
	if !isWatching(app) {
		t.Error("F3 stopped the watch")
	}
}

func TestWatchFailureDifferentNatureIsNotCompared(t *testing.T) {
	for name, bodies := range map[string][]string{
		"JSON then text": {`{"a":1}`, "plain text\n", "plain text\n"},
		"text then JSON": {"plain text\n", `{"a":1}`, `{"a":1}`},
	} {
		t.Run(name, func(t *testing.T) {
			server, url := newSequenceServer(t, 0, bodies...)
			app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
			startWatching(t, app, screen, 500*time.Millisecond, "GET _cat/thing")
			eventually(t, "the first pass", func() bool { return strings.Contains(statusMessage(app), "HTTP 200") })
			second := "plain text"
			if strings.HasPrefix(bodies[0], "plain") {
				second = `"a"`
			}
			eventually(t, "the second pass", func() bool { return strings.Contains(resultPlainText(app), second) })
			msg := statusMessage(app)
			if strings.Contains(msg, "aucun changement") || strings.Contains(msg, "changements") || !strings.HasSuffix(msg, "— Echap : arrêter le suivi") {
				t.Errorf("status after a change of nature: %q", msg)
			}
			if displayedMarked(app) {
				t.Error("marks after a change of nature")
			}
			eventually(t, "the third pass", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
			_ = server
		})
	}
}

// TestWatchPauseOffScreen checks that, with two connections, the watch
// of the one that is not on screen — the connection screen included — sends
// nothing, and goes again at once when its screen is back, at its own pace
// after that, in one chain only.
func TestWatchPauseOffScreen(t *testing.T) {
	server := newScriptServer(t, statusAnswers(200))
	a := &testCluster{name: "alpha", url: server.url}
	other := newScriptServer(t, statusAnswers(200))
	b := &testCluster{name: "beta", url: other.url}
	h := newSessionsHarness(t, a, b)
	appA := h.connectTo(t, a)
	startWatching(t, appA, h.screen, time.Second, "GET watched")
	eventually(t, "two passes", func() bool { return server.count() >= 2 })

	// On the connection screen: nothing goes, though the pause is longer
	// than the interval; a pass in flight ends in its panel.
	h.key(t, tcell.KeyCtrlO)
	time.Sleep(150 * time.Millisecond)
	away := server.count()
	time.Sleep(1500 * time.Millisecond)
	if got := server.count(); got != away {
		t.Errorf("requests on the connection screen: %d then %d", away, got)
	}
	// On the other cluster's screen too.
	h.connectTo(t, b)
	time.Sleep(1500 * time.Millisecond)
	if got := server.count(); got != away {
		t.Errorf("requests while another cluster is on screen: %d then %d", away, got)
	}
	if got := other.count(); got != 0 {
		t.Errorf("the other cluster got %d requests", got)
	}

	// Back: a pass at once, then the normal pace.
	h.key(t, tcell.KeyCtrlO)
	h.choose(t, h.indexOf(a.url))
	h.waitFor(t, a)
	eventually(t, "the pass at the return", func() bool { return server.count() == away+1 })
	back := time.Now()
	time.Sleep(500 * time.Millisecond)
	if got := server.count(); got != away+1 {
		t.Errorf("expected one pass at the return and none yet, got %d", got-away)
	}
	eventually(t, "the normal pace", func() bool { return server.count() >= away+2 })
	if gap := time.Since(back); gap < 700*time.Millisecond {
		t.Errorf("the next pass came %v after the return", gap)
	}
	if got := server.concurrent(); got != 1 {
		t.Errorf("%d requests at once", got)
	}
}

// TestWatchPauseQuickRoundTripKeepsOneChain checks that Ctrl+O then Esc, done
// three times in a row, doesn't start a second chain of passes.
func TestWatchPauseQuickRoundTripKeepsOneChain(t *testing.T) {
	server := newScriptServer(t, statusAnswers(200))
	a := &testCluster{name: "alpha", url: server.url}
	h := newSessionsHarness(t, a)
	appA := h.connectTo(t, a)
	startWatching(t, appA, h.screen, time.Second, "GET watched")
	eventually(t, "a pass", func() bool { return server.count() >= 1 })
	// Each return runs a pass at once; once they are over, the pace must be
	// that of a single chain.
	for i := 0; i < 3; i++ {
		h.key(t, tcell.KeyCtrlO)
		h.key(t, tcell.KeyEscape)
	}
	time.Sleep(200 * time.Millisecond)
	settled := server.count()
	time.Sleep(2500 * time.Millisecond)
	if passes := server.count() - settled; passes < 1 || passes > 3 {
		t.Errorf("%d passes in 2.5 s at one per second: a second chain?", passes)
	}
	if got := server.concurrent(); got != 1 {
		t.Errorf("%d requests at once", got)
	}
}

// TestWatchRunSlowPassSaysWhatEscDoes checks the message of a run that takes
// its time: Esc stops the watch, it doesn't abandon that run alone.
func TestWatchRunSlowPassSaysWhatEscDoes(t *testing.T) {
	s := newSlowServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: s.url})
	startWatching(t, app, screen, time.Second, "GET slow")
	s.waitArrived(t)
	eventually(t, "the elapsed time", func() bool {
		msg := statusMessage(app)
		return strings.HasPrefix(msg, "requête en cours... ") && strings.HasSuffix(msg, " s — Echap : arrêter le suivi")
	})
}

// TestWatchFieldRemembersIntervalAcrossConnections checks that the last
// interval is the session's, not each connection's.
func TestWatchFieldRemembersIntervalAcrossConnections(t *testing.T) {
	a := &testCluster{name: "alpha", url: newScriptServer(t, statusAnswers(200)).url}
	b := &testCluster{name: "beta", url: newScriptServer(t, statusAnswers(200)).url}
	h := newSessionsHarness(t, a, b)
	appA := h.connectTo(t, a)
	ctrlR(t, appA, h.screen, "GET watched")
	onUI(appA, func() { appA.watch.field.SetText("42") })
	h.key(t, tcell.KeyEnter)
	h.key(t, tcell.KeyCtrlO)
	appB := h.connectTo(t, b)
	ctrlR(t, appB, h.screen, "GET watched")
	if got := watchFieldText(appB); got != "42" {
		t.Errorf("expected the other connection's interval, 42, got %q", got)
	}
}
