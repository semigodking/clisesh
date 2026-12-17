package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/semigodking/clisesh/internal/domain"
	"github.com/semigodking/clisesh/internal/i18n"
	"github.com/semigodking/clisesh/internal/textutil"
	"github.com/semigodking/clisesh/internal/theme"
)

// View implements tea.Model.
func (m Model) View() string {
	if m.quitting {
		return ""
	}
	base := m.viewFrame()
	if m.mode == modeInfo {
		return compositeModal(base, m.infoModal())
	}
	if m.mode == modeError {
		return compositeModal(base, m.errorModal())
	}
	if m.mode == modeEditDesc {
		return compositeModal(base, m.editModal())
	}
	return base
}

// viewFrame renders the normal full-screen frame (header, list, status, footer).
func (m Model) viewFrame() string {
	w := m.width
	if w <= 0 {
		w = 80
	}
	var b strings.Builder
	b.WriteString(m.viewHeader(w))
	b.WriteByte('\n')
	b.WriteString(m.viewList(w))
	b.WriteString(m.viewStatus(w))
	b.WriteByte('\n')
	b.WriteString(m.viewFooter(w))
	return b.String()
}

func (m Model) viewHeader(w int) string {
	title := i18n.T("app.title", m.provider.ID())
	line := center(title, w)
	return m.theme.Style(theme.Header).Render(textutil.PadToWidth(line, w))
}

func (m Model) viewList(w int) string {
	f := m.filtered()
	lh := m.listHeight()
	var b strings.Builder
	drawn := 0
	for i := m.offset; i < len(f) && drawn < lh; i++ {
		b.WriteString(m.viewRow(f[i], i == m.cursor, w))
		b.WriteByte('\n')
		drawn++
	}
	// Pad remaining rows so the layout is stable.
	for ; drawn < lh; drawn++ {
		b.WriteString(strings.Repeat(" ", 0))
		b.WriteByte('\n')
	}
	return b.String()
}

// viewRow renders a single session row with uniform column positions.
func (m Model) viewRow(s domain.Session, isCursor bool, w int) string {
	mark := " "
	if m.marked[s.ID] {
		mark = "✓"
	}
	lock := " "
	if s.Locked {
		lock = "●"
	}
	badge := ProviderBadge(s.ProviderID)
	age := leftPad(textutil.Truncate(ageOf(s), 9), 9)
	// Uniform prefix: " M L BBB  AGE  [SHORTID]  " (BBB = 3-character provider badge)
	prefix := fmt.Sprintf(" %s %s %s  %s  [%s]  ", mark, lock, badge, age, s.ShortID())
	descWidth := w - textutil.DisplayWidth(prefix)
	if descWidth < 0 {
		descWidth = 0
	}
	desc := textutil.Truncate(m.displayDescription(s.Description), descWidth)
	line := textutil.PadToWidth(prefix+desc, w)

	switch {
	case isCursor:
		role := theme.Cursor
		return m.colorBadgesInLine(line, s, &role)
	case m.marked[s.ID]:
		role := theme.Marked
		return m.colorBadgesInLine(line, s, &role)
	default:
		return m.colorBadgesInLine(line, s, nil)
	}
}

// colorBadgesInLine renders the session row, coloring the active lock glyph (green)
// and provider badge (signature brand color). When role is non-nil (Cursor or Marked),
// the lock and badge inherit the row's background color so the highlight bar remains solid.
// Layout in prefix:
// index 0: ' '
// index 1: mark (' ' or '✓')
// index 2: ' '
// index 3: lock (' ' or '●')
// index 4: ' '
// index 5..7: provider badge (3 characters)
// index 8..: rest of row
func (m Model) colorBadgesInLine(line string, s domain.Session, role *theme.Role) string {
	runes := []rune(line)
	if len(runes) < 9 {
		if role != nil {
			return m.theme.Style(*role).Render(line)
		}
		return line
	}

	if role == nil {
		var lockPart string
		if s.Locked && runes[3] == '●' {
			lockPart = m.theme.Style(theme.Lock).Render("●")
		} else {
			lockPart = string(runes[3])
		}

		badgeText := string(runes[5:8])
		badgePart := m.theme.ProviderColor(s.ProviderID).Render(badgeText)

		return string(runes[:3]) + lockPart + " " + badgePart + string(runes[8:])
	}

	rowBg := m.theme.BgColor(*role)
	rowStyle := m.theme.Style(*role)
	lockStyle := m.theme.LockStyleWithBg(rowBg)
	badgeStyle := m.theme.ProviderColorWithBg(s.ProviderID, rowBg)

	part0 := rowStyle.Render(string(runes[:3]))
	var partLock string
	if s.Locked && runes[3] == '●' {
		partLock = lockStyle.Render("●")
	} else {
		partLock = rowStyle.Render(string(runes[3]))
	}
	partSpace := rowStyle.Render(" ")
	badgeText := string(runes[5:8])
	partBadge := badgeStyle.Render(badgeText)
	partRest := rowStyle.Render(string(runes[8:]))

	return part0 + partLock + partSpace + partBadge + partRest
}

