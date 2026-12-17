//go:build integration

// Integration test: the execution history against real clusters, through the
// whole interface (Ctrl+E, Ctrl+P and Enter on the simulated screen).
//
//	bash tools/testclusters.sh up es-9.5.4 os-3.9.0
//	TDT_IT_TARGETS=$(bash tools/testclusters.sh env) go test -tags integration -run IntegrationHistory ./ui/
//
// It creates and deletes indices of its own, all named tdthistory-*, on the
// throwaway clusters tools/testclusters.sh starts — containers on this
// machine, holding nothing.
package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/config"
	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/history"
	"github.com/gnocent/termdevtools/internal/testclusters"
)

func TestIntegrationHistory(t *testing.T) {
	clusters, err := testclusters.FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	for _, cluster := range clusters {
		target, err := cluster.Target()
		if err != nil {
			t.Fatal(err)
		}
		admin, err := esclient.New(esclient.Params{URL: cluster.URL, Timeout: 30 * time.Second})
		if err != nil {
			t.Fatalf("esclient.New: %v", err)
		}
		c := namesCluster{name: cluster.Name, target: target, admin: admin, appURL: cluster.URL}
		t.Run(cluster.Name, func(t *testing.T) { checkHistory(t, c) })
	}
}

// historyRows splits the rows of the window into status and "METHOD path".
func historyRows(app *App) (statuses, requests []string) {
	for _, label := range readHistory(app).labels {
		f := strings.Fields(label) // date, time, status, duration, method, path
		if len(f) < 6 {
			statuses, requests = append(statuses, "?"), append(requests, label)
			continue
		}
		statuses, requests = append(statuses, f[2]), append(requests, strings.Join(f[4:], " "))
	}
	return statuses, requests
}

func checkHistory(t *testing.T, c namesCluster) {
	const index, missing, settings = "tdthistory-a", "tdthistory-missing", `{"settings": {"number_of_replicas": 0}}`
	remove := func() {
		c.request(t, "DELETE", "/"+index, "")
		c.request(t, "DELETE", "/"+missing, "")
	}
	remove() // left by an interrupted run
	t.Cleanup(remove)

	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	path, err := config.HistoryPathForURL(c.appURL)
	if err != nil {
		t.Fatal(err)
	}
	log := history.Log{Path: path}

	app, screen := newTestAppWith(t, testAppOptions{clusterURL: c.appURL, history: true, configHome: home})
	onUI(app, func() { app.variables = map[string]string{"index": index} })
	run := func(app *App, screen tcell.SimulationScreen, n int, request string) {
		t.Helper()
		execute(t, app, screen, request)
		eventually(t, "the outcome of "+request, func() bool {
			e, err := log.Load()
			return err == nil && len(e) == n && e[0].Done
		})
	}

	run(app, screen, 1, "PUT ${index}\n"+settings)
	c.mustRequest(t, "GET", "/_cluster/health/"+index+"?wait_for_status=green&timeout=20s", "")
	run(app, screen, 2, "GET ${index}/_count")
	run(app, screen, 3, "GET "+missing+"/_count")
	run(app, screen, 4, "DELETE ${index}")

	wantStatuses := []string{"200", "404", "200", "200"}
	wantRequests := []string{"DELETE " + index, "GET " + missing + "/_count", "GET " + index + "/_count", "PUT " + index}
	check := func(who string, app *App, screen tcell.SimulationScreen, wantStatuses, wantRequests []string) {
		t.Helper()
		openHistory(t, app, screen)
		statuses, requests := historyRows(app)
		if strings.Join(statuses, " ") != strings.Join(wantStatuses, " ") || strings.Join(requests, "|") != strings.Join(wantRequests, "|") {
			t.Errorf("%s: statuses %q, requests %q; want %q, %q", who, statuses, requests, wantStatuses, wantRequests)
		}
	}
	check("first app", app, screen, wantStatuses, wantRequests)
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	eventually(t, "the window to close", func() bool { return !readHistory(app).visible })

	// Another session on the same cluster and folder: the same lines, and a
	// request brought back from the history runs again.
	if status := c.request(t, "GET", "/"+index, ""); status != 404 {
		t.Fatalf("%s should be gone, got HTTP %d", index, status)
	}
	app2, screen2 := newTestAppWith(t, testAppOptions{clusterURL: c.appURL, history: true, configHome: home})
	check("second app", app2, screen2, wantStatuses, wantRequests)
	setFilter(app2, "put tdthistory")
	screen2.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	eventually(t, "the window to close", func() bool { return !readHistory(app2).visible })
	if got, want := editorText(app2), "PUT ${index}\n"+settings+"\n"; got != want {
		t.Fatalf("editor %q, want %q", got, want)
	}
	onUI(app2, func() { app2.variables = map[string]string{"index": index} })
	screen2.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
	eventually(t, "the fifth line", func() bool { e, err := log.Load(); return err == nil && len(e) == 5 && e[0].Done })
	c.mustRequest(t, "GET", "/"+index, "")
	check("second app, after", app2, screen2, append([]string{"200"}, wantStatuses...), append([]string{"PUT " + index}, wantRequests...))
	screen2.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	eventually(t, "the window to close", func() bool { return !readHistory(app2).visible })

	// A password under the "password" key never reaches the file.
	const secret = "hunter2-tdthistory-literal"
	run(app2, screen2, 6, "PUT "+index+"/_doc/1?refresh=true\n{\"password\": \""+secret+"\"}")
	raw, err := os.ReadFile(log.Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), secret) {
		t.Errorf("the password is in the history file:\n%s", raw)
	}
	if e, _ := log.Load(); len(e) != 6 || e[0].Body != "" || e[0].NoBody != history.NoBodySecret {
		t.Errorf("secret body kept: %+v", e)
	}
}
