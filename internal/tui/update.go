package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Update implements tea.Model. It is pure and testable without a terminal.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resetMouseInteraction()
		// Geometry depends on terminal size: keep the list cursor visible and
		// clamp any open modal's scroll offset to its new viewport.
		m.ensureCursorVisible()
		m.normalizeInfoOffset()
		m.normalizeErrorOffset()
		return m, nil
	case summarizeChunkDoneMsg:
		cmd := m.applyResummarize(msg)
		return m, cmd
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.BatchMsg:
		var cmds []tea.Cmd
		for _, c := range msg {
			if c != nil {
				mResult, cmdResult := m.Update(c())
				if newM, ok := mResult.(Model); ok {
					m = newM
				}
				if cmdResult != nil {
					cmds = append(cmds, cmdResult)
				}
			}
		}
		if len(cmds) == 1 {
			return m, cmds[0]
		}
		return m, tea.Batch(cmds...)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Any keyboard input ends a pending double-click gesture.
	m.lastClick = clickRecord{}
	switch m.mode {
	case modeFilter:
		return m.handleFilterKey(msg)
	case modeConfirmDelete:
		return m.handleConfirmKey(msg)
	case modeInfo:
		return m.handleInfoKey(msg)
	case modeError:
		return m.handleErrorKey(msg)
	case modeEditDesc:
		return m.handleEditDescKey(msg)
	default:
		return m.handleNormalKey(msg)
	}
}

func (m Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	keyNav := false
	switch msg.String() {
	case "q", "ctrl+c":
		return m.performAction(actQuit)
	case "up", "k":
		m.moveCursor(-1)
		keyNav = true
	case "down", "j":
		m.moveCursor(1)
		keyNav = true
	case "pgup", "ctrl+u":
		m.moveCursor(-m.listHeight())
		keyNav = true
	case "pgdown", "ctrl+d":
		m.moveCursor(m.listHeight())
		keyNav = true
	case "home", "g":
		m.cursor = 0
		m.offset = 0
		keyNav = true
	case "end", "G":
		m.cursor = len(m.filtered()) - 1
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.ensureCursorVisible()
		keyNav = true
	case " ":
		return m.performAction(actMark)
	case "enter":
		return m.performAction(actResume)
	case "/":
		return m.performAction(actFilter)
	case "i":
		return m.performAction(actInfo)
	case "e":
		return m.performAction(actError)
	case "m":
		return m.performAction(actEdit)
	case "r":
		return m.performAction(actResummarize)
	case "d":
		return m.performAction(actDeletePrompt)
	}
	if keyNav {
		m.selectionAnchor = m.anchorAfterCursorMove()
	}
	return m, nil
}

func (m Model) handleEditDescKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return m.performAction(actCancelEdit)
	case "enter":
		return m.performAction(actSaveEdit)
	default:
		var cmd tea.Cmd
		m.editInput, cmd = m.editInput.Update(msg)
		return m, cmd
	}
}

func (m Model) handleInfoKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "down", "j":
		m.scrollInfo(1)
	case "up", "k":
		m.scrollInfo(-1)
	case "pgdown", "ctrl+d":
		m.scrollInfo(8)
	case "pgup", "ctrl+u":
		m.scrollInfo(-8)
	case "home", "g":
		m.infoOffset = 0
	case "end", "G":
		m.infoOffset = m.infoMaxOffset()
	default:
		return m.performAction(actCloseModal)
	}
	return m, nil
}

func (m Model) handleErrorKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "down", "j":
		m.scrollError(1)
	case "up", "k":
		m.scrollError(-1)
	case "pgdown", "ctrl+d":
		m.scrollError(10)
	case "pgup", "ctrl+u":
		m.scrollError(-10)
	case "home", "g":
		m.errOffset = 0
	case "end", "G":
		m.errOffset = m.errorMaxOffset()
	case "esc", "q", "enter", "e":
		return m.performAction(actCloseModal)
	}
	return m, nil
}

func (m Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	keyNav := false
	switch msg.String() {
	case "ctrl+c":
		return m.performAction(actQuit)
	case "esc":
		return m.performFooterAction(actActionClearFilter)
	case "enter":
		return m.performFooterAction(actActionApplyFilter)
	case "up":
		m.moveCursor(-1)
		keyNav = true
	case "down":
		m.moveCursor(1)
		keyNav = true
	case "pgup":
		m.moveCursor(-m.listHeight())
		keyNav = true
	case "pgdown":
		m.moveCursor(m.listHeight())
		keyNav = true
	case "tab", "ctrl+i", "alt+i":
		return m.performAction(actInfo)
	case "backspace":
		if len(m.filter) > 0 {
			r := []rune(m.filter)
			m.filter = string(r[:len(r)-1])
			m.cursor = 0
			m.offset = 0
			m.selectionAnchor = ""
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.filter += string(msg.Runes)
			m.cursor = 0
			m.offset = 0
			m.selectionAnchor = ""
		}
	}
	if keyNav {
		m.selectionAnchor = m.anchorAfterCursorMove()
	}
	return m, nil
}

func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		return m.performAction(actConfirmDelete)
	}
	return m.performAction(actCancelConfirm)
}

// moveCursor moves the cursor by delta, clamped to the filtered list, and
// keeps the offset so the cursor stays visible.
func (m *Model) moveCursor(delta int) {
	n := len(m.filtered())
	if n == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
	m.ensureCursorVisible()
}

func (m *Model) ensureCursorVisible() {
	n := len(m.filtered())
	if n == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
	lh := m.listHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+lh {
		m.offset = m.cursor - lh + 1
	}
	m.clampListOffset()
}

// clampListOffset bounds the viewport offset to the current filtered list and
// falls back to zero when there are no sessions or no overflow.
func (m *Model) clampListOffset() {
	n := len(m.filtered())
	lh := m.listHeight()
	maxOff := maxInt(0, n-lh)
	if m.offset > maxOff {
		m.offset = maxOff
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

// anchorAfterCursorMove returns the current cursor session id, used to keep
// the range anchor aligned with non-range keyboard navigation.
func (m Model) anchorAfterCursorMove() string {
	if s, ok := m.current(); ok {
		return s.ID
	}
	return ""
}

// scrollList scrolls the visible list viewport without changing the cursor,
// marks, or selection anchor. This allows Shift-clicking a distant row.
func (m *Model) scrollList(delta int) {
	m.offset += delta
	m.clampListOffset()
}

// listHeight is the number of session rows visible (excludes header, status,
// footer). Falls back to a sane value before the first WindowSizeMsg.
func (m Model) listHeight() int {
	h := m.height - 3 // header + status + footer
	if h < 1 {
		return 10
	}
	return h
}
