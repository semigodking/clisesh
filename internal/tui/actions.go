package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/semigodking/clisesh/internal/i18n"
)

// actionID identifies a user action shared by keyboard shortcuts and mouse
// buttons. Keeping actions independent from the input device guarantees that
// capability gates, validation, and deletion confirmation cannot be bypassed.
type actionID int

const (
	actNone actionID = iota
	actQuit
	actResume
	actMark
	actFilter
	actInfo
	actError
	actEdit
	actResummarize
	actDeletePrompt
	actConfirmDelete
	actCancelConfirm
	actCloseModal
	actSaveEdit
	actCancelEdit
)

type buttonSpec struct {
	id         actionID
	key, label string
}

// performAction runs a shared action in the current mode. It is used by both
// key handling and clickable buttons.
func (m Model) performAction(id actionID) (tea.Model, tea.Cmd) {
	switch id {
	case actQuit:
		if m.cancel != nil {
			m.cancel()
		}
		m.quitting = true
		return m, tea.Quit

	case actResume:
		if m.caps.CanResume {
			if s, ok := m.current(); ok {
				if err := m.provider.ValidateResume(m.ctx, s.ID); err != nil {
					m.lastErr = err.Error()
					m.errKind = "resume"
					m.errOffset = 0
					m.status = i18n.T("status.resume_failed")
					m.mode = modeError
					return m, nil
				}
				if m.cancel != nil {
					m.cancel()
				}
				m.resumeID = s.ID
				m.quitting = true
				return m, tea.Quit
			}
		}

	case actMark:
		if s, ok := m.current(); ok {
			if m.marked[s.ID] {
				delete(m.marked, s.ID)
			} else {
				m.marked[s.ID] = true
			}
			m.moveCursor(1)
			m.selectionAnchor = m.anchorAfterCursorMove()
		}

	case actFilter:
		if m.mode == modeNormal {
			m.mode = modeFilter
			m.resetMouseInteraction()
		}

	case actInfo:
		if _, ok := m.current(); ok {
			m.infoOffset = 0
			if m.mode == modeFilter {
				m.prevMode = modeFilter
			} else {
				m.prevMode = modeNormal
			}
			m.mode = modeInfo
			m.resetMouseInteraction()
		}

	case actError:
		if m.lastErr != "" {
			m.errOffset = 0
			m.mode = modeError
			m.resetMouseInteraction()
		}

	case actEdit:
		if s, ok := m.current(); ok {
			cmd := m.openEditDesc(s)
			m.mode = modeEditDesc
			m.resetMouseInteraction()
			return m, cmd
		}

	case actResummarize:
		if m.caps.ProvidesPrompts {
			if ids := m.actionTargets(); len(ids) > 0 {
				cmd := m.startResummarize(ids)
				m.marked = map[string]bool{}
				m.selectionAnchor = ""
				return m, cmd
			}
		}

	case actDeletePrompt:
		if m.caps.CanDelete {
			if len(m.deleteTargets()) > 0 {
				m.mode = modeConfirmDelete
				m.resetMouseInteraction()
			} else if m.hasActiveTarget() {
				m.status = i18n.T("status.cannot_delete_active")
			}
		}

	case actConfirmDelete:
		if m.mode == modeConfirmDelete {
			ids := m.deleteTargets()
			m.doDelete(ids)
			m.mode = modeNormal
			m.resetMouseInteraction()
		}

	case actCancelConfirm:
		if m.mode == modeConfirmDelete {
			m.mode = modeNormal
			m.resetMouseInteraction()
		}

	case actCloseModal:
		m.closeModal()

	case actSaveEdit:
		if m.mode == modeEditDesc {
			m.saveEditedDesc()
			m.resetMouseInteraction()
		}

	case actCancelEdit:
		if m.mode == modeEditDesc {
			m.cancelEditDesc()
			m.resetMouseInteraction()
		}
	}
	return m, nil
}

func (m *Model) closeModal() {
	switch m.mode {
	case modeInfo:
		m.infoOffset = 0
		if m.prevMode == modeFilter {
			m.mode = modeFilter
		} else {
			m.mode = modeNormal
		}
		m.prevMode = modeNormal
	case modeError:
		m.errOffset = 0
		m.mode = modeNormal
	}
	m.resetMouseInteraction()
}

func (m *Model) resetMouseInteraction() {
	m.drag = nil
	m.lastClick = clickRecord{}
	m.hover = hoverTarget{}
}

// footerButtons returns the clickable buttons for the current mode.
func (m Model) footerButtons() []buttonSpec {
	switch m.mode {
	case modeEditDesc, modeInfo, modeError:
		return nil
	case modeConfirmDelete:
		return []buttonSpec{
			{id: actConfirmDelete, key: "Y", label: i18n.T("action.confirm")},
			{id: actCancelConfirm, key: "Esc", label: i18n.T("action.cancel")},
		}
	case modeFilter:
		var items []buttonSpec
		items = append(items,
			buttonSpec{id: actActionClearFilter, key: "Esc", label: i18n.T("action.clear")},
			buttonSpec{id: actActionApplyFilter, key: "Enter", label: i18n.T("action.apply")},
			buttonSpec{id: actInfo, key: "Tab", label: i18n.T("action.info")},
		)
		return items
	case modeNormal:
		var items []buttonSpec
		if m.caps.CanResume {
			items = append(items, buttonSpec{id: actResume, key: "Enter", label: i18n.T("action.resume")})
		}
		items = append(items,
			buttonSpec{id: actMark, key: "Space", label: i18n.T("action.mark")},
			buttonSpec{id: actFilter, key: "/", label: i18n.T("action.filter")},
			buttonSpec{id: actInfo, key: "I", label: i18n.T("action.info")},
			buttonSpec{id: actEdit, key: "M", label: i18n.T("action.edit")},
		)
		if m.caps.ProvidesPrompts {
			items = append(items, buttonSpec{id: actResummarize, key: "R", label: i18n.T("action.resummarize")})
		}
		if m.caps.CanDelete {
			items = append(items, buttonSpec{id: actDeletePrompt, key: "D", label: i18n.T("action.delete")})
		}
		items = append(items, buttonSpec{id: actQuit, key: "Q", label: i18n.T("action.quit")})
		return items
	}
	return nil
}

const (
	actActionClearFilter actionID = 100 + iota
	actActionApplyFilter
)

// performFooterAction handles actions that only exist in footer buttons.
func (m Model) performFooterAction(id actionID) (tea.Model, tea.Cmd) {
	switch id {
	case actActionClearFilter:
		if m.mode == modeFilter {
			m.filter = ""
			m.mode = modeNormal
			m.cursor = 0
			m.offset = 0
			m.selectionAnchor = ""
			m.resetMouseInteraction()
		}
		return m, nil
	case actActionApplyFilter:
		if m.mode == modeFilter {
			m.mode = modeNormal
			m.resetMouseInteraction()
		}
		return m, nil
	default:
		return m.performAction(id)
	}
}

func (m Model) performAnyAction(id actionID) (tea.Model, tea.Cmd) {
	if id == actActionClearFilter || id == actActionApplyFilter {
		return m.performFooterAction(id)
	}
	return m.performAction(id)
}
