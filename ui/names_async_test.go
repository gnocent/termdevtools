package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/refdata"
)

// Tests of the wait for the cluster's names (SPEC criterion 5): slow or
// broken answers, a request replaced, a Ctrl+E in progress, F7, another
// cluster. namesServer (names_e2e_test.go) answers at once; this one can
// hold its answers back.

// gatedCluster answers "GET _resolve/index/<start>*" with the names starting
// with <start>, and any other request (a Ctrl+E) with a fixed body, each
// kind only once released when it is held. "GET /" gets a version, so that
// the cluster can be connected to.
type gatedCluster struct {
	*httptest.Server
	names []string
	// raw, when set, is the body of the names' answer; status its status
	// (200 when zero).
	raw    string
	status int
	// holdNames and holdOther hold the answers of each kind back until
	// releaseNames / releaseOther is called, or the client goes away.
	holdNames, holdOther bool
	// arrivedNames and arrivedOther receive each request as it arrives;
	// outcome then receives "released" or "cancelled" for each names' one.
	arrivedNames, arrivedOther chan string
	outcome                    chan string
	gateNames, gateOther       chan struct{}
	onceNames, onceOther       sync.Once
}

func newGatedCluster(t *testing.T, g *gatedCluster) *gatedCluster {
	t.Helper()
	g.arrivedNames, g.arrivedOther = make(chan string, 8), make(chan string, 8)
	g.outcome = make(chan string, 8)
	g.gateNames, g.gateOther = make(chan struct{}), make(chan struct{})
	g.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_, _ = w.Write([]byte(`{"version": {"number": "9.5.4"}}`))
			return
		}
		resolve := strings.HasPrefix(r.URL.Path, "/_resolve/index/")
		arrived, gate, held := g.arrivedOther, g.gateOther, g.holdOther
		if resolve {
			arrived, gate, held = g.arrivedNames, g.gateNames, g.holdNames
		}
		arrived <- r.URL.Path
		if held {
			select {
			case <-gate:
			case <-r.Context().Done():
				if resolve {
					g.outcome <- "cancelled"
				}
				return
			}
		}
		if !resolve {
			_, _ = w.Write([]byte(`{"result":"done"}`))
			return
		}
		g.outcome <- "released"
		if g.status != 0 {
			http.Error(w, `{"error":"no"}`, g.status)
			return
		}
		if g.raw != "" {
			_, _ = w.Write([]byte(g.raw))
			return
		}
		start := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/_resolve/index/"), "*")
		type entry struct {
			Name string `json:"name"`
		}
		var found []entry
		for _, n := range g.names {
			if strings.HasPrefix(n, start) {
				found = append(found, entry{n})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"indices": found})
	}))
	t.Cleanup(g.Close)
	// Registered after Close, so run before it: Close waits for the handlers
	// still blocked.
	t.Cleanup(g.releaseNames)
	t.Cleanup(g.releaseOther)
	return g
}

func (g *gatedCluster) releaseNames() { g.onceNames.Do(func() { close(g.gateNames) }) }
func (g *gatedCluster) releaseOther() { g.onceOther.Do(func() { close(g.gateOther) }) }

func waitOn(t *testing.T, ch chan string, what string) string {
	t.Helper()
	select {
	case got := <-ch:
		return got
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for: %s", what)
		return ""
	}
}

func newGatedApp(t *testing.T, g *gatedCluster) (*App, tcell.SimulationScreen) {
	t.Helper()
	return newTestAppWith(t, testAppOptions{clusterURL: g.URL, reference: refdata.Sources{UserDir: t.TempDir()}})
}

// waiting tells whether the status bar says a request is in progress.
func waiting(app *App) bool {
	return strings.Contains(statusText(app), app.msgs.StatusRunning)
}

func tab(t *testing.T, screen tcell.SimulationScreen) {
	t.Helper()
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	waitForDraw(t, screen)
}

func ctrlE(t *testing.T, screen tcell.SimulationScreen) {
	t.Helper()
	screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
}

// counterRuns waits for the Ctrl+E request's seconds counter to be shown.
func counterRuns(t *testing.T, app *App) {
	t.Helper()
	want := fmt.Sprintf(app.msgs.StatusRunningForFmt, 1)
	eventually(t, "the request's counter", func() bool { return strings.Contains(statusText(app), want) })
}

