package ui

import (
	"fmt"
	"testing"
)

func TestDiffMemoryKey(t *testing.T) {
	base := newDiffKey("GET", "/a", "")
	for _, other := range []diffKey{
		newDiffKey("POST", "/a", ""),
		newDiffKey("GET", "/b", ""),
		newDiffKey("GET", "/a", "{}"),
		newDiffKey("GET", "/a\x00", ""),
		newDiffKey("GET/a", "", ""),
	} {
		if other == base {
			t.Errorf("key %q equals %q", other, base)
		}
	}
	if newDiffKey("GET", "/a", "") != base {
		t.Error("same request, different keys")
	}
	if newDiffKey("A", "B C", "") == newDiffKey("A B", "C", "") {
		t.Error("separator ambiguity")
	}
}

func TestDiffMemoryRecordLastReplaceForget(t *testing.T) {
	var m diffMemory
	k := newDiffKey("GET", "/a", "")
	if _, ok := m.last(k); ok {
		t.Fatal("empty memory has an answer")
	}
	m.record(k, diffAnswer{body: "one", status: 200})
	m.record(k, diffAnswer{body: "two", isJSON: true, status: 201})
	a, ok := m.last(k)
	if !ok || a.body != "two" || !a.isJSON || a.status != 201 {
		t.Errorf("last = %+v, %v", a, ok)
	}
	if len(m.order) != 1 {
		t.Errorf("order has %d entries", len(m.order))
	}
	m.forget(k)
	if _, ok := m.last(k); ok {
		t.Error("answer still there after forget")
	}
	m.forget(k)
}

func TestDiffMemoryEvictsLeastRecent(t *testing.T) {
	var m diffMemory
	key := func(i int) diffKey { return newDiffKey("GET", fmt.Sprint("/", i), "") }
	for i := 0; i <= diffMemoryKeys; i++ {
		m.record(key(i), diffAnswer{status: i})
	}
	if _, ok := m.last(key(0)); ok {
		t.Error("first key not forgotten at 51 keys")
	}
	for i := 1; i <= diffMemoryKeys; i++ {
		if _, ok := m.last(key(i)); !ok {
			t.Errorf("key %d forgotten", i)
		}
	}
}

func TestDiffMemoryRecordRefreshes(t *testing.T) {
	var m diffMemory
	key := func(i int) diffKey { return newDiffKey("GET", fmt.Sprint("/", i), "") }
	for i := 0; i < diffMemoryKeys; i++ {
		m.record(key(i), diffAnswer{})
	}
	m.record(key(0), diffAnswer{status: 1})
	m.record(key(100), diffAnswer{})
	if _, ok := m.last(key(0)); !ok {
		t.Error("refreshed key was evicted")
	}
	if _, ok := m.last(key(1)); ok {
		t.Error("key 1 should be the one evicted")
	}
}
