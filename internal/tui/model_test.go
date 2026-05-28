package tui

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/veirt/gatevpn/internal/app"
	"github.com/veirt/gatevpn/internal/vpngate"
)

type fakeSource struct{ list vpngate.ServerList }

func (f fakeSource) List(context.Context, bool) (vpngate.ServerList, error) { return f.list, nil }

type fakeBackend struct{ preflightErr error }

func (f fakeBackend) Preflight(context.Context) error { return f.preflightErr }
func (fakeBackend) Connect(context.Context, vpngate.Server) (app.Connection, error) {
	return app.Connection{}, nil
}

func (fakeBackend) Disconnect(context.Context, app.Connection) error { return nil }
func (fakeBackend) CleanupStale(context.Context) error               { return nil }

func TestModelFiltersServersFromSlashInput(t *testing.T) {
	m := New(ModelOptions{Source: fakeSource{}, Backend: fakeBackend{}})
	m.servers = []vpngate.Server{{HostName: "jp", CountryLong: "Japan"}, {HostName: "us", CountryLong: "United States"}}
	m.applyFilter("jap")
	if len(m.filtered) != 1 || m.filtered[0].HostName != "jp" {
		t.Fatalf("filtered = %+v", m.filtered)
	}
}

func TestQuestionMarkTogglesHelp(t *testing.T) {
	model := New(ModelOptions{Source: fakeSource{}, Backend: fakeBackend{}})
	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Code: '?', Text: "?"}))
	m := updated.(Model)
	if !m.showHelp {
		t.Fatal("expected help to be visible")
	}
}

func TestPreflightFailureIsNotOverwrittenByServerList(t *testing.T) {
	model := New(ModelOptions{Source: fakeSource{}, Backend: fakeBackend{preflightErr: errors.New("missing nmcli")}})
	updated, cmd := model.Update(preflightMsg{err: errors.New("missing nmcli")})
	m := updated.(Model)
	if cmd != nil {
		t.Fatal("preflight failure should not schedule startup commands")
	}

	updated, _ = m.Update(serverListMsg{list: vpngate.ServerList{Servers: []vpngate.Server{{HostName: "server"}}}})
	m = updated.(Model)
	if m.status != statusFailed {
		t.Fatalf("status = %v, want failed", m.status)
	}
}

func TestCanConnectRequiresReadyRowsAndNoActiveConnection(t *testing.T) {
	model := New(ModelOptions{Source: fakeSource{}, Backend: fakeBackend{}})
	model.status = statusReady
	if model.canConnect() {
		t.Fatal("empty selection should not be connectable")
	}

	model.filtered = []vpngate.Server{{HostName: "server"}}
	if !model.canConnect() {
		t.Fatal("ready model with a row should be connectable")
	}

	model.connection = app.Connection{UUID: "abc"}
	if model.canConnect() {
		t.Fatal("active connection should block a second connect")
	}
}

func TestRefreshWhileConnectedPreservesConnectedStatus(t *testing.T) {
	model := New(ModelOptions{Source: fakeSource{}, Backend: fakeBackend{}})
	model.status = statusConnected
	model.connection = app.Connection{UUID: "abc"}
	updated, _ := model.Update(serverListMsg{list: vpngate.ServerList{Servers: []vpngate.Server{{HostName: "server"}}}})
	m := updated.(Model)
	if m.status != statusConnected {
		t.Fatalf("status = %v, want connected", m.status)
	}
}
