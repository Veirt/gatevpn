package tui

import (
	"github.com/veirt/gatevpn/internal/app"
	"github.com/veirt/gatevpn/internal/vpngate"
)

type serverListMsg struct {
	list vpngate.ServerList
	err  error
}
type preflightMsg struct{ err error }
type cleanupMsg struct{ err error }
type connectMsg struct {
	connection app.Connection
	err        error
}
type disconnectMsg struct{ err error }
