package process

import (
	"fmt"
	"os"
	"strings"
)

func InspectSelf() {
	pid := os.Getpid()

	executable, err := os.Executable()
	if err != nil {
		executable = "Unknown"
	}

	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		fmt.Println("Cannot read process status:", err)
		return
	}

	fmt.Println("=================================")
	fmt.Println("       GoSysKit PROCESS")
	fmt.Println("=================================")

	fmt.Printf("Executable : %s\n", executable)
	fmt.Printf("PID        : %d\n", pid)

	fields := []string{
		"Name:",
		"State:",
		"PPid:",
		"VmRSS:",
		"Threads:",
	}

	for _, line := range strings.Split(string(status), "\n") {
		for _, field := range fields {
			if strings.HasPrefix(line, field) {
				fmt.Println(line)
				break
			}
		}
	}

	fmt.Println("=================================")
	fmt.Println("Process inspection completed.")
}
