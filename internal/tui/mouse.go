package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/semigodking/clisesh/internal/domain"
)

type hoverTarget struct {
	valid bool
	id    actionID
	scope string // "footer" | "modal"
}

func (m Model) hoveredFor(scope string) actionID {
	if m.hover.valid && m.hover.scope == scope {
		return m.hover.id
	}
	return actNone
}

type clickRecord struct {
	valid bool
	at    time.Time
	id    string
	x, y  int
}

// scrollDrag captures an active scrollbar thumb drag. Motion and release
// events continue to affect the dialog even when the pointer leaves it.
type scrollDrag struct {
	mode        mode
	startY      int
	startOffset int
	maxOffset   int
	trackH      int
}

const (
	doubleClickWindow = 500 * time.Millisecond
	wheelStep         = 3
	markGutterWidth   = 3
)

// handleMouse maps pointer events to layout regions and shared actions.
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.quitting {
		return m, nil
	}

	// Wheel events scroll without moving focus, selection, or anchor.
	if tea.MouseEvent(msg).IsWheel() {
		m.lastClick = clickRecord{}
		m.drag = nil // wheel input supersedes an active scrollbar drag
		if msg.Button == tea.MouseButtonWheelUp {
			m.handleWheel(msg.X, msg.Y, -wheelStep)
		} else if msg.Button == tea.MouseButtonWheelDown {
			m.handleWheel(msg.X, msg.Y, wheelStep)
		}
		return m, nil
	}

	if msg.Action == tea.MouseActionMotion {
		if m.drag != nil {
			m.updateDrag(msg.Y)
		} else {
			m.updateHover(msg.X, msg.Y)
		}
		return m, nil
	}
	if msg.Action == tea.MouseActionRelease {
		if m.drag != nil {
			m.drag = nil
		}
		return m, nil
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonMiddle {
		if m.mode == modeNormal || m.mode == modeFilter {
			return m.handleListMiddleClick(msg)
		}
		return m, nil
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	if m.drag != nil {
		m.drag = nil
	}

	switch m.mode {
	case modeInfo:
		return m.handleInfoMouse(msg)
	case modeError:
		return m.handleErrorMouse(msg)
	case modeEditDesc:
		return m.handleEditMouse(msg)
	case modeConfirmDelete:
		return m.handleConfirmMouse(msg)
	case modeNormal, modeFilter:
		return m.handleListMouse(msg)
	}
	return m, nil
}

// updateHover highlights the button currently under the pointer. Only
// clickable buttons participate; other regions clear the highlight.
func (m *Model) updateHover(x, y int) {
	m.hover = hoverTarget{}
	switch m.mode {
	case modeInfo:
		mv := m.infoModal()
		if id, ok := buttonAt(mv.buttons, x, y); ok {
			m.hover = hoverTarget{valid: true, id: id, scope: "modal"}
		}
	case modeError:
		mv := m.errorModal()
		if id, ok := buttonAt(mv.buttons, x, y); ok {
			m.hover = hoverTarget{valid: true, id: id, scope: "modal"}
		}
	case modeEditDesc:
		mv := m.editModal()
		if id, ok := buttonAt(mv.buttons, x, y); ok {
			m.hover = hoverTarget{valid: true, id: id, scope: "modal"}
		}
	case modeNormal, modeFilter, modeConfirmDelete:
		_, hits := m.footerLayout(m.screenWidth())
		for _, h := range hits {
			if h.rect.contains(x, y) {
				m.hover = hoverTarget{valid: true, id: h.id, scope: "footer"}
				return
			}
		}
	}
}

func (m *Model) handleWheel(x, y, delta int) {
	switch m.mode {
	case modeInfo:
		mv := m.infoModal()
		if mv.rect.contains(x, y) {
			m.scrollInfo(delta)
		}
	case modeError:
		mv := m.errorModal()
		if mv.rect.contains(x, y) {
			m.scrollError(delta)
		}
	case modeNormal, modeFilter:
		listRect := rect{X: 0, Y: 1, W: m.screenWidth(), H: m.listHeight()}
		if listRect.contains(x, y) {
			m.scrollList(delta)
		}
	}
}

func (m Model) handleInfoMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	mv := m.infoModal()
	if !mv.rect.contains(msg.X, msg.Y) {
		if !msg.Ctrl && !msg.Shift && !msg.Alt {
			return m.performAction(actCloseModal)
		}
		return m, nil
	}
	if !msg.Ctrl && !msg.Shift && !msg.Alt {
		if id, ok := buttonAt(mv.buttons, msg.X, msg.Y); ok {
			return m.performAction(id)
		}
		if mv.track.contains(msg.X, msg.Y) && mv.maxOffset > 0 {
			thumb := thumbRect(mv.track, mv.total, mv.offset)
			if thumb.contains(msg.X, msg.Y) {
				m.startDrag(modeInfo, msg.Y, mv)
			} else if msg.Y < thumb.Y {
				m.scrollInfo(-maxInt(1, mv.body.H))
			} else {
				m.scrollInfo(maxInt(1, mv.body.H))
			}
		}
	}
	return m, nil
}

