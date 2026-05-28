package openvpn

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
)

const (
	DefaultUsername      = "vpn"
	DefaultPassword      = "vpn"
	LegacyVPNGateCipher  = "AES-128-CBC"
	PreferredDataCiphers = "AES-256-GCM:AES-128-GCM:AES-128-CBC"
)

var directiveRE = regexp.MustCompile(`^\s*([^#;\s]+)\s+(.+?)\s*$`)

// Profile is a normalized OpenVPN client profile ready to import into NetworkManager.
type Profile struct {
	Name   string
	Config string
}

// DecodeEmbeddedProfile decodes VPN Gate's Base64 OpenVPN profile and normalizes
// it for modern OpenVPN clients while preserving VPN Gate compatibility.
func DecodeEmbeddedProfile(name, encoded string) (Profile, error) {
	if strings.TrimSpace(name) == "" {
		return Profile{}, fmt.Errorf("profile name is required")
	}

	if strings.TrimSpace(encoded) == "" {
		return Profile{}, fmt.Errorf("embedded OpenVPN config is empty")
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return Profile{}, fmt.Errorf("decode OpenVPN config: %w", err)
	}

	config := strings.ReplaceAll(string(decoded), "\r\n", "\n")
	return Profile{Name: name, Config: NormalizeCipherCompatibility(config)}, nil
}

// NormalizeCipherCompatibility ensures VPN Gate's legacy AES-128-CBC profiles
// remain connectable on OpenVPN 2.5+ / 2.6+ clients. It avoids the newer DEFAULT
// keyword so generated profiles work on older OpenVPN versions too.
func NormalizeCipherCompatibility(config string) string {
	config = strings.ReplaceAll(config, "\r\n", "\n")
	legacyCipher := findDirective(config, "cipher")
	if legacyCipher == "" {
		legacyCipher = LegacyVPNGateCipher
	}

	lines := splitLinesPreserve(config)
	lines, hasDataCiphers := ensureDirectiveValue(lines, "data-ciphers", func(current string) string {
		if current == "" {
			return dataCiphersWithLegacy(PreferredDataCiphers, legacyCipher)
		}

		return dataCiphersWithLegacy(current, legacyCipher)
	})
	if !hasDataCiphers {
		lines = append(lines, "data-ciphers "+dataCiphersWithLegacy(PreferredDataCiphers, legacyCipher))
	}

	if findDirective(config, "data-ciphers-fallback") == "" {
		lines = append(lines, "data-ciphers-fallback "+legacyCipher)
	}

	return strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
}

func ExtractMetadata(config string) map[string]string {
	result := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(config))
	for scanner.Scan() {
		matches := directiveRE.FindStringSubmatch(scanner.Text())
		if len(matches) != 3 {
			continue
		}

		key := strings.ToLower(matches[1])
		if _, exists := result[key]; !exists {
			result[key] = strings.TrimSpace(matches[2])
		}
	}

	return result
}

func findDirective(config, name string) string {
	return ExtractMetadata(config)[strings.ToLower(name)]
}

func splitLinesPreserve(config string) []string {
	trimmed := strings.TrimRight(config, "\n")
	if trimmed == "" {
		return nil
	}

	return strings.Split(trimmed, "\n")
}

func ensureDirectiveValue(lines []string, name string, value func(current string) string) ([]string, bool) {
	for i, line := range lines {
		matches := directiveRE.FindStringSubmatch(line)
		if len(matches) != 3 || !strings.EqualFold(matches[1], name) {
			continue
		}
		lines[i] = name + " " + value(strings.TrimSpace(matches[2]))
		return lines, true
	}

	return lines, false
}

func dataCiphersWithLegacy(list, legacy string) string {
	for _, item := range strings.Split(list, ":") {
		if strings.EqualFold(strings.TrimSpace(item), legacy) {
			return list
		}
	}

	return strings.TrimRight(list, ":") + ":" + legacy
}
