package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeHistoryTestConfig writes content as config.yaml under a fresh config dir.
func writeHistoryTestConfig(t *testing.T, content string) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestHistoryDefaultsToTrueAndIsBackfilled(t *testing.T) {
	path := writeHistoryTestConfig(t, "default_timeout_seconds: 30\nlanguage: en\n")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.History {
		t.Error("expected History=true when the key is absent")
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "history: true") {
		t.Errorf("expected history: true to be backfilled, got:\n%s", data)
	}
}

func TestHistoryFalseIsRespectedAndSurvivesSave(t *testing.T) {
	writeHistoryTestConfig(t, "history: false\n")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.History {
		t.Fatal("expected History=false")
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load after Save: %v", err)
	}
	if cfg.History {
		t.Error("expected History=false to survive Save")
	}
}

func TestHistoryOnFreshFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.History {
		t.Error("expected History=true on first launch")
	}
	path, _ := Path()
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "history: true") {
		t.Errorf("expected history: true in the fresh file, got:\n%s", data)
	}
}

func TestHistoryPathForURL(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/home/test/.config")

	path, err := HistoryPathForURL("https://es-prod.example.com:9200")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantDir := filepath.Join("/home/test/.config", appDirName)
	if dir := filepath.Dir(path); dir != wantDir {
		t.Errorf("expected dir %q, got %q", wantDir, dir)
	}
	want := "history_https___es-prod.example.com_9200.jsonl"
	if base := filepath.Base(path); base != want {
		t.Errorf("expected %q, got %q", want, base)
	}
}
