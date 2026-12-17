package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/semigodking/clisesh/internal/i18n"
	"github.com/semigodking/clisesh/internal/summarize"
	"github.com/semigodking/clisesh/internal/textutil"
	"github.com/semigodking/clisesh/internal/theme"
)

type buttonHit struct {
	rect rect
	id   actionID
}

// modalView contains both the rendered dialog and geometry used for hit
// testing. Rendering and mouse handling both consume this representation.
type modalView struct {
	box       string
	rect      rect
	body      rect
	track     rect
	total     int
	maxOffset int
	offset    int
	buttons   []buttonHit
}

func (m Model) screenWidth() int {
	if m.width > 0 {
		return m.width
	}
	return 80
}

func (m Model) screenHeight() int {
	return m.listHeight() + 3
}

func centeredModalRect(box string, width, frameHeight int) rect {
	lines := strings.Split(box, "\n")
	boxW := 0
	for _, ln := range lines {
		if w := lipgloss.Width(ln); w > boxW {
			boxW = w
		}
	}
	boxH := len(lines)
	startCol := (width - boxW) / 2
	if startCol < 0 {
		startCol = 0
	}
	startRow := (frameHeight - boxH) / 2
	if startRow < 1 {
		startRow = 1
	}
	return rect{X: startCol, Y: startRow, W: boxW, H: boxH}.intersect(rect{W: width, H: frameHeight})
}

func (m Model) buildModalBox(lines []string, contentWidth int, buttonLine int, spans []buttonSpan, border string, width, frameHeight int) modalView {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(border)).
		Padding(0, 2).
		Width(contentWidth + 2).
		Render(strings.Join(lines, "\n"))
	r := centeredModalRect(box, width, frameHeight)
	mv := modalView{box: box, rect: r}
	contentX := r.X + 3
	contentY := r.Y + 1
	screen := rect{W: width, H: frameHeight}
	for _, sp := range spans {
		br := rect{X: contentX + sp.x, Y: contentY + buttonLine, W: sp.w, H: 1}.intersect(screen)
		if !br.empty() {
			mv.buttons = append(mv.buttons, buttonHit{rect: br, id: sp.id})
		}
	}
	return mv
}

func (m Model) infoScrollMetrics() (contentWidth, textWidth, window, total int, wrapped []string) {
	w := m.screenWidth()
	boxWidth := w - 8
	if boxWidth > 76 {
		boxWidth = 76
	}
	if boxWidth < 20 {
		boxWidth = 20
	}
	contentWidth = boxWidth - 6
	if contentWidth < 10 {
		contentWidth = 10
	}
	// Reserve two columns for the scrollbar gutter.
	textWidth = contentWidth - 2
	if textWidth < 4 {
		textWidth = 4
	}
	window = 8
	if m.height > 24 {
		window = m.height - 17
	}
	if h := m.height; h > 0 && window > h-15 {
		window = h - 15
	}
	if window < 3 {
		window = 3
	}
	s, ok := m.current()
	if !ok {
		return contentWidth, textWidth, window, 0, nil
	}
	wrapped = textutil.WrapByWidth(m.displayDescription(s.Description), textWidth)
	if len(wrapped) == 0 {
		wrapped = []string{""}
	}
	total = len(wrapped)
	return contentWidth, textWidth, window, total, wrapped
}

func (m Model) infoMaxOffset() int {
	_, _, window, total, _ := m.infoScrollMetrics()
	return maxInt(0, total-window)
}

func (m *Model) normalizeInfoOffset() {
	m.infoOffset = clampOffset(m.infoOffset, m.infoMaxOffset())
}

func (m *Model) scrollInfo(delta int) {
	m.infoOffset += delta
	m.normalizeInfoOffset()
}

