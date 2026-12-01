package monitor

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type CPUStats struct {
	Total uint64
	Idle  uint64
}

type MemoryStats struct {
	Total     uint64
	Available uint64
	SwapTotal uint64
	SwapFree  uint64
}

func readCPU() (CPUStats, error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return CPUStats{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		return CPUStats{}, fmt.Errorf("unable to read CPU statistics")
	}

	fields := strings.Fields(scanner.Text())

	if len(fields) < 5 || fields[0] != "cpu" {
		return CPUStats{}, fmt.Errorf("invalid CPU statistics")
	}

	var stats CPUStats

	for i, field := range fields[1:] {
		value, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return CPUStats{}, err
		}

		stats.Total += value

		if i == 3 || i == 4 {
			stats.Idle += value
		}
	}

	return stats, nil
}

func readMemory() (MemoryStats, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryStats{}, err
	}
	defer file.Close()

	var stats MemoryStats

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		if len(fields) < 2 {
			continue
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		switch fields[0] {
		case "MemTotal:":
			stats.Total = value
		case "MemAvailable:":
			stats.Available = value
		case "SwapTotal:":
			stats.SwapTotal = value
		case "SwapFree:":
			stats.SwapFree = value
		}
	}

	if err := scanner.Err(); err != nil {
		return stats, err
	}

	if stats.Total == 0 {
		return stats, fmt.Errorf("memory information unavailable")
	}

	if stats.Available > stats.Total {
		stats.Available = stats.Total
	}

	if stats.SwapFree > stats.SwapTotal {
		stats.SwapFree = stats.SwapTotal
	}

	return stats, nil
}

func Inspect() {
	fmt.Println("=================================")
	fmt.Println("    GoSysKit RESOURCE MONITOR")
	fmt.Println("=================================")

	// CPU MONITOR
	fmt.Println("\nCPU")
	fmt.Printf("  Logical CPUs : %d\n", runtime.NumCPU())

	first, err := readCPU()

	if err != nil {
		fmt.Println("  Usage        : Unavailable")
		fmt.Println("  Status       : Permission restricted")
	} else {
		time.Sleep(500 * time.Millisecond)

		second, err := readCPU()

		if err != nil {
			fmt.Println("  Usage        : Unavailable")
		} else {
			totalDelta := second.Total - first.Total
			idleDelta := second.Idle - first.Idle

			if totalDelta > 0 && idleDelta <= totalDelta {
				usage := float64(totalDelta-idleDelta) /
					float64(totalDelta) * 100

				fmt.Printf("  Usage        : %.2f%%\n", usage)
			} else {
				fmt.Println("  Usage        : Unavailable")
			}
		}
	}

	// MEMORY MONITOR
	memory, err := readMemory()

	if err != nil {
		fmt.Println("\nMEMORY")
		fmt.Println("  Status       : Unavailable")
		fmt.Println("  Error        :", err)
	} else {
		used := memory.Total - memory.Available

		fmt.Println("\nMEMORY")
		fmt.Printf("  Total        : %.2f GB\n",
			float64(memory.Total)/1024/1024)
		fmt.Printf("  Available    : %.2f GB\n",
			float64(memory.Available)/1024/1024)
		fmt.Printf("  Used         : %.2f GB\n",
			float64(used)/1024/1024)

		fmt.Println("\nSWAP")
		fmt.Printf("  Total        : %.2f MB\n",
			float64(memory.SwapTotal)/1024)
		fmt.Printf("  Free         : %.2f MB\n",
			float64(memory.SwapFree)/1024)
	}

	// GO RUNTIME
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	fmt.Println("\nGO RUNTIME")
	fmt.Println("  OS           :", runtime.GOOS)
	fmt.Println("  Architecture :", runtime.GOARCH)
	fmt.Println("  Go Version   :", runtime.Version())
	fmt.Println("  Goroutines   :", runtime.NumGoroutine())

	fmt.Printf("  Heap Alloc   : %.2f MB\n",
		float64(mem.HeapAlloc)/1024/1024)

	fmt.Printf("  Heap Sys     : %.2f MB\n",
		float64(mem.HeapSys)/1024/1024)

	fmt.Println("\n=================================")
	fmt.Println("Resource inspection completed.")
}
