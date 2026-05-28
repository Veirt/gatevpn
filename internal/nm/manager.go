package nm

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const profilePrefix = "gatevpn-"

var uuidRE = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

type Options struct {
	PluginPaths []string
}

type Manager struct {
	runner      CommandRunner
	pluginPaths []string
}

type TemporaryProfile struct {
	Name           string
	ConfigPath     string
	Username       string
	Password       string
	DataCiphers    string
	FallbackCipher string
}

func NewManager(runner CommandRunner, options Options) *Manager {
	if runner == nil {
		runner = ExecRunner{}
	}

	paths := options.PluginPaths
	if len(paths) == 0 {
		paths = defaultOpenVPNPluginPaths()
	}

	return &Manager{runner: runner, pluginPaths: paths}
}

func (m *Manager) Preflight(ctx context.Context) error {
	if _, err := m.runner.LookPath("nmcli"); err != nil {
		return fmt.Errorf("nmcli is not installed")
	}

	if stdout, stderr, err := m.runner.Run(ctx, "nmcli", "-t", "-f", "RUNNING", "general"); err != nil {
		return CommandError{Operation: "check NetworkManager status", Stdout: stdout, Stderr: stderr, Err: err}
	} else if strings.TrimSpace(stdout) != "running" {
		return fmt.Errorf("NetworkManager is not running")
	}

	if !m.hasOpenVPNPlugin() {
		return fmt.Errorf(
			"NetworkManager OpenVPN plugin is not installed; install network-manager-openvpn / NetworkManager-openvpn",
		)
	}

	return nil
}

func (m *Manager) ImportOpenVPN(ctx context.Context, profile TemporaryProfile) (string, error) {
	if strings.TrimSpace(profile.ConfigPath) == "" {
		return "", fmt.Errorf("OpenVPN config path is required")
	}

	stdout, stderr, err := m.runner.Run(
		ctx,
		"nmcli",
		"connection", "import",
		"--temporary",
		"type", "openvpn",
		"file", profile.ConfigPath,
	)
	if err != nil {
		return "", CommandError{Operation: "import OpenVPN profile", Stdout: stdout, Stderr: stderr, Err: err}
	}

	uuid, ok := parseUUID(stdout)
	if !ok {
		return "", fmt.Errorf("NetworkManager import did not report a UUID: %s", strings.TrimSpace(stdout))
	}

	args := []string{
		"connection", "modify",
		"uuid", uuid,
		"connection.id", profile.Name,
		"connection.autoconnect", "no",
	}

	if profile.Username != "" {
		args = append(args, "+vpn.data", "username="+profile.Username)
	}

	if profile.Password != "" {
		args = append(args, "+vpn.data", "password-flags=0", "+vpn.secrets", "password="+profile.Password)
	}

	if profile.DataCiphers != "" {
		args = append(args, "+vpn.data", "data-ciphers="+profile.DataCiphers)
	}

	if stdout, stderr, err = m.runner.Run(ctx, "nmcli", args...); err != nil {
		_ = m.Delete(ctx, uuid)
		return "", CommandError{Operation: "configure OpenVPN profile", Stdout: stdout, Stderr: stderr, Err: err}
	}

	if profile.FallbackCipher != "" {
		_ = m.SetData(ctx, uuid, "data-ciphers-fallback", profile.FallbackCipher)
	}

	return uuid, nil
}

func (m *Manager) Up(ctx context.Context, uuid string) error {
	return m.simple(ctx, "connect", "connection", "up", "uuid", uuid)
}

func (m *Manager) Down(ctx context.Context, uuid string) error {
	return m.simple(ctx, "disconnect", "connection", "down", "uuid", uuid)
}

func (m *Manager) Delete(ctx context.Context, uuid string) error {
	return m.simple(ctx, "delete", "connection", "delete", "uuid", uuid)
}

func (m *Manager) SetData(ctx context.Context, uuid, key, value string) error {
	return m.simple(ctx, "set VPN data", "connection", "modify", "uuid", uuid, "+vpn.data", key+"="+value)
}

func (m *Manager) RemoveData(ctx context.Context, uuid, key string) error {
	return m.simple(ctx, "remove VPN data", "connection", "modify", "uuid", uuid, "-vpn.data", key)
}

func (m *Manager) CleanupStale(ctx context.Context) error {
	stdout, stderr, err := m.runner.Run(ctx, "nmcli", "-t", "-f", "UUID,NAME,TYPE", "connection", "show")
	if err != nil {
		return CommandError{Operation: "list NetworkManager profiles", Stdout: stdout, Stderr: stderr, Err: err}
	}

	for _, line := range strings.Split(stdout, "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 3 || fields[2] != "vpn" || !strings.HasPrefix(fields[1], profilePrefix) {
			continue
		}
		_ = m.Delete(ctx, fields[0])
	}

	return nil
}

func (m *Manager) simple(ctx context.Context, operation string, args ...string) error {
	stdout, stderr, err := m.runner.Run(ctx, "nmcli", args...)
	if err != nil {
		return CommandError{Operation: operation, Stdout: stdout, Stderr: stderr, Err: err}
	}

	return nil
}

func parseUUID(output string) (string, bool) {
	match := uuidRE.FindString(output)
	return match, match != ""
}

func (m *Manager) hasOpenVPNPlugin() bool {
	for _, p := range m.pluginPaths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}

	return false
}

func defaultOpenVPNPluginPaths() []string {
	return []string{
		"/usr/lib/NetworkManager/VPN/nm-openvpn-service.name",
		"/usr/lib64/NetworkManager/VPN/nm-openvpn-service.name",
		"/etc/NetworkManager/VPN/nm-openvpn-service.name",
	}
}
