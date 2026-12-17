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
	// status and duration are those of the answer, for the status line.
	status   int
	duration time.Duration
}

// diffPrepare builds the diffShown of an answer received, outside the
// interface's goroutine: prev is the previous answer of key, copied by the
// caller. The comparison and the marks are made here as they can be long.
func diffPrepare(key diffKey, prev diffAnswer, hasPrev bool, path string, result *esclient.Result, rendered renderedResult) diffShown {
	d := diffShown{key: key, raw: rendered, prev: prev, hasPrev: hasPrev, status: result.StatusCode, duration: result.Duration}
	// An answer beyond the limit is never kept: prev is always within it.
	d.tooBig = len(result.Body) > watchCompareLimit
	if d.tooBig || !hasPrev {
		return d
	}
	d.cmp, d.compared = compareBodies(path, prev.body, prev.isJSON, rendered.body(), rendered.isJSON)
	d.marked = rendered.highlighted(d.cmp.marks)
	return d
}

// remember keeps the answer in the diff memory, in the interface's goroutine
// (showAnswer then makes d the state of the result on screen). A too big
// answer is not kept, and the previous one is forgotten.
func (a *App) remember(d diffShown, result *esclient.Result, at time.Time) {
	if d.tooBig {
		a.diffs.forget(d.key)
		return
	}
	a.diffs.record(d.key, diffAnswer{body: d.raw.body(), isJSON: d.raw.isJSON, status: result.StatusCode, at: at})
}

// diffOffer is the status line of a result that can be compared with the run
// before it, or "" when it can't.
func (a *App) diffOffer(d diffShown) string {
	if d.key == "" || d.tooBig || !d.hasPrev {
		return ""
	}
	base := fmt.Sprintf(a.msgs.StatusResultFmt, d.status, d.duration.Round(time.Millisecond))
	return fmt.Sprintf(a.msgs.DiffOfferFmt, base, d.prev.at.Format("15:04:05"))
}

// toggleDiff (Ctrl+D) switches the result between the answer as received and
// its comparison with the previous run of the same request.
func (a *App) toggleDiff() {
	d := a.diffShown
	switch {
	case a.watching != nil:
		a.status.SetWarning(a.msgs.DiffWatching)
	case a.result.diffing:
		a.result.refresh(d.raw)
		a.result.clearDiff()
		a.status.SetResultMessage(d.status, a.diffOffer(d), "")
	case d.tooBig:
		a.status.SetWarning(a.msgs.DiffTooBig)
	case d.key == "" || !d.hasPrev:
		a.status.SetWarning(a.msgs.DiffNothing)
	case !d.compared:
		a.status.SetWarning(a.msgs.DiffFormats)
	default:
		a.result.refresh(d.marked)
		a.result.setDiff(d.prev.at)
		base := fmt.Sprintf(a.msgs.DiffHTTPFmt, d.status)
		if d.status != d.prev.status {
			base = fmt.Sprintf(a.msgs.DiffHTTPBeforeFmt, d.status, d.prev.status)
		}
		text := fmt.Sprintf(a.msgs.DiffChangesFmt, base, d.cmp.changed, d.cmp.gone)
		if d.cmp.changed == 0 && d.cmp.gone == 0 {
			text = fmt.Sprintf(a.msgs.DiffSameFmt, base, d.prev.at.Format("15:04:05"))
		}
		a.status.SetResultMessage(d.status, text, "")
	}
}
