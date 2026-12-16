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
	// seconds is the last interval validated in this session, 0 before any.
	seconds int
	// The request frozen when the field opened.
	method, path string
	body         []byte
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
	method, path, body, ok := a.currentRequest()
	if !ok {
		return
	}
	if !esclient.IsRead(method, path) {
		a.status.SetError(fmt.Sprintf(a.msgs.ErrWatchWriteFmt, method, path))
		return
	}
	p := a.watch
	p.method, p.path, p.body = method, path, body
	seconds := p.seconds
	if seconds == 0 {
		seconds = watchDefaultSeconds
	}
	p.field.SetText(strconv.Itoa(seconds))
	a.root.ResizeItem(p.field, 1, 0)
	a.tapp.SetFocus(p.field)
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
		p.seconds = seconds
		p.errorShown = false
		a.closeWatchField()
		a.startWatch(p.method, p.path, p.body, seconds)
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
	method, path string
	body         []byte
	seconds      int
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
func (a *App) startWatch(method, path string, body []byte, seconds int) {
	a.stopWatch(false)
	w := &watchRun{method: method, path: path, body: body, seconds: seconds}
	a.watching = w
	a.status.SetRunning()
	a.watchPass(w)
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
	method, path := w.method, w.path
	a.launch(method, path, w.body, func(result *esclient.Result, err error) func() {
		var rendered renderedResult
		if err == nil {
			rendered = renderResult(method, path, result.Headers, result.Body)
		}
		if err != nil || result.StatusCode >= 400 {
			return func() {
				if a.watching != w || w.pass != pass {
					return
				}
				a.stopWatch(false)
				if a.host != nil {
					a.host.answered(a)
				}
				a.showAnswer(method, path, result, err, rendered)
			}
		}
		var cmp comparison
		tooBig := len(result.Body) > watchCompareLimit || previousSize > watchCompareLimit
		if !first && !tooBig {
			switch {
			case previous.isJSON && rendered.isJSON:
				cmp = compareJSON(previous.body(), rendered.body())
			case !previous.isJSON && !rendered.isJSON:
				cmp = compareText(path, previous.body(), rendered.body())
			}
		}
		shown := rendered.highlighted(cmp.marks)
		size := len(result.Body)
		return func() {
			if a.watching != w || w.pass != pass {
				return
			}
			w.last, w.lastSize = rendered, size
			w.passes++
			if first {
				a.resultSearchLine = -1
				a.result.display(shown)
			} else {
				a.result.refresh(shown)
			}
			a.result.setWatch(w.seconds, time.Now())
			base := fmt.Sprintf(a.msgs.StatusResultFmt, result.StatusCode, result.Duration.Round(time.Millisecond))
			switch {
			case tooBig:
				a.status.SetWarning(fmt.Sprintf(a.msgs.WatchTooBigFmt, base))
			case first:
				a.status.SetInfo(fmt.Sprintf(a.msgs.WatchFirstFmt, base))
			case cmp.changed == 0 && cmp.gone == 0:
				a.status.SetInfo(fmt.Sprintf(a.msgs.WatchSameFmt, base))
			default:
				a.status.SetInfo(fmt.Sprintf(a.msgs.WatchChangesFmt, base, cmp.changed, cmp.gone))
			}
			w.waiting = true
			w.timer = time.AfterFunc(time.Duration(w.seconds)*a.watchUnit, func() {
				a.tapp.QueueUpdateDraw(func() {
					if a.watching == w && w.pass == pass && w.waiting {
						a.watchPass(w)
					}
				})
			})
		}
	})
	w.req = a.running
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
