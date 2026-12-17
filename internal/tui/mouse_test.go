package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/semigodking/clisesh/internal/domain"
	"github.com/semigodking/clisesh/internal/i18n"
	"github.com/semigodking/clisesh/internal/summarize"
	"github.com/semigodking/clisesh/internal/textutil"
	"github.com/semigodking/clisesh/internal/theme"
)

func mousePress(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
}

func mouseMod(x, y int, ctrl, shift bool) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, Ctrl: ctrl, Shift: shift}
}

func mouseMiddle(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonMiddle, Action: tea.MouseActionPress}
}

func mouseWheel(x, y int, down bool) tea.MouseMsg {
	b := tea.MouseButtonWheelUp
	if down {
		b = tea.MouseButtonWheelDown
	}
	return tea.MouseMsg{X: x, Y: y, Button: b, Action: tea.MouseActionPress}
}

func mouseMotion(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion}
}

func mouseRelease(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease}
}

func updateMouse(t *testing.T, m Model, msg tea.MouseMsg) Model {
	t.Helper()
	mm, _ := m.Update(msg)
	out, ok := mm.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", mm)
	}
	return out
}

func TestMouseClickAndMarker(t *testing.T) {
	m, _ := newModel(allCaps())
	m = updateMouse(t, m, mousePress(10, 2)) // second row
	if m.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.cursor)
	}
	if m.selectionAnchor != "bbbbbbbb-2" {
		t.Fatalf("anchor = %q", m.selectionAnchor)
	}
	// Plain marker click toggles mark without moving focus or clearing marks.
	m = updateMouse(t, m, mousePress(1, 1))
	if !m.marked["aaaaaaaa-1"] {
		t.Fatal("marker click should mark the first row")
	}
	if m.cursor != 1 {
		t.Fatalf("marker click moved cursor to %d", m.cursor)
	}
	if m.selectionAnchor != "aaaaaaaa-1" {
		t.Fatalf("marker click anchor = %q", m.selectionAnchor)
	}
	// Plain body click must not clear existing marks.
	m = updateMouse(t, m, mousePress(10, 3))
	if !m.marked["aaaaaaaa-1"] {
		t.Fatal("plain click cleared existing marks")
	}
}

func TestMouseMiddleClickOpensInfo(t *testing.T) {
	for _, filterMode := range []bool{false, true} {
		name := "normal"
		if filterMode {
			name = "filter"
		}
		t.Run(name, func(t *testing.T) {
			m, _ := newModel(allCaps())
			m.marked["aaaaaaaa-1"] = true
			m.selectionAnchor = "aaaaaaaa-1"
			clickY := 2
			wantID := "bbbbbbbb-2"
			if filterMode {
				m.mode = modeFilter
				m.filter = "Beta"
				m.cursor = 0
				clickY = 1
			}
			m = updateMouse(t, m, mouseMiddle(10, clickY))
			if m.mode != modeInfo {
				t.Fatalf("middle click should open info, mode = %v", m.mode)
			}
			if m.prevMode != modeNormal && !filterMode {
				t.Fatalf("prevMode = %v, want normal", m.prevMode)
			}
			if filterMode && m.prevMode != modeFilter {
				t.Fatalf("prevMode = %v, want filter", m.prevMode)
			}
			if s, ok := m.current(); !ok || s.ID != wantID {
				t.Fatalf("info target = %+v, want %s", s, wantID)
			}
			if !m.marked["aaaaaaaa-1"] {
				t.Fatal("middle click must preserve existing marks")
			}
			if m.selectionAnchor != "aaaaaaaa-1" {
				t.Fatalf("middle click changed anchor to %q", m.selectionAnchor)
			}
		})
	}
}

func TestMouseMiddleClickIgnoresNonRowsAndModifiers(t *testing.T) {
	m, _ := newModel(allCaps())
	m = updateMouse(t, m, mouseMiddle(10, 0))
	if m.mode != modeNormal {
		t.Fatal("middle click on header must not open info")
	}
	m = updateMouse(t, m, mouseMiddle(10, m.height-1))
	if m.mode != modeNormal {
		t.Fatal("middle click on footer must not open info")
	}
	modified := mouseMiddle(10, 1)
	modified.Ctrl = true
	m = updateMouse(t, m, modified)
	if m.mode != modeNormal {
		t.Fatal("modified middle click must not open info")
	}
}

