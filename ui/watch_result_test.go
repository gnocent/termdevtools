package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/i18n"
)

// marksOf marks each of parts, first occurrence in the body of res.
func marksOf(t *testing.T, res renderedResult, parts ...string) []mark {
	t.Helper()
	var marks []mark
	from := 0
	for _, part := range parts {
		i := strings.Index(res.body()[from:], part)
		if i < 0 {
			t.Fatalf("%q not in the body %q", part, res.body())
		}
		marks = append(marks, mark{from + i, from + i + len(part)})
		from += i + len(part)
	}
	return marks
}

// resultRows is what the result panel shows, row by row, as cells.
func resultRows(app *App, screen tcell.SimulationScreen) [][]tcell.SimCell {
	var x, y, width, height int
	onUI(app, func() { x, y, width, height = app.result.view.GetInnerRect() })
	cells, screenWidth, _ := screenContents(screen)
	rows := make([][]tcell.SimCell, height)
	for row := range rows {
		rows[row] = cells[(y+row)*screenWidth+x : (y+row)*screenWidth+x+width]
	}
	return rows
}

func rowText(cells []tcell.SimCell) string {
	var b strings.Builder
	for _, c := range cells {
		b.WriteString(string(c.Runes))
	}
	return b.String()
}

// reversed gives the text shown in reverse video, one string per run, and
// the foreground colors of the cells.
func reversed(cells []tcell.SimCell) (runs []string, colors []tcell.Color) {
	in := false
	for _, c := range cells {
		fg, _, attr := c.Style.Decompose()
		if attr&tcell.AttrReverse == 0 {
			in = false
			continue
		}
		if !in {
			runs = append(runs, "")
			in = true
		}
		runs[len(runs)-1] += string(c.Runes)
		colors = append(colors, fg)
	}
	return runs, colors
}

func rowWith(t *testing.T, rows [][]tcell.SimCell, text string) []tcell.SimCell {
	t.Helper()
	for _, row := range rows {
		if strings.Contains(rowText(row), text) {
			return row
		}
	}
	t.Fatalf("no row with %q", text)
	return nil
}

func TestWatchResultMarksJSON(t *testing.T) {
	app, screen := newTestApp(t)
	res := renderResult("GET", "_cat/x", nil, []byte(`{"list":[1,22],"name":"ab"}`))
	marks := marksOf(t, res, "[", "22", `"ab"`)
	onUI(app, func() { app.result.refresh(res.highlighted(marks)) })
	waitForDraw(t, screen)

	row := rowWith(t, resultRows(app, screen), `"list"`)
	if got := rowText(row); !strings.Contains(got, `"list": [`) {
		t.Errorf("brackets must show as they are, got %q", got)
	}
	runs, _ := reversed(row)
	if len(runs) != 1 || runs[0] != "[" {
		t.Errorf("expected [ in reverse video, got %q", runs)
	}
	// The colors the values have without a mark.
	colorOf := func(rows [][]tcell.SimCell, text string) tcell.Color {
		row := rowWith(t, rows, text)
		fg, _, _ := row[strings.Index(rowText(row), text)].Style.Decompose()
		return fg
	}
	rows := resultRows(app, screen)
	number, str := colorOf(rows, "22"), colorOf(rows, `"ab"`)
	if reversedRuns, _ := reversed(rowWith(t, rows, "22")); len(reversedRuns) != 1 || reversedRuns[0] != "22" {
		t.Errorf("expected 22 in reverse video, got %q", reversedRuns)
	}
	onUI(app, func() { app.result.refresh(res) })
	waitForDraw(t, screen)
	plain := resultRows(app, screen)
	if number != colorOf(plain, "22") || str != colorOf(plain, `"ab"`) {
		t.Errorf("values must keep their color under a mark")
	}
	if number == str {
		t.Errorf("the test needs two different colors")
	}
}

func TestWatchResultMarksText(t *testing.T) {
	app, screen := newTestApp(t)
	// A mark inside a tag-like text, one ending on a "[", one beginning
	// after the "]" it would close.
	res := renderResult("GET", "_cat/x", nil, []byte("a [red] b [x] c [a] d ["))
	marks := marksOf(t, res, "red", "[", "x", "a", "[")
	onUI(app, func() { app.result.refresh(res.highlighted(marks)) })
	waitForDraw(t, screen)

	row := rowWith(t, resultRows(app, screen), "a [red]")
	if got := strings.TrimSpace(rowText(row)); got != "a [red] b [x] c [a] d [" {
		t.Errorf("text must show as it is, got %q", got)
	}
	runs, _ := reversed(row)
	if want := []string{"red", "[x", "a", "["}; strings.Join(runs, "|") != strings.Join(want, "|") {
		t.Errorf("expected %q in reverse video, got %q", want, runs)
	}
}

