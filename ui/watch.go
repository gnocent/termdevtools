package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/i18n"
)

// Bounds of the watch interval, in seconds, and its first proposal.
const (
	watchMinSeconds     = 1
	watchMaxSeconds     = 3600
	watchDefaultSeconds = 5
)

// watchPrompt is the one-line field that asks for the watch interval (Ctrl+R),
// and the request set aside while it is open.
type watchPrompt struct {
	field *tview.InputField
	// seconds is the last interval validated, 0 before any, for an App on its
	// own (see lastWatchSeconds).
	seconds int
	// The request frozen when the field opened.
	request readyRequest
	// errorShown is set while the status bar shows the interval error.
	errorShown bool
}

func newWatchPrompt(a *App) *watchPrompt {
	p := &watchPrompt{field: tview.NewInputField().SetLabel(a.msgs.WatchLabel)}
	p.field.SetDoneFunc(a.handleWatchDone)
	return p
}

// openWatch handles Ctrl+R: the request under the cursor is frozen and the
// interval field opens — unless the request writes, whatever the protection.
func (a *App) openWatch() {
	rr, ok := a.currentRequest()
	if !ok {
		return
	}
	if !esclient.IsRead(rr.method, rr.path) {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrWatchWriteFmt, rr.method, rr.path))
		return
	}
	p := a.watch
	p.request = rr
	seconds := *a.lastWatchSeconds()
	if seconds == 0 {
		seconds = watchDefaultSeconds
	}
	p.field.SetText(strconv.Itoa(seconds))
	a.root.ResizeItem(p.field, 1, 0)
	a.tapp.SetFocus(p.field)
}

// lastWatchSeconds is where the last interval validated is kept: one for all
// the connections of the session.
func (a *App) lastWatchSeconds() *int {
	if a.host != nil {
		return &a.host.watchSeconds
	}
	return &a.watch.seconds
}

func (a *App) closeWatchField() {
	a.root.ResizeItem(a.watch.field, 0, 0)
	a.focusEditor()
}

func (a *App) handleWatchDone(key tcell.Key) {
	p := a.watch
	switch key {
	case tcell.KeyEnter:
		seconds, err := strconv.Atoi(strings.TrimSpace(p.field.GetText()))
		if err != nil || seconds < watchMinSeconds || seconds > watchMaxSeconds {
			a.status.SetError(a.msgs.ErrWatchInterval)
			p.errorShown = true
			return
		}
		*a.lastWatchSeconds() = seconds
		p.errorShown = false
		a.closeWatchField()
		a.startWatch(p.request, seconds)
	case tcell.KeyEscape:
		if p.errorShown {
			a.status.SetIdle()
			p.errorShown = false
		}
		a.closeWatchField()
	}
}

// watchCompareLimit is the size of a raw response beyond which two passes are
// no longer compared.
const watchCompareLimit = 1 << 20

// watchRun is the watch in progress (App.watching).
type watchRun struct {
	// The request frozen at the start, and the seconds between passes.
	request readyRequest
	seconds int
	// last is the last good result, without marks, lastSize its raw size;
	// passes counts the good ones.
	last     renderedResult
	lastSize int
	passes   int
	// pass numbers the passes: a tick of an older one is ignored. waiting is
	// set from the answer's display to the next pass; req is the request of
	// the pass in flight.
	pass    uint64
	waiting bool
	timer   *time.Timer
	req     *runningRequest
}

// startWatch starts watching a request: the first pass goes at once.
func (a *App) startWatch(rr readyRequest, seconds int) {
	a.stopWatch(false)
	w := &watchRun{request: rr, seconds: seconds}
	a.watching = w
	if a.result.diffing {
		// Should the watch stop before its first pass, the answer on screen
		// must not stay marked with nothing left to toggle back.
		a.result.refresh(a.diffShown.raw)
		a.result.clearDiff()
	}
	a.diffShown = diffShown{}
	a.status.SetRunning()
	a.watchPass(w)
}

// compareBodies compares two rendered bodies: as JSON when both are JSON, as
// text when neither is. It reports false when one side is JSON and the other
// is not.
func compareBodies(path, prevBody string, prevJSON bool, nextBody string, nextJSON bool) (comparison, bool) {
	switch {
	case prevJSON && nextJSON:
		return compareJSON(prevBody, nextBody), true
	case !prevJSON && !nextJSON:
		return compareText(path, prevBody, nextBody), true
	}
	return comparison{}, false
}