func TestMouseAltCombinationsIgnored(t *testing.T) {
	cases := []struct {
		name string
		msg  tea.MouseMsg
	}{
		{"alt-body", tea.MouseMsg{X: 10, Y: 2, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, Alt: true}},
		{"ctrl-alt-body", tea.MouseMsg{X: 10, Y: 2, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, Ctrl: true, Alt: true}},
		{"shift-alt-body", tea.MouseMsg{X: 10, Y: 2, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, Shift: true, Alt: true}},
		{"ctrl-shift-alt-body", tea.MouseMsg{X: 10, Y: 2, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, Ctrl: true, Shift: true, Alt: true}},
		{"alt-marker", tea.MouseMsg{X: 1, Y: 1, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, Alt: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := newModel(allCaps())
			m = updateMouse(t, m, tc.msg)
			if m.cursor != 0 || len(m.marked) != 0 || m.selectionAnchor != "" || m.mode != modeNormal {
				t.Fatalf("alt-modified click had side effects: cursor=%d marked=%v anchor=%q mode=%v",
					m.cursor, m.marked, m.selectionAnchor, m.mode)
			}
		})
	}
}

func TestMouseCtrlClickToggles(t *testing.T) {
	m, _ := newModel(allCaps())
	m = updateMouse(t, m, mouseMod(10, 1, true, false))
	if !m.marked["aaaaaaaa-1"] || m.cursor != 0 {
		t.Fatalf("ctrl-click failed: marked=%v cursor=%d", m.marked, m.cursor)
	}
	m = updateMouse(t, m, mouseMod(10, 3, true, false))
	if !m.marked["cccccccc-3"] || m.cursor != 2 {
		t.Fatalf("ctrl-click second row failed: marked=%v cursor=%d", m.marked, m.cursor)
	}
	m = updateMouse(t, m, mouseMod(10, 1, true, false))
	if m.marked["aaaaaaaa-1"] {
		t.Fatal("ctrl-click should untoggle")
	}
	if !m.marked["cccccccc-3"] {
		t.Fatal("ctrl-click changed another row")
	}
}

func TestMouseShiftRangeAndCtrlShiftSubtract(t *testing.T) {
	m, _ := newModel(allCaps())
	m = updateMouse(t, m, mousePress(10, 1))            // anchor row 0
	m = updateMouse(t, m, mouseMod(10, 2, false, true)) // mark rows 0..1
	if !m.marked["aaaaaaaa-1"] || !m.marked["bbbbbbbb-2"] || m.marked["cccccccc-3"] {
		t.Fatalf("unexpected marks after shift range: %v", m.marked)
	}
	if m.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.cursor)
	}
	if m.selectionAnchor != "aaaaaaaa-1" {
		t.Fatalf("shift range changed anchor to %q", m.selectionAnchor)
	}
	// Extend with another shift click from the preserved anchor.
	m = updateMouse(t, m, mouseMod(10, 3, false, true))
	if !m.marked["cccccccc-3"] || !m.marked["aaaaaaaa-1"] {
		t.Fatalf("shift extension failed: %v", m.marked)
	}
	// Subtract a sub-range while preserving marks outside it.
	m = updateMouse(t, m, mousePress(10, 1)) // anchor row 0
	m = updateMouse(t, m, mouseMod(10, 2, true, true))
	if m.marked["aaaaaaaa-1"] || m.marked["bbbbbbbb-2"] {
		t.Fatalf("ctrl-shift should unmark range: %v", m.marked)
	}
	if !m.marked["cccccccc-3"] {
		t.Fatalf("ctrl-shift removed mark outside range: %v", m.marked)
	}
}

func TestMouseRangeUsesFilteredListOnly(t *testing.T) {
	m, _ := newModel(allCaps())
	m.filter = "Beta"
	m.marked["cccccccc-3"] = true
	m.selectionAnchor = "bbbbbbbb-2"
	m = updateMouse(t, m, mouseMod(10, 1, false, true))
	if !m.marked["bbbbbbbb-2"] {
		t.Fatal("visible target should be marked")
	}
	if !m.marked["cccccccc-3"] {
		t.Fatal("mark on filtered-out row must be preserved")
	}
}