func TestWatchResultNoMarkChangesNothing(t *testing.T) {
	for _, body := range []string{`{"a":[1,"x[red]"]}`, "text [red] [a"} {
		res := renderResult("GET", "p", nil, []byte(body))
		if got := res.highlighted(nil); got != res {
			t.Errorf("expected the same result without marks for %q", body)
		}
		marked := res.highlighted([]mark{{0, 1}})
		if marked.plain != res.plain || marked.isJSON != res.isJSON {
			t.Errorf("highlighted must leave plain and the kind alone")
		}
	}
}

func TestWatchResultPlainTextAndExportHaveNoMark(t *testing.T) {
	r := NewResultView(i18n.For(i18n.EN))
	res := renderResult("GET", "p", nil, []byte(`{"a":1}`))
	r.refresh(res.highlighted(marksOf(t, res, "1")))
	if got, want := r.PlainText(), "# GET p\n{\n  \"a\": 1\n}"; got != want {
		t.Errorf("PlainText = %q, want %q", got, want)
	}
	path, err := r.Export(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, ".json") {
		t.Errorf("expected a .json export, got %s", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data := string(raw)
	if strings.Contains(data, "::") || data != r.PlainText() {
		t.Errorf("export must be the plain text, got %q", data)
	}
}

func TestWatchResultKeepsScrolling(t *testing.T) {
	app, screen := newTestApp(t)
	show := func(text string) renderedResult {
		return renderResult("GET", "p", nil, []byte(text))
	}
	onUI(app, func() { app.result.display(show(numberedLines(200))) })
	waitForDraw(t, screen)
	offset := func() int {
		return uiValue(app, func() int { row, _ := app.result.view.GetScrollOffset(); return row })
	}
	onUI(app, func() { app.result.view.ScrollTo(40, 0) })
	waitForDraw(t, screen)

	onUI(app, func() { app.result.refresh(show(numberedLines(200))) })
	waitForDraw(t, screen)
	if got := offset(); got != 40 {
		t.Errorf("expected row 40 after refresh, got %d", got)
	}
	if got := rowText(resultRows(app, screen)[0]); !strings.Contains(got, "line 40") {
		t.Errorf("expected line 40 at the top, got %q", got)
	}

	// Jumped to the end: stays on the row, even for a longer result.
	onUI(app, app.focusResultPanel)
	screen.InjectKey(tcell.KeyEnd, 0, tcell.ModNone)
	waitForDraw(t, screen)
	end := offset()
	onUI(app, func() { app.result.refresh(show(numberedLines(250))) })
	waitForDraw(t, screen)
	if got := offset(); got != end || end == 40 {
		t.Errorf("expected row %d kept after refresh at the end, got %d", end, got)
	}
}

func TestWatchResultShorterThanTheScrolling(t *testing.T) {
	app, screen := newTestApp(t)
	onUI(app, func() { app.result.display(renderResult("GET", "p", nil, []byte(numberedLines(200)))) })
	waitForDraw(t, screen)
	onUI(app, func() { app.result.view.ScrollTo(100, 0) })
	waitForDraw(t, screen)

	onUI(app, func() { app.result.refresh(renderResult("GET", "p", nil, []byte("short"))) })
	waitForDraw(t, screen)
	if got := rowText(resultRows(app, screen)[1]); !strings.Contains(got, "short") {
		t.Errorf("expected the short result in view, got %q", got)
	}
}

func TestWatchResultTitle(t *testing.T) {
	r := NewResultView(i18n.For(i18n.FR))
	at := time.Date(2026, 12, 16, 14, 2, 26, 0, time.Local)
	r.setWatch(5, at)
	if got, want := r.view.GetTitle(), " Résultat — suivi 5 s — 14:02:26 "; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	r.SetLanguage(i18n.For(i18n.EN))
	if got, want := r.view.GetTitle(), " Result — watch 5 s — 14:02:26 "; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	r.clearWatch()
	if got, want := r.view.GetTitle(), " Result "; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	r.SetLanguage(i18n.For(i18n.FR))
	if got, want := r.view.GetTitle(), " Résultat "; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
}

func TestWatchResultSearchAfterRefresh(t *testing.T) {
	r := NewResultView(i18n.For(i18n.EN))
	r.Show("GET", "p", nil, []byte("one\ntwo"))
	if _, found := r.FindNext("two", -1); !found {
		t.Fatal("expected a match before the refresh")
	}
	r.refresh(renderResult("GET", "p", nil, []byte("one\nthree\nfour")))
	if line, found := r.FindNext("four", -1); !found || line != 3 {
		t.Errorf("expected the new line 3, got %d, %v", line, found)
	}
	if _, found := r.FindNext("two", -1); found {
		t.Error("the previous result must not be searched any more")
	}
	r.HighlightLine(2)
}
