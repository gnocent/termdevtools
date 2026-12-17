package ui

import "time"

// diffMemoryKeys is how many requests the diff memory keeps an answer for.
const diffMemoryKeys = 50

// diffKey identifies a request: method, path and body.
type diffKey string

// newDiffKey builds the key of a request. The parts are joined with NUL bytes,
// which neither a method nor a path nor a text body can hold, so two different
// requests never share a key.
func newDiffKey(method, path, body string) diffKey {
	return diffKey(method + "\x00" + path + "\x00" + body)
}

// diffAnswer is the last answer received to a request, HTTP errors included.
type diffAnswer struct {
	body   string
	isJSON bool
	status int
	at     time.Time
}

// diffMemory keeps the last answer of each of the last diffMemoryKeys
// requests run. The zero value is ready to use. It has no lock: it is only
// used from the UI goroutine.
type diffMemory struct {
	answers map[diffKey]diffAnswer
	// order lists the keys, the least recently run first.
	order []diffKey
}

// last returns the stored answer of k.
func (m *diffMemory) last(k diffKey) (diffAnswer, bool) {
	a, ok := m.answers[k]
	return a, ok
}

// record replaces the answer of k and makes it the most recent one; beyond
// diffMemoryKeys keys, the key run least recently is dropped.
func (m *diffMemory) record(k diffKey, a diffAnswer) {
	if m.answers == nil {
		m.answers = map[diffKey]diffAnswer{}
	}
	m.forget(k)
	m.answers[k] = a
	m.order = append(m.order, k)
	for len(m.order) > diffMemoryKeys {
		delete(m.answers, m.order[0])
		m.order = m.order[1:]
	}
}

// forget drops the answer of k.
func (m *diffMemory) forget(k diffKey) {
	if _, ok := m.answers[k]; !ok {
		return
	}
	delete(m.answers, k)
	for i, o := range m.order {
		if o == k {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}