func TestMouseWheelScrollsWithoutMovingSelection(t *testing.T) {
	fp := &fakeProvider{caps: allCaps()}
	th, _ := theme.Load("default", nil)
	sessions := make([]domain.Session, 10)
	for i := range sessions {
		sessions[i] = domain.Session{ID: fmt.Sprintf("s%d", i), ProviderID: "fake", Description: "d"}
	}
	m := New(fp, nil, nil, th, sessions, nil, nil, context.Background(), nil)
	m.width, m.height = 80, 6 // list height 3
	m = updateMouse(t, m, mouseWheel(10, 2, true))
	if m.offset != 3 {
		t.Fatalf("offset = %d, want 3", m.offset)
	}
	if m.cursor != 0 || m.selectionAnchor != "" {
		t.Fatalf("wheel changed selection: cursor=%d anchor=%q", m.cursor, m.selectionAnchor)
	}
	// Click now maps through the scrolled viewport.
	m = updateMouse(t, m, mousePress(10, 3))
	if m.cursor != 5 { // offset 3 + row 2
		t.Fatalf("cursor after scrolled click = %d, want 5", m.cursor)
	}
	m = updateMouse(t, m, mouseWheel(10, 2, false))
	if m.offset != 0 {
		t.Fatalf("offset after wheel up = %d, want 0", m.offset)
	}
}

func TestMouseDoubleClickResumesOnlyUnmodifiedBody(t *testing.T) {
	m, fp := newModel(allCaps())
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }
	m = updateMouse(t, m, mousePress(10, 1))
	m = updateMouse(t, m, mousePress(10, 1))
	if m.resumeID != "aaaaaaaa-1" || !m.quitting {
		t.Fatalf("double click should resume, id=%q quitting=%v", m.resumeID, m.quitting)
	}
	_ = fp

	m, _ = newModel(allCaps())
	m.now = func() time.Time { return now }
	// Ctrl+double-click must toggle twice and never resume.
	m = updateMouse(t, m, mouseMod(10, 1, true, false))
	m = updateMouse(t, m, mouseMod(10, 1, true, false))
	if m.resumeID != "" || m.quitting {
		t.Fatal("modified clicks must not trigger double-click resume")
	}

	m, _ = newModel(allCaps())
	m.now = func() time.Time { return now }
	m.mode = modeFilter
	m = updateMouse(t, m, mousePress(10, 1))
	m = updateMouse(t, m, mousePress(10, 1))
	if m.resumeID != "" || m.quitting {
		t.Fatal("filter-mode double click must not resume")
	}
}

func TestDoubleClickRespectsCanResumeCapability(t *testing.T) {
	caps := allCaps()
	caps.CanResume = false
	m, _ := newModel(caps)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return now }
	m = updateMouse(t, m, mousePress(10, 1))
	m = updateMouse(t, m, mousePress(10, 1))
	if m.resumeID != "" || m.quitting {
		t.Fatal("double click bypassed CanResume")
	}
}

func hitCenter(r rect) (int, int) { return r.X + r.W/2, r.Y + r.H/2 }

