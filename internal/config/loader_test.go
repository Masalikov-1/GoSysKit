package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	content := `{
		"monitor": {
			"refresh_interval": 2
		},
		"terminal": {
			"color": false
		}
	}`

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Monitor.RefreshInterval != 2 {
		t.Errorf("expected refresh interval 2, got %d",
			cfg.Monitor.RefreshInterval)
	}

	if cfg.Terminal.Color != false {
		t.Errorf("expected terminal color false")
	}
}
