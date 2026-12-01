package monitor

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func Watch() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	var previous *CPUStats

	fmt.Print("\033[2J\033[H")

	for {
		select {
		case <-stop:
			fmt.Println("\n\nGoSysKit Live Monitor stopped.")
			return

		default:
			renderWatch(previous)

			current, err := readCPU()

			if err != nil {
				previous = nil
			} else {
				previous = &current
			}
		}

		select {
		case <-stop:
			fmt.Println("\n\nGoSysKit Live Monitor stopped.")
			return

		case <-ticker.C:
		}
	}
}

func renderWatch(previous *CPUStats) {
	fmt.Print("\033[H\033[2J")

	fmt.Println("=================================")
	fmt.Println("      GoSysKit LIVE MONITOR")
	fmt.Println("=================================")
	fmt.Println("Time :", time.Now().Format("15:04:05"))
	fmt.Println("Refresh : 1 second")

	// CPU MONITOR
	fmt.Println("\nCPU")
	fmt.Printf("  Logical CPUs : %d\n", runtime.NumCPU())

	current, err := readCPU()

	if err != nil {
		fmt.Println("  Usage        : Unavailable")
		fmt.Println("  Status       : Permission restricted")
	} else if previous == nil {
		fmt.Println("  Usage        : Sampling...")
	} else {
		totalDelta := current.Total - previous.Total
		idleDelta := current.Idle - previous.Idle

		if totalDelta > 0 && idleDelta <= totalDelta {
			usage := float64(totalDelta-idleDelta) /
				float64(totalDelta) * 100

			fmt.Printf("  Usage        : %.2f%%\n", usage)
		} else {
			fmt.Println("  Usage        : Unavailable")
		}
	}

	// MEMORY MONITOR
	memory, err := readMemory()

	fmt.Println("\nMEMORY")

	if err != nil {
		fmt.Println("  Status       : Unavailable")
		fmt.Println("  Error        :", err)
	} else {
		used := memory.Total - memory.Available

		fmt.Printf("  Total        : %.2f GB\n",
			float64(memory.Total)/1024/1024)

		fmt.Printf("  Available    : %.2f GB\n",
			float64(memory.Available)/1024/1024)

		fmt.Printf("  Used         : %.2f GB\n",
			float64(used)/1024/1024)

		fmt.Printf("  Usage        : %.2f%%\n",
			float64(used)/float64(memory.Total)*100)
	}

	// SWAP MONITOR
	fmt.Println("\nSWAP")

	if err == nil {
		swapUsed := memory.SwapTotal - memory.SwapFree

		fmt.Printf("  Total        : %.2f MB\n",
			float64(memory.SwapTotal)/1024)

		fmt.Printf("  Used         : %.2f MB\n",
			float64(swapUsed)/1024)

		fmt.Printf("  Free         : %.2f MB\n",
			float64(memory.SwapFree)/1024)
	} else {
		fmt.Println("  Status       : Unavailable")
	}

	// GO RUNTIME
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	fmt.Println("\nGO RUNTIME")
	fmt.Println("  OS           :", runtime.GOOS)
	fmt.Println("  Architecture :", runtime.GOARCH)
	fmt.Println("  Goroutines   :", runtime.NumGoroutine())

	fmt.Printf("  Heap Alloc   : %.2f MB\n",
		float64(mem.HeapAlloc)/1024/1024)

	fmt.Printf("  Heap Sys     : %.2f MB\n",
		float64(mem.HeapSys)/1024/1024)

	fmt.Println("\n=================================")
	fmt.Println("Press CTRL+C to exit")
}
