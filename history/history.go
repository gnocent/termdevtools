// Package history keeps the requests a user has run against a cluster, one
// file per cluster and user, so that they survive the session.
package history

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/gnocent/termdevtools/config"
)

const (
	// maxEntries is how many executions are kept and returned.
	maxEntries = 1000
	// trimAbove is how many executions the file may hold before Trim
	// rewrites it: rewriting is rare, as two instances may cross paths.
	trimAbove = 1200
)

// Entry is one execution: what was sent, and how it ended.
type Entry struct {
	At     time.Time
	Method string
	Path   string // as typed
	Sent   string // path sent, empty if identical to Path
	Body   string // as typed
	// NoBody says why the body was not kept (empty if it was).
	NoBody string
	// Watch is the watch interval in seconds, 0 if not watched.
	Watch int
	// Done is true once the outcome is known.
	Done bool
	// Status is the HTTP status; 0 with Done means no response from the
	// cluster.
	Status   int
	Duration time.Duration
}

// Log is a history file. The zero value is not usable: Path is required.
type Log struct {
	Path string
}

// record is a line of the file: either the start of an execution, or (Done)
// its outcome, tied to the start by At in nanoseconds.
type record struct {
	At       int64  `json:"at"`
	Done     bool   `json:"done,omitempty"`
	Method   string `json:"method,omitempty"`
	Path     string `json:"path,omitempty"`
	Sent     string `json:"sent,omitempty"`
	Body     string `json:"body,omitempty"`
	NoBody   string `json:"no_body,omitempty"`
	Watch    int    `json:"watch,omitempty"`
	Status   int    `json:"status,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

// Start records the sending of a request.
func (l Log) Start(e Entry) error {
	return l.append(record{
		At: e.At.UnixNano(), Method: e.Method, Path: e.Path, Sent: e.Sent,
		Body: e.Body, NoBody: e.NoBody, Watch: e.Watch,
	})
}

// Finish records the outcome of the request started at at: status 0 means
// the cluster did not answer.
func (l Log) Finish(at time.Time, status int, duration time.Duration) error {
	return l.append(record{At: at.UnixNano(), Done: true, Status: status, Duration: int64(duration)})
}

// append adds a line with a single write, preceded by a line break: a line
// cut short by a crash or a full disk then cannot spoil the next one.
func (l Log) append(r record) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.Path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(l.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append([]byte{'\n'}, data...))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// Load returns the executions, the most recent first, at most 1000. A
// missing file is an empty history; lines that can't be read are skipped.
func (l Log) Load() ([]Entry, error) {
	all, err := l.read()
	if err != nil {
		return nil, err
	}
	if len(all) > maxEntries {
		all = all[len(all)-maxEntries:]
	}
	for i, j := 0, len(all)-1; i < j; i, j = i+1, j-1 {
		all[i], all[j] = all[j], all[i]
	}
	return all, nil
}

// Trim rewrites the file with the last 1000 executions and their outcomes,
// but only above 1200 executions.
func (l Log) Trim() error {
	all, err := l.read()
	if err != nil || len(all) <= trimAbove {
		return err
	}
	var out []byte
	for _, e := range all[len(all)-maxEntries:] {
		at := e.At.UnixNano()
		recs := []record{{
			At: at, Method: e.Method, Path: e.Path, Sent: e.Sent,
			Body: e.Body, NoBody: e.NoBody, Watch: e.Watch,
		}}
		if e.Done {
			recs = append(recs, record{At: at, Done: true, Status: e.Status, Duration: int64(e.Duration)})
		}
		for _, r := range recs {
			data, err := json.Marshal(r)
			if err != nil {
				return err
			}
			out = append(out, '\n')
			out = append(out, data...)
		}
	}
	return config.WriteFileAtomic(l.Path, out)
}

// read returns every execution of the file, the oldest first.
func (l Log) read() ([]Entry, error) {
	data, err := os.ReadFile(l.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []Entry
	index := map[int64]int{} // At -> position in entries
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var r record
		if json.Unmarshal(line, &r) != nil || r.At == 0 {
			continue
		}
		if r.Done {
			if i, ok := index[r.At]; ok {
				entries[i].Done = true
				entries[i].Status = r.Status
				entries[i].Duration = time.Duration(r.Duration)
			}
			continue
		}
		if _, ok := index[r.At]; ok {
			continue
		}
		index[r.At] = len(entries)
		entries = append(entries, Entry{
			At: time.Unix(0, r.At), Method: r.Method, Path: r.Path, Sent: r.Sent,
			Body: r.Body, NoBody: r.NoBody, Watch: r.Watch,
		})
	}
	// Two instances append in their own order: the order is that of At.
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].At.Before(entries[j].At) })
	return entries, nil
}
