package ui

import (
	"slices"
	"strings"
)

// What the watch mode (SPEC.md §3.3) highlights: the differences between two
// successive answers to one request. Pure functions, safe to call from any
// goroutine.

// mark is a part of a response's body to highlight, as byte offsets. It never
// spans a line break.
type mark struct {
	start, end int
}

// comparison is what differs between two bodies.
type comparison struct {
	// marks are the parts of the new body that differ, in order, without
	// overlap.
	marks []mark
	// changed counts the values that differ and the new lines; gone counts
	// the values and lines of the previous body the new one doesn't have.
	changed, gone int
}

// catKeyColumns lists, per _cat command, the header names whose values
// identify a line. A command listed with no column has a single line.
var catKeyColumns = map[string][]string{
	"shards":        {"index", "shard", "prirep"},
	"indices":       {"index"},
	"allocation":    {"node"},
	"nodes":         {"name"},
	"recovery":      {"index", "shard", "target_node"},
	"thread_pool":   {"node_name", "name"},
	"aliases":       {"alias", "index"},
	"segments":      {"index", "shard", "prirep", "segment", "ip"},
	"tasks":         {"task_id"},
	"plugins":       {"name", "component"},
	"nodeattrs":     {"node", "attr"},
	"fielddata":     {"node", "field"},
	"pending_tasks": {"insertOrder"},
	"snapshots":     {"id"},
	"repositories":  {"id"},
	"templates":     {"name"},
	"count":         nil,
	"health":        nil,
	"master":        nil,
}

// catCommand extracts the _cat command and the verbose flag (?v) from a
// request path, parameters included, with or without a leading "/".
func catCommand(path string) (keys []string, known, verbose bool) {
	p, query, _ := strings.Cut(strings.TrimPrefix(path, "/"), "?")
	for _, param := range strings.Split(query, "&") {
		name, value, _ := strings.Cut(param, "=")
		if name == "v" && value != "false" {
			verbose = true
		}
	}
	parts := strings.Split(p, "/")
	if len(parts) >= 2 && parts[0] == "_cat" {
		keys, known = catKeyColumns[parts[1]]
	}
	return keys, known, verbose
}

// wLine is a non-blank line of a body, without its line break.
type wLine struct {
	text  string
	start int // byte offset in the body
}

// wCell is a value of a line; start and end are byte offsets in the body.
type wCell struct {
	text       string
	start, end int
}

// wRow is a line cut into cells. start and end delimit the line without its
// edge spaces.
type wRow struct {
	cells      []wCell
	start, end int
}

func splitLines(body string) []wLine {
	var lines []wLine
	for pos := 0; pos < len(body); {
		end := strings.IndexByte(body[pos:], '\n')
		if end < 0 {
			end = len(body)
		} else {
			end += pos
		}
		text := strings.TrimSuffix(body[pos:end], "\r")
		if strings.TrimSpace(text) != "" {
			lines = append(lines, wLine{text, pos})
		}
		pos = end + 1
	}
	return lines
}

// isHeader tells whether a body's first line names the columns: it holds every
// column that identifies a line or, for a command without any, ?v was asked.
func isHeader(line string, keys []string, verbose bool) bool {
	if len(keys) == 0 {
		return verbose
	}
	fields := strings.Fields(line)
	for _, key := range keys {
		if !slices.Contains(fields, key) {
			return false
		}
	}
	return true
}

func isBlank(b byte) bool { return b == ' ' || b == '\t' }

// trimSpan returns the bounds of s without its edge spaces.
func trimSpan(s string) (lo, hi int) {
	hi = len(s)
	for lo < hi && isBlank(s[lo]) {
		lo++
	}
	for hi > lo && isBlank(s[hi-1]) {
		hi--
	}
	return lo, hi
}

// wBody is a body whose columns are known. Columns are the runs of rune
// positions where at least one line is not blank. With a header, a run that
// holds no header name joins the column on its left (a value with spaces).
type wBody struct {
	lines  []wLine // data lines, the header excluded
	offs   [][]int // per line: byte offset of each rune, then the length
	starts []int   // first rune of each column
	names  []string
	header bool
}

func runeOffsets(s string) []int {
	offs := make([]int, 0, len(s)+1)
	for i := range s {
		offs = append(offs, i)
	}
	return append(offs, len(s))
}

