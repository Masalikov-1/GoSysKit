package process

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Explore() {
	entries, err := os.ReadDir("/proc")

	if err != nil {
		fmt.Println("Cannot access /proc:", err)
		return
	}

	fmt.Println("=================================")
	fmt.Println("       GoSysKit PROCESS LIST")
	fmt.Println("=================================")

	count := 0

	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())

		if err != nil || !entry.IsDir() {
			continue
		}

		status, err := os.ReadFile(
			"/proc/" + entry.Name() + "/status",
		)

		if err != nil {
			continue
		}

		name := "Unknown"

		for _, line := range strings.Split(
			string(status), "\n",
		) {
			if strings.HasPrefix(line, "Name:") {
				name = strings.TrimSpace(
					strings.TrimPrefix(line, "Name:"),
				)
				break
			}
		}

		fmt.Printf("PID: %-8d NAME: %s\n", pid, name)
		count++
	}

	fmt.Println("---------------------------------")
	fmt.Printf("Visible processes: %d\n", count)
	fmt.Println("=================================")
}
