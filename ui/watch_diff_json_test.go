package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func indentJSON(t testing.TB, s string) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Indent(&b, []byte(s), "", "  "); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// diffJSON compares two compact documents and returns the marked texts.
func diffJSON(t *testing.T, prev, next string) (marked []string, changed, gone int) {
	t.Helper()
	n := indentJSON(t, next)
	c := compareJSON(indentJSON(t, prev), n)
	for _, m := range c.marks {
		marked = append(marked, n[m.start:m.end])
	}
	return marked, c.changed, c.gone
}

func checkJSON(t *testing.T, prev, next string, marked []string, changed, gone int) {
	t.Helper()
	m, c, g := diffJSON(t, prev, next)
	if fmt.Sprint(m) != fmt.Sprint(marked) || c != changed || g != gone {
		t.Errorf("got %q changed=%d gone=%d, want %q changed=%d gone=%d", m, c, g, marked, changed, gone)
	}
}

func TestWatchDiffJSONStatus(t *testing.T) {
	a := `{"cluster_name":"x","status":"yellow","nodes":3}`
	b := `{"cluster_name":"x","status":"green","nodes":3}`
	checkJSON(t, a, b, []string{`"green"`}, 1, 0)
	checkJSON(t, b, b, nil, 0, 0)
}

func TestWatchDiffJSONArray(t *testing.T) {
	checkJSON(t, `{"a":[1,2]}`, `{"a":[1,2,3]}`, []string{"3"}, 1, 0)
	checkJSON(t, `{"a":[1,2,3]}`, `{"a":[1,2]}`, nil, 0, 1)
	checkJSON(t, `[1,2]`, `[2,1]`, []string{"2", "1"}, 2, 0)
}

func TestWatchDiffJSONNewObject(t *testing.T) {
	checkJSON(t, `{"a":1}`, `{"a":1,"_tasks":{"x":"y","n":2}}`, []string{`"y"`, "2"}, 2, 0)
}

func TestWatchDiffJSONEmpty(t *testing.T) {
	checkJSON(t, `{"a":{},"b":[]}`, `{"a":{},"b":[]}`, nil, 0, 0)
	// empty fills: the container is not gone, its content is new
	checkJSON(t, `{"a":{},"b":[]}`, `{"a":{"x":1},"b":[7]}`, []string{"1", "7"}, 2, 0)
	// filled empties: the container is new, its content gone
	checkJSON(t, `{"a":{"x":1,"y":2}}`, `{"a":{}}`, []string{"{}"}, 1, 2)
	// scalar becomes container and back
	checkJSON(t, `{"a":1}`, `{"a":{"x":1}}`, []string{"1"}, 1, 0)
	checkJSON(t, `{"a":{"x":1}}`, `{"a":1}`, []string{"1"}, 1, 1)
}

func TestWatchDiffJSONAwkwardKeys(t *testing.T) {
	// "a.b" (one key) vs a then b (nested) must not collide
	checkJSON(t, `{"a.b":1,"a":{"b":2}}`, `{"a.b":1,"a":{"b":3}}`, []string{"3"}, 1, 0)
	checkJSON(t, `{"a\"b":1,"c/d":2}`, `{"a\"b":9,"c/d":2}`, []string{"9"}, 1, 0)
	checkJSON(t, `{"a\\":1}`, `{"a\\":2}`, []string{"2"}, 1, 0)
	checkJSON(t, `{"a":1}`, `{"a":1,"a.b":2,"a\"":3}`, []string{"2", "3"}, 2, 0)
}

func TestWatchDiffJSONSameKeysInTwoBranches(t *testing.T) {
	checkJSON(t, `{"x":{"v":1},"y":{"v":1}}`, `{"x":{"v":1},"y":{"v":2}}`, []string{"2"}, 1, 0)
}

func TestWatchDiffJSONKeyOrder(t *testing.T) {
	checkJSON(t, `{"a":1,"b":[true,null],"c":"x"}`, `{"c":"x","b":[true,null],"a":1}`, nil, 0, 0)
}

func TestWatchDiffJSONRoot(t *testing.T) {
	checkJSON(t, `1`, `2`, []string{"2"}, 1, 0)
	checkJSON(t, `"a"`, `"a"`, nil, 0, 0)
	checkJSON(t, `null`, `true`, []string{"true"}, 1, 0)
	checkJSON(t, `[]`, `[]`, nil, 0, 0)
	checkJSON(t, `[]`, `[1]`, []string{"1"}, 1, 0)
}

func TestWatchDiffJSONNumbers(t *testing.T) {
	big := `{"n":12345678901234567890123,"f":1.0}`
	checkJSON(t, big, big, nil, 0, 0)
	checkJSON(t, big, `{"n":12345678901234567890124,"f":1}`, []string{"12345678901234567890124", "1"}, 2, 0)
}

func TestWatchDiffJSONLarge(t *testing.T) {
	var a, b strings.Builder
	a.WriteString("[")
	b.WriteString("[")
	for i := 0; i < 30000; i++ {
		if i > 0 {
			a.WriteString(",")
			b.WriteString(",")
		}
		fmt.Fprintf(&a, `{"id":%d,"name":"node-%d","tags":["a","b"],"ok":true}`, i, i)
		fmt.Fprintf(&b, `{"id":%d,"name":"node-%d","tags":["a","b"],"ok":%v}`, i, i, i%1000 != 0)
	}
	a.WriteString("]")
	b.WriteString("]")
	pa, pb := indentJSON(t, a.String()), indentJSON(t, b.String())
	if len(pb) < 1<<20 {
		t.Fatalf("text too small: %d", len(pb))
	}
	start := time.Now()
	c := compareJSON(pa, pb)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v", d)
	}
	if c.changed != 30 || c.gone != 0 {
		t.Errorf("changed=%d gone=%d, want 30, 0", c.changed, c.gone)
	}
}