func (m Model) infoModal() modalView {
	w := m.screenWidth()
	s, ok := m.current()
	if !ok {
		return modalView{}
	}
	contentWidth, _, window, total, wrapped := m.infoScrollMetrics()

	lines := []string{
		m.theme.Style(theme.Title).Render(i18n.T("dialog.info.title")),
		"",
	}
	addField := func(label, value string) {
		lines = append(lines, formatModalField(label, textutil.Truncate(value, maxInt(1, contentWidth-12))))
	}
	addField(i18n.T("dialog.info.id"), s.ID)
	addField(i18n.T("dialog.info.age"), ageOf(s))
	if s.ProviderID != "" {
		addField(i18n.T("dialog.info.provider"), s.ProviderID)
	}
	if s.CWD != "" {
		addField(i18n.T("dialog.info.directory"), s.CWD)
	}
	status := i18n.T("dialog.info.inactive")
	if s.Locked {
		status = m.theme.Style(theme.Lock).Render(i18n.T("dialog.info.active"))
	}
	addField(i18n.T("dialog.info.status"), status)
	lines = append(lines, "", i18n.T("dialog.info.description"))

	maxOff := maxInt(0, total-window)
	offset := clampOffset(m.infoOffset, maxOff)
	bodyStart := len(lines)
	bar := scrollbar(total, window, offset)
	end := minInt(total, offset+window)
	for i := 0; i < window; i++ {
		line := ""
		if offset+i < end {
			line = wrapped[offset+i]
		}
		lines = append(lines, appendScrollbar(line, contentWidth, 2, bar[i]))
	}

	footerStyle := m.theme.Style(theme.Footer)
	footerBg := m.theme.BgColor(theme.Footer)
	if total > window {
		lines = append(lines, footerStyle.Render(i18n.T("dialog.info.scroll_range", offset+1, end, total))+
			m.formatKeyBadge("↑/↓", footerBg)+footerStyle.Render(": "+i18n.T("action.scroll")))
	}
	lines = append(lines, "")
	specs := []buttonSpec{{id: actCloseModal, key: "Esc", label: i18n.T("dialog.info.close")}}
	btnLine, spans := m.renderButtonLine(specs, footerStyle, footerBg, m.hoveredFor("modal"))
	buttonLine := len(lines)
	lines = append(lines, btnLine)

	mv := m.buildModalBox(lines, contentWidth, buttonLine, spans, borderColor, w, m.screenHeight())
	if mv.rect.empty() {
		return mv
	}
	originX := mv.rect.X + 3
	originY := mv.rect.Y + 1
	mv.body = rect{X: originX, Y: originY + bodyStart, W: contentWidth - 2, H: window}.intersect(mv.rect)
	mv.track = rect{X: originX + contentWidth - 2, Y: originY + bodyStart, W: 2, H: window}.intersect(mv.rect)
	mv.total = total
	mv.maxOffset = maxOff
	mv.offset = offset
	return mv
}

func (m Model) errorScrollMetrics() (contentWidth, textWidth, window, total int, lines []string) {
	w := m.screenWidth()
	h := m.height
	if h <= 0 {
		h = 24
	}
	boxWidth := w - 6
	if boxWidth > 90 {
		boxWidth = 90
	}
	if boxWidth < 30 {
		boxWidth = 30
	}
	contentWidth = boxWidth - 6
	if contentWidth < 20 {
		contentWidth = 20
	}
	textWidth = contentWidth - 2
	if textWidth < 8 {
		textWidth = 8
	}
	window = h - 10
	if window > 25 {
		window = 25
	}
	if window < 3 {
		window = 3
	}
	rawErr := m.lastErr
	if rawErr == "" {
		rawErr = i18n.T("dialog.error.no_details")
	}
	for _, rawLine := range strings.Split(rawErr, "\n") {
		wrapped := textutil.WrapByWidth(rawLine, textWidth)
		if len(wrapped) == 0 {
			lines = append(lines, "")
		} else {
			lines = append(lines, wrapped...)
		}
	}
	return contentWidth, textWidth, window, len(lines), lines
}

func (m Model) errorMaxOffset() int {
	_, _, window, total, _ := m.errorScrollMetrics()
	return maxInt(0, total-window)
}

func (m *Model) normalizeErrorOffset() {
	m.errOffset = clampOffset(m.errOffset, m.errorMaxOffset())
}

func (m *Model) scrollError(delta int) {
	m.errOffset += delta
	m.normalizeErrorOffset()
}

