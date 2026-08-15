package config

import (
	"os"
	"path/filepath"
	"runtime"
)

const appName = "ptncli"

// Dir returns the configuration directory for ptncli.
// macOS:   ~/Library/Application Support/ptncli
// Linux:   $XDG_CONFIG_HOME/ptncli (defaults to ~/.config/ptncli)
// Windows: %AppData%\ptncli
func Dir() (string, error) {
	var base string

	switch runtime.GOOS {
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, "Library", "Application Support")
	case "windows":
		base = os.Getenv("APPDATA")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, "AppData", "Roaming")
		}
	default: // Linux, FreeBSD, etc.
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".config")
		}
	}

	return filepath.Join(base, appName), nil
}

// FilePath returns the full path to the config file.
func FilePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}
