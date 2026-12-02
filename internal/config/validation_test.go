package config

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid configuration",
			config:  Default(),
			wantErr: false,
		},
		{
			name: "zero refresh interval",
			config: &Config{
				Monitor: MonitorConfig{
					RefreshInterval: 0,
				},
			},
			wantErr: true,
		},
		{
			name: "negative refresh interval",
			config: &Config{
				Monitor: MonitorConfig{
					RefreshInterval: -1,
				},
			},
			wantErr: true,
		},
		{
			name:    "nil configuration",
			config:  nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"Validate() error = %v, wantErr %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}