func (m Model) handleErrorMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	mv := m.errorModal()
	if !mv.rect.contains(msg.X, msg.Y) {
		if !msg.Ctrl && !msg.Shift && !msg.Alt {
			return m.performAction(actCloseModal)
		}
		return m, nil
	}
	if !msg.Ctrl && !msg.Shift && !msg.Alt {
		if id, ok := buttonAt(mv.buttons, msg.X, msg.Y); ok {
			return m.performAction(id)
		}
		if mv.track.contains(msg.X, msg.Y) && mv.maxOffset > 0 {
			thumb := thumbRect(mv.track, mv.total, mv.offset)
			if thumb.contains(msg.X, msg.Y) {
				m.startDrag(modeError, msg.Y, mv)
			} else if msg.Y < thumb.Y {
				m.scrollError(-maxInt(1, mv.body.H))
			} else {
				m.scrollError(maxInt(1, mv.body.H))
			}
		}
	}
	return m, nil
}

func (m Model) handleEditMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	mv := m.editModal()
	if !mv.rect.contains(msg.X, msg.Y) {
		return m, nil // protect unsaved edits
	}
	if !msg.Ctrl && !msg.Shift && !msg.Alt {
		if id, ok := buttonAt(mv.buttons, msg.X, msg.Y); ok {
			return m.performAction(id)
		}
	}
	return m, nil
}

func (m Model) handleConfirmMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	_, hits := m.footerLayout(m.screenWidth())
	if !msg.Ctrl && !msg.Shift && !msg.Alt {
		for _, h := range hits {
			if h.rect.contains(msg.X, msg.Y) {
				return m.performAction(h.id)
			}
		}
	}
	// Any click outside the buttons cancels the confirmation, mirroring the
	// keyboard contract, and is consumed.
	return m.performAction(actCancelConfirm)
}

// handleListMiddleClick opens the info dialog for the clicked visible row
// without toggling marks or triggering resume.
func (m Model) handleListMiddleClick(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Ctrl || msg.Shift || msg.Alt {
		return m, nil
	}
	if msg.Y < 1 || msg.Y >= 1+m.listHeight() || msg.X < 0 || msg.X >= m.screenWidth() {
		return m, nil
	}
	idx := m.offset + (msg.Y - 1)
	f := m.filtered()
	if idx < 0 || idx >= len(f) {
		return m, nil
	}
	m.cursor = idx
	m.ensureCursorVisible()
	m.lastClick = clickRecord{}
	return m.performAction(actInfo)
}

