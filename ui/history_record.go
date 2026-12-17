package ui

import (
	"context"
	"errors"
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
// The errors of both writes are dropped here for now: they are the only two
// places to wire a failure report to.
func (a *App) recordStart(rr readyRequest, watch int) func(res *esclient.Result, err error, started time.Time) {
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
	_ = log.Start(entry)
	return func(res *esclient.Result, err error, started time.Time) {
		switch {
		case err == nil:
			_ = log.Finish(entry.At, res.StatusCode, res.Duration)
		case errors.Is(err, context.Canceled):
			// Abandoned or replaced: the outcome is unknown.
		default:
			_ = log.Finish(entry.At, 0, time.Since(started))
		}
	}
}