func TestMouseFooterDeleteRequiresConfirmation(t *testing.T) {
	m, fp := newModel(allCaps())
	_, hits := m.footerLayout(m.screenWidth())
	var del *rect
	for i := range hits {
		if hits[i].id == actDeletePrompt {
			del = &hits[i].rect
		}
	}
	if del == nil {
		t.Fatal("delete footer button not found")
	}
	x, y := hitCenter(*del)
	m = updateMouse(t, m, mousePress(x, y))
	if m.mode != modeConfirmDelete {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	if len(fp.deleted) != 0 {
		t.Fatal("footer click deleted without confirmation")
	}
	_, hits = m.footerLayout(m.screenWidth())
	var confirm *rect
	for i := range hits {
		if hits[i].id == actConfirmDelete {
			confirm = &hits[i].rect
		}
	}
	if confirm == nil {
		t.Fatal("confirm button not found")
	}
	x, y = hitCenter(*confirm)
	m = updateMouse(t, m, mousePress(x, y))
	if m.mode != modeNormal {
		t.Fatalf("mode after confirm = %v, want normal", m.mode)
	}
	if len(fp.deleted) != 1 || fp.deleted[0] != "aaaaaaaa-1" {
		t.Fatalf("deleted = %v", fp.deleted)
	}
}

func TestMouseConfirmOutsideCancelsAndDoesNotChangeList(t *testing.T) {
	m, fp := newModel(allCaps())
	m.mode = modeConfirmDelete
	m = updateMouse(t, m, mousePress(10, 1))
	if m.mode != modeNormal {
		t.Fatalf("mode = %v, want normal", m.mode)
	}
	if len(fp.deleted) != 0 || m.cursor != 0 {
		t.Fatalf("outside confirm click had side effects: deleted=%v cursor=%d", fp.deleted, m.cursor)
	}
}

func modalButton(t *testing.T, mv modalView, id actionID) rect {
	t.Helper()
	for _, b := range mv.buttons {
		if b.id == id {
			return b.rect
		}
	}
	t.Fatalf("button %v not found in modal", id)
	return rect{}
}

func TestMouseInfoModalCloseButtonOutsideAndFilterRestore(t *testing.T) {
	m, _ := newModel(allCaps())
	m.filter = "Alpha"
	m.mode = modeFilter
	mm, _ := m.performAction(actInfo)
	m = mm.(Model)
	if m.mode != modeInfo || m.prevMode != modeFilter {
		t.Fatalf("info did not open from filter: mode=%v prev=%v", m.mode, m.prevMode)
	}
	mv := m.infoModal()
	if mv.rect.empty() {
		t.Fatal("info modal has empty rect")
	}
	// Clicking inside the body does nothing.
	cx, cy := hitCenter(mv.body)
	m2 := updateMouse(t, m, mousePress(cx, cy))
	if m2.mode != modeInfo {
		t.Fatal("inside body click closed info modal")
	}
	// Close button closes and restores filter mode/query.
	bx, by := hitCenter(modalButton(t, mv, actCloseModal))
	m = updateMouse(t, m, mousePress(bx, by))
	if m.mode != modeFilter || m.filter != "Alpha" {
		t.Fatalf("close button did not restore filter: mode=%v filter=%q", m.mode, m.filter)
	}
	// Outside click also closes but is consumed (cursor and marks unchanged).
	m.mode = modeInfo
	m.prevMode = modeNormal
	beforeCursor := m.cursor
	_, _ = m.performAction(actInfo)
	m = updateMouse(t, m, mousePress(0, 0))
	if m.mode != modeNormal {
		t.Fatalf("outside click did not close info: %v", m.mode)
	}
	if m.cursor != beforeCursor || len(m.marked) != 0 {
		t.Fatal("outside click leaked through to the list")
	}
}

func TestMouseInfoWheelScrollsInsideOnly(t *testing.T) {
	m, _ := newModel(allCaps())
	m.width, m.height = 70, 12
	m.sessions[0].Description = strings.Repeat("long description ", 40)
	m.mode = modeInfo
	mv := m.infoModal()
	if mv.maxOffset == 0 {
		t.Fatal("test setup should overflow info description")
	}
	cx, cy := hitCenter(mv.body)
	m = updateMouse(t, m, mouseWheel(cx, cy, true))
	if m.infoOffset == 0 {
		t.Fatal("wheel inside info did not scroll")
	}
	before := m.infoOffset
	m = updateMouse(t, m, mouseWheel(0, 0, true))
	if m.infoOffset != before {
		t.Fatal("wheel outside info scrolled it")
	}
	if m.mode != modeInfo {
		t.Fatal("wheel must not close info modal")
	}
}

func TestMouseWheelClampsModalOffsets(t *testing.T) {
	m, _ := newModel(allCaps())
	m.width, m.height = 70, 12
	m.sessions[0].Description = strings.Repeat("long description ", 40)
	m.mode = modeInfo
	mv := m.infoModal()
	cx, cy := hitCenter(mv.body)
	for i := 0; i < 50; i++ {
		m = updateMouse(t, m, mouseWheel(cx, cy, true))
	}
	wantMax := m.infoMaxOffset()
	if wantMax <= 0 {
		t.Fatal("test setup should overflow info description")
	}
	if m.infoOffset != wantMax {
		t.Fatalf("infoOffset = %d, want clamped max %d", m.infoOffset, wantMax)
	}
	m = updateMouse(t, m, mouseWheel(cx, cy, false))
	if m.infoOffset != maxInt(0, wantMax-wheelStep) {
		t.Fatalf("infoOffset after wheel up = %d, want %d", m.infoOffset, maxInt(0, wantMax-wheelStep))
	}

	em, _ := newModel(allCaps())
	em.width, em.height = 80, 20
	var lines []string
	for i := 0; i < 80; i++ {
		lines = append(lines, fmt.Sprintf("error line %d", i))
	}
	em.lastErr = strings.Join(lines, "\n")
	em.errKind = "summarize"
	em.mode = modeError
	mv = em.errorModal()
	cx, cy = hitCenter(mv.body)
	for i := 0; i < 80; i++ {
		em = updateMouse(t, em, mouseWheel(cx, cy, true))
	}
	wantErrMax := em.errorMaxOffset()
	if wantErrMax <= 0 {
		t.Fatal("test setup should overflow error output")
	}
	if em.errOffset != wantErrMax {
		t.Fatalf("errOffset = %d, want clamped max %d", em.errOffset, wantErrMax)
	}
	em = updateMouse(t, em, mouseWheel(cx, cy, false))
	if em.errOffset != maxInt(0, wantErrMax-wheelStep) {
		t.Fatalf("errOffset after wheel up = %d, want %d", em.errOffset, maxInt(0, wantErrMax-wheelStep))
	}
}

func TestMouseErrorScrollbarDragAndCancelOnResize(t *testing.T) {
	m, _ := newModel(allCaps())
	m.width, m.height = 80, 20
	var lines []string
	for i := 0; i < 80; i++ {
		lines = append(lines, fmt.Sprintf("error line %d", i))
	}
	m.lastErr = strings.Join(lines, "\n")
	m.errKind = "summarize"
	m.mode = modeError
	mv := m.errorModal()
	if mv.maxOffset <= 0 || mv.track.H <= 0 {
		t.Fatalf("error modal not scrollable: max=%d track=%+v", mv.maxOffset, mv.track)
	}
	thumb := thumbRect(mv.track, mv.total, mv.offset)
	x, y := hitCenter(thumb)
	// Modified clicks never start a scrollbar drag.
	for _, mod := range []struct{ ctrl, shift, alt bool }{{true, false, false}, {false, true, false}, {false, false, true}} {
		msg := mousePress(x, y)
		msg.Ctrl, msg.Shift, msg.Alt = mod.ctrl, mod.shift, mod.alt
		m2 := updateMouse(t, m, msg)
		if m2.drag != nil || m2.errOffset != m.errOffset {
			t.Fatalf("modified scrollbar click had effects: drag=%v offset=%d", m2.drag, m2.errOffset)
		}
	}
	m = updateMouse(t, m, mousePress(x, y))
	if m.drag == nil {
		t.Fatal("pressing thumb did not start drag")
	}
	// Wheel input supersedes an active drag.
	wx, wy := hitCenter(mv.body)
	m = updateMouse(t, m, mouseWheel(wx, wy, true))
	if m.drag != nil {
		t.Fatal("wheel did not cancel active scrollbar drag")
	}
	if m.errOffset == 0 {
		t.Fatal("wheel during drag did not scroll error modal")
	}
	m.errOffset = 0
	mv = m.errorModal()
	thumb = thumbRect(mv.track, mv.total, mv.offset)
	x, y = hitCenter(thumb)
	m = updateMouse(t, m, mousePress(x, y))
	if m.drag == nil {
		t.Fatal("pressing thumb did not start drag after wheel")
	}
	m = updateMouse(t, m, mouseMotion(x, y+3))
	if m.errOffset <= 0 {
		t.Fatal("dragging thumb did not scroll")
	}
	m = updateMouse(t, m, mouseRelease(x, y+3))
	if m.drag != nil {
		t.Fatal("release did not clear drag")
	}
	off := m.errOffset
	m = updateMouse(t, m, mouseMotion(x, y+6))
	if m.errOffset != off {
		t.Fatal("motion after release still scrolled")
	}
	// Resize cancels an active drag.
	mv = m.errorModal()
	thumb = thumbRect(mv.track, mv.total, mv.offset)
	x, y = hitCenter(thumb)
	m = updateMouse(t, m, mousePress(x, y))
	m2, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 18})
	m = m2.(Model)
	if m.drag != nil {
		t.Fatal("resize did not cancel drag")
	}
}

