package tui

import tea "github.com/charmbracelet/bubbletea"

// MouseCompatModel wraps Model to enable two overlapping mouse tracking modes
// at startup:
//
//   - cell-motion tracking (1002), supported by PuTTY and most terminals;
//   - all-motion tracking (1003), supported by terminals that can report
//     hover movement.
//
// Both modes are requested. Terminals that support 1003 report all motion and
// hover works; terminals such as PuTTY ignore 1003 but keep 1002 active, so
// clicks, wheel input, and scrollbar dragging still work. Bubble Tea disables
// both modes on exit.
type MouseCompatModel struct {
	Model
}

// WrapMouseCompat attaches the compatibility mouse startup command.
func WrapMouseCompat(m Model) MouseCompatModel {
	return MouseCompatModel{Model: m}
}

// Init implements tea.Model.
func (m MouseCompatModel) Init() tea.Cmd {
	return tea.Batch(tea.EnableMouseAllMotion, m.Model.Init())
}

// Update implements tea.Model while preserving the wrapper type.
func (m MouseCompatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.Model.Update(msg)
	if updated, ok := next.(Model); ok {
		m.Model = updated
	}
	return m, cmd
}

// View implements tea.Model.
func (m MouseCompatModel) View() string { return m.Model.View() }