func (m Model) handleListMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// Alt is a reserved modifier; ignore every Alt-modified click (including
	// Ctrl/Shift combinations) so they cannot toggle marks or mark ranges.
	if msg.Alt {
		m.lastClick = clickRecord{}
		return m, nil
	}
	// Footer action buttons take precedence over the list behind them.
	if !msg.Ctrl && !msg.Shift {
		_, hits := m.footerLayout(m.screenWidth())
		for _, h := range hits {
			if h.rect.contains(msg.X, msg.Y) {
				m.lastClick = clickRecord{}
				return m.performFooterAction(h.id)
			}
		}
	}

	if msg.Y < 1 || msg.Y >= 1+m.listHeight() || msg.X < 0 || msg.X >= m.screenWidth() {
		return m, nil
	}
	idx := m.offset + (msg.Y - 1)
	f := m.filtered()
	if idx < 0 || idx >= len(f) {
		return m, nil
	}
	target := f[idx]
	sessionID := target.ID

	modified := msg.Ctrl || msg.Shift
	if modified {
		m.lastClick = clickRecord{}
		m.applyModifiedClick(idx, sessionID, msg.Ctrl, msg.Shift)
		return m, nil
	}

	// Plain click on the leading marker cell toggles that row without moving
	// focus. It still establishes the range anchor for a subsequent Shift-click.
	if msg.X < markGutterWidth {
		m.lastClick = clickRecord{}
		if m.marked[sessionID] {
			delete(m.marked, sessionID)
		} else {
			m.marked[sessionID] = true
		}
		m.selectionAnchor = sessionID
		return m, nil
	}

	// Unmodified body click: select, or resume on a double click in normal mode.
	now := time.Now()
	if m.now != nil {
		now = m.now()
	}
	if m.mode == modeNormal && m.lastClick.valid &&
		m.lastClick.id == sessionID &&
		now.Sub(m.lastClick.at) >= 0 && now.Sub(m.lastClick.at) <= doubleClickWindow &&
		absInt(msg.X-m.lastClick.x) <= 2 && absInt(msg.Y-m.lastClick.y) <= 1 {
		m.cursor = idx
		m.ensureCursorVisible()
		m.lastClick = clickRecord{}
		return m.performAction(actResume)
	}

	m.cursor = idx
	m.ensureCursorVisible()
	m.selectionAnchor = sessionID
	m.lastClick = clickRecord{valid: true, at: now, id: sessionID, x: msg.X, y: msg.Y}
	return m, nil
}

func (m *Model) applyModifiedClick(idx int, sessionID string, ctrl, shift bool) {
	f := m.filtered()
	if ctrl && shift {
		m.markRange(f, sessionID, false)
		m.cursor = idx
		m.ensureCursorVisible()
		return
	}
	if shift {
		m.markRange(f, sessionID, true)
		m.cursor = idx
		m.ensureCursorVisible()
		return
	}
	// Ctrl+click toggles one row, focuses it, and becomes the new anchor.
	if m.marked[sessionID] {
		delete(m.marked, sessionID)
	} else {
		m.marked[sessionID] = true
	}
	m.cursor = idx
	m.ensureCursorVisible()
	m.selectionAnchor = sessionID
}

// markRange marks or unmarks the inclusive range between the anchor and target
// in the currently filtered list. Existing marks outside the range are kept.
func (m *Model) markRange(f []domain.Session, targetID string, mark bool) {
	anchorIdx := -1
	targetIdx := -1
	for i, s := range f {
		if s.ID == m.selectionAnchor {
			anchorIdx = i
		}
		if s.ID == targetID {
			targetIdx = i
		}
	}
	if targetIdx < 0 {
		return
	}
	if anchorIdx < 0 {
		anchorIdx = targetIdx
		m.selectionAnchor = targetID
	}
	lo, hi := anchorIdx, targetIdx
	if lo > hi {
		lo, hi = hi, lo
	}
	for i := lo; i <= hi; i++ {
		id := f[i].ID
		if mark {
			m.marked[id] = true
		} else {
			delete(m.marked, id)
		}
	}
}

func (m *Model) startDrag(md mode, y int, mv modalView) {
	m.hover = hoverTarget{}
	thumbH := thumbRect(mv.track, mv.total, mv.offset).H
	m.drag = &scrollDrag{
		mode:        md,
		startY:      y,
		startOffset: mv.offset,
		maxOffset:   mv.maxOffset,
		trackH:      mv.track.H - thumbH,
	}
}

func (m *Model) updateDrag(y int) {
	d := m.drag
	if d == nil || d.trackH <= 0 || d.maxOffset <= 0 {
		return
	}
	delta := (y - d.startY) * d.maxOffset / d.trackH
	off := d.startOffset + delta
	if off > d.maxOffset {
		off = d.maxOffset
	}
	if off < 0 {
		off = 0
	}
	switch d.mode {
	case modeInfo:
		m.infoOffset = off
	case modeError:
		m.errOffset = off
	}
}

func buttonAt(buttons []buttonHit, x, y int) (actionID, bool) {
	for _, b := range buttons {
		if b.rect.contains(x, y) {
			return b.id, true
		}
	}
	return actNone, false
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
