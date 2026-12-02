package config

import (
	"os"
	"path/filepath"
)

func Path() (string, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(baseDir, "gsyskit", "config.json"), nil
}
