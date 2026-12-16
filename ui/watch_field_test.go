package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/gnocent/termdevtools/config"
)

func watchFieldOpen(app *App) bool {
	return uiValue(app, func() bool { return app.watch.field.HasFocus() })
}

func watchFieldText(app *App) string {
	return uiValue(app, func() string { return app.watch.field.GetText() })
}

func statusMessage(app *App) string {
	return uiValue(app, func() string { return app.status.message })
}

// ctrlR puts request in the editor and presses Ctrl+R.
func ctrlR(t *testing.T, app *App, screen tcell.SimulationScreen, request string) {
	t.Helper()
	onUI(app, func() { app.editor.view.SetText(request, true) })
	screen.InjectKey(tcell.KeyCtrlR, 0, tcell.ModCtrl)
	waitForDraw(t, screen)
}

func TestWatchFieldRefusesWrites(t *testing.T) {
	server, url := newRecordingServer(t)
	for _, protection := range []string{"", config.ProtectionConfirm, config.ProtectionReadOnly} {
		app, screen := newTestAppWith(t, testAppOptions{clusterURL: url, protection: protection})
		for _, request := range []string{"DELETE logs-2025", "POST logs/_reindex\n{}"} {
			ctrlR(t, app, screen, request)
			if watchFieldOpen(app) {
				t.Errorf("%q (protection %q): the field opened", request, protection)
			}
			if msg := statusMessage(app); !strings.Contains(msg, "suivi refusé : ") || !strings.Contains(msg, "écrit sur le cluster") {
				t.Errorf("%q (protection %q): unexpected status %q", request, protection, msg)
			}
		}
	}
	if got := server.received(); len(got) != 0 {
		t.Errorf("expected no request, got %v", got)
	}
}

func TestWatchFieldRejectsBadIntervals(t *testing.T) {
	server, url := newRecordingServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})
	for _, value := range []string{"0", "3601", "abc", "-1", ""} {
		ctrlR(t, app, screen, "GET _cat/health")
		if !watchFieldOpen(app) {
			t.Fatalf("%q: the field did not open", value)
		}
		onUI(app, func() { app.watch.field.SetText(value) })
		screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
		waitForDraw(t, screen)
		if msg := statusMessage(app); msg != "intervalle attendu : un nombre entier de 1 à 3600" {
			t.Errorf("%q: unexpected status %q", value, msg)
		}
		if !watchFieldOpen(app) {
			t.Errorf("%q: the field closed", value)
		}
		screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
		waitForDraw(t, screen)
	}
	if got := server.received(); len(got) != 0 {
		t.Errorf("expected no request, got %v", got)
	}
}

func TestWatchFieldValidatesAndRemembersInterval(t *testing.T) {
	server, url := newRecordingServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})

	ctrlR(t, app, screen, "GET _cat/health")
	if got := watchFieldText(app); got != "5" {
		t.Errorf("first time: expected 5, got %q", got)
	}
	onUI(app, func() { app.watch.field.SetText(" 2 ") })
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if watchFieldOpen(app) {
		t.Error("the field stayed open after a valid interval")
	}
	if !uiValue(app, func() bool { return app.editor.view.HasFocus() }) {
		t.Error("the editor did not get the focus back")
	}
	eventually(t, "the request", func() bool { return len(server.received()) == 1 })

	// The watch started above runs: Ctrl+R stops it before it asks again.
	ctrlR(t, app, screen, "GET _cat/health")
	ctrlR(t, app, screen, "GET _cat/health")
	if got := watchFieldText(app); got != "2" {
		t.Errorf("second time: expected 2, got %q", got)
	}
	if got := server.received(); len(got) != 1 {
		t.Errorf("expected exactly one request, got %v", got)
	}
}

func TestWatchFieldEscape(t *testing.T) {
	server, url := newRecordingServer(t)
	app, screen := newTestAppWith(t, testAppOptions{clusterURL: url})

	ctrlR(t, app, screen, "GET _cat/health")
	onUI(app, func() { app.watch.field.SetText("0") })
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitForDraw(t, screen)
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if watchFieldOpen(app) {
		t.Error("the field stayed open after Escape")
	}
	if msg := statusMessage(app); msg != "prêt" {
		t.Errorf("expected the status back to idle, got %q", msg)
	}
	if got := server.received(); len(got) != 0 {
		t.Errorf("expected no request, got %v", got)
	}
	// Escape did not validate: the next proposal is still the default.
	ctrlR(t, app, screen, "GET _cat/health")
	if got := watchFieldText(app); got != "5" {
		t.Errorf("expected 5, got %q", got)
	}
}

func TestWatchFieldOnlyFromEditor(t *testing.T) {
	app, screen := newTestApp(t)
	onUI(app, func() { app.focusResultPanel() })
	ctrlR(t, app, screen, "GET _cat/health")
	if watchFieldOpen(app) {
		t.Error("the field opened from the result panel")
	}
}

func TestWatchFieldLanguage(t *testing.T) {
	for lang, want := range map[string]string{"fr": "Rejouer toutes les (secondes) : ", "en": "Replay every (seconds): "} {
		app, _ := newTestAppLang(t, lang)
		if got := uiValue(app, func() string { return app.watch.field.GetLabel() }); got != want {
			t.Errorf("%s: expected %q, got %q", lang, want, got)
		}
	}
	app, screen := newTestAppLang(t, "fr")
	screen.InjectKey(tcell.KeyF3, 0, tcell.ModNone)
	waitForDraw(t, screen)
	if got := uiValue(app, func() string { return app.watch.field.GetLabel() }); got != "Replay every (seconds): " {
		t.Errorf("after F3: got %q", got)
	}
}
