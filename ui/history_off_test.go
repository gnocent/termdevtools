package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rivo/tview"

	"github.com/gnocent/termdevtools/config"
	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/history"
)

// Tests of the history switched off, and of its failures (a write that
// fails, a trim that fails) which never get in the way of a request.

func okServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"a":1}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// breakHistory puts a directory where the history file is expected, so that
// every write to it fails.
func breakHistory(t *testing.T, url string) {
	t.Helper()
	if err := os.MkdirAll(historyLog(t, url).Path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryOffWritesNothing(t *testing.T) {
	url := okServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	dir, err := config.ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	existing := historyLog(t, url).Path
	if err := os.WriteFile(existing, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}

	execute(t, app, screen, "GET _cluster/health")
	eventually(t, "the answer", func() bool { return strings.Contains(statusMessage(app), "HTTP 200") })
	time.Sleep(100 * time.Millisecond)
	if raw, err := os.ReadFile(existing); err != nil || string(raw) != "keep me" {
		t.Errorf("existing file: %q, %v", raw, err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "history_*"))
	if len(files) != 1 || files[0] != existing {
		t.Errorf("history files: %v", files)
	}
}

func TestHistoryWriteFailureIsToldOnceWithTheNextResult(t *testing.T) {
	for lang, want := range map[string]string{"fr": " — historique non écrit : is a directory", "en": " — history not written: is a directory"} {
		t.Run(lang, func(t *testing.T) {
			url := okServer(t)
			app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true, lang: lang})
			breakHistory(t, url)

			execute(t, app, screen, "GET _cluster/health")
			eventually(t, "the answer with the warning", func() bool { return strings.HasSuffix(statusMessage(app), want) })
			if got := statusMessage(app); !strings.HasPrefix(got, "HTTP 200 ") || strings.Contains(got, "/") {
				t.Errorf("message: %q", got)
			}
			if color := uiValue(app, func() string { return app.status.color }); color != "yellow" {
				t.Errorf("color: %q", color)
			}
			if !strings.Contains(uiValue(app, func() string { return app.result.displayedText }), `"a"`) {
				t.Error("the answer is not displayed")
			}

			execute(t, app, screen, "GET _cluster/health")
			eventually(t, "the second answer", func() bool { return uiValue(app, func() bool { return app.status.color == "green" }) })
			if got := statusMessage(app); strings.Contains(got, "istor") {
				t.Errorf("second message: %q", got)
			}
		})
	}
}

func TestHistoryWriteFailureKeepsErrorStatusRed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: srv.URL, history: true})
	breakHistory(t, srv.URL)
	execute(t, app, screen, "GET missing")
	eventually(t, "the 404 with the warning", func() bool {
		return strings.Contains(statusMessage(app), "HTTP 404") && strings.Contains(statusMessage(app), "historique non écrit")
	})
	if color := uiValue(app, func() string { return app.status.color }); color != "red" {
		t.Errorf("color: %q", color)
	}
}

func TestHistoryWriteFailureIsToldDuringAWatch(t *testing.T) {
	_, url := newSequenceServer(t, 0, `{"a":1}`)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, history: true})
	breakHistory(t, url)
	startWatching(t, app, screen, 400*time.Millisecond, "GET _cluster/health")
	eventually(t, "the warning", func() bool { return strings.Contains(statusMessage(app), "historique non écrit") })
	eventually(t, "the warning to go", func() bool {
		return !strings.Contains(statusMessage(app), "historique") && strings.Contains(statusMessage(app), "HTTP 200")
	})
}

// bareApp is NewApp over a configuration directory prepared by prepare,
// without the screen.
func bareApp(t *testing.T, prepare func(path string)) *App {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	url := "http://127.0.0.1:1"
	p, err := config.HistoryPathForURL(url)
	if err != nil {
		t.Fatal(err)
	}
	prepare(p)
	client, err := esclient.New(esclient.Params{URL: url})
	if err != nil {
		t.Fatal(err)
	}
	cr := ConnectResult{Client: client, Cluster: config.Cluster{URL: url}, DisplayUser: "test", Target: es95}
	cfg := &config.Config{DefaultTimeoutSeconds: 5, History: true}
	return NewApp(tview.NewApplication(), cr, cfg, Paths{Cheatsheet: "/nonexistent/cheatsheet.txt", Exports: t.TempDir()})
}

func TestHistoryIsTrimmedOnConnection(t *testing.T) {
	var path string
	bareApp(t, func(p string) {
		path = p
		log := history.Log{Path: p}
		for i := 0; i < 1201; i++ {
			if err := log.Start(history.Entry{At: time.Unix(int64(1000+i), 0), Method: "GET", Path: "/"}); err != nil {
				t.Fatal(err)
			}
		}
	})
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "\n"); n != 1000 {
		t.Errorf("lines after the connection: %d", n)
	}
}

func TestHistoryTrimFailureIsHeldForTheFirstResult(t *testing.T) {
	app := bareApp(t, func(p string) {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	})
	if app.historyIssue == "" {
		t.Fatal("trim failure not kept")
	}
	if msg := app.status.message; strings.Contains(msg, "istor") {
		t.Errorf("message at connection: %q", msg)
	}
}
