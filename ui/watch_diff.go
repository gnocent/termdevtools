package ui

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
