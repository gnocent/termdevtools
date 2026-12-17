package ui

import (
	"fmt"
	"time"

	"github.com/gnocent/termdevtools/esclient"
)

// diffShown is what the App knows of the result on screen for the comparison
// with the previous run of the same request (Ctrl+D). The zero value means
// the result can't be compared: a watch pass, an error with no answer, or
// nothing yet.
type diffShown struct {
	// key is the request that gave the result; empty if not comparable.
	key diffKey
	// raw is the result as displayed; marked, the same with the parts that
	// differ from prev in reverse video, when compared.
	raw, marked renderedResult
	// cmp is the comparison with prev; compared is false when the two
	// formats differ (JSON against text), so that there is none.
	cmp      comparison
	compared bool
	// prev is the previous answer of key, if hasPrev.
	prev    diffAnswer
	hasPrev bool
	// tooBig: the answer is beyond watchCompareLimit, so it wasn't compared
	// nor kept.
	tooBig bool
}

// diffPrepare builds the diffShown of an answer received, outside the
// interface's goroutine: prev is the previous answer of key, copied by the
// caller. The comparison and the marks are made here as they can be long.
func diffPrepare(key diffKey, prev diffAnswer, hasPrev bool, path string, result *esclient.Result, rendered renderedResult) diffShown {
	d := diffShown{key: key, raw: rendered, prev: prev, hasPrev: hasPrev}
	d.tooBig = len(result.Body) > watchCompareLimit || len(prev.body) > watchCompareLimit
	if d.tooBig || !hasPrev {
		return d
	}
	d.cmp, d.compared = compareBodies(path, prev.body, prev.isJSON, rendered.body(), rendered.isJSON)
	d.marked = rendered.highlighted(d.cmp.marks)
	return d
}

// remember keeps the answer in the diff memory, in the interface's goroutine,
// and makes d the state of the result on screen. A too big answer is not kept,
// and the previous one is forgotten.
func (a *App) remember(d diffShown, result *esclient.Result, at time.Time) {
	a.diffShown = d
	if d.tooBig {
		a.diffs.forget(d.key)
		return
	}
	a.diffs.record(d.key, diffAnswer{body: d.raw.body(), isJSON: d.raw.isJSON, status: result.StatusCode, at: at})
}

// diffOffer is the status line of a result that can be compared with the run
// before it, or "" when it can't.
func (a *App) diffOffer(result *esclient.Result, d diffShown) string {
	if d.key == "" || d.tooBig || !d.hasPrev {
		return ""
	}
	base := fmt.Sprintf(a.msgs.StatusResultFmt, result.StatusCode, result.Duration.Round(time.Millisecond))
	return fmt.Sprintf(a.msgs.DiffOfferFmt, base, d.prev.at.Format("15:04:05"))
}
