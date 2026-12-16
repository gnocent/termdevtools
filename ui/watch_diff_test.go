package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// catText lays rows out like a _cat answer: cells padded to their column's
// width, one space between columns.
func catText(rows ...[]string) string {
	widths := map[int]int{}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], utf8.RuneCountInString(c))
		}
	}
	var sb strings.Builder
	for _, r := range rows {
		for i, c := range r {
			sb.WriteString(c)
			if i < len(r)-1 {
				sb.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)+1))
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// covered returns the text of next each mark covers (inner spaces
// collapsed), checking the marks are
// ordered, disjoint, on one line and without edge spaces.
func covered(t *testing.T, next string, c comparison) []string {
	t.Helper()
	var out []string
	last := 0
	for _, m := range c.marks {
		if m.start < last || m.end <= m.start || m.end > len(next) {
			t.Fatalf("bad mark %v after %d", m, last)
		}
		text := next[m.start:m.end]
		if strings.ContainsAny(text, "\n") || text != strings.TrimSpace(text) {
			t.Fatalf("mark %q spans a line break or has edge spaces", text)
		}
		out = append(out, strings.Join(strings.Fields(text), " "))
		last = m.end
	}
	return out
}

func checkDiff(t *testing.T, path, prev, next string, wantMarks []string, changed, gone int) {
	t.Helper()
	c := compareText(path, prev, next)
	got := covered(t, next, c)
	if !reflect.DeepEqual(got, wantMarks) || c.changed != changed || c.gone != gone {
		t.Errorf("marks %q changed %d gone %d, want %q changed %d gone %d",
			got, c.changed, c.gone, wantMarks, changed, gone)
	}
}

var shardsHeader = []string{"index", "shard", "prirep", "state", "docs", "node"}

func TestWatchDiffCell_row_swap_appear_disappear(t *testing.T) {
	prev := catText(shardsHeader,
		[]string{"a", "0", "p", "STARTED", "10", "n1"},
		[]string{"a", "0", "r", "STARTED", "10", "n2"},
		[]string{"b", "0", "p", "STARTED", "5", "n1"},
		[]string{"c", "0", "p", "STARTED", "7", "n3"})
	next := catText(shardsHeader,
		[]string{"b", "0", "p", "STARTED", "5", "n1"},
		[]string{"a", "0", "p", "STARTED", "11", "n1"},
		[]string{"a", "0", "r", "STARTED", "10", "n2"},
		[]string{"d", "0", "p", "STARTED", "1", "n1"})
	checkDiff(t, "_cat/shards?v", prev, next, []string{"11", "d 0 p STARTED 1 n1"}, 2, 1)
}

func TestWatchDiffReplicaInitialized(t *testing.T) {
	prev := catText(shardsHeader,
		[]string{"a", "0", "p", "STARTED", "10", "n1"},
		[]string{"a", "0", "r", "INITIALIZING", "0", "n2"},
		[]string{"a", "0", "r", "INITIALIZING", "0", "n3"})
	next := catText(shardsHeader,
		[]string{"a", "0", "p", "STARTED", "10", "n1"},
		[]string{"a", "0", "r", "INITIALIZING", "0", "n3"},
		[]string{"a", "0", "r", "STARTED", "10", "n2"})
	checkDiff(t, "/_cat/shards/a?v&s=index", prev, next, []string{"STARTED", "10"}, 2, 0)
}

// TestWatchDiffReplicasKeepTheirNode checks that, of two replicas of a shard
// whose lines both changed, the one that stayed on its node is compared to
// itself.
func TestWatchDiffReplicasKeepTheirNode(t *testing.T) {
	prev := catText(shardsHeader,
		[]string{"a", "0", "r", "STARTED", "10", "n2"},
		[]string{"a", "0", "r", "STARTED", "10", "n3"})
	next := catText(shardsHeader,
		[]string{"a", "0", "r", "STARTED", "12", "n4"},
		[]string{"a", "0", "r", "STARTED", "12", "n2"})
	checkDiff(t, "_cat/shards?v", prev, next, []string{"12", "n4", "12"}, 3, 0)
}

func TestWatchDiffRelocation(t *testing.T) {
	prev := catText(shardsHeader,
		[]string{"a", "0", "p", "STARTED", "10", "es-data-1"},
		[]string{"b", "0", "p", "STARTED", "10", "es-data-2"})
	next := catText(shardsHeader,
		[]string{"a", "0", "p", "RELOCATING", "10", "es-data-1 -> 10.0.0.3 xYz es-data-3"},
		[]string{"b", "0", "p", "STARTED", "10", "es-data-2"})
	checkDiff(t, "_cat/shards?v", prev, next,
		[]string{"RELOCATING", "es-data-1 -> 10.0.0.3 xYz es-data-3"}, 2, 0)
}

func TestWatchDiffIndicesHealth(t *testing.T) {
	h := []string{"health", "status", "index", "pri", "docs.count"}
	prev := catText(h, []string{"green", "open", "a", "1", "10"}, []string{"green", "open", "b", "1", "20"})
	next := catText(h, []string{"yellow", "open", "a", "1", "10"}, []string{"green", "open", "b", "1", "20"})
	checkDiff(t, "_cat/indices?v", prev, next, []string{"yellow"}, 1, 0)
}

