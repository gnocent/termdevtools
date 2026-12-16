package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/refdata"
)

// namesServer is a test cluster answering "GET _resolve/index/<start>*" with
// the names (indices) starting with <start>, and counting every request.
type namesServer struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

func newNamesServer(t *testing.T, status int, names ...string) *namesServer {
	t.Helper()
	s := &namesServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.URL.RequestURI())
		s.mu.Unlock()
		if status != http.StatusOK {
			http.Error(w, `{"error":"forbidden"}`, status)
			return
		}
		start := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/_resolve/index/"), "*")
		type entry struct {
			Name string `json:"name"`
		}
		var found []entry
		for _, n := range names {
			if strings.HasPrefix(n, start) {
				found = append(found, entry{n})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"indices": found})
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *namesServer) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

// teamLine is a team's line starting with a name.
const teamLine = "logs-app/_search?size=1\n"

func newNamesApp(t *testing.T, srv *namesServer, extra ...string) (*App, tcell.SimulationScreen) {
	t.Helper()
	userDir := t.TempDir()
	writeReferenceFile(t, userDir, "endpoints.txt", strings.Join(extra, ""))
	return newTestAppWith(t, testAppOptions{clusterURL: srv.URL, reference: refdata.Sources{UserDir: userDir}})
}

// complete types text then presses Tab.
func complete(t *testing.T, screen tcell.SimulationScreen, text string) {
	t.Helper()
	injectText(screen, text)
	waitForDraw(t, screen)
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
}

func completionItems(app *App) []string {
	return uiValue(app, func() []string {
		var items []string
		for i := 0; i < app.completionList.GetItemCount(); i++ {
			text, _ := app.completionList.GetItemText(i)
			items = append(items, text)
		}
		return items
	})
}

// Criterion 2: only the name after the last comma is completed.
func TestNamesCompleteAfterLastComma(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a", "logs-closed", ".ds-logsds-1")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET logs-a,logs-c")
	eventually(t, "the name to complete", func() bool { return editorText(app) == "GET logs-a,logs-closed" })
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.requests) != 1 || !strings.HasPrefix(srv.requests[0], "/_resolve/index/logs-c*") {
		t.Errorf("expected one request for logs-c*, got %v", srv.requests)
	}
}

// Several names open the list; hidden ones are not offered.
func TestNamesListSeveral(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a", "logs-closed", "logsalias", ".ds-logsds-1")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET lo")
	eventually(t, "the list", func() bool { return completionCount(app) == 3 })
	if got := strings.Join(completionItems(app), " "); got != "logs-a logs-closed logsalias" {
		t.Errorf("unexpected names %q", got)
	}
}

// Criterion 3: index endpoints after a name, and the name of a _cat
// command, the query after the cursor kept.
func TestNamesIndexEndpointsAndCatNames(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a", "logs-closed")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET logs-a/_sett")
	eventually(t, "the index endpoint", func() bool { return editorText(app) == "GET logs-a/_settings" })
	if n := srv.requestCount(); n != 0 {
		t.Errorf("an index endpoint needs no request, got %d", n)
	}

	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	injectText(screen, "GET _cat/shards/logs-c?s=index")
	for range "?s=index" {
		screen.InjectKey(tcell.KeyLeft, 0, tcell.ModNone)
	}
	waitForDraw(t, screen)
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	eventually(t, "the name in the _cat path", func() bool {
		return editorText(app) == "GET logs-a/_settings\nGET _cat/shards/logs-closed?s=index"
	})
}

// Recadrage: the other endpoints ending with a name offer the same names.
func TestNamesAfterClusterHealth(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a", "logs-closed")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET _cluster/health/lo")
	eventually(t, "the list", func() bool { return completionCount(app) == 2 })
	if got := strings.Join(completionItems(app), " "); got != "logs-a logs-closed" {
		t.Errorf("unexpected names %q", got)
	}
}

