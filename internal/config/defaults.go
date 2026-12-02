package config

func Default() *Config {
	return &Config{
		Monitor: MonitorConfig{
			RefreshInterval: 1,
		},
		Terminal: TerminalConfig{
			Color: true,
		},
	}
}
