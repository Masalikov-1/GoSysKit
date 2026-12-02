package config

import "fmt"

type Config struct {
	Monitor  MonitorConfig  `json:"monitor"`
	Terminal TerminalConfig `json:"terminal"`
}

type MonitorConfig struct {
	RefreshInterval int `json:"refresh_interval"`
}

type TerminalConfig struct {
	Color bool `json:"color"`
}

func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("configuration cannot be nil")
	}

	if c.Monitor.RefreshInterval <= 0 {
		return fmt.Errorf(
			"monitor.refresh_interval must be greater than 0",
		)
	}

	return nil
}
