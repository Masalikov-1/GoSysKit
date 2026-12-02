package hardware

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectDevice(t *testing.T) {
	root := t.TempDir()
	sysRoot := filepath.Join(root, "sys")
	procRoot := filepath.Join(root, "proc")

	files := map[string]string{
		"devices/soc0/machine": "Test Android Device",
		"devices/soc0/family":  "Test ARM Board",
		"devices/soc0/vendor":  "Test Manufacturer",
	}

	for path, content := range files {
		fullPath := filepath.Join(sysRoot, path)

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.MkdirAll(procRoot, 0755); err != nil {
		t.Fatal(err)
	}

	cpuInfo := `processor : 0
Hardware : Test Hardware
`

	if err := os.WriteFile(
		filepath.Join(procRoot, "cpuinfo"),
		[]byte(cpuInfo),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	inspector := &Inspector{
		ProcRoot: procRoot,
		SysRoot:  sysRoot,
	}

	info, err := inspector.InspectDevice()
	if err != nil {
		t.Fatalf("InspectDevice failed: %v", err)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Name", info.Name, "Test Android Device"},
		{"Board", info.Board, "Test ARM Board"},
		{"Manufacturer", info.Manufacturer, "Test Manufacturer"},
		{"Hardware", info.Hardware, "Test Hardware"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf(
					"expected %s = %q, got %q",
					test.name,
					test.want,
					test.got,
				)
			}
		})
	}
}

func TestInspectDeviceMissingProperties(t *testing.T) {
	inspector := &Inspector{
		ProcRoot: t.TempDir(),
		SysRoot:  t.TempDir(),
	}

	info, err := inspector.InspectDevice()
	if err != nil {
		t.Fatalf("InspectDevice should tolerate missing properties: %v", err)
	}

	if info == nil {
		t.Fatal("expected DeviceInfo, got nil")
	}

	if info.Name != "" || info.Board != "" ||
		info.Manufacturer != "" || info.Hardware != "" {
		t.Error("expected empty properties when system files are missing")
	}
}
