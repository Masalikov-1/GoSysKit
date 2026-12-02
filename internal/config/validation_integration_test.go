package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRejectsInvalidConfiguration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	content := `{
		"monitor": {
			"refresh_interval": 0
		},
		"terminal": {
			"color": true
		}
	}`

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)

	if err == nil {
		t.Fatal("expected Load to reject invalid configuration")
	}
}

func TestSaveRejectsInvalidConfiguration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	cfg := &Config{
		Monitor: MonitorConfig{
			RefreshInterval: 0,
		},
		Terminal: TerminalConfig{
			Color: true,
		},
	}

	err := Save(path, cfg)

	if err == nil {
		t.Fatal("expected Save to reject invalid configuration")
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("invalid configuration file should not be created")
	}
}

func TestSaveRejectsNilConfiguration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	err := Save(path, nil)

	if err == nil {
		t.Fatal("expected Save to reject nil configuration")
	}
}
