package cli

import (
	"fmt"
	"runtime"
)

const (
	AppName      = "GoSysKit"
	AppVersion   = "0.1.0"
	VersionMajor = 0
	VersionMinor = 1
	VersionPatch = 0
)

func showVersion() {
	Header(AppName + " VERSION")

	Section("Application")
	fmt.Printf("Name    : %s\n", AppName)
	fmt.Printf("Version : v%s\n", AppVersion)

	Section("Version Components")
	fmt.Printf("Major   : %d\n", VersionMajor)
	fmt.Printf("Minor   : %d\n", VersionMinor)
	fmt.Printf("Patch   : %d\n", VersionPatch)

	Section("Environment")
	fmt.Printf("Platform: %s\n", platformName())
	fmt.Printf("GOOS    : %s\n", runtime.GOOS)
	fmt.Printf("GOARCH  : %s\n", runtime.GOARCH)
	fmt.Printf("Runtime : %s\n", runtime.Version())

	Reset()
}

func platformName() string {
	switch runtime.GOOS {
	case "android":
		return "Android"
	case "linux":
		return "Linux"
	case "windows":
		return "Windows"
	case "darwin":
		return "macOS"
	default:
		return runtime.GOOS
	}
}
