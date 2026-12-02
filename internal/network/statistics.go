package network

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type NetworkStats struct {
	Interface string
	RXBytes   uint64
	TXBytes   uint64
	RXPackets uint64
	TXPackets uint64
	RXErrors  uint64
	TXErrors  uint64
	Status    string
}

func (i *Inspector) InspectStatistics() ([]NetworkStats, error) {
	root := filepath.Join(i.SysRoot, "class", "net")

	entries, err := os.ReadDir(root)
	if err == nil {
		results := make([]NetworkStats, 0, len(entries))

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			interfaceName := entry.Name()
			statsPath := filepath.Join(
				root,
				interfaceName,
				"statistics",
			)

			stats := NetworkStats{
				Interface: interfaceName,
				RXBytes:   readStat(statsPath, "rx_bytes"),
				TXBytes:   readStat(statsPath, "tx_bytes"),
				RXPackets: readStat(statsPath, "rx_packets"),
				TXPackets: readStat(statsPath, "tx_packets"),
				RXErrors:  readStat(statsPath, "rx_errors"),
				TXErrors:  readStat(statsPath, "tx_errors"),
			}

			results = append(results, stats)
		}

		return results, nil
	}

	procPath := filepath.Join(i.ProcRoot, "net", "dev")
	results, procErr := inspectProcNetDev(procPath)

	if procErr == nil {
		return results, nil
	}

	if errors.Is(procErr, os.ErrPermission) {
		return unavailableStatistics()
	}

	return nil, fmt.Errorf(
		"unable to read sysfs and proc network statistics: %w",
		procErr,
	)
}

func unavailableStatistics() ([]NetworkStats, error) {
	interfaces, err := netInterfaces()
	if err != nil {
		return nil, err
	}

	results := make([]NetworkStats, 0, len(interfaces))

	for _, iface := range interfaces {
		results = append(results, NetworkStats{
			Interface: iface,
			Status:    "Permission restricted",
		})
	}

	return results, nil
}

func netInterfaces() ([]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(interfaces))

	for _, iface := range interfaces {
		names = append(names, iface.Name)
	}

	return names, nil
}

func inspectProcNetDev(path string) ([]NetworkStats, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []NetworkStats

	scanner := bufio.NewScanner(file)

	for line := 0; line < 2; line++ {
		if !scanner.Scan() {
			return nil, fmt.Errorf("invalid /proc/net/dev format")
		}
	}

	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), ":", 2)

		if len(parts) != 2 {
			continue
		}

		interfaceName := strings.TrimSpace(parts[0])
		fields := strings.Fields(parts[1])

		if len(fields) < 16 {
			continue
		}

		values := make([]uint64, 16)
		valid := true

		for index, field := range fields[:16] {
			value, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				valid = false
				break
			}

			values[index] = value
		}

		if !valid {
			continue
		}

		results = append(results, NetworkStats{
			Interface: interfaceName,
			RXBytes:   values[0],
			RXPackets: values[1],
			RXErrors:  values[2],
			TXBytes:   values[8],
			TXPackets: values[9],
			TXErrors:  values[10],
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func readStat(root, filename string) uint64 {
	path := filepath.Join(root, filename)

	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	value, err := strconv.ParseUint(
		strings.TrimSpace(string(data)),
		10,
		64,
	)

	if err != nil {
		return 0
	}

	return value
}
