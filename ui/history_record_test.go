package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/config"
	"github.com/gnocent/termdevtools/history"
)

// Tests of the recording of executions in the history (what Ctrl+E and the
// watch write, and when).

func historyLog(t *testing.T, url string) history.Log {
	t.Helper()
	p, err := config.HistoryPathForURL(url)
	if err != nil {
		t.Fatalf("HistoryPathForURL: %v", err)
	}
	return history.Log{Path: p}
}

func loadHistory(t *testing.T, log history.Log) []history.Entry {
	t.Helper()
	got, err := log.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return got
}

func TestHistoryRecordsTypedAndSentPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "missing") {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: srv.URL, history: true})
	log := historyLog(t, srv.URL)
	onUI(app, func() { app.variables = map[string]string{"index": "logs-1"} })

	execute(t, app, screen, "POST /${index}/_search\n{\"size\": 1}")
	eventually(t, "the outcome", func() bool { e := loadHistory(t, log); return len(e) == 1 && e[0].Done })
	got := loadHistory(t, log)[0]
	if got.Method != "POST" || got.Path != "/${index}/_search" || got.Sent != "/logs-1/_search" {
		t.Errorf("path: %+v", got)
	}
	if got.Body != "{\"size\": 1}" || got.NoBody != "" || got.Status != 200 || got.Duration <= 0 || got.Watch != 0 {
		t.Errorf("rest: %+v", got)
	}

	execute(t, app, screen, "GET /missing")
	eventually(t, "the 404", func() bool { e := loadHistory(t, log); return len(e) == 2 && e[0].Done })
	if got := loadHistory(t, log)[0]; got.Status != 404 || got.Sent != "" {
		t.Errorf("404: %+v", got)
	}
}

func TestHistoryKeepsSecretsOut(t *testing.T) {
	_, url := newRecordingServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true})
	log := historyLog(t, url)
	onUI(app, func() { app.variables = map[string]string{"motdepasse": "s3cr3t-value"} })

	execute(t, app, screen, "PUT _security/user/bob\n{\"password\": \"hunter2-literal\"}")
	execute(t, app, screen, "POST _reindex\n{\"source\": {\"remote\": {\"password\": \"reindex-literal\"}}}")
	execute(t, app, screen, "POST docs/_doc\n{\"note\": \"${motdepasse}\"}")
	eventually(t, "three executions", func() bool { return len(loadHistory(t, log)) == 3 })
	eventually(t, "their outcomes", func() bool {
		for _, e := range loadHistory(t, log) {
			if !e.Done {
				return false
			}
		}
		return true
	})
	raw, err := os.ReadFile(log.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{"hunter2-literal", "reindex-literal", "s3cr3t-value"} {
		if strings.Contains(string(raw), leak) {
			t.Errorf("%q found in the file:\n%s", leak, raw)
		}
	}
	entries := loadHistory(t, log) // most recent first
	if entries[0].Body != `{"note": "${motdepasse}"}` || entries[0].NoBody != "" {
		t.Errorf("typed body: %+v", entries[0])
	}
	for _, e := range entries[1:] {
		if e.Body != "" || e.NoBody != history.NoBodySecret {
			t.Errorf("secret body kept: %+v", e)
		}
	}
}

func TestHistoryWriteAbandonedByEscIsNotDone(t *testing.T) {
	s := newSlowServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: s.url, history: true})
	log := historyLog(t, s.url)

	execute(t, app, screen, "PUT slow")
	s.waitArrived(t)
	if e := loadHistory(t, log); len(e) != 1 || e[0].Done {
		t.Fatalf("before any answer: %+v", e)
	}
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	s.waitOutcome(t)
	time.Sleep(200 * time.Millisecond)
	if e := loadHistory(t, log); len(e) != 1 || e[0].Done {
		t.Errorf("after Esc: %+v", e)
	}
}

func TestHistoryConnectionFailureIsDoneWithoutStatus(t *testing.T) {
	app, screen := newTestAppWith(t, testAppOptions{history: true})
	log := historyLog(t, "http://127.0.0.1:1")
	execute(t, app, screen, "GET _cluster/health")
	eventually(t, "the failure", func() bool { e := loadHistory(t, log); return len(e) == 1 && e[0].Done })
	if e := loadHistory(t, log)[0]; e.Status != 0 {
		t.Errorf("status: %+v", e)
	}
}

func TestHistoryWatchIsOneLine(t *testing.T) {
	server, url := newSequenceServer(t, 0, `{"a":1}`)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true})
	log := historyLog(t, url)
	startWatching(t, app, screen, 30*time.Millisecond, "GET _cluster/health")
	eventually(t, "several passes", func() bool { return server.count() >= 3 })
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	eventually(t, "the watch to stop", func() bool { return !isWatching(app) })
	time.Sleep(100 * time.Millisecond)
	e := loadHistory(t, log)
	if len(e) != 1 || e[0].Watch != 1 || e[0].Method != "GET" {
		t.Errorf("entries: %+v", e)
	}
}

func TestHistoryProtectedWrites(t *testing.T) {
	_, url := newRecordingServer(t)

	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true, protection: config.ProtectionReadOnly})
	execute(t, app, screen, "DELETE /my-index")
	time.Sleep(100 * time.Millisecond)
	if e := loadHistory(t, historyLog(t, url)); len(e) != 0 {
		t.Errorf("read_only: %+v", e)
	}

	app, screen = newTestAppWith(t, testAppOptions{clusterURL: url, history: true, protection: config.ProtectionConfirm})
	log := historyLog(t, url)
	execute(t, app, screen, "DELETE /my-index")
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	time.Sleep(100 * time.Millisecond)
	if e := loadHistory(t, log); len(e) != 0 {
		t.Errorf("cancelled: %+v", e)
	}
	screen.InjectKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitForDraw(t, screen)
	eventually(t, "the confirmed write", func() bool { e := loadHistory(t, log); return len(e) == 1 && e[0].Done })
}
