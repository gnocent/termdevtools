package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/gnocent/termdevtools/esclient"
	"github.com/gnocent/termdevtools/history"
	"github.com/gnocent/termdevtools/parser"
)

// historyPageName is the tview.Pages key of the history window.
const historyPageName = "history"

// historyRowWidth is the width of a row: the popup's 76 columns, less its
// border.
const historyRowWidth = 74

// historyWindow is the Ctrl+P popup: the executions run on the connected
// cluster, the most recent first, with the request as typed for the one
// selected. Like the recipe palette, focus stays on the filter field.
type historyWindow struct {
	app *App

	frame   *tview.Flex
	filter  *tview.InputField
	list    *tview.List
	preview *tview.TextView

	// all is what the file held when the window was opened; shown is what is
	// listed, in list order.
	all, shown []history.Entry
	// haystacks holds, for each entry of all, the lowercased text the filter
	// looks in. It is built once per opening (and language change), so that
	// typing does not lowercase megabytes of bodies at every key.
	haystacks []string
	// marked is the row drawn plain, because it is the selected one (-1 for
	// none).
	marked int
	// fromEditor says which panel had the focus when the window was opened.
	fromEditor bool
}

func newHistoryWindow(a *App) *historyWindow {
	h := &historyWindow{
		app:     a,
		filter:  tview.NewInputField(),
		list:    tview.NewList().ShowSecondaryText(false),
		preview: tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetWordWrap(false),
		marked:  -1,
	}
	h.preview.SetBorder(true)

	h.filter.SetChangedFunc(func(string) { h.refresh() })
	h.filter.SetInputCapture(h.handleKey)
	// The index is taken from the callback: tview calls it before the list's
	// own current item is updated.
	h.list.SetChangedFunc(func(index int, _, _ string, _ rune) { h.mark(index) })
	h.list.SetDoneFunc(func() { a.closeHistory() })
	h.list.SetSelectedFunc(func(index int, _, _ string, _ rune) { h.use(index) })
	h.preview.SetFocusFunc(func() { a.tapp.SetFocus(h.filter) })

	h.frame = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(h.filter, 1, 0, true).
		AddItem(h.list, 0, 1, false).
		AddItem(h.preview, 0, 1, false)
	h.frame.SetBorder(true).SetBorderColor(themeAccent)

	h.applyLanguage()
	return h
}

func (h *historyWindow) overlay() tview.Primitive { return popupOver(h.frame) }

func (h *historyWindow) applyLanguage() {
	h.filter.SetLabel(h.app.msgs.RecipeFilterLabel)
	h.preview.SetTitle(h.app.msgs.RecipePreviewTitle)
	current := h.list.GetCurrentItem()
	h.prepare()
	h.refresh() // dates and texts are in the new language
	if current > 0 && current < h.list.GetItemCount() {
		h.list.SetCurrentItem(current)
	}
}

// open reads the file again and resets the window (empty filter, most
// recent execution selected).
func (h *historyWindow) open() error {
	entries, err := h.app.history.Load()
	if err != nil {
		return err
	}
	h.all = entries
	h.prepare()
	h.filter.SetText("") // triggers refresh through the changed callback...
	h.refresh()          // ...unless the text was already empty
	return nil
}

// status is an execution's status as listed, without its color.
func (h *historyWindow) status(e history.Entry) string {
	switch {
	case !e.Done:
		return "—"
	case e.Status == 0:
		return h.app.msgs.HistoryFailed
	}
	return strconv.Itoa(e.Status)
}

// watched is the mention that follows the path of a watched request.
func (h *historyWindow) watched(e history.Entry) string {
	return fmt.Sprintf(h.app.msgs.HistoryWatchedFmt, e.Watch)
}

// prepare builds the text the filter looks in for each execution: method,
// path as typed and as sent, kept body, status and watch mention, as shown.
func (h *historyWindow) prepare() {
	h.haystacks = h.haystacks[:0]
	for _, e := range h.all {
		parts := []string{e.Method, e.Path, e.Sent, e.Body, h.status(e)}
		if e.Watch > 0 {
			parts = append(parts, h.watched(e))
		}
		h.haystacks = append(h.haystacks, strings.ToLower(strings.Join(parts, " ")))
	}
}

