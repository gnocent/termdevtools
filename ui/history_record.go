package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/history"
)

// recordStart writes the start of an execution to the history, in the
// interface's goroutine, before the request goes out. It returns the function
// that writes its outcome, to be called from the request's goroutine once
// Execute returns; nil if nothing is recorded (history off). watch is the
// watch interval in seconds, 0 if not watched.
//
// A failed write never gets in the way of the request: the error of Start is
// kept for the next result shown (noteHistoryError); that of Finish, which
// happens off the interface's goroutine, is returned by the function for
// launch to hand over.
func (a *App) recordStart(rr readyRequest, watch int) func(res *esclient.Result, err error, started time.Time) error {
	if a.history == nil {
		return nil
	}
	log := *a.history
	entry := history.Entry{
		At:     time.Now(),
		Method: rr.method,
		Path:   rr.typedPath,
		NoBody: history.OmitBody(rr.path, rr.typedBody, rr.body),
		Watch:  watch,
	}
	if rr.path != rr.typedPath {
		entry.Sent = rr.path
	}
	if entry.NoBody == "" {
		entry.Body = string(rr.typedBody)
	}
	a.noteHistoryError(log.Start(entry))
	return func(res *esclient.Result, err error, started time.Time) error {
		switch {
		case err == nil:
			return log.Finish(entry.At, res.StatusCode, res.Duration)
		case errors.Is(err, context.Canceled):
			// Abandoned or replaced: the outcome is unknown.
		default:
			return log.Finish(entry.At, 0, time.Since(started))
		}
		return nil
	}
}

// noteHistoryError keeps the first failure to write the history, to be told
// once with the next result shown (takeHistoryNote). Interface goroutine only.
func (a *App) noteHistoryError(err error) {
	if err == nil || a.historyWarned || a.historyIssue != "" {
		return
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	a.historyIssue = err.Error()
}

// takeHistoryNote returns what to append to the message of the result being
// shown, once per App: empty if there is nothing to say or it was said.
func (a *App) takeHistoryNote() string {
	if a.historyIssue == "" {
		return ""
	}
	note := fmt.Sprintf(a.msgs.WarnHistoryNotWrittenFmt, a.historyIssue)
	a.historyIssue, a.historyWarned = "", true
	return note
}
