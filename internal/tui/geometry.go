package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/semigodking/clisesh/internal/textutil"
)

// rect is a rectangle in zero-based terminal cells. Width and height are
// half-open extents, so contains uses x < X+W and y < Y+H.
type rect struct {
	X, Y, W, H int
}

func (r rect) contains(x, y int) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (r rect) empty() bool { return r.W <= 0 || r.H <= 0 }

func (r rect) intersect(other rect) rect {
	x0 := maxInt(r.X, other.X)
	y0 := maxInt(r.Y, other.Y)
	x1 := minInt(r.X+r.W, other.X+other.W)
	y1 := minInt(r.Y+r.H, other.Y+other.H)
	if x1 <= x0 || y1 <= y0 {
		return rect{}
	}
	return rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampOffset(offset, maxOffset int) int {
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		return maxOffset
	}
	if offset < 0 {
		return 0
	}
	return offset
}

type buttonSpan struct {
	id    actionID
	x, w  int // x is relative to the start of the rendered button line
	drawn string
}

// renderButtonLine renders clickable key-hint buttons and reports their
// horizontal spans using the same string construction used for rendering.
func (m Model) renderButtonLine(specs []buttonSpec, parentStyle lipgloss.Style, bg string, hovered actionID) (string, []buttonSpan) {
	var b strings.Builder
	var spans []buttonSpan
	x := 0
	for i, it := range specs {
		if i > 0 {
			sep := parentStyle.Render("  ")
			b.WriteString(sep)
			x += lipgloss.Width(sep)
		}
		badge := m.formatKeyBadge(it.key, bg)
		label := parentStyle.Render(": " + it.label)
		if hovered != actNone && it.id == hovered {
			// Hover changes only the background of this button; foreground,
			// weight, and surrounding buttons keep their existing styling.
			badge = m.theme.KeyStyleWithHoverBg(bg).Render(it.key)
			label = m.theme.WithBackground(parentStyle, m.theme.HoverBackground(bg)).Render(": " + it.label)
		}
		w := lipgloss.Width(badge) + lipgloss.Width(label)
		spans = append(spans, buttonSpan{id: it.id, x: x, w: w})
		b.WriteString(badge)
		b.WriteString(label)
		x += w
	}
	return b.String(), spans
}

// scrollbar returns one column of glyphs for a body of total lines shown in a
// viewport of height lines at the supplied offset.
func scrollbar(total, height, offset int) []rune {
	out := make([]rune, height)
	for i := range out {
		out[i] = ' '
	}
	if height <= 0 || total <= height {
		return out
	}
	thumbH := height * height / total
	if thumbH < 1 {
		thumbH = 1
	}
	if thumbH > height {
		thumbH = height
	}
	maxOff := total - height
	if offset < 0 {
		offset = 0
	}
	if offset > maxOff {
		offset = maxOff
	}
	thumbTop := 0
	if maxOff > 0 {
		thumbTop = offset * (height - thumbH) / maxOff
	}
	for i := 0; i < height; i++ {
		if i >= thumbTop && i < thumbTop+thumbH {
			out[i] = '█'
		} else {
			out[i] = '│'
		}
	}
	return out
}

// thumbRect returns the screen rect of the draggable thumb for a vertical
// scrollbar track.
func thumbRect(track rect, total, offset int) rect {
	if track.H <= 0 || total <= track.H {
		return rect{}
	}
	thumbH := track.H * track.H / total
	if thumbH < 1 {
		thumbH = 1
	}
	maxOff := total - track.H
	if offset < 0 {
		offset = 0
	}
	if offset > maxOff {
		offset = maxOff
	}
	top := 0
	if maxOff > 0 {
		top = offset * (track.H - thumbH) / maxOff
	}
	return rect{X: track.X, Y: track.Y + top, W: track.W, H: thumbH}
}

// appendScrollbar adds a reserved gutter and scrollbar glyph to a content line.
func appendScrollbar(line string, width int, gutter int, glyph rune) string {
	textW := width - gutter
	if textW < 1 {
		textW = 1
	}
	line = textutil.Truncate(line, textW)
	pad := textW - textutil.DisplayWidth(line)
	return line + strings.Repeat(" ", maxInt(0, pad)) + strings.Repeat(" ", maxInt(0, gutter-1)) + string(glyph)
}
