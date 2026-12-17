package ui

import (
	"testing"
	"time"

	"github.com/gnocent/termdevtools/i18n"
)

func titleIs(t *testing.T, r *ResultView, want string) {
	t.Helper()
	if got := r.view.GetTitle(); got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
}

func TestDiffResultTitle(t *testing.T) {
	r := NewResultView(i18n.For(i18n.FR))
	r.setDiff(time.Date(2026, 12, 17, 15, 4, 5, 0, time.Local))
	titleIs(t, r, " Résultat — comparé à 15:04:05 ")
	r.SetLanguage(i18n.For(i18n.EN))
	titleIs(t, r, " Result — compared with 15:04:05 ")
	r.clearDiff()
	titleIs(t, r, " Result ")
}

func TestDiffResultClearedByDisplayKeptByRefresh(t *testing.T) {
	r := NewResultView(i18n.For(i18n.EN))
	r.setDiff(time.Date(2026, 12, 17, 15, 4, 5, 0, time.Local))
	r.refresh(renderResult("GET", "p", nil, []byte("x")))
	titleIs(t, r, " Result — compared with 15:04:05 ")
	r.display(renderResult("GET", "p", nil, []byte("x")))
	titleIs(t, r, " Result ")
}

func TestDiffResultWatchWins(t *testing.T) {
	r := NewResultView(i18n.For(i18n.EN))
	at := time.Date(2026, 12, 17, 15, 4, 5, 0, time.Local)
	r.setDiff(at)
	r.setWatch(5, at)
	titleIs(t, r, " Result — watch 5 s — 15:04:05 ")
}
