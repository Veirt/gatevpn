// Package loader provides reusable braille loading animations for Bubble Tea views.
package loader

import (
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// SpinnerDef describes one reusable loading animation.
type SpinnerDef struct {
	Frames   []string
	Interval time.Duration
}

// Built-in spinner names. The frame sets mirror the braille-first style from
// references/cli-loaders while staying usable as plain terminal glyphs.
const (
	Braille     = "braille"
	BrailleWave = "braillewave"
	ScanLine    = "scanline"
	Line        = "line"
)

var definitions = map[string]SpinnerDef{
	Braille: {
		Frames:   []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		Interval: 80 * time.Millisecond,
	},
	BrailleWave: {
		Frames:   []string{"⠁⠈", "⠂⠐", "⠄⠠", "⡀⢀", "⢀⡀", "⠠⠄", "⠐⠂", "⠈⠁"},
		Interval: 90 * time.Millisecond,
	},
	ScanLine: {
		Frames:   []string{"⠉⠉⠉", "⠛⠛⠛", "⠿⠿⠿", "⣿⣿⣿", "⣶⣶⣶", "⣤⣤⣤", "⠤⠤⠤", "⠀⠀⠀"},
		Interval: 120 * time.Millisecond,
	},
	Line: {
		Frames:   []string{"⠁", "⠂", "⠄", "⡀", "⠄", "⠂"},
		Interval: 70 * time.Millisecond,
	},
}

// Definition returns a spinner definition by name, falling back to Braille.
func Definition(name string) SpinnerDef {
	def, ok := definitions[name]
	if !ok {
		return definitions[Braille]
	}

	return def
}

// Names returns the available spinner names.
func Names() []string {
	names := make([]string, 0, len(definitions))
	for name := range definitions {
		names = append(names, name)
	}

	return names
}

// Model wraps bubbles/spinner so the rest of the app depends on this small
// package instead of hard-coding animation frames in TUI state.
type Model struct {
	spinner spinner.Model
}

// New constructs a loader model using one of the named built-in definitions.
func New(name string, style lipgloss.Style) Model {
	def := Definition(name)
	return Model{
		spinner: spinner.New(
			spinner.WithSpinner(spinner.Spinner{Frames: def.Frames, FPS: def.Interval}),
			spinner.WithStyle(style),
		),
	}
}

// Tick starts or advances the loader animation.
func (m Model) Tick() tea.Msg { return m.spinner.Tick() }

// Update advances the loader when Bubble Tea delivers a spinner tick.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.spinner.Update(msg)
	m.spinner = next
	return m, cmd
}

// View renders the current loader frame.
func (m Model) View() string { return m.spinner.View() }
