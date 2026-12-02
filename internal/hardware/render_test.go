package hardware

import (
	"strings"
	"testing"
)

func TestRenderCPU(t *testing.T) {
	info := &CPUInfo{
		Architecture:        "arm64",
		Model:               "Test ARM CPU",
		Hardware:            "Test Hardware",
		ProcessorCount:      8,
		CurrentFrequencyMHz: 1800,
		MaxFrequencyMHz:     2400,
	}

	output := RenderCPU(info)

	expected := []string{
		"CPU INFORMATION",
		"Architecture      : arm64",
		"Model             : Test ARM CPU",
		"Processor Count   : 8",
		"Current Frequency : 1800 MHz",
		"Maximum Frequency : 2400 MHz",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRenderMemory(t *testing.T) {
	info := &MemoryInfo{
		TotalKB:     8192000,
		AvailableKB: 4096000,
		FreeKB:      2048000,
		SwapTotalKB: 2048000,
		SwapFreeKB:  1024000,
	}

	output := RenderMemory(info)

	expected := []string{
		"MEMORY INFORMATION",
		"Total RAM     : 7.81 GB",
		"Available RAM : 3.91 GB",
		"Free RAM      : 1.95 GB",
		"Swap Total    : 1.95 GB",
		"Swap Free     : 1000 MB",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRenderDevice(t *testing.T) {
	info := &DeviceInfo{
		Name:         "Test Android",
		Board:        "Test Board",
		Manufacturer: "Test Manufacturer",
		Hardware:     "Test Hardware",
	}

	output := RenderDevice(info)

	expected := []string{
		"DEVICE INFORMATION",
		"Device Name   : Test Android",
		"Board         : Test Board",
		"Manufacturer  : Test Manufacturer",
		"Hardware      : Test Hardware",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRenderUnavailableValues(t *testing.T) {
	cpuOutput := RenderCPU(&CPUInfo{})
	memoryOutput := RenderMemory(&MemoryInfo{})
	deviceOutput := RenderDevice(&DeviceInfo{})

	outputs := []string{
		cpuOutput,
		memoryOutput,
		deviceOutput,
	}

	for _, output := range outputs {
		if !strings.Contains(output, "Unavailable") {
			t.Error("expected unavailable values to be displayed")
		}
	}
}

func TestRenderNil(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"CPU", RenderCPU(nil), "CPU information unavailable"},
		{"Memory", RenderMemory(nil), "Memory information unavailable"},
		{"Device", RenderDevice(nil), "Device information unavailable"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("expected %q, got %q", test.want, test.got)
			}
		})
	}
}
