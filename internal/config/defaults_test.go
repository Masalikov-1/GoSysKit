package config

import "testing"

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg == nil {
		t.Fatal("expected config, got nil")
	}

	if cfg.Monitor.RefreshInterval != 1 {
		t.Errorf("expected refresh interval 1, got %d",
			cfg.Monitor.RefreshInterval)
	}

	if cfg.Terminal.Color != true {
		t.Error("expected terminal color true")
	}
}
