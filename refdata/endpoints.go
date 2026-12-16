package refdata

import (
	"fmt"
	"strings"
)

// indexSlot is the placeholder for an index name in an endpoints line.
const indexSlot = "{index}"

// Endpoint is one completion candidate and the clusters it applies to.
type Endpoint struct {
	Path       string
	Constraint Constraint
}

// parseEndpoints reads an endpoints file: one endpoint per line, optionally
// followed by constraint tags (see Constraint); empty lines and lines
// starting with '#' are ignored. A malformed line is skipped and reported
// rather than failing the whole file: one typo in a hand-edited file
// shouldn't cost the user every other line of it.
func parseEndpoints(file string, data []byte) (endpoints []Endpoint, problems []Problem) {
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		path, constraint, err := splitAnnotated(line)
		if err != nil {
			problems = append(problems, Problem{File: file, Line: i + 1, Message: err.Error()})
			continue
		}
		path, err = normalizeIndexSlot(path)
		if err != nil {
			problems = append(problems, Problem{File: file, Line: i + 1, Message: err.Error()})
			continue
		}
		endpoints = append(endpoints, Endpoint{Path: path, Constraint: constraint})
	}
	return endpoints, problems
}

// mergeEndpoints stacks layers, lowest priority first (embedded, then the
// team's file, then the user's). A higher layer adds endpoints; for one that
// already exists below, it replaces the constraint only if it states one —
// an untagged duplicate changes nothing. That last rule matters for the
// endpoints.txt older releases shipped next to the binary: every line of it
// is untagged, and must not wipe out the embedded entry's version interval.
func mergeEndpoints(layers ...[]Endpoint) []Endpoint {
	var merged []Endpoint
	index := make(map[string]int)
	for _, layer := range layers {
		for _, e := range layer {
			i, exists := index[e.Path]
			switch {
			case !exists:
				index[e.Path] = len(merged)
				merged = append(merged, e)
			case !e.Constraint.IsZero():
				merged[i].Constraint = e.Constraint
			}
		}
	}
	return merged
}

// normalizeIndexSlot checks the placement of {index} in a line and returns
// the form kept in Endpoint.Path: "{index}/<path>" for an endpoint of an
// index, "<path>/{index}" for a path whose last segment is an index name, in
// both cases without a leading '/' (the lines are matched against
// IndexEndpoints and NamePaths by prefix and suffix) and, for the second, without
// default parameters (they belong to the endpoints that completion offers
// today, not to the place where a name goes). A line without the slot is
// returned as is. Anywhere else the slot would need a grammar nobody asked for.
func normalizeIndexSlot(path string) (string, error) {
	if !strings.Contains(path, indexSlot) {
		return path, nil
	}
	bad := fmt.Errorf("%s must be the first segment (%s/<path>) or the last one (<path>/%s)", indexSlot, indexSlot, indexSlot)
	if strings.Count(path, indexSlot) != 1 {
		return "", bad
	}
	path = strings.TrimPrefix(path, "/")
	if rest, ok := strings.CutPrefix(path, indexSlot+"/"); ok && rest != "" {
		return path, nil
	}
	bare, _, _ := strings.Cut(path, "?")
	if prefix, ok := strings.CutSuffix(bare, "/"+indexSlot); ok && prefix != "" {
		return bare, nil
	}
	return "", bad
}
