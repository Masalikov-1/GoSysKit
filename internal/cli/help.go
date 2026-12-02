package cli

import "fmt"

func showHelp(topic string) {
	switch topic {
	case "":
		showMainHelp()
	case "system":
		showSystemHelp()
	case "files":
		showFilesHelp()
	case "process":
		showProcessHelp()
	case "monitor":
		showMonitorHelp()
	case "exec":
		showExecHelp()
	case "config":
		showConfigHelp()
	case "version":
		showVersionHelp()
	case "build":
		showBuildHelp()
	case "hardware":
		fmt.Println("  network  - Inspect network interfaces and statistics")
		showHardwareHelp()
	case "network":
		showNetworkHelp()
	default:
		Warning("Unknown help topic: " + topic)
		showMainHelp()
	}
}

func showMainHelp() {
	Header("GoSysKit HELP")

	Section("Available Commands")
	fmt.Println("  system   - Inspect system information")
	fmt.Println("  files    - Explore filesystem")
	fmt.Println("  process  - Process management")
	fmt.Println("  exec     - Execute system command")
	fmt.Println("  monitor  - Monitor system resources")
	fmt.Println("  hardware - Inspect hardware information")
	fmt.Println("  config   - Display configuration")
	fmt.Println("  version  - Display application version")
	fmt.Println("  build    - Display build metadata")
	fmt.Println("  help     - Display help information")

	Section("Help Topics")
	fmt.Println("  gsyskit help system")
	fmt.Println("  gsyskit help files")
	fmt.Println("  gsyskit help process")
	fmt.Println("  gsyskit help monitor")
	fmt.Println("  gsyskit help exec")
	fmt.Println("  gsyskit help hardware")
	fmt.Println("  gsyskit help network")
	fmt.Println("  gsyskit help config")
	fmt.Println("  gsyskit help version")
	fmt.Println("  gsyskit help build")

	Reset()
}

func showSystemHelp() {
	Header("SYSTEM HELP")
	Section("Description")
	fmt.Println("  Inspect operating system information.")
	Section("Usage")
	fmt.Println("  gsyskit system")
	Reset()
}

func showFilesHelp() {
	Header("FILES HELP")
	Section("Description")
	fmt.Println("  Explore filesystem information.")
	Section("Usage")
	fmt.Println("  gsyskit files")
	Reset()
}

func showProcessHelp() {
	Header("PROCESS HELP")
	Section("Description")
	fmt.Println("  Inspect and manage processes.")
	Section("Usage")
	fmt.Println("  gsyskit process <subcommand>")
	Section("Subcommands")
	fmt.Println("  self              - Inspect current process")
	fmt.Println("  list              - List running processes")
	fmt.Println("  exec <command>    - Execute a command")
	Section("Examples")
	fmt.Println("  gsyskit process self")
	fmt.Println("  gsyskit process list")
	fmt.Println("  gsyskit process exec uname -a")
	Reset()
}

func showMonitorHelp() {
	Header("MONITOR HELP")
	Section("Description")
	fmt.Println("  Monitor system resources.")
	Section("Usage")
	fmt.Println("  gsyskit monitor [--watch]")
	Section("Options")
	fmt.Println("  --watch    - Enable live resource monitoring")
	Section("Examples")
	fmt.Println("  gsyskit monitor")
	fmt.Println("  gsyskit monitor --watch")
	Reset()
}

func showExecHelp() {
	Header("EXECUTOR HELP")
	Section("Description")
	fmt.Println("  Execute external system commands.")
	Section("Usage")
	fmt.Println("  gsyskit exec <command> [arguments]")
	Section("Examples")
	fmt.Println("  gsyskit exec uname -a")
	fmt.Println("  gsyskit exec ls -la")
	fmt.Println("  gsyskit exec whoami")
	Reset()
}

func showHardwareHelp() {
	Header("HARDWARE INSPECTOR HELP")
	Section("Description")
	fmt.Println("  Inspect CPU, memory, and device information.")
	Section("Usage")
	fmt.Println("  gsyskit hardware [subcommand]")
	Section("Subcommands")
	fmt.Println("  cpu       - Inspect CPU information")
	fmt.Println("  memory    - Inspect memory information")
	fmt.Println("  device    - Inspect device and board information")
	Section("Examples")
	fmt.Println("  gsyskit hardware")
	fmt.Println("  gsyskit hardware cpu")
	fmt.Println("  gsyskit hardware memory")
	fmt.Println("  gsyskit hardware device")
	Reset()
}

func showConfigHelp() {
	Header("CONFIGURATION HELP")
	Section("Description")
	fmt.Println("  Display application configuration.")
	Section("Usage")
	fmt.Println("  gsyskit config")
	Reset()
}

func showVersionHelp() {
	Header("GoSysKit VERSION")
	Section("Description")
	fmt.Println("  Display application version and environment.")
	Section("Usage")
	fmt.Println("  gsyskit version")
	Section("Examples")
	fmt.Println("  gsyskit version")
	Reset()
}

func showBuildHelp() {
	Header("GoSysKit BUILD")
	Section("Description")
	fmt.Println("  Display build metadata and compiler environment.")
	Section("Usage")
	fmt.Println("  gsyskit build")
	Section("Information")
	fmt.Println("  Version")
	fmt.Println("  Git commit")
	fmt.Println("  Build date")
	fmt.Println("  Go runtime")
	fmt.Println("  Target platform")
	Reset()
}
func showNetworkHelp() {
	Header("NETWORK INSPECTOR HELP")
	Section("Description")
	fmt.Println("  Inspect network interfaces, IP addresses, and traffic statistics.")
	Section("Usage")
	fmt.Println("  gsyskit network [subcommand]")
	Section("Subcommands")
	fmt.Println("  ip       - Inspect IPv4 and IPv6 addresses")
	fmt.Println("  stats    - Inspect network traffic statistics")
	Section("Examples")
	fmt.Println("  gsyskit network")
	fmt.Println("  gsyskit network ip")
	fmt.Println("  gsyskit network stats")
	Reset()
}
