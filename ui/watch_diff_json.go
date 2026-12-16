package ui

import "strconv"

// jsonLeaf is a simple value or an empty container of an indented JSON text.
type jsonLeaf struct {
	path       string
	text       string
	start, end int
}

// jsonLeaves lists the leaves of a valid JSON text, in order, and the paths
// of its non-empty containers. A path is unambiguous: an object key is
// appended as "." and its raw quoted text (so a "." or "/" inside a key stays
// inside the quotes), an array element as "[position]".
func jsonLeaves(text string) (leaves []jsonLeaf, containers map[string]bool) {
	type frame struct {
		obj       bool
		path, key string
		idx       int
		wantKey   bool
	}
	containers = map[string]bool{}
	var stack []frame
	valuePath := func() string {
		if len(stack) == 0 {
			return ""
		}
		f := &stack[len(stack)-1]
		if f.obj {
			return f.path + "." + f.key
		}
		p := f.path + "[" + strconv.Itoa(f.idx) + "]"
		f.idx++
		return p
	}
	n := len(text)
	for i := 0; i < n; {
		c := text[i]
		switch c {
		case ' ', '\t', '\r', '\n', ':':
			i++
		case ',':
			if len(stack) > 0 && stack[len(stack)-1].obj {
				stack[len(stack)-1].wantKey = true
			}
			i++
		case '{', '[':
			j := i + 1
			for j < n && (text[j] == ' ' || text[j] == '\t' || text[j] == '\r' || text[j] == '\n') {
				j++
			}
			path := valuePath()
			if j < n && (text[j] == '}' || text[j] == ']') {
				leaves = append(leaves, jsonLeaf{path, text[i : j+1], i, j + 1})
				i = j + 1
				continue
			}
			containers[path] = true
			stack = append(stack, frame{obj: c == '{', path: path, wantKey: true})
			i++
		case '}', ']':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			i++
		case '"':
			j := i + 1
			for j < n && text[j] != '"' {
				if text[j] == '\\' {
					j++
				}
				j++
			}
			j++
			if j > n {
				j = n
			}
			if len(stack) > 0 && stack[len(stack)-1].obj && stack[len(stack)-1].wantKey {
				stack[len(stack)-1].key = text[i:j]
				stack[len(stack)-1].wantKey = false
			} else {
				leaves = append(leaves, jsonLeaf{valuePath(), text[i:j], i, j})
			}
			i = j
		default:
			j := i
			for j < n {
				d := text[j]
				if d == ',' || d == '}' || d == ']' || d == ' ' || d == '\t' || d == '\r' || d == '\n' {
					break
				}
				j++
			}
			leaves = append(leaves, jsonLeaf{valuePath(), text[i:j], i, j})
			i = j
		}
	}
	return leaves, containers
}

// compareJSON compares two indented JSON texts value by value, by path.
// Values are compared on their text, so key order doesn't matter. A value
// that differs or has a new path is marked and counted in changed; a path of
// the previous text with no value left in the new one is counted in gone,
// unless it became a non-empty container (an empty container that fills up
// is not gone).
func compareJSON(previous, next string) comparison {
	prevLeaves, _ := jsonLeaves(previous)
	nextLeaves, nextContainers := jsonLeaves(next)
	old := make(map[string]string, len(prevLeaves))
	for _, l := range prevLeaves {
		old[l.path] = l.text
	}
	var cmp comparison
	now := make(map[string]bool, len(nextLeaves))
	for _, l := range nextLeaves {
		now[l.path] = true
		if t, ok := old[l.path]; !ok || t != l.text {
			cmp.marks = append(cmp.marks, mark{l.start, l.end})
			cmp.changed++
		}
	}
	for _, l := range prevLeaves {
		if !now[l.path] && !nextContainers[l.path] {
			cmp.gone++
		}
	}
	return cmp
}
