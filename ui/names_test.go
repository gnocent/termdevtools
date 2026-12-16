package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestNameContext(t *testing.T) {
	paths := []string{"_cat/shards", "_cluster/health"}
	tests := []struct {
		prefix string
		kind   completionKind
		typed  string
	}{
		{"", completeEndpoint, ""},
		{"_cat/sh", completeEndpoint, "_cat/sh"},
		{"_cat/shards?v&h=ind", completeEndpoint, "_cat/shards?v&h=ind"},
		{"logs?x", completeEndpoint, "logs?x"},
		{"_all", completeEndpoint, "_all"},
		{"_all/", completeIndexEndpoint, ""},
		{"_all/_se", completeIndexEndpoint, "_se"},
		{"${index}/_se", completeIndexEndpoint, "_se"},
		{"logs-*,x/_se", completeIndexEndpoint, "_se"},
		{"logs-app/", completeIndexEndpoint, ""},
		{"lo", completeName, "lo"},
		{"logs-a,lo", completeName, "lo"},
		{"logs-a,", completeName, ""},
		{"_cat/shards/", completeEndpoint, "_cat/shards/"},
		{"_cat/shards/lo", completeName, "lo"},
		{"_cat/shards/logs-a,", completeName, ""},
		{"_cat/shards/logs-a,b", completeName, "b"},
		{"_cat/shards/lo/x", completeEndpoint, "_cat/shards/lo/x"},
		{"_cat/shards/_all", completeEndpoint, "_cat/shards/_all"},
		{"_cluster/health/lo", completeName, "lo"},
		{"_cat/indices/lo", completeEndpoint, "_cat/indices/lo"},
	}
	for _, tt := range tests {
		kind, typed := nameContext(tt.prefix, paths)
		if kind != tt.kind || typed != tt.typed {
			t.Errorf("nameContext(%q) = (%d, %q), want (%d, %q)", tt.prefix, kind, typed, tt.kind, tt.typed)
		}
	}
}

func TestValidNamePrefix(t *testing.T) {
	tests := map[string]bool{
		"":           true,
		"logs-app_1": true,
		".kibana":    true,
		"Logs@a=b~c": true,
		"a+b":        true,
		"-logs":      false,
		"+logs":      false,
		"a/b":        false,
		"a?b":        false,
		"a b":        false,
		"a\x00b":     false,
		"a\nb":       false,
		"[red]":      false,
		"lo*":        false,
		"a,b":        false,
		"é":          false,
	}
	for in, want := range tests {
		if got := validNamePrefix(in); got != want {
			t.Errorf("validNamePrefix(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestResolveNamesPath(t *testing.T) {
	const tail = "&filter_path=indices.name,aliases.name,data_streams.name"
	tests := map[string]string{
		"":     "_resolve/index/*?expand_wildcards=open,closed" + tail,
		"logs": "_resolve/index/logs*?expand_wildcards=open,closed" + tail,
		".ki":  "_resolve/index/.ki*?expand_wildcards=open,closed,hidden" + tail,
	}
	for in, want := range tests {
		if got := resolveNamesPath(in); got != want {
			t.Errorf("resolveNamesPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseResolvedNames(t *testing.T) {
	full := `{"indices":[{"name":"logs-b"},{"name":".kibana"},{"name":"logs-a"}],
"aliases":[{"name":"logs"},{"name":"logs-a"}],"data_streams":[{"name":"logs-ds"}]}`
	hostile := `{"indices":[{"name":"logs/x"},{"name":"logs?y"},{"name":"logs z"},
{"name":"logs\u0007"},{"name":"logs[red]"},{"name":"logs-ok"},{"name":"Logs-up"},{"name":""}]}`
	tests := []struct {
		name, body, typed string
		want              []string
		wantErr           bool
	}{
		{"merged sorted deduplicated", full, "", []string{"logs", "logs-a", "logs-b", "logs-ds"}, false},
		{"typed filter case-sensitive", full, "logs-", []string{"logs-a", "logs-b", "logs-ds"}, false},
		{"dot names when typed has dot", full, ".", []string{".kibana"}, false},
		{"hostile names dropped", hostile, "", []string{"Logs-up", "logs-ok"}, false},
		{"empty object", `{}`, "", nil, false},
		{"invalid JSON", `{"indices":`, "", nil, true},
		{"not an object", `[]`, "", nil, true},
		{"null", `null`, "", nil, true},
		{"wrong type", `{"indices":"x"}`, "", nil, true},
		{"empty body", ``, "", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, truncated, err := parseResolvedNames([]byte(tt.body), tt.typed)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if truncated || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got (%v, %v), want (%v, false)", got, truncated, tt.want)
			}
		})
	}
}

func TestParseResolvedNamesTruncated(t *testing.T) {
	for _, tc := range []struct {
		count     int
		truncated bool
	}{{maxResolvedNames, false}, {maxResolvedNames + 1, true}} {
		var items []string
		for i := 0; i < tc.count; i++ {
			items = append(items, fmt.Sprintf(`{"name":"idx-%04d"}`, i))
		}
		body := `{"indices":[` + strings.Join(items, ",") + `]}`
		got, truncated, err := parseResolvedNames([]byte(body), "idx")
		if err != nil || truncated != tc.truncated || len(got) != maxResolvedNames {
			t.Errorf("count %d: len %d, truncated %v, err %v", tc.count, len(got), truncated, err)
		}
		if got[0] != "idx-0000" {
			t.Errorf("count %d: first = %q", tc.count, got[0])
		}
	}
}
