package cli

import (
	"fmt"

	hw "github.com/Masalikov-1/GoSysKit/internal/hardware"
)

func runHardware(args []string) {
	if len(args) > 1 {
		Error("Too many hardware arguments.")
		showHelp("hardware")
		return
	}

	inspector := hw.New()

	target := ""
	if len(args) == 1 {
		target = args[0]
	}

	switch target {
	case "":
		cpu, err := inspector.InspectCPU()
		if err != nil {
			Error("CPU inspection failed: " + err.Error())
		} else {
			fmt.Print(hw.RenderCPU(cpu))
		}

		memory, err := inspector.InspectMemory()
		if err != nil {
			Error("Memory inspection failed: " + err.Error())
		} else {
			fmt.Print(hw.RenderMemory(memory))
		}

		device, err := inspector.InspectDevice()
		if err != nil {
			Error("Device inspection failed: " + err.Error())
		} else {
			fmt.Print(hw.RenderDevice(device))
		}

	case "cpu":
		info, err := inspector.InspectCPU()
		if err != nil {
			Error("CPU inspection failed: " + err.Error())
			return
		}
		fmt.Print(hw.RenderCPU(info))

	case "memory":
		info, err := inspector.InspectMemory()
		if err != nil {
			Error("Memory inspection failed: " + err.Error())
			return
		}
		fmt.Print(hw.RenderMemory(info))

	case "device":
		info, err := inspector.InspectDevice()
		if err != nil {
			Error("Device inspection failed: " + err.Error())
			return
		}
		fmt.Print(hw.RenderDevice(info))

	default:
		Warning("Unknown hardware command: " + target)
		showHelp("hardware")
	}
}
