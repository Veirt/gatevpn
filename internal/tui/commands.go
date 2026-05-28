package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m Model) preflightCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return preflightMsg{err: m.backend.Preflight(ctx)}
	}
}

func (m Model) cleanupCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return cleanupMsg{err: m.backend.CleanupStale(ctx)}
	}
}

func (m Model) loadServersCmd(force bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		list, err := m.source.List(ctx, force)
		return serverListMsg{list: list, err: err}
	}
}

func (m Model) connectCmd() tea.Cmd {
	server := m.selectedServer()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		conn, err := m.backend.Connect(ctx, server)
		return connectMsg{connection: conn, err: err}
	}
}

func (m Model) disconnectCmd() tea.Cmd {
	conn := m.connection
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return disconnectMsg{err: m.backend.Disconnect(ctx, conn)}
	}
}
