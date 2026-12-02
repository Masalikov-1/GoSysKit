package hardware

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type CPUInfo struct {
	Architecture        string
	Model               string
	Hardware            string
	ProcessorCount      int
	CurrentFrequencyMHz float64
	MaxFrequencyMHz     float64
}

func (i *Inspector) InspectCPU() (*CPUInfo, error) {
	file, err := os.Open(filepath.Join(i.ProcRoot, "cpuinfo"))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info := &CPUInfo{
		Architecture: runtime.GOARCH,
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch strings.ToLower(key) {
		case "processor":
			info.ProcessorCount++

		case "model name":
			if info.Model == "" {
				info.Model = value
			}

		case "hardware":
			if info.Hardware == "" {
				info.Hardware = value
			}

		case "model":
			if info.Model == "" {
				info.Model = value
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if info.ProcessorCount == 0 {
		info.ProcessorCount = runtime.NumCPU()
	}

	if info.Model == "" {
		info.Model = info.Hardware
	}

	info.CurrentFrequencyMHz = readFrequency(
		filepath.Join(
			i.SysRoot,
			"devices/system/cpu/cpu0/cpufreq/scaling_cur_freq",
		),
	)

	info.MaxFrequencyMHz = readFrequency(
		filepath.Join(
			i.SysRoot,
			"devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq",
		),
	)

	return info, nil
}

func readFrequency(path string) float64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	value, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
	if err != nil {
		return 0
	}

	return value / 1000
}
