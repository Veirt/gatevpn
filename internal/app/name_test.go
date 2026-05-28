package app

import (
	"strings"
	"testing"

	"github.com/veirt/gatevpn/internal/vpngate"
)

func TestTemporaryProfileNameIsStableSafeAndPrefixed(t *testing.T) {
	name := TemporaryProfileName(vpngate.Server{HostName: "public vpn/162", IP: "203.0.113.10", CountryShort: "JP"})
	if !strings.HasPrefix(name, "gatevpn-") {
		t.Fatalf("missing prefix: %q", name)
	}

	if strings.ContainsAny(name, " /") {
		t.Fatalf("name is not sanitized: %q", name)
	}
}
