package main

import "testing"

func TestKeptPath(t *testing.T) {
	cases := []struct {
		path      string
		indexOnly bool
		want      string
		kept      bool
	}{
		{"/_cluster/health", false, "/_cluster/health", true},
		{"/_cluster/health", true, "/_cluster/health", false},
		{"/{index}/_search", false, "/{index}/_search", true},
		{"/{index}/_delete_by_query", true, "/{index}/_delete_by_query", true},
		{"/_cat/shards/{index}", false, "/_cat/shards/{index}", true},
		{"/{index}", false, "/{index}", false},
		{"/{index}/_doc/{id}", true, "/{index}/_doc/{id}", false},
		{"/_snapshot/{repository}", false, "/_snapshot/{repository}", false},
		{"/_nodes/{node_id}/stats", false, "/_nodes/{node_id}/stats", false},
		{"/{alias}/_rollover", false, "/{index}/_rollover", true},
		{"/{alias}/_rollover/{new_index}", false, "/{alias}/_rollover/{new_index}", false},
		{"/_cat/aliases/{name}", false, "/_cat/aliases/{index}", true},
		{"/_data_stream/{name}", false, "/_data_stream/{index}", true},
		{"/_resolve/index/{name}", false, "/_resolve/index/{index}", true},
		{"/_template/{name}", false, "/_template/{name}", false},
	}
	for _, c := range cases {
		got, kept := keptPath(c.path, c.indexOnly)
		if kept != c.kept || kept && got != c.want {
			t.Errorf("keptPath(%q, %v) = %q, %v; want %q, %v", c.path, c.indexOnly, got, kept, c.want, c.kept)
		}
	}
}

func TestDisplayNoQueryOnIndexSlot(t *testing.T) {
	for path, want := range map[string]string{
		"/_cat/shards":         "_cat/shards?v",
		"/_cat/shards/{index}": "_cat/shards/{index}",
		"/{index}/_search":     "{index}/_search",
	} {
		if got := display(path); got != want {
			t.Errorf("display(%q) = %q, want %q", path, got, want)
		}
	}
}
