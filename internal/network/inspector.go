package network

import "net"

type Inspector struct {
	SysRoot  string
	ProcRoot string
}

func New() *Inspector {
	return &Inspector{
		SysRoot:  "/sys",
		ProcRoot: "/proc",
	}
}

type InterfaceInfo struct {
	Name        string
	MACAddress  string
	Flags       string
	MTU         int
	IPAddresses []string
}

func (i *Inspector) InspectInterfaces() ([]InterfaceInfo, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	results := make([]InterfaceInfo, 0, len(interfaces))

	for _, iface := range interfaces {
		info := InterfaceInfo{
			Name:       iface.Name,
			MACAddress: iface.HardwareAddr.String(),
			Flags:      iface.Flags.String(),
			MTU:        iface.MTU,
		}

		addresses, err := iface.Addrs()
		if err == nil {
			for _, address := range addresses {
				info.IPAddresses = append(
					info.IPAddresses,
					address.String(),
				)
			}
		}

		results = append(results, info)
	}

	return results, nil
}

func (i *Inspector) InspectIPAddresses() (map[string][]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	results := make(map[string][]string)

	for _, iface := range interfaces {
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, address := range addresses {
			ipNet, ok := address.(*net.IPNet)
			if !ok {
				continue
			}

			ip := ipNet.IP.String()

			if ipNet.IP.To4() != nil {
				results[iface.Name] = append(
					results[iface.Name],
					"IPv4: "+ip,
				)
			} else {
				results[iface.Name] = append(
					results[iface.Name],
					"IPv6: "+ip,
				)
			}
		}
	}

	return results, nil
}
