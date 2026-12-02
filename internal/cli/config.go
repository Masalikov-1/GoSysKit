package cli

import (
	"fmt"

	"github.com/Masalikov-1/GoSysKit/internal/config"
)

func showConfig() {
	path, err := config.Path()
	if err != nil {
		fmt.Printf("[ERROR] Cannot determine config path: %v\n", err)
		return
	}

	cfg, err := config.LoadOrDefault(path)
	if err != nil {
		fmt.Printf("[ERROR] Cannot load configuration: %v\n", err)
		return
	}

	Header("GoSysKit CONFIGURATION")

	Section("Configuration File")
	fmt.Println("  Path:", path)

	Section("Monitor")
	fmt.Printf("  Refresh Interval: %d second(s)\n",
		cfg.Monitor.RefreshInterval)

	Section("Terminal")
	fmt.Printf("  Color: %t\n", cfg.Terminal.Color)

	Reset()
}
