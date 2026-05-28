package xdg

import (
	"path/filepath"
	"testing"
)

func TestServerCachePathUsesDiscoveredCacheDir(t *testing.T) {
	paths := Paths{CacheDir: filepath.Join("/tmp", "cache", AppName), RuntimeDir: filepath.Join("/tmp", "run", AppName)}
	want := filepath.Join("/tmp", "cache", AppName, "servers.csv")
	if got := paths.ServerCachePath(); got != want {
		t.Fatalf("ServerCachePath() = %q, want %q", got, want)
	}
}
