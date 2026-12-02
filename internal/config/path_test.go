package config

import (
	"path/filepath"
	"testing"
)

func TestPath(t *testing.T) {
	path, err := Path()

	if err != nil {
		t.Fatalf("Path failed: %v", err)
	}

	expected := filepath.Join(
		"gsyskit",
		"config.json",
	)

	if filepath.Base(path) != "config.json" {
		t.Errorf("expected config.json, got %s", path)
	}

	if filepath.Base(filepath.Dir(path)) != "gsyskit" {
		t.Errorf("expected parent directory gsyskit")
	}

	if path == expected {
		t.Error("configuration path should include base directory")
	}
}