func buildBody(lines []wLine, header bool) *wBody {
	b := &wBody{header: header && len(lines) > 0}
	all := lines
	if b.header {
		b.lines = lines[1:]
	} else {
		b.lines = lines
	}
	offsAll := make([][]int, len(all))
	width := 0
	for i, l := range all {
		offsAll[i] = runeOffsets(l.text)
		width = max(width, len(offsAll[i])-1)
	}
	occupied := make([]bool, width)
	for i, l := range all {
		for k, o := range offsAll[i][:len(offsAll[i])-1] {
			if !isBlank(l.text[o]) {
				occupied[k] = true
			}
		}
	}
	// The header is line 0 of all when there is one.
	var hdr string
	var hoffs []int
	if b.header {
		hdr, hoffs = all[0].text, offsAll[0]
		offsAll = offsAll[1:]
	}
	b.offs = offsAll
	for a := 0; a < width; {
		if !occupied[a] {
			a++
			continue
		}
		e := a
		for e < width && occupied[e] {
			e++
		}
		if !b.header {
			b.starts = append(b.starts, a)
		} else {
			name := ""
			for p := a; p < e && p < len(hoffs)-1; p++ {
				if isBlank(hdr[hoffs[p]]) {
					continue
				}
				q := p
				for q < e && q < len(hoffs)-1 && !isBlank(hdr[hoffs[q]]) {
					q++
				}
				name = hdr[hoffs[p]:hoffs[q]]
				break
			}
			if name != "" || len(b.starts) == 0 {
				b.starts = append(b.starts, a)
				b.names = append(b.names, name)
			}
		}
		a = e
	}
	return b
}

// rows cuts every data line into cells: by column, or by word with words.
func (b *wBody) rows(words bool) []wRow {
	rows := make([]wRow, len(b.lines))
	for i, l := range b.lines {
		lo, hi := trimSpan(l.text)
		row := wRow{start: l.start + lo, end: l.start + hi}
		if words {
			for p := lo; p < hi; {
				if isBlank(l.text[p]) {
					p++
					continue
				}
				q := p
				for q < hi && !isBlank(l.text[q]) {
					q++
				}
				row.cells = append(row.cells, wCell{l.text[p:q], l.start + p, l.start + q})
				p = q
			}
		} else {
			offs := b.offs[i]
			runes := len(offs) - 1
			for c, s := range b.starts {
				e := runes
				if c+1 < len(b.starts) {
					e = min(b.starts[c+1], runes)
				}
				if s >= e {
					at := l.start + len(l.text)
					row.cells = append(row.cells, wCell{"", at, at})
					continue
				}
				seg := l.text[offs[s]:offs[e]]
				clo, chi := trimSpan(seg)
				at := l.start + offs[s]
				row.cells = append(row.cells, wCell{seg[clo:chi], at + clo, at + chi})
			}
		}
		rows[i] = row
	}
	return rows
}

func rowID(r wRow) string {
	texts := make([]string, len(r.cells))
	for i, c := range r.cells {
		texts[i] = c.text
	}
	return strings.Join(texts, "\x00")
}

func rowKey(r wRow, idx []int) string {
	var sb strings.Builder
	for _, i := range idx {
		if i >= 0 && i < len(r.cells) {
			sb.WriteString(r.cells[i].text)
		}
		sb.WriteByte(0)
	}
	return sb.String()
}

func uniqueKeys(rows []wRow, idx []int) bool {
	seen := make(map[string]struct{}, len(rows))
	for _, r := range rows {
		k := rowKey(r, idx)
		if _, dup := seen[k]; dup {
			return false
		}
		seen[k] = struct{}{}
	}
	return true
}

// What compareText pairs a line with, when it isn't a previous line to compare
// it to: none, or one that is the same.
const (
	noLine   = -1
	sameLine = -2
)

// pairByKey pairs the lines still without a pair whose key columns, pk in
// prev and nk in next, hold the same values: in order when several do.
func pairByKey(prev, next []wRow, pk, nk []int, pair []int, pUsed []bool) {
	queues := make(map[string][]int, len(prev))
	for i, r := range prev {
		if !pUsed[i] {
			k := rowKey(r, pk)
			queues[k] = append(queues[k], i)
		}
	}
	for j, r := range next {
		if pair[j] != noLine {
			continue
		}
		k := rowKey(r, nk)
		if q := queues[k]; len(q) > 0 {
			pair[j], pUsed[q[0]] = q[0], true
			queues[k] = q[1:]
		}
	}
}

