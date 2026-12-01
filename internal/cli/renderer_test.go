package cli

import "testing"

func TestRendererFunctions(t *testing.T) {
	Header("GoSysKit TEST")
	Section("System")
	Success("Test successful")
	Warning("Test warning")
	Error("Test error")
	Info("Test information")
	Reset()
}
