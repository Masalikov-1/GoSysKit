package hardware

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectMemory(t *testing.T) {
	procRoot := t.TempDir()

	memInfo := `MemTotal:        8192000 kB
MemFree:         2048000 kB
MemAvailable:    4096000 kB
SwapTotal:       2048000 kB
SwapFree:        1024000 kB
`

	if err := os.WriteFile(
		filepath.Join(procRoot, "meminfo"),
		[]byte(memInfo),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	inspector := &Inspector{
		ProcRoot: procRoot,
		SysRoot:  t.TempDir(),
	}

	info, err := inspector.InspectMemory()
	if err != nil {
		t.Fatalf("InspectMemory failed: %v", err)
	}

	tests := []struct {
		name string
		got  uint64
		want uint64
	}{
		{"TotalKB", info.TotalKB, 8192000},
		{"FreeKB", info.FreeKB, 2048000},
		{"AvailableKB", info.AvailableKB, 4096000},
		{"SwapTotalKB", info.SwapTotalKB, 2048000},
		{"SwapFreeKB", info.SwapFreeKB, 1024000},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf(
					"expected %s = %d, got %d",
					test.name,
					test.want,
					test.got,
				)
			}
		})
	}
}

func TestInspectMemoryMissingFile(t *testing.T) {
	inspector := &Inspector{
		ProcRoot: t.TempDir(),
		SysRoot:  t.TempDir(),
	}

	_, err := inspector.InspectMemory()

	if err == nil {
		t.Fatal("expected error when meminfo is missing")
	}
}

func TestInspectMemoryMissingTotal(t *testing.T) {
	procRoot := t.TempDir()

	content := `MemFree: 1024 kB
SwapTotal: 2048 kB
`

	if err := os.WriteFile(
		filepath.Join(procRoot, "meminfo"),
		[]byte(content),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	inspector := &Inspector{
		ProcRoot: procRoot,
		SysRoot:  t.TempDir(),
	}

	_, err := inspector.InspectMemory()

	if err == nil {
		t.Fatal("expected error when MemTotal is missing")
	}
}
