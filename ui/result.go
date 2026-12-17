package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/rivo/tview"

	"github.com/gnocent/termdevtools/i18n"
)

// searchRegionID is the single tview region used to highlight/scroll to the
// current search match (Ctrl+F, see HighlightLine) — only one result
// highlighted at a time, so no need for distinct IDs.
const searchRegionID = "match"

// ResultView is the right panel: the result of the last request.
// Pretty-printed and colorized JSON if the response is valid JSON, plain
// text otherwise (e.g. `_cat` responses). See SPEC.md §3.3.
type ResultView struct {
	view          *tview.TextView
	panel         *scrollPanel
	plain         string // displayed text without color tags, for search and export
	displayedText string // last text actually sent to SetText (with color tags), for HighlightLine
	isJSON        bool
	msgs          *i18n.Strings

	// The watch mode's note in the title: the interval, and when the result
	// was last refreshed.
	watching     bool
	watchSeconds int
	watchAt      time.Time

	// The comparison's note in the title: when the previous run was.
	diffing bool
	diffAt  time.Time

	// The lines of plain (lowercased) and of displayedText, split on first
	// use by search and kept until the next result: each "next match"
	// would otherwise split, and lowercase, the whole result again.
	searchLines    []string
	displayedLines []string
}

// renderedResult is a result ready to be displayed: what turning a response
// into text — indenting and colorizing its JSON — produces. A separate step
// from displaying it so that it can be done outside the interface's own
// goroutine, which a response of several megabytes would otherwise freeze.
type renderedResult struct {
	plain, displayed string
	isJSON           bool

	// What highlighted needs to rebuild displayed: the request reminder,
	// colorized, and its length in plain.
	header    string
	headerLen int
}

// body is the displayed text without the request reminder and its headers:
// what the watch mode compares, and the offsets of its marks refer to.
func (res renderedResult) body() string {
	return res.plain[res.headerLen:]
}

// highlighted is res with the marked parts of its body (see body) in reverse
// video. plain is left as it is: neither export nor search sees the marks.
// Touches no widget: safe to call from any goroutine.
func (res renderedResult) highlighted(marks []mark) renderedResult {
	if len(marks) == 0 {
		return res
	}
	body := res.body()
	var b strings.Builder
	b.WriteString(res.header)
	if res.isJSON {
		colorizeJSONMarked(&b, body, marks)
	} else {
		writeMarked(&b, body, 0, marks)
	}
	res.displayed = b.String()
	return res
}

// writeMarked writes text, escaped for tview, with the parts that marks cover
// in reverse video. text is body[base:base+len(text)]; marks are in order,
// without overlap. Each piece is escaped by itself: a tag always lies between
// two pieces, so a "[" ending one can't join the characters starting the next
// to make a color tag that was never in the text.
func writeMarked(b *strings.Builder, text string, base int, marks []mark) {
	end := base + len(text)
	pos := base
	i := sort.Search(len(marks), func(i int) bool { return marks[i].end > base })
	for ; i < len(marks) && marks[i].start < end; i++ {
		start, stop := max(marks[i].start, base), min(marks[i].end, end)
		if start >= stop {
			continue
		}
		b.WriteString(tview.Escape(text[pos-base : start-base]))
		b.WriteString("[::r]" + tview.Escape(text[start-base:stop-base]) + "[::-]")
		pos = stop
	}
	b.WriteString(tview.Escape(text[pos-base:]))
}

// OnFocus registers f to be called whenever the panel receives the focus,
// however it got it (shortcut, popup closing, mouse click).
func (r *ResultView) OnFocus(f func()) {
	r.view.SetFocusFunc(f)
}

// NewResultView creates an empty result panel.
func NewResultView(msgs *i18n.Strings) *ResultView {
	view := tview.NewTextView().
		SetDynamicColors(true).
		SetWrap(true).
		SetScrollable(true).
		SetRegions(true)
	view.SetBorder(true).SetTitle(msgs.ResultTitle)
	return &ResultView{view: view, panel: &scrollPanel{TextView: view}, msgs: msgs}
}

// Widget returns the tview component to insert into the layout.
func (r *ResultView) Widget() tview.Primitive {
	return r.panel
}

// Primitive returns the underlying TextView.
func (r *ResultView) Primitive() tview.Primitive {
	return r.view
}

// SetLanguage re-applies the panel's chrome (border title) in msgs'
// language, and switches which language ErrNothingToExport is reported in —
// the displayed result itself is untouched.
func (r *ResultView) SetLanguage(msgs *i18n.Strings) {
	r.msgs = msgs
	r.setTitle()
}

// setTitle shows the title that goes with the state: the ordinary one, or
// the watch mode's.
func (r *ResultView) setTitle() {
	if r.watching {
		r.view.SetTitle(fmt.Sprintf(r.msgs.ResultWatchTitleFmt, r.watchSeconds, r.watchAt.Format("15:04:05")))
		return
	}
	if r.diffing {
		r.view.SetTitle(fmt.Sprintf(r.msgs.ResultDiffTitleFmt, r.diffAt.Format("15:04:05")))
		return
	}
	r.view.SetTitle(r.msgs.ResultTitle)
}

