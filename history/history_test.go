package history

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func newLog(t *testing.T) Log {
	t.Helper()
	return Log{Path: filepath.Join(t.TempDir(), "sub", "history_x.jsonl")}
}

func TestRoundTrip(t *testing.T) {
	l := newLog(t)
	if got, err := l.Load(); err != nil || len(got) != 0 {
		t.Fatalf("missing file: got %v, %v", got, err)
	}

	first := Entry{At: t0, Method: "GET", Path: "_cat/health"}
	second := Entry{At: t0.Add(time.Second), Method: "DELETE", Path: "${index}", Sent: "logs-2025", Body: "{\"a\":1}\n", Watch: 5}
	third := Entry{At: t0.Add(2 * time.Second), Method: "POST", Path: "_x", NoBody: "secret"}
	for _, e := range []Entry{first, second, third} {
		if err := l.Start(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Finish(first.At, 200, 12*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if err := l.Finish(second.At, 0, 3*time.Second); err != nil {
		t.Fatal(err)
	}

	got, err := l.Load()
	if err != nil || len(got) != 3 {
		t.Fatalf("Load: %v, %v", got, err)
	}
	if !got[0].At.Equal(third.At) || got[0].Done || got[0].NoBody != "secret" {
		t.Errorf("most recent first, no outcome: %+v", got[0])
	}
	want := second
	want.Done, want.Duration = true, 3*time.Second
	if got[1].Method != want.Method || got[1].Path != want.Path || got[1].Sent != want.Sent ||
		got[1].Body != want.Body || got[1].Watch != 5 || !got[1].Done || got[1].Status != 0 || got[1].Duration != want.Duration {
		t.Errorf("second: %+v", got[1])
	}
	if !got[2].Done || got[2].Status != 200 || got[2].Duration != 12*time.Millisecond || !got[2].At.Equal(first.At) {
		t.Errorf("first: %+v", got[2])
	}
}

func TestPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	l := newLog(t)
	if err := l.Start(Entry{At: t0, Method: "GET", Path: "_cat"}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(l.Path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("file: %v, %v", info, err)
	}
	if info, err := os.Stat(filepath.Dir(l.Path)); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("directory: %v, %v", info, err)
	}
}

func TestLimitsAndTrim(t *testing.T) {
	l := newLog(t)
	add := func(from, to int) {
		for i := from; i < to; i++ {
			e := Entry{At: t0.Add(time.Duration(i) * time.Second), Method: "GET", Path: "p"}
			if err := l.Start(e); err != nil {
				t.Fatal(err)
			}
			if err := l.Finish(e.At, 200, time.Duration(i)); err != nil {
				t.Fatal(err)
			}
		}
	}

	add(0, 1200)
	if err := l.Trim(); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(l.Path)
	if n := strings.Count(string(before), "\n"); n != 2400 {
		t.Fatalf("1200 executions must not be rewritten: %d lines", n)
	}

	add(1200, 1201)
	got, err := l.Load()
	if err != nil || len(got) != 1000 {
		t.Fatalf("Load: %d entries, %v", len(got), err)
	}
	if !got[0].At.Equal(t0.Add(1200 * time.Second)) {
		t.Errorf("most recent first: %v", got[0].At)
	}
	if err := l.Trim(); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(l.Path)
	if n := strings.Count(string(after), "\n"); n != 2000 {
		t.Fatalf("1000 executions with outcomes expected, %d lines", n)
	}
	got, err = l.Load()
	if err != nil || len(got) != 1000 || !got[999].At.Equal(t0.Add(201*time.Second)) {
		t.Fatalf("after Trim: %d entries, %v", len(got), err)
	}
	for _, e := range got {
		if !e.Done || e.Status != 200 {
			t.Fatalf("outcome lost: %+v", e)
		}
	}
}

func TestTruncatedLine(t *testing.T) {
	l := newLog(t)
	for i := 0; i < 2; i++ {
		if err := l.Start(Entry{At: t0.Add(time.Duration(i) * time.Second), Method: "GET", Path: "a"}); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.OpenFile(l.Path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\n{\"at\":99,\"method\":\"PO"); err != nil { // cut short, no line break
		t.Fatal(err)
	}
	f.Close()

	if err := l.Start(Entry{At: t0.Add(5 * time.Second), Method: "GET", Path: "b"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Finish(t0.Add(5*time.Second), 404, time.Second); err != nil {
		t.Fatal(err)
	}
	got, err := l.Load()
	if err != nil || len(got) != 3 {
		t.Fatalf("Load: %v, %v", got, err)
	}
	if got[0].Path != "b" || got[0].Status != 404 || got[2].Path != "a" {
		t.Errorf("unexpected entries: %+v", got)
	}
}

func TestLongLine(t *testing.T) {
	l := newLog(t)
	body := strings.Repeat("x", 300_000)
	if err := l.Start(Entry{At: t0, Method: "PUT", Path: "i", Body: body}); err != nil {
		t.Fatal(err)
	}
	got, err := l.Load()
	if err != nil || len(got) != 1 || got[0].Body != body {
		t.Fatalf("long line lost: %d entries, %v", len(got), err)
	}
}

func TestUnwritableDirectory(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("read-only directories are not enforced here")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	l := Log{Path: filepath.Join(dir, "history_x.jsonl")}
	if err := l.Start(Entry{At: t0, Method: "GET", Path: "a"}); err == nil {
		t.Error("Start in a read-only directory must fail")
	}
	if err := l.Finish(t0, 200, 0); err == nil {
		t.Error("Finish in a read-only directory must fail")
	}
}

func TestConcurrentLogs(t *testing.T) {
	l := newLog(t)
	const each = 100
	var wg sync.WaitGroup
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			log := Log{Path: l.Path} // each instance has its own value
			for i := 0; i < each; i++ {
				e := Entry{At: t0.Add(time.Duration(2*i+w) * time.Second), Method: "GET", Path: "p"}
				if err := log.Start(e); err != nil {
					t.Error(err)
					return
				}
				if err := log.Finish(e.At, 200, time.Millisecond); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	got, err := l.Load()
	if err != nil || len(got) != 2*each {
		t.Fatalf("Load: %d entries, %v", len(got), err)
	}
	for i, e := range got {
		if !e.Done || (i > 0 && !e.At.Before(got[i-1].At)) {
			t.Fatalf("entry %d: %+v", i, e)
		}
	}
}
