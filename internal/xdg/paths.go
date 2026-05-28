package xdg

import (
	"fmt"
	"os"
	"path/filepath"
)

const AppName = "gatevpn"

type Paths struct {
	CacheDir   string
	RuntimeDir string
}

func Discover() (Paths, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve XDG cache directory: %w", err)
	}

	return Paths{
		CacheDir:   filepath.Join(cache, AppName),
		RuntimeDir: runtimeDir(),
	}, nil
}

func (p Paths) ServerCachePath() string { return filepath.Join(p.CacheDir, "servers.csv") }

func (p Paths) Ensure() error {
	if err := os.MkdirAll(p.CacheDir, 0o700); err != nil {
		return fmt.Errorf("create cache directory: %w", err)
	}

	if err := os.MkdirAll(p.RuntimeDir, 0o700); err != nil {
		return fmt.Errorf("create runtime directory: %w", err)
	}

	return nil
}

func runtimeDir() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, AppName)
	}

	return filepath.Join(os.TempDir(), AppName)
}