// statusText returns the text to display in the status bar.
// summState.status (written via the shared pointer) takes priority over
// m.status so that progress set inside Init()'s value-receiver call—which
// cannot modify m.status directly—is still visible in the outer model's View.
func (m Model) statusText() string {
	if m.summState != nil && m.summState.status != "" {
		return m.summState.status
	}
	return m.status
}

func tailByDisplayWidth(s string, maxCols int) string {
	if maxCols <= 0 {
		return ""
	}
	s = strings.ToValidUTF8(s, "")
	if textutil.DisplayWidth(s) <= maxCols {
		return s
	}
	runes := []rune(s)
	used := 0
	start := len(runes)
	for i := len(runes) - 1; i >= 0; i-- {
		cw := textutil.CharWidth(runes[i])
		if used+cw > maxCols {
			break
		}
		used += cw
		start = i
	}
	return string(runes[start:])
}

func (m Model) viewStatus(w int) string {
	f := m.filtered()
	total := len(f)
	pos := 0
	if total > 0 {
		pos = m.cursor + 1
	}
	rightText := fmt.Sprintf(" %d/%d ", pos, total)

	isError := m.mode != modeFilter && m.lastErr != "" && (m.errKind == "summarize" || m.errKind == "resume")

	statusBg := m.theme.BgColor(theme.Status)
	statusStyle := m.theme.Style(theme.Status)
	if isError {
		warnStyle := m.theme.Style(theme.Warning)
		warnBg := m.theme.BgColor(theme.Warning)
		if warnBg != "" {
			statusBg = warnBg
			statusStyle = warnStyle
		} else {
			statusStyle = warnStyle
			if statusBg != "" {
				statusStyle = statusStyle.Background(lipgloss.Color(statusBg))
			}
		}
	}

	right := statusStyle.Render(rightText)
	rightW := lipgloss.Width(right)

	var renderedLeft string
	st := m.statusText()
	switch {
	case m.mode == modeFilter:
		filterPrompt := i18n.T("status.filter")
		cursorGlyph := "▌"
		maxFilterLen := w - rightW - textutil.DisplayWidth(filterPrompt) - textutil.DisplayWidth(cursorGlyph)
		dispFilter := m.filter
		if maxFilterLen > 0 && textutil.DisplayWidth(dispFilter) > maxFilterLen {
			dispFilter = tailByDisplayWidth(dispFilter, maxFilterLen)
		} else if maxFilterLen <= 0 {
			dispFilter = ""
		}
		renderedLeft = statusStyle.Render(filterPrompt + dispFilter + cursorGlyph)
	case st != "":
		cleanStatus := textutil.SingleLine(st)
		if isError {
			hintKey := m.formatKeyBadge("E", statusBg)
			hintKeyW := lipgloss.Width(hintKey)
			hintSuffix := ": " + i18n.T("status.show_error") + "]"
			hintTotalW := hintKeyW + textutil.DisplayWidth(hintSuffix)

			maxStatusLen := w - rightW - hintTotalW - 1
			if maxStatusLen < 10 {
				maxStatusLen = 10
			}
			truncated := textutil.Truncate(cleanStatus, maxStatusLen)
			renderedLeft = statusStyle.Render(" "+truncated+" [") + hintKey + statusStyle.Render(hintSuffix)
		} else {
			maxStatusLen := w - rightW - 1
			if maxStatusLen < 10 {
				maxStatusLen = 10
			}
			renderedLeft = statusStyle.Render(" " + textutil.Truncate(cleanStatus, maxStatusLen))
		}
	case len(m.marked) > 0:
		renderedLeft = statusStyle.Render(i18n.T("status.marked", len(m.marked)))
	default:
		if s, ok := m.current(); ok {
			badge := ProviderBadge(s.ProviderID)
			maxStatusLen := w - rightW - 1
			if maxStatusLen < 10 {
				maxStatusLen = 10
			}
			plain := fmt.Sprintf(" [%s] %s  %s", badge, s.ID, s.CWD)
			renderedLeft = statusStyle.Render(textutil.Truncate(plain, maxStatusLen))
		} else {
			renderedLeft = statusStyle.Render(i18n.T("status.sessions", total))
		}
	}

	leftW := lipgloss.Width(renderedLeft)
	gap := w - leftW - rightW
	if gap < 0 {
		gap = 0
	}
	line := renderedLeft + statusStyle.Render(strings.Repeat(" ", gap)) + right
	currentWidth := lipgloss.Width(line)
	if currentWidth < w {
		line += statusStyle.Render(strings.Repeat(" ", w-currentWidth))
	}
	return line
}

func (m Model) formatKeyBadge(key string, parentBg string) string {
	return m.theme.KeyStyleWithBg(parentBg).Render(key)
}

func (m Model) viewFooter(w int) string {
	line, _ := m.footerLayout(w)
	return line
}

