package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/veirt/gatevpn/internal/app"
	"github.com/veirt/gatevpn/internal/loader"
	"github.com/veirt/gatevpn/internal/vpngate"
)

type status int

const (
	statusStarting status = iota
	statusLoading
	statusReady
	statusConnecting
	statusConnected
	statusDisconnecting
	statusFailed
)

type ModelOptions struct {
	Source  app.ServerSource
	Backend app.VPNBackend
}

type Model struct {
	source              app.ServerSource
	backend             app.VPNBackend
	keys                keyMap
	help                help.Model
	loader              loader.Model
	table               table.Model
	filter              textinput.Model
	width, height       int
	servers, filtered   []vpngate.Server
	status              status
	message             string
	showHelp, filtering bool
	fatal               bool
	connection          app.Connection
}

func New(options ModelOptions) Model {
	columns := []table.Column{
		{Title: "Country", Width: 8},
		{Title: "Hostname", Width: 24},
		{Title: "Ping", Width: 7},
		{Title: "Speed", Width: 10},
		{Title: "Score", Width: 10},
		{Title: "Proto", Width: 6},
	}

	t := table.New(table.WithColumns(columns), table.WithFocused(true), table.WithHeight(12))

	input := textinput.New()
	input.Prompt = "Filter: "
	input.CharLimit = 80

	return Model{
		source:  options.Source,
		backend: options.Backend,
		keys:    newKeyMap(),
		help:    help.New(),
		loader:  loader.New(loader.BrailleWave, statusStyle),
		table:   t,
		filter:  input,
		status:  statusStarting,
		message: "starting",
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loader.Tick, m.preflightCmd(), m.cleanupCmd(), m.loadServersCmd(false))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
	case preflightMsg:
		if msg.err != nil {
			m.status = statusFailed
			m.fatal = true
			m.message = msg.err.Error()
			return m, nil
		}

		m.fatal = false
		if m.status == statusStarting {
			m.status = statusLoading
			m.message = "loading VPN Gate servers"
		}
	case cleanupMsg:
		if msg.err != nil {
			m.message = "stale cleanup warning: " + msg.err.Error()
		}
	case serverListMsg:
		if m.fatal {
			return m, nil
		}

		if msg.err != nil {
			m.status = statusFailed
			m.message = msg.err.Error()
			return m, nil
		}
		m.message = fmt.Sprintf("loaded %d servers from %s", len(msg.list.Servers), msg.list.Source)
		if msg.list.Warning != "" {
			m.message = msg.list.Warning
		}
		m.servers = append([]vpngate.Server(nil), msg.list.Servers...)
		app.SortByScoreDesc(m.servers)
		m.applyFilter(m.filter.Value())
		if m.connection.UUID != "" {
			m.status = statusConnected
		} else {
			m.status = statusReady
		}
	case connectMsg:
		if msg.err != nil {
			m.status = statusFailed
			m.message = msg.err.Error()
			return m, nil
		}
		m.connection = msg.connection
		m.status = statusConnected
		m.message = "connected to " + msg.connection.Server.HostName
	case disconnectMsg:
		if msg.err != nil {
			m.status = statusFailed
			m.message = msg.err.Error()
			return m, nil
		}
		m.connection = app.Connection{}
		m.status = statusReady
		m.message = "disconnected and cleaned up profile"
	case tea.KeyPressMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			if m.connection.UUID != "" {
				return m, tea.Sequence(m.disconnectCmd(), tea.Quit)
			}

			return m, tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.showHelp = !m.showHelp
		case key.Matches(msg, m.keys.Escape):
			m.showHelp = false
		case key.Matches(msg, m.keys.Filter):
			m.filtering = true
			cmd := m.filter.Focus()
			cmds = append(cmds, cmd)
		case key.Matches(msg, m.keys.Refresh):
			if m.connection.UUID == "" {
				m.status = statusLoading
				cmds = append(cmds, m.loader.Tick)
			}
			m.message = "refreshing server list"
			cmds = append(cmds, m.loadServersCmd(true))
		case key.Matches(msg, m.keys.Connect):
			if m.canConnect() {
				m.status = statusConnecting
				m.message = "connecting"
				cmds = append(cmds, m.loader.Tick, m.connectCmd())
			} else if len(m.filtered) == 0 {
				m.message = "no VPN Gate server selected"
			}
		case key.Matches(msg, m.keys.Disconnect):
			if m.connection.UUID != "" && m.status != statusDisconnecting {
				m.status = statusDisconnecting
				m.message = "disconnecting"
				cmds = append(cmds, m.loader.Tick, m.disconnectCmd())
			}
		}
	}

	var cmd tea.Cmd
	if m.isBusy() {
		m.loader, cmd = m.loader.Update(msg)
		cmds = append(cmds, cmd)
	}

	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) updateFilter(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Escape) {
		m.filtering = false
		m.filter.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter(m.filter.Value())
	return m, cmd
}