func TestListScrollOffsetClampedOnResizeAndDelete(t *testing.T) {
	fp := &fakeProvider{caps: allCaps()}
	th, _ := theme.Load("default", nil)
	sessions := make([]domain.Session, 10)
	for i := range sessions {
		sessions[i] = domain.Session{ID: fmt.Sprintf("s-%d", i), ProviderID: "fake", Description: "d"}
	}
	m := New(fp, nil, nil, th, sessions, nil, nil, context.Background(), nil)
	m.width, m.height = 80, 6 // list height 3, max offset 7
	for i := 0; i < 3; i++ {
		m = updateMouse(t, m, mouseWheel(10, 2, true))
	}
	if m.offset != 7 {
		t.Fatalf("offset after wheel = %d, want 7", m.offset)
	}
	// Growing the terminal clamps the offset to the new maximum.
	m2, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m = m2.(Model)
	if m.offset != 0 {
		t.Fatalf("offset after grow resize = %d, want 0", m.offset)
	}
	// Return to small viewport, scroll to bottom, focus the last row, mark the
	// visible rows, and delete them: offset/cursor must remain in bounds.
	m2, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 6})
	m = m2.(Model)
	for i := 0; i < 3; i++ {
		m = updateMouse(t, m, mouseWheel(10, 2, true))
	}
	m = updateMouse(t, m, mousePress(10, 3))
	if m.cursor != 9 {
		t.Fatalf("cursor after bottom click = %d, want 9", m.cursor)
	}
	for y := 1; y <= 3; y++ {
		m = updateMouse(t, m, mousePress(1, y))
	}
	mm, _ := m.performAction(actDeletePrompt)
	m = mm.(Model)
	if m.mode != modeConfirmDelete {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	mm, _ = m.performAction(actConfirmDelete)
	m = mm.(Model)
	if len(fp.deleted) != 3 {
		t.Fatalf("deleted = %v, want 3 sessions", fp.deleted)
	}
	if m.cursor != 6 || m.offset != 4 {
		t.Fatalf("after delete: cursor=%d offset=%d, want cursor=6 offset=4", m.cursor, m.offset)
	}
}

