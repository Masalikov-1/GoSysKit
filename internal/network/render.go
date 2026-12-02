package network

import (
	"fmt"
	"strings"
)

func RenderInterfaces(interfaces []InterfaceInfo) string {
	var output strings.Builder

	output.WriteString("=================================\n")
	output.WriteString("       NETWORK INTERFACES\n")
	output.WriteString("=================================\n")

	if len(interfaces) == 0 {
		output.WriteString("No network interfaces available.\n")
		return output.String()
	}

	for _, iface := range interfaces {
		fmt.Fprintf(&output, "Interface    : %s\n", iface.Name)
		fmt.Fprintf(&output, "MAC Address  : %s\n", displayNetworkValue(iface.MACAddress))
		fmt.Fprintf(&output, "Flags        : %s\n", displayNetworkValue(iface.Flags))
		fmt.Fprintf(&output, "MTU          : %d\n", iface.MTU)

		output.WriteString("---------------------------------\n")
	}

	return output.String()
}

func RenderIPAddresses(addresses map[string][]string) string {
	var output strings.Builder

	output.WriteString("=================================\n")
	output.WriteString("        IP ADDRESSES\n")
	output.WriteString("=================================\n")

	if len(addresses) == 0 {
		output.WriteString("No IP addresses available.\n")
		return output.String()
	}

	for name, ips := range addresses {
		fmt.Fprintf(&output, "Interface: %s\n", name)

		if len(ips) == 0 {
			output.WriteString("  No IP addresses available.\n")
			continue
		}

		for _, ip := range ips {
			fmt.Fprintf(&output, "  %s\n", ip)
		}
	}

	return output.String()
}

func RenderStatistics(stats []NetworkStats) string {
	var output strings.Builder

	output.WriteString("=================================\n")
	output.WriteString("        NETWORK STATISTICS\n")
	output.WriteString("=================================\n")

	if len(stats) == 0 {
		output.WriteString("No network statistics available.\n")
		return output.String()
	}

	for _, stat := range stats {
		fmt.Fprintf(&output, "Interface     : %s\n", stat.Interface)

		if stat.Status != "" {
			fmt.Fprintf(&output, "RX Bytes      : Unavailable\n")
			fmt.Fprintf(&output, "TX Bytes      : Unavailable\n")
			fmt.Fprintf(&output, "RX Packets    : Unavailable\n")
			fmt.Fprintf(&output, "TX Packets    : Unavailable\n")
			fmt.Fprintf(&output, "RX Errors     : Unavailable\n")
			fmt.Fprintf(&output, "TX Errors     : Unavailable\n")
			fmt.Fprintf(&output, "Status        : %s\n", stat.Status)
		} else {
			fmt.Fprintf(&output, "RX Bytes      : %d\n", stat.RXBytes)
			fmt.Fprintf(&output, "TX Bytes      : %d\n", stat.TXBytes)
			fmt.Fprintf(&output, "RX Packets    : %d\n", stat.RXPackets)
			fmt.Fprintf(&output, "TX Packets    : %d\n", stat.TXPackets)
			fmt.Fprintf(&output, "RX Errors     : %d\n", stat.RXErrors)
			fmt.Fprintf(&output, "TX Errors     : %d\n", stat.TXErrors)
			fmt.Fprintf(&output, "Status        : Available\n")
		}

		output.WriteString("---------------------------------\n")
	}

	return output.String()
}

func displayNetworkValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Unavailable"
	}

	return value
}
