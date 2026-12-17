//go:build integration

// Integration test: the comparison between two runs (Ctrl+D) against real
// clusters, through the whole interface.
//
//	bash tools/testclusters.sh up es-7.17.29 es-9.5.4 os-2.11.1 os-3.9.0
//	TDT_IT_TARGETS=$(bash tools/testclusters.sh env) go test -tags integration -run IntegrationDiff ./ui/
//
// It changes a harmless persistent cluster setting and resets it at the end,
// on the throwaway clusters tools/testclusters.sh starts.
package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/internal/testclusters"
)

func TestIntegrationDiff(t *testing.T) {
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
		t.Run(cluster.Name, func(t *testing.T) { checkDiffSettings(t, c) })
	}
}

func checkDiffSettings(t *testing.T, c namesCluster) {
	const setting = "cluster.routing.allocation.node_concurrent_recoveries"
	put := func(value string) {
		c.mustRequest(t, "PUT", "/_cluster/settings", `{"persistent": {"`+setting+`": `+value+`}}`)
	}
	t.Cleanup(func() { c.request(t, "PUT", "/_cluster/settings", `{"persistent": {"`+setting+`": null}}`) })
	put(`"2"`)

	app, screen := newTestAppWith(t, testAppOptions{clusterURL: c.appURL})
	const request = "GET _cluster/settings?flat_settings=true"
	execute(t, app, screen, request)
	waitAnswered(t, app, 1)
	first, ok := diffLast(app, strings.Fields(request)[1])
	if !ok {
		t.Fatal("first answer not remembered")
	}

	put(`"3"`)
	time.Sleep(10 * time.Millisecond)
	execute(t, app, screen, request)
	eventually(t, "the second answer", func() bool { return diffState(app).hasPrev })

	ctrlD(t, app, screen)
	got := markedTexts(app)
	if len(got) != 1 || !strings.Contains(got[0], "3") {
		t.Errorf("marked = %q, want the changed value alone", got)
	}
	if title := titleOf(app); !strings.Contains(title, "comparé à "+first.at.Format("15:04:05")) {
		t.Errorf("title %q", title)
	}
}
