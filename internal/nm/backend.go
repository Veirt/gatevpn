package nm

import (
	"context"
	"fmt"
	"os"

	"github.com/veirt/gatevpn/internal/app"
	"github.com/veirt/gatevpn/internal/openvpn"
	"github.com/veirt/gatevpn/internal/vpngate"
)

type Backend struct {
	manager    *Manager
	runtimeDir string
}

func NewBackend(manager *Manager, runtimeDir string) *Backend {
	return &Backend{manager: manager, runtimeDir: runtimeDir}
}

func (b *Backend) Preflight(ctx context.Context) error { return b.manager.Preflight(ctx) }

func (b *Backend) CleanupStale(ctx context.Context) error { return b.manager.CleanupStale(ctx) }

func (b *Backend) Connect(ctx context.Context, server vpngate.Server) (app.Connection, error) {
	name := app.TemporaryProfileName(server)
	profile, err := openvpn.DecodeEmbeddedProfile(name, server.OpenVPNConfigBase64)
	if err != nil {
		return app.Connection{}, err
	}

	path, err := openvpn.WriteTemporaryProfile(b.runtimeDir, profile)
	if err != nil {
		return app.Connection{}, err
	}

	defer func() { _ = os.Remove(path) }()

	uuid, err := b.manager.ImportOpenVPN(ctx, TemporaryProfile{
		Name:           name,
		ConfigPath:     path,
		Username:       openvpn.DefaultUsername,
		Password:       openvpn.DefaultPassword,
		DataCiphers:    openvpn.PreferredDataCiphers,
		FallbackCipher: openvpn.LegacyVPNGateCipher,
	})
	if err != nil {
		return app.Connection{}, err
	}

	if err := b.manager.Up(ctx, uuid); err != nil {
		_ = b.manager.RemoveData(ctx, uuid, "data-ciphers-fallback")
		if retryErr := b.manager.Up(ctx, uuid); retryErr != nil {
			_ = b.manager.Delete(ctx, uuid)
			return app.Connection{}, fmt.Errorf("connect temporary VPN profile: %w", err)
		}
	}

	return app.Connection{UUID: uuid, Name: name, Server: server}, nil
}

func (b *Backend) Disconnect(ctx context.Context, connection app.Connection) error {
	if connection.UUID == "" {
		return nil
	}

	_ = b.manager.Down(ctx, connection.UUID)
	return b.manager.Delete(ctx, connection.UUID)
}
