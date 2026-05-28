package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/veirt/gatevpn/internal/nm"
	"github.com/veirt/gatevpn/internal/tui"
	"github.com/veirt/gatevpn/internal/version"
	"github.com/veirt/gatevpn/internal/vpngate"
	"github.com/veirt/gatevpn/internal/xdg"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version.Version)
		return
	}

	paths, err := xdg.Discover()
	if err != nil {
		fatal(err)
	}

	if err := paths.Ensure(); err != nil {
		fatal(err)
	}

	client := vpngate.NewClient(vpngate.ClientOptions{CachePath: paths.ServerCachePath()})
	manager := nm.NewManager(nm.ExecRunner{}, nm.Options{})
	backend := nm.NewBackend(manager, paths.RuntimeDir)
	model := tui.New(tui.ModelOptions{Source: client, Backend: backend})
	program := tea.NewProgram(model)
	if _, err := program.Run(); err != nil {
		fatal(err)
	}
}

func fatal(err error) { fmt.Fprintln(os.Stderr, "gatevpn:", err); os.Exit(1) }
