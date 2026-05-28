package vpngate

import (
	"encoding/base64"
	"testing"
)

func TestParseCSVParsesServersAndExtractsOpenVPNMetadata(t *testing.T) {
	ovpn := "client\ndev tun\nproto tcp\nremote 203.0.113.10 443\ncipher AES-128-CBC\nauth SHA1\n"
	encoded := base64.StdEncoding.EncodeToString([]byte(ovpn))
	raw := "*vpn servers\n#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\n" +
		"host1,203.0.113.10,42,11,120000000,Japan,JP,3,1000,10,999,2weeks,operator,message," + encoded + "\n"

	servers, err := ParseCSV([]byte(raw))
	if err != nil {
		t.Fatalf("ParseCSV returned error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	server := servers[0]
	if server.HostName != "host1" || server.CountryShort != "JP" || server.Score != 42 || server.PingMillis != 11 {
		t.Fatalf("parsed server mismatch: %+v", server)
	}

	if server.OpenVPN.Protocol != "tcp" || server.OpenVPN.RemoteHost != "203.0.113.10" || server.OpenVPN.RemotePort != "443" || server.OpenVPN.Cipher != "AES-128-CBC" || server.OpenVPN.Auth != "SHA1" {
		t.Fatalf("metadata mismatch: %+v", server.OpenVPN)
	}
}

func TestParseCSVSkipsRowsWithoutOpenVPNConfig(t *testing.T) {
	raw := "host1,203.0.113.10,42,11,120000000,Japan,JP,3,1000,10,999,2weeks,operator,message,\n"
	servers, err := ParseCSV([]byte(raw))
	if err != nil {
		t.Fatalf("ParseCSV returned error: %v", err)
	}

	if len(servers) != 0 {
		t.Fatalf("expected no selectable servers, got %d", len(servers))
	}
}
