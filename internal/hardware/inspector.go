package hardware

type Inspector struct {
	ProcRoot string
	SysRoot  string
}

func New() *Inspector {
	return &Inspector{
		ProcRoot: "/proc",
		SysRoot:  "/sys",
	}
}
