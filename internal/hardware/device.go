package hardware

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type DeviceInfo struct {
	Name         string
	Board        string
	Manufacturer string
	Hardware     string
}

func (i *Inspector) InspectDevice() (*DeviceInfo, error) {
	info := &DeviceInfo{
		Name:         readDeviceProperty(i.SysRoot, "devices/virtual/dmi/id/product_name"),
		Board:        readDeviceProperty(i.SysRoot, "devices/virtual/dmi/id/board_name"),
		Manufacturer: readDeviceProperty(i.SysRoot, "devices/virtual/dmi/id/sys_vendor"),
		Hardware:     readProcProperty(filepath.Join(i.ProcRoot, "cpuinfo"), "Hardware"),
	}

	if info.Name == "" {
		info.Name = readDeviceProperty(i.SysRoot, "devices/soc0/machine")
	}

	if info.Board == "" {
		info.Board = readDeviceProperty(i.SysRoot, "devices/soc0/family")
	}

	if info.Manufacturer == "" {
		info.Manufacturer = readDeviceProperty(i.SysRoot, "devices/soc0/vendor")
	}

	// Android property fallback.
	// Only use getprop with real Android system roots.
	if i.ProcRoot == "/proc" && i.SysRoot == "/sys" {
		if info.Name == "" {
			info.Name = androidProperty("ro.product.model")
		}

		if info.Board == "" {
			info.Board = androidProperty("ro.product.board")
		}

		if info.Manufacturer == "" {
			info.Manufacturer = androidProperty("ro.product.manufacturer")
		}

		if info.Hardware == "" {
			info.Hardware = androidProperty("ro.hardware")
		}

		if info.Hardware == "" {
			info.Hardware = androidProperty("ro.board.platform")
		}
	}

	return info, nil
}

func androidProperty(property string) string {
	output, err := exec.Command("getprop", property).Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(output))
}

func readDeviceProperty(root, path string) string {
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

func readProcProperty(path, property string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		if strings.EqualFold(strings.TrimSpace(parts[0]), property) {
			return strings.TrimSpace(parts[1])
		}
	}

	return ""
}