func TestWatchDiffAllocationSwap(t *testing.T) {
	h := []string{"shards", "disk.used", "node"}
	prev := catText(h, []string{"3", "1gb", "n1"}, []string{"5", "2gb", "n2"})
	next := catText(h, []string{"5", "1gb", "n1"}, []string{"3", "2gb", "n2"})
	checkDiff(t, "_cat/allocation?v", prev, next, []string{"5", "3"}, 2, 0)
}

func TestWatchDiffSingleLine(t *testing.T) {
	checkDiff(t, "_cat/count", "1700000000 12:00:00 42\n", "1700000001 12:00:01 43\n",
		[]string{"1700000001", "12:00:01", "43"}, 3, 0)
	checkDiff(t, "_cat/count?v",
		catText([]string{"epoch", "timestamp", "count"}, []string{"1700000000", "12:00:00", "42"}),
		catText([]string{"epoch", "timestamp", "count"}, []string{"1700000000", "12:00:00", "43"}),
		[]string{"43"}, 1, 0)
}

// TestWatchDiffSingleLineReplaced checks that the only line giving way to
// another one is a new line, not the same one with another name.
func TestWatchDiffSingleLineReplaced(t *testing.T) {
	h := []string{"index", "docs"}
	checkDiff(t, "_cat/indices?v", catText(h, []string{"a", "1"}), catText(h, []string{"b", "1"}), []string{"b 1"}, 1, 1)
}

func TestWatchDiffEmptyAndFilled(t *testing.T) {
	filled := catText([]string{"index", "docs"}, []string{"a", "1"}, []string{"b", "2"})
	checkDiff(t, "_cat/indices?v", "", filled, []string{"a 1", "b 2"}, 2, 0)
	checkDiff(t, "_cat/indices?v", filled, "", nil, 0, 2)
	checkDiff(t, "_cat/indices?v", "", "", nil, 0, 0)
}

func TestWatchDiffWithoutHeader(t *testing.T) {
	prev := catText(
		[]string{"a", "0", "p", "STARTED", "10", "n1"},
		[]string{"a", "0", "r", "STARTED", "10", "n2"})
	next := catText(
		[]string{"a", "0", "r", "STARTED", "12", "n2"},
		[]string{"a", "0", "p", "STARTED", "10", "n1"})
	checkDiff(t, "_cat/shards", prev, next, []string{"12"}, 1, 0)
	// Different numbers of columns: words, by rank.
	checkDiff(t, "_cat/shards", "a 0 p STARTED 10 n1\n", "a 0 p STARTED 10\n", nil, 0, 1)
	checkDiff(t, "foo/bar", "a b\nc d\n", "a b\nc d e\n", []string{"e"}, 1, 0)
}

func TestWatchDiffNonASCII(t *testing.T) {
	h := []string{"index", "docs", "node"}
	prev := catText(h, []string{"café-é", "1", "日本語"}, []string{"naïve", "2", "ñ"})
	next := catText(h, []string{"café-é", "1", "日本語"}, []string{"naïve", "3", "ñandú"})
	checkDiff(t, "_cat/indices?v", prev, next, []string{"3", "ñandú"}, 2, 0)
}

func TestWatchDiffIdentical(t *testing.T) {
	body := catText(shardsHeader, []string{"a", "0", "p", "STARTED", "10", "n1"})
	checkDiff(t, "_cat/shards?v", body, body, nil, 0, 0)
	// Same header, padded differently.
	prev := catText([]string{"index", "docs"}, []string{"a", "1"})
	next := catText([]string{"index", "docs"}, []string{"a", "1"}, []string{"longer-index", "1"})
	checkDiff(t, "_cat/indices?v", prev, next, []string{"longer-index 1"}, 1, 0)
}

func TestWatchDiffManyLines(t *testing.T) {
	build := func(n int) string {
		rows := [][]string{{"index", "shard", "prirep", "docs"}}
		for i := 0; i < 10000; i++ {
			rows = append(rows, []string{fmt.Sprintf("idx-%05d", i), "0", "p", fmt.Sprint(i + n)})
		}
		return catText(rows...)
	}
	prev, next := build(0), build(1)
	start := time.Now()
	c := compareText("_cat/shards?v", prev, next)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v", d)
	}
	if c.changed != 10000 || c.gone != 0 || len(c.marks) != 10000 {
		t.Errorf("changed %d gone %d marks %d", c.changed, c.gone, len(c.marks))
	}
}

// TestWatchDiffRealLayout uses the layout of a cluster's answer: numbers to
// the right, cells left blank in the middle of a line.
func TestWatchDiffRealLayout(t *testing.T) {
	prev := "index  shard prirep state        docs  store ip        node\n" +
		"logs-a 0     p      STARTED      1204  1.1mb 10.0.0.1  es-data-1\n" +
		"logs-a 0     r      UNASSIGNED                         \n" +
		"logs-b 0     p      STARTED         8   64kb 10.0.0.2  es-data-2\n"
	next := "index  shard prirep state         docs  store ip        node\n" +
		"logs-a 0     p      STARTED       1204  1.1mb 10.0.0.1  es-data-1\n" +
		"logs-a 0     r      INITIALIZING              10.0.0.2  es-data-2\n" +
		"logs-b 0     p      STARTED         10   64kb 10.0.0.2  es-data-2\n"
	checkDiff(t, "_cat/shards?v", prev, next, []string{"INITIALIZING", "10.0.0.2", "es-data-2", "10"}, 4, 0)
}