func TestModalScrollOffsetClampedOnResize(t *testing.T) {
	m, _ := newModel(allCaps())
	m.width, m.height = 70, 12
	m.sessions[0].Description = strings.Repeat("long description ", 80)
	m.mode = modeInfo
	mv := m.infoModal()
	cx, cy := hitCenter(mv.body)
	for i := 0; i < 30; i++ {
		m = updateMouse(t, m, mouseWheel(cx, cy, true))
	}
	if m.infoOffset <= 0 {
		t.Fatal("test setup should scroll info modal")
	}
	beforeInfo := m.infoOffset
	m2, _ := m.Update(tea.WindowSizeMsg{Width: 70, Height: 40})
	m = m2.(Model)
	if m.infoOffset != m.infoMaxOffset() {
		t.Fatalf("infoOffset after resize = %d, want %d", m.infoOffset, m.infoMaxOffset())
	}
	if m.infoOffset >= beforeInfo {
		t.Fatalf("taller info modal should clamp offset: before=%d after=%d", beforeInfo, m.infoOffset)
	}

	em, _ := newModel(allCaps())
	em.width, em.height = 80, 20
	var lines []string
	for i := 0; i < 80; i++ {
		lines = append(lines, fmt.Sprintf("error line %d", i))
	}
	em.lastErr = strings.Join(lines, "\n")
	em.mode = modeError
	em.errOffset = em.errorMaxOffset()
	if em.errOffset <= 0 {
		t.Fatal("test setup should overflow error modal")
	}
	beforeErr := em.errOffset
	em2, _ := em.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	em = em2.(Model)
	if em.errOffset != em.errorMaxOffset() || em.errOffset >= beforeErr {
		t.Fatalf("errOffset after resize = %d, want clamped %d (< %d)", em.errOffset, em.errorMaxOffset(), beforeErr)
	}
}

