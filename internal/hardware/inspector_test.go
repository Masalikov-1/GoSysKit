package hardware

import "testing"

func TestNew(t *testing.T) {
	inspector := New()

	if inspector == nil {
		t.Fatal("expected inspector, got nil")
	}

	if inspector.ProcRoot != "/proc" {
		t.Errorf(
			"expected ProcRoot /proc, got %s",
			inspector.ProcRoot,
		)
	}

	if inspector.SysRoot != "/sys" {
		t.Errorf(
			"expected SysRoot /sys, got %s",
			inspector.SysRoot,
		)
	}
}