// A cluster that doesn't answer in time: a warning, the text intact.
func TestNamesTimeoutWarns(t *testing.T) {
	g := newGatedCluster(t, &gatedCluster{holdNames: true, names: []string{"logs-a"}})
	app, screen := newGatedApp(t, g)
	onUI(app, func() { app.namesTimeout = 150 * time.Millisecond })

	injectText(screen, "GET lo")
	tab(t, screen)
	eventually(t, "the warning", func() bool { return strings.Contains(statusText(app), app.msgs.WarnNamesUnavailable) })
	if got := editorText(app); got != "GET lo" {
		t.Errorf("expected the text intact, got %q", got)
	}
}

// A 200 that isn't JSON: a warning, the text intact.
func TestNamesInvalidJSONWarns(t *testing.T) {
	g := newGatedCluster(t, &gatedCluster{raw: "<html>proxy</html>"})
	app, screen := newGatedApp(t, g)

	injectText(screen, "GET lo")
	tab(t, screen)
	eventually(t, "the warning", func() bool { return strings.Contains(statusText(app), app.msgs.WarnNamesUnavailable) })
	if got := editorText(app); got != "GET lo" {
		t.Errorf("expected the text intact, got %q", got)
	}
}

// Text or cursor changed while waiting: nothing is inserted, and the bar
// doesn't stay on "in progress".
func TestNamesIgnoredWhenEditorChanges(t *testing.T) {
	for name, change := range map[string]func(screen tcell.SimulationScreen){
		"text":   func(screen tcell.SimulationScreen) { injectText(screen, "g") },
		"cursor": func(screen tcell.SimulationScreen) { screen.InjectKey(tcell.KeyLeft, 0, tcell.ModNone) },
	} {
		t.Run(name, func(t *testing.T) {
			g := newGatedCluster(t, &gatedCluster{holdNames: true, names: []string{"logs-a"}})
			app, screen := newGatedApp(t, g)

			injectText(screen, "GET lo")
			tab(t, screen)
			waitOn(t, g.arrivedNames, "the names request")
			if !waiting(app) {
				t.Fatalf("expected the bar to say a request is in progress, got %q", statusText(app))
			}
			change(screen)
			waitForDraw(t, screen)
			before := editorText(app)
			g.releaseNames()
			eventually(t, "the bar to be released", func() bool { return !waiting(app) })
			if got := editorText(app); got != before || completionCount(app) != 0 {
				t.Errorf("expected nothing offered, text %q (was %q), %d items", got, before, completionCount(app))
			}
		})
	}
}

// A second Tab replaces the first request, which stays silent: one list.
func TestNamesSecondTabReplacesFirst(t *testing.T) {
	g := newGatedCluster(t, &gatedCluster{holdNames: true, names: []string{"logs-a", "logs-closed"}})
	app, screen := newGatedApp(t, g)

	injectText(screen, "GET lo")
	tab(t, screen)
	waitOn(t, g.arrivedNames, "the first request")
	tab(t, screen)
	waitOn(t, g.arrivedNames, "the second request")
	if got := waitOn(t, g.outcome, "the first request's end"); got != "cancelled" {
		t.Errorf("expected the first request cancelled, got %s", got)
	}
	g.releaseNames()
	eventually(t, "the list", func() bool { return completionCount(app) == 2 })
	eventually(t, "the bar to be released", func() bool { return !waiting(app) })
	if got := editorText(app); got != "GET lo" {
		t.Errorf("expected the text intact, got %q", got)
	}
}

// The same with a Ctrl+E between the two Tab: its counter goes on, and the
// bar is never left on "in progress" once everything has answered.
func TestNamesSecondTabAroundCtrlE(t *testing.T) {
	g := newGatedCluster(t, &gatedCluster{holdNames: true, holdOther: true, names: []string{"logs-a", "logs-closed"}})
	app, screen := newGatedApp(t, g)

	injectText(screen, "GET lo")
	tab(t, screen)
	waitOn(t, g.arrivedNames, "the first request")
	ctrlE(t, screen)
	waitOn(t, g.arrivedOther, "the Ctrl+E request")
	tab(t, screen)
	waitOn(t, g.arrivedNames, "the second request")
	g.releaseNames()
	eventually(t, "the list", func() bool { return completionCount(app) == 2 })
	counterRuns(t, app)
	g.releaseOther()
	eventually(t, "the bar to be released", func() bool { return !waiting(app) })
}