// refresh rebuilds the list from the filter: every word typed must appear
// (case-insensitively) somewhere in the execution.
func (h *historyWindow) refresh() {
	words := strings.Fields(strings.ToLower(h.filter.GetText()))
	h.shown = h.shown[:0]
	for i, e := range h.all {
		matches := true
		for _, w := range words {
			if !strings.Contains(h.haystacks[i], w) {
				matches = false
				break
			}
		}
		if matches {
			h.shown = append(h.shown, e)
		}
	}
	h.marked = -1
	h.list.Clear()
	for _, e := range h.shown {
		h.list.AddItem(h.label(e, false), "", 0, nil)
	}
	h.list.SetCurrentItem(0)
	h.mark(0)
	h.frame.SetTitle(" " + fmt.Sprintf(h.app.msgs.HistoryTitleFmt, len(h.shown)) + " — " + h.app.msgs.HistoryHint + " ")
}

// mark draws the index-th row plain and the previous one colored: tagged
// colors would not stand out on the selection's background. It then shows
// that execution.
func (h *historyWindow) mark(index int) {
	if index == h.marked {
		return
	}
	if h.marked >= 0 && h.marked < len(h.shown) {
		h.list.SetItemText(h.marked, h.label(h.shown[h.marked], false), "")
	}
	h.marked = -1
	if index >= 0 && index < len(h.shown) {
		h.list.SetItemText(index, h.label(h.shown[index], true), "")
		h.marked = index
	}
	h.showPreviewOf(index)
}

// label is the row of an execution: date, status, duration, request as
// sent. Everything that comes from the file is escaped; the request is cut
// to the room left.
func (h *historyWindow) label(e history.Entry, plain bool) string {
	msgs := h.app.msgs
	date := e.At.Local().Format(msgs.HistoryTimeFormat)

	status, statusTag := h.status(e), "red"
	switch {
	case !e.Done:
		statusTag = "yellow"
	case e.Status >= 200 && e.Status < 300:
		statusTag = "green"
	}
	var duration string
	if e.Done {
		duration = e.Duration.Round(time.Millisecond).String()
		if e.Duration >= time.Minute {
			duration = e.Duration.Round(time.Second).String()
		}
	}
	status, duration = padLeft(status, 5), padLeft(duration, 7)

	path := e.Path
	if e.Sent != "" {
		path = e.Sent
	}
	var mention string
	if e.Watch > 0 {
		mention = " " + h.watched(e)
	}
	room := historyRowWidth - utf8.RuneCountInString(date) - 1 - utf8.RuneCountInString(status) - 1 - utf8.RuneCountInString(duration) - 2
	// A long path is cut, not the mention that follows it.
	request := cutShort(e.Method+" "+path, max(room-utf8.RuneCountInString(mention), 8)) + mention

	if plain {
		return tview.Escape(date + " " + status + " " + duration + "  " + request)
	}
	if rest, ok := strings.CutPrefix(request, e.Method+" "); ok {
		request = methodTag(e.Method) + tview.Escape(e.Method) + "[white] " + tview.Escape(rest)
	} else {
		request = tview.Escape(request)
	}
	return "[gray]" + date + "[white] [" + statusTag + "]" + status + "[white] " + duration + "  " + request
}

func padLeft(s string, width int) string {
	if n := utf8.RuneCountInString(s); n < width {
		return strings.Repeat(" ", width-n) + s
	}
	return s
}

// methodTag is the color tag of an HTTP method, as the editor colors it.
func methodTag(method string) string {
	return fmt.Sprintf("[#%06x]", methodColor(method).Hex())
}