func (m Model) View() tea.View {
	if m.width > 0 && (m.width < 80 || m.height < 24) {
		return tea.NewView("terminal too small; please resize to at least 80x24\n")
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render("GateVPN") + "\n")
	b.WriteString(m.header() + "\n")
	if m.filtering {
		b.WriteString(m.filter.View() + "\n")
	} else {
		b.WriteString("Filter: " + emptyDash(m.filter.Value()) + "\n")
	}

	b.WriteString(panelStyle.Width(max(0, m.width-2)).Render(m.table.View()) + "\n")
	b.WriteString(statusStyle.Render(m.message) + "\n")
	if m.showHelp {
		b.WriteString(m.help.FullHelpView(m.keys.FullHelp()) + "\n")
	} else {
		b.WriteString(m.help.ShortHelpView(m.keys.ShortHelp()) + "\n")
	}

	return tea.NewView(b.String())
}

func (m *Model) applyFilter(query string) {
	m.filtered = app.FilterServers(m.servers, query)
	m.table.SetRows(rowsForServers(m.filtered))
}

func (m Model) selectedServer() vpngate.Server {
	idx := m.table.Cursor()
	if idx < 0 || idx >= len(m.filtered) {
		return vpngate.Server{}
	}

	return m.filtered[idx]
}

func (m Model) canConnect() bool {
	return m.status == statusReady && m.connection.UUID == "" && len(m.filtered) > 0
}

func (m *Model) resize() {
	h := m.height - 9
	if h < 5 {
		h = 5
	}

	m.table.SetHeight(h)
	if m.width > 0 {
		m.table.SetWidth(m.width - 4)
		m.filter.SetWidth(m.width - 12)
		m.help.SetWidth(m.width)
	}
}

func (m Model) header() string {
	return fmt.Sprintf(
		"Status: %s  Servers: %d  Backend: NetworkManager  Sort: Score ↓",
		m.statusText(),
		len(m.filtered),
	)
}

func (m Model) isBusy() bool {
	return m.status == statusStarting ||
		m.status == statusLoading ||
		m.status == statusConnecting ||
		m.status == statusDisconnecting
}

func (m Model) statusText() string {
	switch m.status {
	case statusLoading:
		return m.loader.View() + " Loading"
	case statusConnecting:
		return m.loader.View() + " Connecting"
	case statusConnected:
		return "● Connected"
	case statusDisconnecting:
		return m.loader.View() + " Disconnecting"
	case statusFailed:
		return "▲ Error"
	default:
		return "○ Disconnected"
	}
}

func rowsForServers(servers []vpngate.Server) []table.Row {
	rows := make([]table.Row, 0, len(servers))
	for _, s := range servers {
		rows = append(rows, table.Row{
			s.CountryShort,
			truncate(s.HostName, 24),
			fmt.Sprintf("%dms", s.PingMillis),
			formatSpeed(s.SpeedBps),
			fmt.Sprintf("%d", s.Score),
			strings.ToUpper(s.OpenVPN.Protocol),
		})
	}

	return rows
}

func formatSpeed(bps int64) string {
	if bps <= 0 {
		return "-"
	}

	return fmt.Sprintf("%.0f Mbps", float64(bps)/1000/1000)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	if n <= 1 {
		return string(r[:n])
	}

	return string(r[:n-1]) + "…"
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}

	return s
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

var titleStyle = lipgloss.NewStyle().Bold(true)
var panelStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("8"))
var statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
