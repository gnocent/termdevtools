//go:build integration

// Integration test: the completion of index, alias and data stream names
// against real clusters, through the whole interface (Tab on the simulated
// screen).
//
//	bash tools/testclusters.sh up es-9.5.4 os-3.9.0 secured-es-9.5.4
//	TDT_IT_TARGETS=$(bash tools/testclusters.sh env) go test -tags integration -run IntegrationNames ./ui/
//
// It creates and deletes indices, a data stream, a role and a user of its
// own, all named tdtnames-*, on the throwaway clusters tools/testclusters.sh
// starts — containers on this machine, holding nothing.
package ui

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/config"
	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/internal/testclusters"
	"github.com/gnocent/termdevtools/refdata"
)

const namesPrefix = "tdtnames-"

// namesCluster is what a test needs to prepare a cluster and to open the
// interface on it: a client for the setup, and the address to give the
// interface (with the credentials of the user under test, if any).
type namesCluster struct {
	name   string
	target refdata.Target
	admin  *esclient.Client
	appURL string
}

// namesRequest sends one request as the administrator and returns its status.
func (c namesCluster) request(t *testing.T, method, path, body string) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := c.admin.Execute(ctx, method, path, []byte(body))
	if err != nil {
		t.Fatalf("%s %s: %v — is %s up? (bash tools/testclusters.sh up %s)", method, path, err, c.name, c.name)
	}
	return result.StatusCode
}

// mustRequest is request, failing unless the cluster answers 200.
func (c namesCluster) mustRequest(t *testing.T, method, path, body string) {
	t.Helper()
	if status := c.request(t, method, path, body); status != 200 {
		t.Fatalf("%s %s: HTTP %d", method, path, status)
	}
}

func TestIntegrationNames(t *testing.T) {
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
		t.Run(cluster.Name, func(t *testing.T) { checkNames(t, c) })
	}
}

// TestIntegrationNamesSecured checks what a user limited to some names is
// offered: those names, and no completion for the others.
func TestIntegrationNamesSecured(t *testing.T) {
	secured := testclusters.Secured
	admin, err := esclient.New(esclient.Params{
		URL: secured.URL, AuthType: config.AuthBasic, Username: secured.Username, Password: secured.Password, Timeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("esclient.New: %v", err)
	}
	probe, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := admin.Execute(probe, "GET", "/", nil); err != nil {
		t.Skipf("%s is not up (bash tools/testclusters.sh up %s): %v", secured.Name, secured.Name, err)
	}
	c := namesCluster{name: secured.Name, target: refdata.Target{Distribution: refdata.Elasticsearch, HasVersion: true}, admin: admin}
	if parsed, ok := refdata.ParseVersion("9.5.4"); ok {
		c.target.Version = parsed
	}

	id := fmt.Sprintf("%d", time.Now().UnixNano())
	role, user, password := "tdtnames-role-"+id, "tdtnames-user-"+id, "tdt-Throwaway-1"
	visible := []string{namesPrefix + "visible-1", namesPrefix + "visible-2"}
	other := namesPrefix + "other"
	t.Cleanup(func() {
		for _, index := range append(visible, other) {
			c.request(t, "DELETE", "/"+index, "")
		}
		c.request(t, "DELETE", "/_security/user/"+user, "")
		c.request(t, "DELETE", "/_security/role/"+role, "")
	})
	for _, index := range append(visible, other) {
		c.mustRequest(t, "PUT", "/"+index, `{"settings": {"number_of_replicas": 0}}`)
	}
	c.mustRequest(t, "PUT", "/_security/role/"+role,
		`{"indices": [{"names": ["`+namesPrefix+`visible*"], "privileges": ["read", "view_index_metadata"]}]}`)
	c.mustRequest(t, "PUT", "/_security/user/"+user, `{"password": "`+password+`", "roles": ["`+role+`"]}`)

	u, err := url.Parse(secured.URL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(user, password)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: u.String(), target: c.target})

	complete(t, screen, "GET "+namesPrefix)
	eventually(t, "the user's names", func() bool { return completionCount(app) == len(visible) })
	if got := completionItems(app); !reflect.DeepEqual(got, visible) {
		t.Errorf("expected only %v, got %v", visible, got)
	}

	app, screen = newTestAppWith(t, testAppOptions{clusterURL: u.String(), target: c.target})
	complete(t, screen, "GET "+namesPrefix+"o")
	eventually(t, "no completion", func() bool { return strings.Contains(statusText(app), app.msgs.ErrNoCompletion) })
	if got := editorText(app); got != "GET "+namesPrefix+"o" {
		t.Errorf("expected the text intact, got %q", got)
	}
}

