package theme

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
	"github.com/muesli/termenv"
)

// ConfigureColorProfile detects the terminal's color capability, applies a
// safe fallback for common terminals whose TERM termenv does not recognize
// (such as xterm and screen), and stores the result on Lipgloss's default
// renderer. Call it once before rendering styled output.
func ConfigureColorProfile() termenv.Profile {
	p := detectColorProfile(os.Getenv, stdoutIsTerminal())
	lipgloss.SetColorProfile(p)
	return p
}

func stdoutIsTerminal() bool {
	fd := os.Stdout.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// detectColorProfile mirrors termenv's environment detection, then falls back
// to ANSI for non-dumb TTYs whose TERM is not recognized. Non-TTY output and
// explicit color-disabling settings stay uncolored.
func detectColorProfile(getenv func(string) string, isTTY bool) termenv.Profile {
	if !isTTY {
		return termenv.Ascii
	}

	cliColor := getenv("CLICOLOR")
	cliColorForced := getenv("CLICOLOR_FORCE")
	forced := cliColorForced != "" && cliColorForced != "0"
	if getenv("NO_COLOR") != "" || (cliColor == "0" && !forced) {
		return termenv.Ascii
	}

	term := strings.TrimSpace(getenv("TERM"))
	if term == "" || strings.EqualFold(term, "dumb") {
		return termenv.Ascii
	}

	if getenv("GOOGLE_CLOUD_SHELL") == "true" {
		return termenv.TrueColor
	}

	lowerTerm := strings.ToLower(term)
	lowerColorTerm := strings.ToLower(strings.TrimSpace(getenv("COLORTERM")))
	switch lowerColorTerm {
	case "24bit", "truecolor":
		if strings.HasPrefix(lowerTerm, "screen") && getenv("TERM_PROGRAM") != "tmux" {
			return termenv.ANSI256
		}
		return termenv.TrueColor
	case "yes", "true":
		return termenv.ANSI256
	}

	switch lowerTerm {
	case "xterm-kitty", "wezterm":
		return termenv.TrueColor
	case "linux":
		return termenv.ANSI
	}
	switch {
	case strings.Contains(lowerTerm, "256color"):
		return termenv.ANSI256
	case strings.Contains(lowerTerm, "color"):
		return termenv.ANSI
	case strings.Contains(lowerTerm, "ansi"):
		return termenv.ANSI
	case strings.HasSuffix(lowerTerm, "-direct"):
		return termenv.TrueColor
	}

	// TTYs with common but unrecognized TERM names (xterm, screen, tmux,
	// rxvt, st, ...) still support ANSI colors. Use ANSI rather than claiming
	// 256-color support.
	return termenv.ANSI
}
