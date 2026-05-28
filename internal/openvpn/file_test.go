package openvpn

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteTemporaryProfileUsesPrivatePermissions(t *testing.T) {
	dir := t.TempDir()
	path, err := WriteTemporaryProfile(dir, Profile{Name: "unsafe/name", Config: "client\n"})
	if err != nil {
		t.Fatalf("WriteTemporaryProfile returned error: %v", err)
	}

	if filepath.Dir(path) != dir {
		t.Fatalf("path %q not under %q", path, dir)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %o, want 0600", got)
	}
}
