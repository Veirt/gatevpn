package nm

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPreflightPassesWhenNmcliRespondsAndPluginExists(t *testing.T) {
	dir := t.TempDir()
	plugin := filepath.Join(dir, "nm-openvpn-service.name")
	if err := os.WriteFile(plugin, []byte("[VPN Connection]\nname=openvpn\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	runner := &fakeRunner{outputs: []string{"running\n"}}
	manager := NewManager(runner, Options{PluginPaths: []string{plugin}})
	if err := manager.Preflight(context.Background()); err != nil {
		t.Fatalf("Preflight returned error: %v", err)
	}
}

func TestPreflightFailsWhenNetworkManagerIsNotRunning(t *testing.T) {
	dir := t.TempDir()
	plugin := filepath.Join(dir, "nm-openvpn-service.name")
	if err := os.WriteFile(plugin, []byte("[VPN Connection]\nname=openvpn\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	runner := &fakeRunner{outputs: []string{"stopped\n"}}
	manager := NewManager(runner, Options{PluginPaths: []string{plugin}})
	if err := manager.Preflight(context.Background()); err == nil {
		t.Fatal("expected preflight to fail")
	}
}