func checkNames(t *testing.T, c namesCluster) {
	index := namesPrefix + "idx"
	alias := namesPrefix + "alias"
	closed := namesPrefix + "closed"
	hidden := namesPrefix + "hidden"
	dotted := "." + namesPrefix + "dot"
	stream := namesPrefix + "ds"
	template := namesPrefix + "tpl"

	t.Cleanup(func() {
		c.request(t, "DELETE", "/_data_stream/"+stream, "")
		c.request(t, "DELETE", "/_index_template/"+template, "")
		for _, name := range []string{index, closed, hidden, dotted} {
			c.request(t, "DELETE", "/"+name, "")
		}
	})
	settings := `{"settings": {"number_of_replicas": 0}}`
	c.mustRequest(t, "PUT", "/"+index, `{"settings": {"number_of_replicas": 0}, "aliases": {"`+alias+`": {}}}`)
	c.mustRequest(t, "PUT", "/"+closed, settings)
	c.mustRequest(t, "POST", "/"+closed+"/_close", "")
	c.mustRequest(t, "PUT", "/"+hidden, `{"settings": {"number_of_replicas": 0, "index.hidden": true}}`)
	hasDotted := c.request(t, "PUT", "/"+dotted, settings) == 200
	if !hasDotted {
		t.Logf("%s refuses an index named %s: not checked", c.name, dotted)
	}
	c.mustRequest(t, "PUT", "/_index_template/"+template, `{"index_patterns": ["`+stream+`"], "data_stream": {}, "priority": 500, "template": {"settings": {"number_of_replicas": 0}}}`)
	c.mustRequest(t, "PUT", "/_data_stream/"+stream, "")

	newApp := func() (*App, tcell.SimulationScreen) {
		return newTestAppWith(t, testAppOptions{clusterURL: c.appURL, target: c.target})
	}

	// The start of the common prefix: the index, the alias, the closed
	// index and the data stream — neither the hidden index nor the data
	// stream's own indices.
	app, screen := newApp()
	complete(t, screen, "GET "+namesPrefix)
	want := []string{alias, closed, stream, index}
	eventually(t, "the names", func() bool { return completionCount(app) == len(want) })
	if got := completionItems(app); !reflect.DeepEqual(got, want) {
		t.Errorf("GET %s: expected %v, got %v", namesPrefix, want, got)
	}

	// After a comma, with nothing typed: no name starting with a dot, no
	// hidden index.
	app, screen = newApp()
	complete(t, screen, "GET "+index+",")
	eventually(t, "the names after the comma", func() bool { return completionCount(app) >= len(want) })
	items := completionItems(app)
	for _, item := range items {
		if strings.HasPrefix(item, ".") || item == hidden {
			t.Errorf("GET %s,: %q offered", index, item)
		}
	}
	if !containsString(items, alias) {
		t.Errorf("GET %s,: %s missing from %v", index, alias, items)
	}

	// The data stream's own index, and the dotted one, when asked for.
	app, screen = newApp()
	complete(t, screen, "GET .")
	eventually(t, "the names starting with a dot", func() bool { return completionCount(app) > 0 })
	items = completionItems(app)
	if !hasPrefixIn(items, ".ds-"+stream) {
		t.Errorf("GET .: no .ds-%s* in %v", stream, items)
	}
	if hasDotted && !containsString(items, dotted) {
		t.Errorf("GET .: %s missing from %v", dotted, items)
	}
	if containsString(items, hidden) {
		t.Errorf("GET .: %s offered", hidden)
	}

	// An index endpoint, and the name in two commands taking it last.
	app, screen = newApp()
	complete(t, screen, "GET "+index+"/_sea")
	eventually(t, "the index endpoints", func() bool { return completionCount(app) > 0 })
	if items := completionItems(app); !containsString(items, "_search") {
		t.Errorf("GET %s/_sea: _search missing from %v", index, items)
	}

	for _, start := range []string{"_cat/shards/", "_cluster/health/"} {
		app, screen = newApp()
		complete(t, screen, "GET "+start+closed[:len(closed)-3])
		eventually(t, start+" name", func() bool { return editorText(app) == "GET "+start+closed })
	}

	// Two completed requests, really sent: one on the index, one on the
	// data stream.
	for _, name := range []string{index, stream} {
		app, screen = newApp()
		complete(t, screen, "GET "+name[:len(name)-1]) // one candidate: inserted
		eventually(t, "the name "+name, func() bool { return editorText(app) == "GET "+name })
		injectText(screen, "/_search")
		waitForDraw(t, screen)
		screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
		eventually(t, "the list", func() bool { return completionCount(app) > 0 })
		screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
		eventually(t, "the endpoint", func() bool { return editorText(app) == "GET "+name+"/_search" })
		screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
		eventually(t, "the answer to "+name, func() bool {
			return strings.Contains(uiValue(app, app.result.PlainText), `"hits"`)
		})
		if got := statusText(app); !strings.Contains(got, "200") {
			t.Errorf("GET %s/_search: expected HTTP 200 in the status bar, got %q", name, got)
		}
	}
}

func containsString(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

func hasPrefixIn(list []string, prefix string) bool {
	for _, item := range list {
		if strings.HasPrefix(item, prefix) {
			return true
		}
	}
	return false
}
