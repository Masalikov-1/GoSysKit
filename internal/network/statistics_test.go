package network

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectStatistics(t *testing.T) {
	sysRoot := t.TempDir()

	statsPath := filepath.Join(
		sysRoot,
		"class",
		"net",
		"wlan0",
		"statistics",
	)

	if err := os.MkdirAll(statsPath, 0755); err != nil {
		t.Fatal(err)
	}

	values := map[string]string{
		"rx_bytes":   "102400",
		"tx_bytes":   "204800",
		"rx_packets": "100",
		"tx_packets": "200",
		"rx_errors":  "2",
		"tx_errors":  "3",
	}

	for filename, value := range values {
		path := filepath.Join(statsPath, filename)

		if err := os.WriteFile(path, []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}

	inspector := &Inspector{
		SysRoot: sysRoot,
	}

	stats, err := inspector.InspectStatistics()
	if err != nil {
		t.Fatalf("InspectStatistics() error = %v", err)
	}

	if len(stats) != 1 {
		t.Fatalf("expected 1 interface, got %d", len(stats))
	}

	got := stats[0]

	if got.Interface != "wlan0" {
		t.Errorf("Interface = %s, want wlan0", got.Interface)
	}

	if got.RXBytes != 102400 {
		t.Errorf("RXBytes = %d, want 102400", got.RXBytes)
	}

	if got.TXBytes != 204800 {
		t.Errorf("TXBytes = %d, want 204800", got.TXBytes)
	}

	if got.RXPackets != 100 || got.TXPackets != 200 {
		t.Error("packet statistics do not match expected values")
	}

	if got.RXErrors != 2 || got.TXErrors != 3 {
		t.Error("error statistics do not match expected values")
	}
}

func TestReadStat(t *testing.T) {
	tempDir := t.TempDir()

	testCases := []struct {
		name     string
		content  string
		expected uint64
	}{
		{"valid value", "1024\n", 1024},
		{"zero value", "0\n", 0},
		{"invalid value", "invalid", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(tempDir, tc.name)

			if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
				t.Fatal(err)
			}

			got := readStat(tempDir, tc.name)

			if got != tc.expected {
				t.Errorf("readStat() = %d, want %d", got, tc.expected)
			}
		})
	}
}

func TestReadStatMissingFile(t *testing.T) {
	tempDir := t.TempDir()

	got := readStat(tempDir, "missing")

	if got != 0 {
		t.Errorf("readStat() = %d, want 0", got)
	}
}

func TestInspectStatisticsProcFallback(t *testing.T) {
	sysRoot := t.TempDir()
	procRoot := t.TempDir()

	procNetPath := filepath.Join(procRoot, "net")
	if err := os.MkdirAll(procNetPath, 0755); err != nil {
		t.Fatal(err)
	}

	content := `Inter-| Receive | Transmit
 face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed
 wlan0: 102400 100 2 0 0 0 0 0 204800 200 3 0 0 0 0 0
`

	if err := os.WriteFile(
		filepath.Join(procNetPath, "dev"),
		[]byte(content),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	inspector := &Inspector{
		SysRoot:  sysRoot,
		ProcRoot: procRoot,
	}

	stats, err := inspector.InspectStatistics()
	if err != nil {
		t.Fatalf("InspectStatistics() error = %v", err)
	}

	if len(stats) != 1 {
		t.Fatalf("expected 1 interface, got %d", len(stats))
	}

	got := stats[0]

	if got.Interface != "wlan0" {
		t.Errorf("Interface = %s, want wlan0", got.Interface)
	}

	if got.RXBytes != 102400 {
		t.Errorf("RXBytes = %d, want 102400", got.RXBytes)
	}

	if got.TXBytes != 204800 {
		t.Errorf("TXBytes = %d, want 204800", got.TXBytes)
	}

	if got.RXPackets != 100 || got.TXPackets != 200 {
		t.Error("packet statistics do not match expected values")
	}

	if got.RXErrors != 2 || got.TXErrors != 3 {
		t.Error("error statistics do not match expected values")
	}
}

func TestInspectProcNetDevMissingFile(t *testing.T) {
	_, err := inspectProcNetDev("/nonexistent/network/dev")

	if err == nil {
		t.Error("expected error for missing proc network file")
	}
}
