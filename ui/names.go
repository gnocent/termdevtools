package ui

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// Pure logic of the dynamic name completion (indices, aliases, data
// streams of the connected cluster): what Tab completes, the request that
// lists the candidates, and how its response is read. No network, no App.

// completionKind is what Tab completes at the cursor.
type completionKind int

const (
	completeEndpoint      completionKind = iota // endpoints (built-in or user's)
	completeName                                // index, alias or data stream names
	completeIndexEndpoint                       // endpoints following an index (`logs/_search`)
)

// maxResolvedNames caps the names offered; the rest is reported as truncated.
const maxResolvedNames = 500

// nameContext decides what Tab completes for prefix, the text between the
// method and the cursor without its leading "/". namePaths are the
// endpoints taking a name filter as last segment (`_cat/shards`). typed is
// the part to replace: the whole prefix for an endpoint, what follows the
// last comma for a name, what follows the first "/" for an index endpoint.
func nameContext(prefix string, namePaths []string) (kind completionKind, typed string) {
	if strings.Contains(prefix, "?") {
		return completeEndpoint, prefix
	}
	if prefix == "" || strings.HasPrefix(prefix, "_") {
		if rest, ok := strings.CutPrefix(prefix, "_all/"); ok {
			return completeIndexEndpoint, rest
		}
		for _, p := range namePaths {
			rest, ok := strings.CutPrefix(prefix, p+"/")
			if !ok || rest == "" || strings.HasPrefix(rest, "_") || strings.Contains(rest, "/") {
				continue
			}
			return completeName, afterLastComma(rest)
		}
		return completeEndpoint, prefix
	}
	if _, rest, found := strings.Cut(prefix, "/"); found {
		return completeIndexEndpoint, rest
	}
	return completeName, afterLastComma(prefix)
}

func afterLastComma(s string) string {
	return s[strings.LastIndex(s, ",")+1:]
}

// validNamePrefix reports whether typed can be sent as the start of a name:
// ASCII letters and digits and . _ - + @ = ~ only, not starting with - or +
// (which include or exclude names in a list) nor with _ (no name does). The
// empty start is valid.
func validNamePrefix(typed string) bool {
	for i := 0; i < len(typed); i++ {
		c := typed[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '.' || c == '@' || c == '=' || c == '~':
		case (c == '-' || c == '+' || c == '_') && i > 0:
		default:
			return false
		}
	}
	return true
}

// resolveNamesPath is the request (without leading "/") listing the names
// starting with typed. Hidden ones are only asked for when typed starts
// with ".". typed must satisfy validNamePrefix.
func resolveNamesPath(typed string) string {
	expand := "open,closed"
	if strings.HasPrefix(typed, ".") {
		expand += ",hidden"
	}
	return "_resolve/index/" + typed + "*?expand_wildcards=" + expand +
		"&filter_path=indices.name,aliases.name,data_streams.name"
}

// parseResolvedNames reads the response of resolveNamesPath: indices,
// aliases and data streams merged, deduplicated, sorted, limited to
// maxResolvedNames (truncated is then true). Names with refused characters,
// not starting with typed (case-sensitive), or starting with "." when typed
// does not, are dropped.
func parseResolvedNames(body []byte, typed string) (names []string, truncated bool, err error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, false, err
	}
	if raw == nil {
		return nil, false, errors.New("response is not a JSON object")
	}
	var resp struct {
		Indices     []struct{ Name string } `json:"indices"`
		Aliases     []struct{ Name string } `json:"aliases"`
		DataStreams []struct{ Name string } `json:"data_streams"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, false, err
	}
	var all []string
	for _, l := range [][]struct{ Name string }{resp.Indices, resp.Aliases, resp.DataStreams} {
		for _, n := range l {
			all = append(all, n.Name)
		}
	}
	dotted := strings.HasPrefix(typed, ".")
	seen := make(map[string]bool)
	for _, n := range all {
		if n == "" || !validNamePrefix(n) || !strings.HasPrefix(n, typed) ||
			(!dotted && strings.HasPrefix(n, ".")) || seen[n] {
			continue
		}
		seen[n] = true
		names = append(names, n)
	}
	sort.Strings(names)
	if len(names) > maxResolvedNames {
		names, truncated = names[:maxResolvedNames], true
	}
	return names, truncated, nil
}
