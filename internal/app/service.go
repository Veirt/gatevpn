package app

import (
	"context"

	"github.com/veirt/gatevpn/internal/vpngate"
)

type ServerSource interface {
	List(ctx context.Context, forceRefresh bool) (vpngate.ServerList, error)
}

type VPNBackend interface {
	Preflight(ctx context.Context) error
	Connect(ctx context.Context, server vpngate.Server) (Connection, error)
	Disconnect(ctx context.Context, connection Connection) error
	CleanupStale(ctx context.Context) error
}

type Connection struct {
	UUID   string
	Name   string
	Server vpngate.Server
}
