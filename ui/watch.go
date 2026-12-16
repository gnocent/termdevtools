package ui

import (
	"fmt"
	"strconv"
	"strings"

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

// startWatch starts watching a request. Placeholder until the watch cycle
// exists: it sends the request once.
func (a *App) startWatch(method, path string, body []byte, seconds int) {
	a.send(method, path, body)
}

func (p *watchPrompt) setLanguage(msgs *i18n.Strings) {
	p.field.SetLabel(msgs.WatchLabel)
}