// compareText compares two answers of a text endpoint (the _cat commands
// above all). path is the request path, parameters included; it only serves
// to find the _cat command, hence the columns that identify a line. Lines
// are paired by those columns, then their cells compared; a line identical
// to a previous one, wherever it was, has not changed. The offsets of the
// marks are bytes of next, edge spaces excluded.
func compareText(path, previous, next string) comparison {
	keys, known, verbose := catCommand(path)
	pl, nl := splitLines(previous), splitLines(next)
	pHead := len(pl) > 0 && isHeader(pl[0].text, keys, verbose)
	nHead := len(nl) > 0 && isHeader(nl[0].text, keys, verbose)
	header := (pHead || len(pl) == 0) && (nHead || len(nl) == 0) && (pHead || nHead)
	pb, nb := buildBody(pl, header), buildBody(nl, header)
	words := !header && len(pb.lines) > 0 && len(nb.lines) > 0 && len(pb.starts) != len(nb.starts)
	pr, nr := pb.rows(words), nb.rows(words)

	var c comparison
	pUsed := make([]bool, len(pr))
	// pair gives, for each line of next, the previous line it is compared to.
	pair := make([]int, len(nr))
	for j := range pair {
		pair[j] = noLine
	}

	// A line identical to a previous one has not changed.
	if slices.Equal(pb.names, nb.names) {
		ids := make(map[string][]int, len(pr))
		for i, r := range pr {
			id := rowID(r)
			ids[id] = append(ids[id], i)
		}
		for j, r := range nr {
			id := rowID(r)
			if q := ids[id]; len(q) > 0 {
				pUsed[q[0]], pair[j] = true, sameLine
				ids[id] = q[1:]
			}
		}
	}

	// Columns that identify a line, in previous and in next.
	var pk, nk []int
	switch {
	case header && len(keys) > 0:
		for _, k := range keys {
			pk = append(pk, slices.Index(pb.names, k))
			nk = append(nk, slices.Index(nb.names, k))
		}
		// The replicas of a shard share that key: those that stayed on their
		// node are paired first.
		if node := slices.Index(nb.names, "node"); node >= 0 {
			pairByKey(pr, nr, append(slices.Clone(pk), slices.Index(pb.names, "node")), append(slices.Clone(nk), node), pair, pUsed)
		}
	case known && len(keys) == 0, len(pr) <= 1 && len(nr) <= 1:
		// One line on each side: the same one.
	default:
		cols := len(nb.starts)
		if words {
			cols = 0
			for _, r := range nr {
				cols = max(cols, len(r.cells))
			}
		}
		for k := 1; k <= cols; k++ {
			pk, nk = pk[:0], nk[:0]
			for i := 0; i < k; i++ {
				nk = append(nk, i)
				if header {
					pk = append(pk, slices.Index(pb.names, nb.names[i]))
				} else {
					pk = append(pk, i)
				}
			}
			if uniqueKeys(pr, pk) && uniqueKeys(nr, nk) {
				break
			}
		}
	}

	pairByKey(pr, nr, pk, nk, pair, pUsed)

	for j, r := range nr {
		switch i := pair[j]; i {
		case sameLine:
		case noLine:
			c.changed++
			c.marks = append(c.marks, mark{r.start, r.end})
		default:
			compareCells(&c, pr[i], r, pb.names, nb.names, header)
		}
	}
	for _, used := range pUsed {
		if !used {
			c.gone++
		}
	}
	return c
}

// compareCells adds to c the differences between two lines with the same
// key: cells by column name with a header, by rank otherwise.
func compareCells(c *comparison, prev, next wRow, pNames, nNames []string, header bool) {
	matched := make([]bool, len(prev.cells))
	for j, cell := range next.cells {
		i := j
		if header {
			i = slices.Index(pNames, nNames[j])
		}
		old := ""
		if i >= 0 && i < len(prev.cells) {
			old = prev.cells[i].text
			matched[i] = true
		}
		switch {
		case cell.text == old:
		case cell.text == "":
			c.gone++
		default:
			c.changed++
			c.marks = append(c.marks, mark{cell.start, cell.end})
		}
	}
	for i, cell := range prev.cells {
		if !matched[i] && cell.text != "" {
			c.gone++
		}
	}
}
