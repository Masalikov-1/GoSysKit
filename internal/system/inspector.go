package system

import (
	"fmt"
	"os"
	"runtime"
)

func Inspect() {
	hostname, err := os.Hostname()

	if err != nil {
		hostname = "Unknown"
	}

	fmt.Println("=================================")
	fmt.Println("          GoSysKit v0.1")
	fmt.Println("         SYSTEM INSPECTOR")
	fmt.Println("=================================")

	fmt.Printf("OS              : %s\n", runtime.GOOS)
	fmt.Printf("Architecture    : %s\n", runtime.GOARCH)
	fmt.Printf("CPU Cores       : %d\n", runtime.NumCPU())
	fmt.Printf("Go Version      : %s\n", runtime.Version())
	fmt.Printf("Compiler        : %s\n", runtime.Compiler)
	fmt.Printf("Hostname        : %s\n", hostname)

	fmt.Println("=================================")
	fmt.Println("System inspection completed.")
}
