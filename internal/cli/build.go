package cli

import (
	"fmt"
	"runtime"
)

var (
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func showBuildInfo() {
	Header("GoSysKit BUILD")

	Section("Application")
	fmt.Printf("Name        : %s\n", AppName)
	fmt.Printf("Version     : v%s\n", AppVersion)

	Section("Build Information")
	fmt.Printf("Git Commit  : %s\n", GitCommit)
	fmt.Printf("Build Date  : %s\n", BuildDate)

	Section("Environment")
	fmt.Printf("Go Version  : %s\n", runtime.Version())
	fmt.Printf("Platform    : %s/%s\n", runtime.GOOS, runtime.GOARCH)

	Reset()
}
