package app

import (
	"testing"

	"github.com/veirt/gatevpn/internal/vpngate"
)

func TestFilterServersUsesCaseInsensitiveSubstringAcrossUsefulFields(t *testing.T) {
	servers := []vpngate.Server{
		{HostName: "public-vpn-162", IP: "219.100.37.125", CountryLong: "Japan", CountryShort: "JP", OpenVPN: vpngate.OpenVPNMetadata{Protocol: "tcp"}},
		{HostName: "us-vpn", IP: "203.0.113.2", CountryLong: "United States", CountryShort: "US", OpenVPN: vpngate.OpenVPNMetadata{Protocol: "udp"}},
	}

	got := FilterServers(servers, "japan")
	if len(got) != 1 || got[0].HostName != "public-vpn-162" {
		t.Fatalf("unexpected filter result: %+v", got)
	}

	got = FilterServers(servers, "UDP")
	if len(got) != 1 || got[0].HostName != "us-vpn" {
		t.Fatalf("unexpected protocol filter result: %+v", got)
	}
}

func TestSortByScoreDescBreaksTiesByPing(t *testing.T) {
	servers := []vpngate.Server{{HostName: "slow", Score: 10, PingMillis: 50}, {HostName: "fast", Score: 10, PingMillis: 5}, {HostName: "best", Score: 20, PingMillis: 100}}
	SortByScoreDesc(servers)
	want := []string{"best", "fast", "slow"}
	for i := range want {
		if servers[i].HostName != want[i] {
			t.Fatalf("sort[%d] = %s, want %s; all=%+v", i, servers[i].HostName, want[i], servers)
		}
	}
}