// watchPass sends one pass of the watch.
func (a *App) watchPass(w *watchRun) {
	if w.timer != nil {
		w.timer.Stop()
	}
	w.waiting = false
	w.pass++
	pass := w.pass
	first := w.passes == 0
	previous, previousSize := w.last, w.lastSize
	method, path := w.request.method, w.request.path
	a.launch(w.request, first, w.seconds, func(result *esclient.Result, err error, _ time.Time) func() {
		var rendered renderedResult
		if err == nil {
			rendered = renderResult(method, path, result.Headers, result.Body)
		}
		if err != nil || result.StatusCode >= 400 {
			return func() {
				if a.watching != w || w.pass != pass {
					return
				}
				if first {
					a.stopWatch(false)
					a.showAnswer(method, path, result, err, rendered, diffShown{})
					return
				}
				a.watchFailed(w, pass, result, err)
			}
		}
		var cmp comparison
		compared := false
		tooBig := len(result.Body) > watchCompareLimit || previousSize > watchCompareLimit
		if !first && !tooBig {
			cmp, compared = compareBodies(path, previous.body(), previous.isJSON, rendered.body(), rendered.isJSON)
		}
		shown := rendered.highlighted(cmp.marks)
		size := len(result.Body)
		return func() {
			if a.watching != w || w.pass != pass {
				return
			}
			w.last, w.lastSize = rendered, size
			a.diffShown = diffShown{}
			w.passes++
			if first {
				a.resultSearchLine = -1
				a.result.display(shown)
			} else {
				a.result.refresh(shown)
			}
			a.result.setWatch(w.seconds, time.Now())
			base := fmt.Sprintf(a.msgs.StatusResultFmt, result.StatusCode, result.Duration.Round(time.Millisecond))
			var message string
			show := a.status.SetInfo
			switch {
			case tooBig:
				message, show = fmt.Sprintf(a.msgs.WatchTooBigFmt, base), a.status.SetWarning
			case first || !compared:
				message = fmt.Sprintf(a.msgs.WatchFirstFmt, base)
			case cmp.changed == 0 && cmp.gone == 0:
				message = fmt.Sprintf(a.msgs.WatchSameFmt, base)
			default:
				message = fmt.Sprintf(a.msgs.WatchChangesFmt, base, cmp.changed, cmp.gone)
			}
			if note := a.takeHistoryNote(); note != "" {
				message, show = message+note, a.status.SetWarning
			}
			show(message)
			a.armWatch(w, pass)
		}
	})
	w.req = a.running
}

// armWatch waits w.seconds, then runs the next pass — unless the App is off
// screen by then (Ctrl+O): the watch stays waiting, and App.show runs the
// pass when the App is back.
func (a *App) armWatch(w *watchRun, pass uint64) {
	w.waiting = true
	w.timer = time.AfterFunc(time.Duration(w.seconds)*a.watchUnit, func() {
		a.tapp.QueueUpdateDraw(func() {
			if a.watching == w && w.pass == pass && w.waiting && !a.offScreen() {
				a.watchPass(w)
			}
		})
	})
}

// offScreen tells whether another connection, or the connection screen, is
// on screen: an App without Sessions is always on screen.
func (a *App) offScreen() bool {
	return a.host != nil && (a.host.current != a || a.host.switching)
}

// watchFailed handles a failed pass after a good one: the last good result
// stays, unmarked, with the title and its time; the next pass is armed. 401
// and 403 end the watch, which would only be refused again.
func (a *App) watchFailed(w *watchRun, pass uint64, result *esclient.Result, err error) {
	var what string
	if err != nil {
		what = err.Error()
	} else {
		what = fmt.Sprintf(a.msgs.WatchHTTPFmt, result.StatusCode)
	}
	a.result.refresh(w.last)
	if err == nil && (result.StatusCode == 401 || result.StatusCode == 403) {
		a.stopWatch(false)
		a.status.SetError(fmt.Sprintf(a.msgs.WatchAuthFmt, what) + a.takeHistoryNote())
		return
	}
	a.status.SetError(fmt.Sprintf(a.msgs.WatchRetryFmt, what, w.seconds) + a.takeHistoryNote())
	a.armWatch(w, pass)
}

// stopWatch ends the watch, if any: the pass in flight is cancelled, the
// title is the ordinary one, the last result and its marks stay. announce
// says so on the status line.
func (a *App) stopWatch(announce bool) {
	w := a.watching
	if w == nil {
		return
	}
	a.watching = nil
	if w.timer != nil {
		w.timer.Stop()
	}
	if a.running != nil && a.running == w.req {
		a.running.cancel()
		a.running.abandoned = true
		a.running = nil
	}
	a.result.clearWatch()
	if announce {
		a.status.SetInfo(fmt.Sprintf(a.msgs.WatchStoppedFmt, w.passes))
	}
}

func (p *watchPrompt) setLanguage(msgs *i18n.Strings) {
	p.field.SetLabel(msgs.WatchLabel)
}
