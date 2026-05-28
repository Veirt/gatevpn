package vpngate

import "time"

type Source string

const (
	SourceNetwork Source = "network"
	SourceCache   Source = "cache"
)

type ServerList struct {
	Servers   []Server
	Source    Source
	FetchedAt time.Time
	Warning   string
}
