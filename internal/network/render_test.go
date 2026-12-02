package network

import (
	"strings"
	"testing"
)

func TestRenderInterfaces(t *testing.T) {
	interfaces := []InterfaceInfo{
		{
			Name:       "wlan0",
			MACAddress: "AA:BB:CC:DD:EE:FF",
			Flags:      "up|broadcast|multicast",
			MTU:        1500,
		},
	}

	output := RenderInterfaces(interfaces)

	expected := []string{
		"NETWORK INTERFACES",
		"wlan0",
		"AA:BB:CC:DD:EE:FF",
		"1500",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRenderIPAddresses(t *testing.T) {
	addresses := map[string][]string{
		"wlan0": {
			"IPv4: 192.168.1.10",
			"IPv6: fe80::1234",
		},
	}

	output := RenderIPAddresses(addresses)

	expected := []string{
		"IP ADDRESSES",
		"wlan0",
		"192.168.1.10",
		"fe80::1234",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRenderStatistics(t *testing.T) {
	stats := []NetworkStats{
		{
			Interface: "wlan0",
			RXBytes:   102400,
			TXBytes:   204800,
			RXPackets: 100,
			TXPackets: 200,
			RXErrors:  2,
			TXErrors:  3,
		},
	}

	output := RenderStatistics(stats)

	expected := []string{
		"NETWORK STATISTICS",
		"wlan0",
		"102400",
		"204800",
		"100",
		"200",
		"2",
		"3",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRenderEmptyValues(t *testing.T) {
	if !strings.Contains(
		RenderInterfaces(nil),
		"No network interfaces available.",
	) {
		t.Error("expected empty interface message")
	}

	if !strings.Contains(
		RenderIPAddresses(nil),
		"No IP addresses available.",
	) {
		t.Error("expected empty IP message")
	}

	if !strings.Contains(
		RenderStatistics(nil),
		"No network statistics available.",
	) {
		t.Error("expected empty statistics message")
	}
}

func TestDisplayNetworkValue(t *testing.T) {
	if got := displayNetworkValue(""); got != "Unavailable" {
		t.Errorf("got %q, want Unavailable", got)
	}

	if got := displayNetworkValue("wlan0"); got != "wlan0" {
		t.Errorf("got %q, want wlan0", got)
	}
}