// showPreviewOf displays the index-th listed execution: comments about what
// is not as typed, then the request as typed.
func (h *historyWindow) showPreviewOf(index int) {
	msgs := h.app.msgs
	if index < 0 || index >= len(h.shown) {
		text := msgs.HistoryEmpty
		if len(h.all) > 0 {
			text = msgs.HistoryNoMatch
		}
		h.preview.SetText("[gray]" + tview.Escape(text) + "[white]")
		return
	}
	e := h.shown[index]

	var b strings.Builder
	if e.Sent != "" && e.Sent != e.Path {
		b.WriteString("[gray]" + tview.Escape(fmt.Sprintf(msgs.HistoryActualPathFmt, e.Method+" "+e.Sent)) + "[white]\n")
	}
	if !e.Done {
		sent := e.Path
		if e.Sent != "" {
			sent = e.Sent
		}
		if esclient.IsRead(e.Method, sent) {
			b.WriteString("[gray]" + tview.Escape(msgs.HistoryNoReplyRead) + "[white]\n")
		} else {
			b.WriteString("[yellow]" + tview.Escape(msgs.HistoryNoReplyWrite) + "[white]\n")
		}
	}
	switch e.NoBody {
	case history.NoBodySecret:
		b.WriteString("[yellow]" + tview.Escape(msgs.HistoryBodySecret) + "[white]\n")
	case history.NoBodySize:
		b.WriteString("[yellow]" + tview.Escape(msgs.HistoryBodySize) + "[white]\n")
	}
	b.WriteString(methodTag(e.Method) + tview.Escape(e.Method) + "[white] " + tview.Escape(e.Path))
	if e.Body != "" {
		b.WriteString("\n" + tview.Escape(e.Body))
	}
	h.preview.SetText(b.String())
	h.preview.ScrollToBeginning()
}

// handleKey is the filter field's input capture: everything that isn't text
// editing — moving in the list, using the selected execution, leaving.
func (h *historyWindow) handleKey(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEscape:
		h.app.closeHistory()
		return nil
	case tcell.KeyEnter:
		h.use(h.list.GetCurrentItem())
		return nil
	case tcell.KeyDown, tcell.KeyCtrlN:
		moveSelection(h.list, 1)
		return nil
	case tcell.KeyUp, tcell.KeyCtrlP:
		moveSelection(h.list, -1)
		return nil
	case tcell.KeyPgDn:
		moveSelection(h.list, pageSizeOf(h.list))
		return nil
	case tcell.KeyPgUp:
		moveSelection(h.list, -pageSizeOf(h.list))
		return nil
	case tcell.KeyTab, tcell.KeyBacktab:
		return nil // nothing to move focus to
	}
	return event
}

// use brings the index-th listed execution back to the editor and closes the
// window: the cursor goes to the same request if the editor holds it (the
// one closest to the end if several do), else the request is added at the
// end. Nothing is sent. With nothing listed, nothing happens.
func (h *historyWindow) use(index int) {
	if index < 0 || index >= len(h.shown) {
		return
	}
	e := h.shown[index]
	a := h.app
	a.closeHistory()
	a.focusEditor()
	when := e.At.Local().Format(a.msgs.HistoryTimeFormat)

	text := a.editor.Text()
	reqs := parser.ParseAll(text)
	for i := len(reqs) - 1; i >= 0; i-- {
		if sameRequest(reqs[i], e) {
			_, end := lineRangeOffsets(text, reqs[i].StartLine, reqs[i].StartLine)
			a.editor.SelectRange(end, end)
			a.status.SetInfo(fmt.Sprintf(a.msgs.HistoryAlreadyFmt, when))
			return
		}
	}

	block := e.Method + " " + e.Path
	if e.Body != "" {
		block += "\n" + e.Body
	}
	a.editor.AppendBlock(block, 0)
	if e.NoBody != "" {
		a.status.SetWarning(fmt.Sprintf(a.msgs.HistoryAddedNoBodyFmt, when))
		return
	}
	a.status.SetInfo(fmt.Sprintf(a.msgs.HistoryAddedFmt, when))
}

// sameRequest tells whether r is the execution e: same method, same path as
// typed, and — if the body was kept — the same body, blanks at both ends
// aside.
func sameRequest(r parser.Request, e history.Entry) bool {
	if r.Method != e.Method || r.Path != e.Path {
		return false
	}
	return e.NoBody != "" || strings.TrimSpace(string(r.Body)) == strings.TrimSpace(e.Body)
}
