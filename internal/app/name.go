package app

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/veirt/gatevpn/internal/vpngate"
)

const ProfilePrefix = "gatevpn-"

var unsafeProfileNameRE = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func TemporaryProfileName(server vpngate.Server) string {
	parts := []string{server.HostName, server.IP, server.CountryShort}
	base := strings.Trim(strings.Join(parts, "-"), "-")
	base = unsafeProfileNameRE.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-.")
	if base == "" {
		base = "server"
	}

	name := ProfilePrefix + base
	if len(name) > 120 {
		name = name[:120]
	}

	return fmt.Sprintf("%s", name)
}