// setDiff shows in the title that the result is a comparison with the run
// made at at. The watch mode's title wins if both are set.
func (r *ResultView) setDiff(at time.Time) {
	r.diffing, r.diffAt = true, at
	r.setTitle()
}

// clearDiff gives the title its ordinary form back.
func (r *ResultView) clearDiff() {
	r.diffing = false
	r.setTitle()
}

// setWatch shows in the title that the request is run again every seconds
// seconds, and when it last was.
func (r *ResultView) setWatch(seconds int, at time.Time) {
	r.watching, r.watchSeconds, r.watchAt = true, seconds, at
	r.setTitle()
}

// clearWatch gives the title its ordinary form back.
func (r *ResultView) clearWatch() {
	r.watching = false
	r.setTitle()
}

// PlainText returns the currently displayed content, without color tags —
// used for export (Ctrl+S) and clipboard copy (F2).
func (r *ResultView) PlainText() string {
	return r.plain
}

// Clear empties the panel (initial state before any execution).
func (r *ResultView) Clear() {
	r.plain = ""
	r.displayedText = ""
	r.isJSON = false
	r.searchLines, r.displayedLines = nil, nil
	r.view.Clear()
	r.view.ScrollToBeginning()
}

// reminderLines returns the "# METHOD path" comment line — a reminder of
// which request produced this result — followed by one "# Header: value"
// line per response header, sorted by name for determinism (SPEC.md §7
// backlog #2). headers may be nil (ShowError: a transport-level failure
// never got a response to have headers from). Header names/casing are
// whatever Go's http.Header canonicalized them to (e.g. "Warning", not
// "warning").
func reminderLines(method, path string, headers http.Header) []string {
	lines := []string{"# " + method + " " + path}

	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, v := range headers[name] {
			lines = append(lines, "# "+name+": "+v)
		}
	}
	return lines
}

// requestReminder joins reminderLines' lines into the plain-text block
// prepended to the result panel — no JSON body included, no color tags:
// this is what ends up in plain (not just displayedText), so it also
// carries over to exports (Ctrl+S) and clipboard copy (F2), per the
// original request-reminder feature request.
func requestReminder(method, path string, headers http.Header) string {
	return strings.Join(reminderLines(method, path, headers), "\n") + "\n"
}

// colorizeReminder is requestReminder's colorized counterpart, for
// displayedText: kept out of the JSON-colorizing pass (a digit in path,
// e.g. "_search?size=10", would otherwise be mistaken for a JSON number
// token), gray like the "#" comment convention already used for editor
// lines (SPEC.md §3.2) — except a "Warning" header (RFC 7234; Elasticsearch
// sets it to flag a deprecated API in use) shown in yellow instead, so a
// deprecation notice doesn't blend into the rest of the metadata.
func colorizeReminder(method, path string, headers http.Header) string {
	var b strings.Builder
	for _, line := range reminderLines(method, path, headers) {
		color := "gray"
		if strings.HasPrefix(line, "# Warning:") {
			color = "yellow"
		}
		b.WriteString("[" + color + "]" + tview.Escape(line) + "[white]\n")
	}
	return b.String()
}

// Show displays the response body body: pretty-printed and colorized JSON
// if valid, plain text (fixed-width) otherwise. method, path and headers
// identify the request/response that produced it (see reminderLines).
func (r *ResultView) Show(method, path string, headers http.Header, body []byte) {
	r.display(renderResult(method, path, headers, body))
}

// renderResult prepares a response for display (see Show). Touches no
// widget: safe to call from any goroutine.
func renderResult(method, path string, headers http.Header, body []byte) renderedResult {
	header := requestReminder(method, path, headers)
	coloredHeader := colorizeReminder(method, path, headers)
	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err == nil {
		return renderedResult{plain: header + buf.String(), displayed: coloredHeader + colorizeJSON(buf.String()), isJSON: true, header: coloredHeader, headerLen: len(header)}
	}
	return renderedResult{plain: header + string(body), displayed: coloredHeader + tview.Escape(string(body)), header: coloredHeader, headerLen: len(header)}
}

// display shows a prepared result, from the top.
func (r *ResultView) display(res renderedResult) {
	if r.diffing {
		r.clearDiff()
	}
	r.plain, r.displayedText, r.isJSON = res.plain, res.displayed, res.isJSON
	r.searchLines, r.displayedLines = nil, nil
	r.view.SetText(r.displayedText)
	r.view.ScrollToBeginning()
}

// refresh shows a prepared result like display, but leaves the scrolling
// where it is, for the watch mode's reruns: a panel jumped to the end
// (End) stays at that row rather than following the end of a longer result.
func (r *ResultView) refresh(res renderedResult) {
	r.plain, r.displayedText, r.isJSON = res.plain, res.displayed, res.isJSON
	r.searchLines, r.displayedLines = nil, nil
	row, column := r.view.GetScrollOffset()
	r.view.SetText(r.displayedText)
	r.view.ScrollTo(row, column)
}

