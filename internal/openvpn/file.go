package openvpn

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var unsafeNameRE = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func WriteTemporaryProfile(dir string, profile Profile) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("runtime directory is required")
	}

	if strings.TrimSpace(profile.Config) == "" {
		return "", fmt.Errorf("OpenVPN config is required")
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create runtime directory: %w", err)
	}

	name := sanitizeFileName(profile.Name)
	if name == "" {
		name = "profile"
	}

	path := filepath.Join(dir, name+".ovpn")
	if err := os.WriteFile(path, []byte(profile.Config), 0o600); err != nil {
		return "", fmt.Errorf("write temporary OpenVPN profile: %w", err)
	}

	return path, nil
}

func sanitizeFileName(name string) string {
	name = strings.Trim(unsafeNameRE.ReplaceAllString(name, "-"), "-.")
	if len(name) > 120 {
		name = name[:120]
	}

	return name
}
