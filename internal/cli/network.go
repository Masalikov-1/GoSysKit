package cli

import (
	"fmt"

	nw "github.com/Masalikov-1/GoSysKit/internal/network"
)

func runNetwork(args []string) {
	if len(args) > 1 {
		Error("Too many network arguments.")
		showHelp("network")
		return
	}

	inspector := nw.New()

	target := ""
	if len(args) == 1 {
		target = args[0]
	}

	switch target {
	case "":
		interfaces, err := inspector.InspectInterfaces()
		if err != nil {
			Error("Network interface inspection failed: " + err.Error())
			return
		}
		fmt.Print(nw.RenderInterfaces(interfaces))

	case "ip":
		addresses, err := inspector.InspectIPAddresses()
		if err != nil {
			Error("IP address inspection failed: " + err.Error())
			return
		}
		fmt.Print(nw.RenderIPAddresses(addresses))

	case "stats":
		stats, err := inspector.InspectStatistics()
		if err != nil {
			Error("Network statistics inspection failed: " + err.Error())
			return
		}
		fmt.Print(nw.RenderStatistics(stats))

	default:
		Warning("Unknown network command: " + target)
		showHelp("network")
	}
}