// A Ctrl+E in progress keeps its counter whatever the names do: a list, a
// single name inserted, a failure, before or during the wait.
func TestNamesLeaveCtrlECounterAlone(t *testing.T) {
	cases := []struct {
		name        string
		names       []string
		status      int
		ctrlEFirst  bool
		wantText    string
		wantListLen int
	}{
		{"list before", []string{"logs-a", "logs-b"}, 0, true, "GET lo", 2},
		{"list during", []string{"logs-a", "logs-b"}, 0, false, "GET lo", 2},
		{"single before", []string{"logs-a"}, 0, true, "GET logs-a", 0},
		{"single during", []string{"logs-a"}, 0, false, "GET logs-a", 0},
		{"no match before", nil, 0, true, "GET lo", 0},
		{"no match during", nil, 0, false, "GET lo", 0},
		{"failure before", nil, http.StatusForbidden, true, "GET lo", 0},
		{"failure during", nil, http.StatusForbidden, false, "GET lo", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newGatedCluster(t, &gatedCluster{holdNames: !c.ctrlEFirst, holdOther: true, names: c.names, status: c.status})
			app, screen := newGatedApp(t, g)

			injectText(screen, "GET lo")
			if c.ctrlEFirst {
				ctrlE(t, screen)
				waitOn(t, g.arrivedOther, "the Ctrl+E request")
				tab(t, screen)
			} else {
				tab(t, screen)
				waitOn(t, g.arrivedNames, "the names request")
				ctrlE(t, screen)
				waitOn(t, g.arrivedOther, "the Ctrl+E request")
				g.releaseNames()
			}
			waitOn(t, g.outcome, "the names' answer")
			eventually(t, "the names' outcome", func() bool {
				return editorText(app) == c.wantText && completionCount(app) == c.wantListLen
			})
			counterRuns(t, app)
			if strings.Contains(statusText(app), app.msgs.WarnNamesUnavailable) {
				t.Errorf("the failure's warning covered the counter: %q", statusText(app))
			}
			if strings.Contains(statusText(app), app.msgs.ErrNoCompletion) {
				t.Errorf("\"no completion\" covered the counter: %q", statusText(app))
			}
			g.releaseOther()
			eventually(t, "the bar to be released", func() bool { return !waiting(app) })
		})
	}
}

// F7 while waiting: the late answer is dropped and leaves no "in progress".
func TestNamesF7DropsPendingRequest(t *testing.T) {
	g := newGatedCluster(t, &gatedCluster{holdNames: true, names: []string{"logs-a", "logs-closed"}})
	app, screen := newGatedApp(t, g)

	injectText(screen, "GET lo")
	tab(t, screen)
	waitOn(t, g.arrivedNames, "the names request")
	screen.InjectKey(tcell.KeyF7, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if waiting(app) {
		t.Errorf("expected F7 to release the bar, got %q", statusText(app))
	}
	g.releaseNames()
	waitOn(t, g.outcome, "the names' answer")
	time.Sleep(200 * time.Millisecond)
	if n := completionCount(app); n != 0 || editorText(app) != "GET lo" {
		t.Errorf("expected the late answer dropped, got %d items, text %q", n, editorText(app))
	}
}

// Ctrl+O while waiting: nothing is inserted in the other connection, and the
// first one's bar is free when it is gone back to.
func TestNamesSwitchClusterWhileWaiting(t *testing.T) {
	alpha := newGatedCluster(t, &gatedCluster{holdNames: true, names: []string{"slow-a", "slow-b"}})
	beta := newTestCluster(t, "beta")
	a := &testCluster{name: "alpha", url: alpha.URL}
	h := newSessionsHarness(t, a, beta)
	appA := h.connectTo(t, a)

	injectText(h.screen, "GET slow")
	tab(t, h.screen)
	waitOn(t, alpha.arrivedNames, "the names request")
	h.key(t, tcell.KeyCtrlO)
	appB := h.connectTo(t, beta)
	injectText(h.screen, "GET zz")
	waitForDraw(t, h.screen)

	alpha.releaseNames()
	waitOn(t, alpha.outcome, "the names' answer")
	time.Sleep(300 * time.Millisecond)
	if got := editorText(appB); got != "GET zz" || completionCount(appB) != 0 || h.current() != appB {
		t.Errorf("expected the other connection untouched, text %q, %d items", got, completionCount(appB))
	}

	h.key(t, tcell.KeyCtrlO)
	h.choose(t, h.indexOf(a.url))
	if got := h.waitFor(t, a); got != appA {
		t.Fatal("expected alpha's own screen back")
	}
	if waiting(appA) {
		t.Errorf("expected alpha's bar free, got %q", statusText(appA))
	}
}
