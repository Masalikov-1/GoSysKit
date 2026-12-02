package hardware

import (
	"fmt"
	"strings"
)

func RenderCPU(info *CPUInfo) string {
	if info == nil {
		return "CPU information unavailable"
	}

	var output strings.Builder

	output.WriteString("=================================\n")
	output.WriteString("         CPU INFORMATION\n")
	output.WriteString("=================================\n")

	fmt.Fprintf(&output, "Architecture      : %s\n", info.Architecture)
	fmt.Fprintf(&output, "Model             : %s\n", displayValue(info.Model))
	fmt.Fprintf(&output, "Hardware          : %s\n", displayValue(info.Hardware))
	fmt.Fprintf(&output, "Processor Count   : %d\n", info.ProcessorCount)
	fmt.Fprintf(&output, "Current Frequency : %s\n", displayFrequency(info.CurrentFrequencyMHz))
	fmt.Fprintf(&output, "Maximum Frequency : %s\n", displayFrequency(info.MaxFrequencyMHz))

	return output.String()
}

func RenderMemory(info *MemoryInfo) string {
	if info == nil {
		return "Memory information unavailable"
	}

	var output strings.Builder

	output.WriteString("=================================\n")
	output.WriteString("        MEMORY INFORMATION\n")
	output.WriteString("=================================\n")

	fmt.Fprintf(&output, "Total RAM     : %s\n", formatMemory(info.TotalKB))
	fmt.Fprintf(&output, "Available RAM : %s\n", formatMemory(info.AvailableKB))
	fmt.Fprintf(&output, "Free RAM      : %s\n", formatMemory(info.FreeKB))
	fmt.Fprintf(&output, "Swap Total    : %s\n", formatMemory(info.SwapTotalKB))
	fmt.Fprintf(&output, "Swap Free     : %s\n", formatMemory(info.SwapFreeKB))

	return output.String()
}

func RenderDevice(info *DeviceInfo) string {
	if info == nil {
		return "Device information unavailable"
	}

	var output strings.Builder

	output.WriteString("=================================\n")
	output.WriteString("        DEVICE INFORMATION\n")
	output.WriteString("=================================\n")

	fmt.Fprintf(&output, "Device Name   : %s\n", displayValue(info.Name))
	fmt.Fprintf(&output, "Board         : %s\n", displayValue(info.Board))
	fmt.Fprintf(&output, "Manufacturer  : %s\n", displayValue(info.Manufacturer))
	fmt.Fprintf(&output, "Hardware      : %s\n", displayValue(info.Hardware))

	return output.String()
}

func displayValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Unavailable"
	}

	return value
}

func displayFrequency(value float64) string {
	if value <= 0 {
		return "Unavailable"
	}

	return fmt.Sprintf("%.0f MHz", value)
}

func formatMemory(kb uint64) string {
	if kb == 0 {
		return "Unavailable"
	}

	mb := float64(kb) / 1024

	if mb >= 1024 {
		return fmt.Sprintf("%.2f GB", mb/1024)
	}

	return fmt.Sprintf("%.0f MB", mb)
}
