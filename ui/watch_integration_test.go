//go:build integration

// Integration test: the watch mode against real clusters, through the whole
// interface (Ctrl+R on the simulated screen).
//
//	bash tools/testclusters.sh up es-9.5.4 os-3.9.0
//	TDT_IT_TARGETS=$(bash tools/testclusters.sh env) go test -tags integration -run IntegrationWatch ./ui/
//
// It creates and deletes indices of its own, all named tdtwatch-*, on the
// throwaway clusters tools/testclusters.sh starts — containers on this
// machine, holding nothing.
package ui

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/internal/testclusters"
)

var markedRe = regexp.MustCompile(`\[::r\](.*?)\[::-\]`)

// markedTexts returns the highlighted parts of the result, inner spaces
// collapsed.
func markedTexts(app *App) []string {
	var texts []string
	for _, m := range markedRe.FindAllStringSubmatch(uiValue(app, func() string { return app.result.displayedText }), -1) {
		texts = append(texts, strings.Join(strings.Fields(m[1]), " "))
	}
	return texts
}

func TestIntegrationWatch(t *testing.T) {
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
		t.Run(cluster.Name, func(t *testing.T) { checkWatch(t, c) })
	}
}

func checkWatch(t *testing.T, c namesCluster) {
	const kept, created, settings = "/tdtwatch-kept", "/tdtwatch-created", `{"settings": {"number_of_replicas": 0}}`
	remove := func() {
		c.request(t, "DELETE", kept, "")
		c.request(t, "DELETE", created, "")
	}
	remove() // left by an interrupted run
	t.Cleanup(remove)
	c.mustRequest(t, "PUT", kept, settings)
	c.mustRequest(t, "GET", "/_cluster/health/tdtwatch-kept?wait_for_status=green&timeout=20s", "")

	app, screen := newTestAppWith(t, testAppOptions{clusterURL: c.appURL})
	// An index created while watching: its line alone is highlighted.
	startWatching(t, app, screen, time.Second, "GET _cat/indices/tdtwatch-*?v&s=index")
	eventually(t, "the first run", func() bool { return strings.Contains(resultPlainText(app), "tdtwatch-kept") })
	eventually(t, "a run without change", func() bool { return strings.Contains(statusMessage(app), "aucun changement") })
	c.mustRequest(t, "PUT", created, settings)
	var marked []string
	eventually(t, "the new index, highlighted", func() bool {
		marked = markedTexts(app)
		return len(marked) > 0
	})
	if len(marked) != 1 || !strings.Contains(marked[0], " tdtwatch-created ") {
		t.Errorf("expected the line of the new index alone to be highlighted, got %q", marked)
	}
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	eventually(t, "the watch to stop", func() bool { return !isWatching(app) })

	// A document indexed while watching a count: that value alone.
	startWatching(t, app, screen, time.Second, "GET tdtwatch-kept/_count")
	eventually(t, "the first count", func() bool { return strings.Contains(resultPlainText(app), `"count": 0`) })
	if status := c.request(t, "PUT", kept+"/_doc/1?refresh=true", `{"a": 1}`); status != 201 {
		t.Fatalf("indexing a document: HTTP %d", status)
	}
	eventually(t, "the new count, highlighted", func() bool {
		marked = markedTexts(app)
		return len(marked) > 0
	})
	if !reflect.DeepEqual(marked, []string{"1"}) {
		t.Errorf("expected the count alone to be highlighted, got %q", marked)
	}
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	eventually(t, "the watch to stop", func() bool { return !isWatching(app) })
}
