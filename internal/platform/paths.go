package platform

import (
	"os"
	"path/filepath"
)

type AppPaths struct{ DataDir, ConfigDir, StateDir string }

func Paths() (AppPaths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return AppPaths{}, err
	}
	xdg := func(key, fallback string) string {
		base := os.Getenv(key)
		if !filepath.IsAbs(base) {
			base = filepath.Join(home, fallback)
		}
		return filepath.Join(base, "mi-noticiero")
	}
	return AppPaths{xdg("XDG_DATA_HOME", ".local/share"), xdg("XDG_CONFIG_HOME", ".config"), xdg("XDG_STATE_HOME", ".local/state")}, nil
}
