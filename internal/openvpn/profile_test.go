package openvpn

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestDecodeEmbeddedProfileNormalizesVPNGateCipherCompatibility(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte("client\ncipher AES-128-CBC\nauth SHA1\n"))
	profile, err := DecodeEmbeddedProfile("vpngate-test", encoded)
	if err != nil {
		t.Fatalf("DecodeEmbeddedProfile returned error: %v", err)
	}

	assertContains(t, profile.Config, "cipher AES-128-CBC")
	assertContains(t, profile.Config, "data-ciphers AES-256-GCM:AES-128-GCM:AES-128-CBC")
	assertContains(t, profile.Config, "data-ciphers-fallback AES-128-CBC")
}

func TestNormalizeCipherCompatibilityDoesNotDuplicateExistingDirectives(t *testing.T) {
	config := "client\ncipher AES-128-CBC\ndata-ciphers AES-128-CBC\ndata-ciphers-fallback AES-128-CBC\n"
	normalized := NormalizeCipherCompatibility(config)
	if got := strings.Count(normalized, "data-ciphers "); got != 1 {
		t.Fatalf("expected one data-ciphers directive, got %d in %q", got, normalized)
	}

	if got := strings.Count(normalized, "data-ciphers-fallback "); got != 1 {
		t.Fatalf("expected one fallback directive, got %d in %q", got, normalized)
	}
}

func TestNormalizeCipherCompatibilityAddsLegacyCipherToExistingDataCiphers(t *testing.T) {
	normalized := NormalizeCipherCompatibility("client\ncipher AES-128-CBC\ndata-ciphers AES-256-GCM:AES-128-GCM\n")
	assertContains(t, normalized, "data-ciphers AES-256-GCM:AES-128-GCM:AES-128-CBC")
}

func assertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected %q to contain %q", haystack, needle)
	}
}