// ShowError displays an error message in red. method and path identify the
// request that produced it (see reminderLines) — no headers: a
// transport-level failure never got a response to have any.
func (r *ResultView) ShowError(method, path, message string) {
	r.display(renderedResult{
		plain:     requestReminder(method, path, nil) + message,
		displayed: colorizeReminder(method, path, nil) + "[red]" + tview.Escape(message) + "[white]",
	})
}

// Export writes the currently displayed result to a timestamped file in
// directory dir (created if needed), as .json if it's valid JSON, .txt
// otherwise. Returns the path of the created file. See SPEC.md §3.3 and §9.1.
func (r *ResultView) Export(dir string) (string, error) {
	if r.plain == "" {
		return "", errors.New(r.msgs.ErrNothingToExport)
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	ext := ".txt"
	if r.isJSON {
		ext = ".json"
	}
	// Reserve the name atomically: rapid exports and separate sessions must
	// never overwrite an earlier result in this directory.
	file, err := os.CreateTemp(dir, time.Now().Format("20060102-150405")+"-*"+ext)
	if err != nil {
		return "", err
	}
	_, writeErr := file.WriteString(r.plain)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

// HighlightLine scrolls the panel to the given (0-indexed) line, used by
// search (Ctrl+F). Goes through tview's region mechanism (anchored to
// content) rather than TextView.ScrollTo(line, ...), whose line number
// becomes a display line — not a logical one — as soon as automatic word
// wrap is active (SPEC.md §3.1): a plain ScrollTo would target the wrong
// spot as soon as a preceding line had wrapped across several display lines.
func (r *ResultView) HighlightLine(line int) {
	if r.displayedLines == nil {
		r.displayedLines = strings.Split(r.displayedText, "\n")
	}
	lines := r.displayedLines
	if line < 0 || line >= len(lines) {
		return
	}

	// JSON tokens never contain "\n" (colorizeJSON only reformats tokens,
	// never inserts/removes a line break), so displayedText has exactly the
	// same line split as plain: wrapping the targeted line in a region is safe.
	tagged := make([]string, len(lines))
	copy(tagged, lines)
	tagged[line] = `["` + searchRegionID + `"]` + tagged[line] + `[""]`

	r.view.SetText(strings.Join(tagged, "\n"))
	r.view.Highlight(searchRegionID)
	r.view.ScrollToHighlight()
}

// FindNext looks for the next (case-insensitive) occurrence of query in the
// displayed plain text, starting from line afterLine (exclusive). Returns
// the line number of the next match, wrapping back to the start.
func (r *ResultView) FindNext(query string, afterLine int) (int, bool) {
	if query == "" || r.plain == "" {
		return 0, false
	}
	if r.searchLines == nil {
		r.searchLines = strings.Split(strings.ToLower(r.plain), "\n")
	}
	lines := r.searchLines
	lowerQuery := strings.ToLower(query)
	// afterLine is the caller's memory of the previous match: it may come
	// from a longer result than the one displayed now.
	if afterLine >= len(lines) {
		afterLine = len(lines) - 1
	}

	search := func(from, to int) (int, bool) {
		for i := from; i < to; i++ {
			if strings.Contains(lines[i], lowerQuery) {
				return i, true
			}
		}
		return 0, false
	}

	if line, ok := search(afterLine+1, len(lines)); ok {
		return line, true
	}
	return search(0, afterLine+1)
}

var jsonTokenRe = regexp.MustCompile(`"(?:\\.|[^"\\])*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null|[{}\[\],:]`)

// colorizeJSON colorizes an already-indented (json.Indent) JSON text with
// tview color tags. Any manual tag construction is only safe if literal "["
// characters in the content are escaped (tview convention).
func colorizeJSON(text string) string {
	var b strings.Builder
	colorizeJSONMarked(&b, text, nil)
	return b.String()
}

// colorizeJSONMarked is colorizeJSON writing to b, with the parts of text
// that marks cover in reverse video — each keeping its color.
func colorizeJSONMarked(b *strings.Builder, text string, marks []mark) {
	last := 0
	for _, loc := range jsonTokenRe.FindAllStringIndex(text, -1) {
		start, end := loc[0], loc[1]
		writeMarked(b, text[last:start], last, marks)
		tok := text[start:end]

		color := ""
		switch {
		case strings.HasPrefix(tok, `"`):
			color = "green"
			if isKeyToken(text, end) {
				color = "aqua"
			}
		case len(tok) == 1 && strings.ContainsRune("{}[],:", rune(tok[0])):
		case tok == "true" || tok == "false":
			color = "fuchsia"
		case tok == "null":
			color = "gray"
		default: // number
			color = "yellow"
		}
		if color != "" {
			b.WriteString("[" + color + "]")
		}
		writeMarked(b, tok, start, marks)
		if color != "" {
			b.WriteString("[white]")
		}
		last = end
	}
	writeMarked(b, text[last:], last, marks)
}

// isKeyToken reports whether the string ending at pos is followed (after
// any whitespace) by a ':', in which case it's a JSON key.
func isKeyToken(text string, pos int) bool {
	for pos < len(text) {
		r := rune(text[pos])
		if unicode.IsSpace(r) {
			pos++
			continue
		}
		return text[pos] == ':'
	}
	return false
}
