package process

import (
	"fmt"
	"os/exec"
)

func Execute(command string, args ...string) error {
	cmd := exec.Command(command, args...)

	output, err := cmd.CombinedOutput()

	fmt.Println()
	fmt.Println("\033[36m\033[1m=================================\033[0m")
	fmt.Println("\033[36m\033[1m       GoSysKit EXECUTOR\033[0m")
	fmt.Println("\033[36m\033[1m=================================\033[0m")

	fmt.Printf("Command: %s\n", command)

	if len(args) > 0 {
		fmt.Printf("Arguments: %v\n", args)
	}

	fmt.Println("---------------------------------")

	if len(output) > 0 {
		fmt.Print(string(output))
		if output[len(output)-1] != '\n' {
			fmt.Println()
		}
	}

	if err != nil {
		return fmt.Errorf("command %q failed: %w", command, err)
	}

	fmt.Println("---------------------------------")
	fmt.Println("\033[32m[SUCCESS] Execution completed.\033[0m")

	return nil
}
