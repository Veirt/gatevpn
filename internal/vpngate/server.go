package vpngate

import "strings"

// Server is one selectable VPN Gate relay with an embedded OpenVPN profile.
type Server struct {
	HostName            string
	IP                  string
	Score               int64
	PingMillis          int
	SpeedBps            int64
	CountryLong         string
	CountryShort        string
	NumVPNSessions      int
	UptimeSeconds       int64
	TotalUsers          int64
	TotalTrafficBytes   int64
	LogType             string
	Operator            string
	Message             string
	OpenVPNConfigBase64 string
	OpenVPN             OpenVPNMetadata
}

// OpenVPNMetadata contains safe-to-display directives extracted from the
// embedded OpenVPN profile.
type OpenVPNMetadata struct {
	Protocol   string
	RemoteHost string
	RemotePort string
	Cipher     string
	Auth       string
}

func (s Server) FilterText() string {
	parts := []string{
		s.CountryShort,
		s.CountryLong,
		s.HostName,
		s.IP,
		s.OpenVPN.Protocol,
		s.OpenVPN.RemotePort,
		s.OpenVPN.Cipher,
	}

	return strings.ToLower(strings.Join(parts, " "))
}
