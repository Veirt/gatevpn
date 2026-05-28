package app

import (
	"sort"
	"strings"

	"github.com/veirt/gatevpn/internal/vpngate"
)

func FilterServers(servers []vpngate.Server, query string) []vpngate.Server {
	query = strings.ToLower(strings.TrimSpace(query))
	filtered := make([]vpngate.Server, 0, len(servers))
	for _, server := range servers {
		if query == "" || strings.Contains(server.FilterText(), query) {
			filtered = append(filtered, server)
		}
	}

	return filtered
}

func SortByScoreDesc(servers []vpngate.Server) {
	sort.SliceStable(servers, func(i, j int) bool {
		if servers[i].Score == servers[j].Score {
			return servers[i].PingMillis < servers[j].PingMillis
		}

		return servers[i].Score > servers[j].Score
	})
}