// footerLayout renders footer buttons and computes their screen hit regions.
// Rendering and mouse handling share this single layout pass.
func (m Model) footerLayout(w int) (string, []buttonHit) {
	footerStyle := m.theme.Style(theme.Footer)
	footerBg := m.theme.BgColor(theme.Footer)
	var line string
	var spans []buttonSpan
	xOffset := 0

	if m.mode == modeConfirmDelete {
		warnStyle := m.theme.Style(theme.Warning)
		warnBg := m.theme.BgColor(theme.Warning)
		n := len(m.deleteTargets())
		key := "action.delete_prompt"
		if m.hasActiveTarget() {
			key = "action.delete_prompt_active"
		}
		prefix := warnStyle.Render(i18n.T(key, n))
		rendered, ss := m.renderButtonLine(m.footerButtons(), warnStyle, warnBg, m.hoveredFor("footer"))
		line = prefix + rendered
		spans = ss
		xOffset = lipgloss.Width(prefix)
		footerStyle = warnStyle
	} else {
		specs := m.footerButtons()
		rendered, ss := m.renderButtonLine(specs, footerStyle, footerBg, m.hoveredFor("footer"))
		prefix := footerStyle.Render(" ")
		line = prefix + rendered
		spans = ss
		xOffset = lipgloss.Width(prefix)
		if m.mode == modeFilter {
			extra := footerStyle.Render("  ") +
				m.formatKeyBadge("↑/↓", footerBg) + footerStyle.Render(": "+i18n.T("footer.filter.nav")+"  ("+i18n.T("footer.filter.type")+")")
			line += extra
		}
	}

	var hits []buttonHit
	if len(spans) > 0 {
		for _, sp := range spans {
			r := rect{X: xOffset + sp.x, Y: m.screenHeight() - 1, W: sp.w, H: 1}.intersect(rect{W: m.screenWidth(), H: m.screenHeight()})
			if !r.empty() {
				hits = append(hits, buttonHit{rect: r, id: sp.id})
			}
		}
	}
	if cw := lipgloss.Width(line); cw < w {
		line += footerStyle.Render(strings.Repeat(" ", w-cw))
	}
	return line, hits
}

// compositeModal overlays box at the geometry rectangle calculated by the
// modal builder, preserving surrounding content on both sides.
func compositeModal(base string, mv modalView) string {
	if mv.box == "" || mv.rect.empty() {
		return base
	}
	return compositeAt(base, mv.box, mv.rect.X, mv.rect.Y, mv.rect.W)
}

func compositeAt(base, box string, startCol, startRow, width int) string {
	baseLines := strings.Split(base, "\n")
	boxLines := strings.Split(box, "\n")
	for i, bl := range boxLines {
		row := startRow + i
		if row < 0 || row >= len(baseLines) {
			continue
		}
		baseLines[row] = overlayLine(baseLines[row], bl, startCol, width)
	}
	return strings.Join(baseLines, "\n")
}

// overlayLine places overlay onto base starting at display column startCol,
// preserving base content on either side. Operates on display columns and is
// ANSI-aware only for the overlay (base cells under the overlay are replaced).
func overlayLine(base, overlay string, startCol, width int) string {
	basePlain := []rune(stripANSIView(base))
	// Pad base to full width so slicing is safe.
	for textutil.DisplayWidth(string(basePlain)) < width {
		basePlain = append(basePlain, ' ')
	}
	overlayW := lipgloss.Width(overlay)
	left := runesUpToCol(basePlain, startCol)
	rightStart := startCol + overlayW
	right := runesFromCol(basePlain, rightStart)
	return left + overlay + right
}

// borderColor is the dialog border color (cyan, matching the cwd accent).
const borderColor = "6"

// runesUpToCol returns the prefix of runes covering the first `col` display cols.
func runesUpToCol(runes []rune, col int) string {
	used := 0
	var out []rune
	for _, r := range runes {
		cw := textutil.CharWidth(r)
		if used+cw > col {
			break
		}
		out = append(out, r)
		used += cw
	}
	// pad to exactly col
	for used < col {
		out = append(out, ' ')
		used++
	}
	return string(out)
}

// runesFromCol returns the suffix of runes starting at display column `col`.
func runesFromCol(runes []rune, col int) string {
	used := 0
	var out []rune
	started := false
	for _, r := range runes {
		cw := textutil.CharWidth(r)
		if used >= col {
			started = true
		}
		if started {
			out = append(out, r)
		}
		used += cw
	}
	return string(out)
}

// stripANSIView removes ANSI escape sequences (view-local helper).
func stripANSIView(s string) string {
	var b []rune
	inEsc := false
	for _, r := range s {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		b = append(b, r)
	}
	return string(b)
}

// center centers s within width w using spaces (display-width aware).
func center(s string, w int) string {
	sw := textutil.DisplayWidth(s)
	if sw >= w {
		return textutil.Truncate(s, w)
	}
	left := (w - sw) / 2
	return strings.Repeat(" ", left) + s
}

// leftPad right-justifies s to n display columns.
func leftPad(s string, n int) string {
	pad := n - textutil.DisplayWidth(s)
	if pad <= 0 {
		return s
	}
	return strings.Repeat(" ", pad) + s
}
