package hardware

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type MemoryInfo struct {
	TotalKB     uint64
	AvailableKB uint64
	FreeKB      uint64
	SwapTotalKB uint64
	SwapFreeKB  uint64
}

func (i *Inspector) InspectMemory() (*MemoryInfo, error) {
	file, err := os.Open(filepath.Join(i.ProcRoot, "meminfo"))
	if err != nil {
		return nil, fmt.Errorf("failed to open meminfo: %w", err)
	}
	defer file.Close()

	info := &MemoryInfo{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		switch key {
		case "MemTotal":
			info.TotalKB = value
		case "MemAvailable":
			info.AvailableKB = value
		case "MemFree":
			info.FreeKB = value
		case "SwapTotal":
			info.SwapTotalKB = value
		case "SwapFree":
			info.SwapFreeKB = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read meminfo: %w", err)
	}

	if info.TotalKB == 0 {
		return nil, fmt.Errorf("MemTotal not found in meminfo")
	}

	return info, nil
}
