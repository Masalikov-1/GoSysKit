package config

import (
	"path/filepath"
	"testing"
)

func TestLoadOrDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gsyskit", "config.json")

	cfg, err := LoadOrDefault(path)
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}

	if cfg.Monitor.RefreshInterval != 1 {
		t.Errorf("expected default refresh interval 1")
	}

	if !cfg.Terminal.Color {
		t.Error("expected default terminal color true")
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("failed to load saved config: %v", err)
	}

	if loaded.Monitor.RefreshInterval != 1 {
		t.Error("saved configuration does not match")
	}
}