func TestMouseEditModalProtectsOutsideAndButtons(t *testing.T) {
	m, _ := newModel(allCaps())
	m.sessions[0].Description = "Original"
	m.mode = modeEditDesc
	m.editSessionID = "aaaaaaaa-1"
	m.editInput.SetValue("Original")
	// Outside click must not close or discard edits.
	m = updateMouse(t, m, mousePress(0, 0))
	if m.mode != modeEditDesc {
		t.Fatal("outside click closed edit dialog")
	}
	m.editInput.SetValue("Changed")
	mv := m.editModal()
	bx, by := hitCenter(modalButton(t, mv, actSaveEdit))
	m = updateMouse(t, m, mousePress(bx, by))
	if m.mode != modeNormal {
		t.Fatalf("save button did not close edit modal: %v", m.mode)
	}
	if m.sessions[0].Description != "Changed" {
		t.Fatalf("description = %q, want Changed", m.sessions[0].Description)
	}

	// Cancel through button.
	m.mode = modeEditDesc
	m.editSessionID = "aaaaaaaa-1"
	m.editInput.SetValue("Should not save")
	mv = m.editModal()
	bx, by = hitCenter(modalButton(t, mv, actCancelEdit))
	m = updateMouse(t, m, mousePress(bx, by))
	if m.mode != modeNormal || m.sessions[0].Description != "Changed" {
		t.Fatalf("cancel failed: mode=%v desc=%q", m.mode, m.sessions[0].Description)
	}
	// Modified button click is ignored.
	m.mode = modeEditDesc
	m.editSessionID = "aaaaaaaa-1"
	mv = m.editModal()
	bx, by = hitCenter(modalButton(t, mv, actSaveEdit))
	m = updateMouse(t, m, mouseMod(bx, by, true, false))
	if m.mode != modeEditDesc {
		t.Fatal("ctrl-click activated modal button")
	}
}

func TestMouseHoverHighlightsButtons(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _ := newModel(allCaps())
	_, hits := m.footerLayout(m.screenWidth())
	var target *rect
	for i := range hits {
		if hits[i].id == actDeletePrompt {
			target = &hits[i].rect
		}
	}
	if target == nil {
		t.Fatal("delete button not found")
	}
	before := m.View()
	x, y := hitCenter(*target)
	m = updateMouse(t, m, mouseMotion(x, y))
	if !m.hover.valid || m.hover.id != actDeletePrompt || m.hover.scope != "footer" {
		t.Fatalf("hover = %+v, want footer delete", m.hover)
	}
	after := m.View()
	if before == after {
		t.Fatal("hover did not change rendered footer styling")
	}
	if stripANSI(before) != stripANSI(after) {
		t.Fatal("hover changed button text or geometry")
	}
	m = updateMouse(t, m, mouseMotion(0, 0))
	if m.hover.valid {
		t.Fatalf("moving away did not clear hover: %+v", m.hover)
	}

	// Hovering the first button must not alter the background of later buttons.
	baseRaw := m.View()
	_, hits = m.footerLayout(m.screenWidth())
	if len(hits) == 0 {
		t.Fatal("no footer buttons")
	}
	x, y = hitCenter(hits[0].rect)
	m = updateMouse(t, m, mouseMotion(x, y))
	hoverRaw := m.View()
	const marker = ": resume\x1b[0m"
	bi := strings.Index(baseRaw, marker)
	hi := strings.Index(hoverRaw, marker)
	if bi < 0 || hi < 0 {
		t.Fatal("resume button marker not found")
	}
	if baseRaw[bi+len(marker):] != hoverRaw[hi+len(marker):] {
		t.Fatal("hovering the first button changed styling of later buttons")
	}
	m = updateMouse(t, m, mouseMotion(0, 0))

	// Modal buttons use their own hover scope.
	m.mode = modeEditDesc
	m.editSessionID = "aaaaaaaa-1"
	m.editInput.SetValue("x")
	mv := m.editModal()
	save := modalButton(t, mv, actSaveEdit)
	x, y = hitCenter(save)
	before = m.View()
	m = updateMouse(t, m, mouseMotion(x, y))
	if !m.hover.valid || m.hover.id != actSaveEdit || m.hover.scope != "modal" {
		t.Fatalf("modal hover = %+v, want save", m.hover)
	}
	after = m.View()
	if before == after || stripANSI(before) != stripANSI(after) {
		t.Fatal("modal hover should only change styling")
	}
	// Moving over non-button modal content clears it.
	m = updateMouse(t, m, mouseMotion(mv.body.X+1, mv.body.Y))
	if m.hover.valid {
		t.Fatalf("non-button modal motion kept hover: %+v", m.hover)
	}
}

