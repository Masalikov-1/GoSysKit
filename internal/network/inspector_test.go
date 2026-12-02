package network

import (
	"net"
	"testing"
)

func TestNew(t *testing.T) {
	inspector := New()

	if inspector == nil {
		t.Fatal("expected inspector, got nil")
	}
}

func TestInspectInterfaces(t *testing.T) {
	inspector := New()

	interfaces, err := inspector.InspectInterfaces()
	if err != nil {
		t.Fatalf("InspectInterfaces() error = %v", err)
	}

	if interfaces == nil {
		t.Fatal("expected interface slice, got nil")
	}

	systemInterfaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("net.Interfaces() error = %v", err)
	}

	if len(interfaces) != len(systemInterfaces) {
		t.Fatalf(
			"expected %d interfaces, got %d",
			len(systemInterfaces),
			len(interfaces),
		)
	}
}

func TestInspectInterfaceFields(t *testing.T) {
	inspector := New()

	interfaces, err := inspector.InspectInterfaces()
	if err != nil {
		t.Fatalf("InspectInterfaces() error = %v", err)
	}

	for _, iface := range interfaces {
		if iface.Name == "" {
			t.Error("interface name should not be empty")
		}

		if iface.MTU < 0 {
			t.Errorf(
				"interface %s has invalid MTU: %d",
				iface.Name,
				iface.MTU,
			)
		}
	}
}

func TestInspectIPAddresses(t *testing.T) {
	inspector := New()

	addresses, err := inspector.InspectIPAddresses()
	if err != nil {
		t.Fatalf("InspectIPAddresses() error = %v", err)
	}

	if addresses == nil {
		t.Fatal("expected address map, got nil")
	}
}

func TestInspectIPAddressesEntries(t *testing.T) {
	inspector := New()

	addresses, err := inspector.InspectIPAddresses()
	if err != nil {
		t.Fatalf("InspectIPAddresses() error = %v", err)
	}

	for interfaceName, ips := range addresses {
		if interfaceName == "" {
			t.Error("interface name should not be empty")
		}

		for _, address := range ips {
			if len(address) < 6 {
				t.Errorf(
					"invalid IP address entry: %s",
					address,
				)
			}
		}
	}
}
