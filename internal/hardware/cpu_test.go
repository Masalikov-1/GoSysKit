package hardware

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInspectCPU(t *testing.T) {
	root := t.TempDir()

	procRoot := filepath.Join(root, "proc")
	sysRoot := filepath.Join(root, "sys")

	if err := os.MkdirAll(procRoot, 0755); err != nil {
		t.Fatal(err)
	}

	cpuInfo := `processor : 0
model name : Test ARM Processor
Hardware : Test Hardware
processor : 1
`

	if err := os.WriteFile(
		filepath.Join(procRoot, "cpuinfo"),
		[]byte(cpuInfo),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	freqDir := filepath.Join(
		sysRoot,
		"devices/system/cpu/cpu0/cpufreq",
	)

	if err := os.MkdirAll(freqDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(freqDir, "scaling_cur_freq"),
		[]byte("1800000"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(freqDir, "cpuinfo_max_freq"),
		[]byte("2400000"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	inspector := &Inspector{
		ProcRoot: procRoot,
		SysRoot:  sysRoot,
	}

	info, err := inspector.InspectCPU()
	if err != nil {
		t.Fatalf("InspectCPU failed: %v", err)
	}

	if info.Architecture != runtime.GOARCH {
		t.Errorf("unexpected architecture: %s", info.Architecture)
	}

	if info.Model != "Test ARM Processor" {
		t.Errorf("unexpected model: %s", info.Model)
	}

	if info.Hardware != "Test Hardware" {
		t.Errorf("unexpected hardware: %s", info.Hardware)
	}

	if info.ProcessorCount != 2 {
		t.Errorf("expected 2 processors, got %d", info.ProcessorCount)
	}

	if info.CurrentFrequencyMHz != 1800 {
		t.Errorf("expected 1800 MHz, got %.2f", info.CurrentFrequencyMHz)
	}

	if info.MaxFrequencyMHz != 2400 {
		t.Errorf("expected 2400 MHz, got %.2f", info.MaxFrequencyMHz)
	}
}

func TestInspectCPUMissingCPUInfo(t *testing.T) {
	inspector := &Inspector{
		ProcRoot: t.TempDir(),
		SysRoot:  t.TempDir(),
	}

	_, err := inspector.InspectCPU()

	if err == nil {
		t.Fatal("expected error when cpuinfo is missing")
	}
}