// A team's line starting with the name typed is offered next to the names,
// as whole candidates.
func TestNamesAndTeamLinesTogether(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a", "logs-app")
	app, screen := newNamesApp(t, srv, teamLine)

	complete(t, screen, "GET logs-a")
	eventually(t, "the list", func() bool { return completionCount(app) == 3 })
	if got := strings.Join(completionItems(app), " "); got != "logs-a logs-app logs-app/_search?size=1" {
		t.Errorf("unexpected candidates %q", got)
	}
}

// A team's line about another index is not offered once the "/" ends the name.
func TestNamesSlashExcludesOtherIndexTeamLines(t *testing.T) {
	srv := newNamesServer(t, 200)
	app, screen := newNamesApp(t, srv, teamLine)

	complete(t, screen, "GET logs/")
	eventually(t, "the list", func() bool { return completionCount(app) > 2 })
	if got := strings.Join(completionItems(app), " "); !strings.Contains(got, "_settings") || strings.Contains(got, "logs-app") {
		t.Errorf("unexpected candidates %q", got)
	}
}

// No name starts with "_": nothing is asked after a comma either.
func TestNamesNoRequestForUnderscore(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET logs-a,_al")
	eventually(t, "no completion", func() bool { return strings.Contains(statusText(app), app.msgs.ErrNoCompletion) })
	if n := srv.requestCount(); n != 0 {
		t.Errorf("expected no request, got %d", n)
	}
}

// Criterion 4: endpoints and an empty path are completed as in 0.9.1, without
// asking the cluster.
func TestNamesNoRequestForEndpoints(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-a")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET _cat/pl")
	eventually(t, "the endpoint", func() bool { return editorText(app) == "GET _cat/plugins?v" })
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	complete(t, screen, "GET ")
	eventually(t, "the endpoint list", func() bool { return completionCount(app) > 10 })
	if n := srv.requestCount(); n != 0 {
		t.Errorf("expected no request, got %d: %v", n, srv.requests)
	}
}

// Criterion 6: a name that can't be written in a path is never offered.
func TestNamesRefuseUnsafeNames(t *testing.T) {
	srv := newNamesServer(t, 200, "logs-ok", "logs/bad", "logs?x", "logs sp", "logs\x01c")
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET logs")
	eventually(t, "the only safe name", func() bool { return editorText(app) == "GET logs-ok" })
}

// Criterion 6: 600 names, 500 offered and a message.
func TestNamesTruncatedAt500(t *testing.T) {
	var names []string
	for i := 0; i < 600; i++ {
		names = append(names, fmt.Sprintf("n%03d", i))
	}
	srv := newNamesServer(t, 200, names...)
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET n")
	eventually(t, "the list", func() bool { return completionCount(app) == 500 })
	eventually(t, "the message", func() bool {
		return strings.Contains(statusText(app), fmt.Sprintf(app.msgs.WarnNamesTruncatedFmt, 500))
	})
}

// Criterion 5, nominal refusal: a 403 warns and inserts nothing.
func TestNamesRefusedWarns(t *testing.T) {
	srv := newNamesServer(t, http.StatusForbidden)
	app, screen := newNamesApp(t, srv)

	complete(t, screen, "GET lo")
	eventually(t, "the warning", func() bool { return strings.Contains(statusText(app), app.msgs.WarnNamesUnavailable) })
	if got := editorText(app); got != "GET lo" {
		t.Errorf("expected the text intact, got %q", got)
	}
}

// A team's line is still offered when the cluster refuses, with the warning.
func TestNamesRefusedStillOffersTeamLines(t *testing.T) {
	srv := newNamesServer(t, http.StatusForbidden)
	app, screen := newNamesApp(t, srv, teamLine)

	complete(t, screen, "GET lo")
	eventually(t, "the team's line", func() bool { return editorText(app) == "GET logs-app/_search?size=1" })
	eventually(t, "the warning", func() bool { return strings.Contains(statusText(app), app.msgs.WarnNamesUnavailable) })
}