func (m Model) errorModal() modalView {
	w := m.screenWidth()
	contentWidth, _, viewHeight, total, allLines := m.errorScrollMetrics()

	titleText := i18n.T("dialog.error.title")
	if m.errKind == "resume" {
		titleText = i18n.T("dialog.error.resume_title")
	} else if m.errKind == "summarize" {
		titleText = i18n.T("dialog.error.summarize_title")
	} else if strings.HasPrefix(m.status, i18n.T("status.resume_failed")) {
		titleText = i18n.T("dialog.error.resume_title")
	} else if strings.HasPrefix(m.status, i18n.T("status.summarize_failed", "")) {
		titleText = i18n.T("dialog.error.summarize_title")
	}
	title := m.theme.Style(theme.Warning).Render(titleText)
	lines := []string{title, ""}

	maxOff := maxInt(0, total-viewHeight)
	offset := clampOffset(m.errOffset, maxOff)
	end := minInt(total, offset+viewHeight)
	bodyStart := len(lines)
	bar := scrollbar(total, viewHeight, offset)
	for i := 0; i < viewHeight; i++ {
		line := ""
		if offset+i < end {
			line = allLines[offset+i]
		}
		lines = append(lines, appendScrollbar(line, contentWidth, 2, bar[i]))
	}

	footerStyle := m.theme.Style(theme.Footer)
	footerBg := m.theme.BgColor(theme.Footer)
	if total > viewHeight {
		lines = append(lines, footerStyle.Render(i18n.T("dialog.error.scroll_range", offset+1, end, total))+
			m.formatKeyBadge("↑/↓/PgUp/PgDn", footerBg)+footerStyle.Render(": "+i18n.T("action.scroll")))
	}
	lines = append(lines, "")
	specs := []buttonSpec{{id: actCloseModal, key: "Esc", label: i18n.T("dialog.error.close")}}
	btnLine, spans := m.renderButtonLine(specs, footerStyle, footerBg, m.hoveredFor("modal"))
	buttonLine := len(lines)
	lines = append(lines, btnLine)

	mv := m.buildModalBox(lines, contentWidth, buttonLine, spans, "1", w, m.screenHeight())
	if mv.rect.empty() {
		return mv
	}
	originX := mv.rect.X + 3
	originY := mv.rect.Y + 1
	mv.body = rect{X: originX, Y: originY + bodyStart, W: contentWidth - 2, H: viewHeight}.intersect(mv.rect)
	mv.track = rect{X: originX + contentWidth - 2, Y: originY + bodyStart, W: 2, H: viewHeight}.intersect(mv.rect)
	mv.total = total
	mv.maxOffset = maxOff
	mv.offset = offset
	return mv
}

func (m Model) editModal() modalView {
	w := m.screenWidth()
	boxWidth := w - 8
	if boxWidth > 76 {
		boxWidth = 76
	}
	if boxWidth < 30 {
		boxWidth = 30
	}
	contentWidth := boxWidth - 6
	if contentWidth < 20 {
		contentWidth = 20
	}

	m.editInput.Width = contentWidth - textutil.DisplayWidth(m.editInput.Prompt) - 2
	if m.editInput.Width < 10 {
		m.editInput.Width = 10
	}
	lines := []string{
		m.theme.Style(theme.Title).Render(i18n.T("dialog.edit.title")),
		"",
	}
	for _, s := range m.sessions {
		if s.ID == m.editSessionID {
			badge := ProviderBadge(s.ProviderID)
			lines = append(lines, formatModalField(i18n.T("dialog.edit.session"), "["+badge+"] "+s.ID))
			break
		}
	}
	lines = append(lines, "", m.editInput.View(), "")
	footerStyle := m.theme.Style(theme.Footer)
	footerBg := m.theme.BgColor(theme.Footer)
	specs := []buttonSpec{
		{id: actSaveEdit, key: "Enter", label: i18n.T("dialog.edit.save")},
		{id: actCancelEdit, key: "Esc", label: i18n.T("dialog.edit.cancel")},
	}
	btnLine, spans := m.renderButtonLine(specs, footerStyle, footerBg, m.hoveredFor("modal"))
	buttonLine := len(lines)
	lines = append(lines, btnLine)

	mv := m.buildModalBox(lines, contentWidth, buttonLine, spans, borderColor, w, m.screenHeight())
	if !mv.rect.empty() {
		// The input line is the last non-empty line before the blank line and buttons.
		inputLine := buttonLine - 2
		mv.body = rect{X: mv.rect.X + 3, Y: mv.rect.Y + 1 + inputLine, W: contentWidth, H: 1}.intersect(mv.rect)
	}
	return mv
}

const modalFieldLabelWidth = 11

// formatModalField aligns label/value pairs by terminal display columns so
// CJK labels line up with ASCII labels.
func formatModalField(label, value string) string {
	return textutil.PadToWidth(label, modalFieldLabelWidth) + " " + value
}

func (m Model) displayDescription(desc string) string {
	switch desc {
	case summarizingPlaceholder:
		return i18n.T("placeholder.summarizing")
	case queuedPlaceholder:
		return i18n.T("placeholder.queued")
	case summarize.NoDescription:
		return i18n.T("placeholder.no_description")
	}
	return desc
}