func TestMouseCompatInitAlwaysEnablesCompatibilityTracking(t *testing.T) {
	m, _ := newModel(allCaps())
	if m.Init() != nil {
		t.Fatal("test setup expected no pending work")
	}
	wrapped := WrapMouseCompat(m)
	cmd := wrapped.Init()
	if cmd == nil {
		t.Fatal("wrapped Init must return the compatibility mouse command")
	}
	if msg := cmd(); msg == nil {
		t.Fatal("compatibility mouse command returned nil message")
	}
}

func TestMouseCompatInitPreservesPendingSummarize(t *testing.T) {
	fp := &fakeProvider{caps: allCaps()}
	th, _ := theme.Load("default", nil)
	m := New(fp, &fakeSummarizer{desc: "d"}, nil, th, testSessions(), []string{"aaaaaaaa-1"}, nil, context.Background(), nil)
	wrapped := WrapMouseCompat(m)
	cmd := wrapped.Init()
	if cmd == nil {
		t.Fatal("wrapped Init returned nil")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("wrapped Init returned %T, want tea.BatchMsg", cmd())
	}
	if len(batch) < 2 {
		t.Fatalf("wrapped Init batch has %d commands, want mouse + summarize", len(batch))
	}
}

func TestChineseLocalizedUI(t *testing.T) {
	old := i18n.Current()
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(old)

	m, _ := newModel(allCaps())
	view := stripANSI(m.View())
	if !strings.Contains(view, "恢复") || !strings.Contains(view, "退出") {
		t.Fatalf("Chinese footer missing: %s", view)
	}
	m.sessions[0].Description = summarize.NoDescription
	view = stripANSI(m.View())
	if !strings.Contains(view, "无描述") || strings.Contains(view, "(no description)") {
		t.Fatalf("no-description placeholder was not localized: %s", view)
	}
	m.mode = modeInfo
	mv := m.infoModal()
	box := stripANSI(mv.box)
	if !strings.Contains(box, "会话信息") || !strings.Contains(box, "关闭") {
		t.Fatalf("Chinese info modal missing: %s", box)
	}

	m.mode = modeFilter
	footer := stripANSI(m.viewFooter(m.screenWidth()))
	if !strings.Contains(footer, "（输入以筛选）") || strings.Contains(footer, "(（") {
		t.Fatalf("Chinese filter footer malformed: %q", footer)
	}
}

func TestChineseModalFieldsAlignByDisplayWidth(t *testing.T) {
	old := i18n.Current()
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(old)

	m, _ := newModel(allCaps())
	m.mode = modeInfo
	s, _ := m.current()
	box := stripANSI(m.infoModal().box)
	valueColumn := func(line, value string) int {
		idx := strings.Index(line, value)
		if idx < 0 {
			return -1
		}
		return textutil.DisplayWidth(line[:idx])
	}
	idCol, ageCol := -1, -1
	for _, line := range strings.Split(box, "\n") {
		if col := valueColumn(line, s.ID); col >= 0 {
			idCol = col
		}
		if col := valueColumn(line, ageOf(s)); col >= 0 {
			ageCol = col
		}
	}
	if idCol < 0 || ageCol < 0 {
		t.Fatalf("missing ID or age field in modal:\n%s", box)
	}
	if idCol != ageCol {
		t.Fatalf("Chinese fields misaligned: ID column=%d age column=%d\n%s", idCol, ageCol, box)
	}
}
