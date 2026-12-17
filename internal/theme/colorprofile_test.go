package theme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func envFromMap(m map[string]string) func(string) string {
	return func(key string) string { return m[key] }
}

func TestDetectColorProfile(t *testing.T) {
	cases := []struct {
		name  string
		env   map[string]string
		isTTY bool
		want  termenv.Profile
	}{
		{"xterm falls back to ANSI", map[string]string{"TERM": "xterm"}, true, termenv.ANSI},
		{"screen falls back to ANSI", map[string]string{"TERM": "screen"}, true, termenv.ANSI},
		{"tmux falls back to ANSI", map[string]string{"TERM": "tmux"}, true, termenv.ANSI},
		{"rxvt falls back to ANSI", map[string]string{"TERM": "rxvt"}, true, termenv.ANSI},
		{"xterm-256color", map[string]string{"TERM": "xterm-256color"}, true, termenv.ANSI256},
		{"screen-256color", map[string]string{"TERM": "screen-256color"}, true, termenv.ANSI256},
		{"truecolor env", map[string]string{"TERM": "xterm", "COLORTERM": "truecolor"}, true, termenv.TrueColor},
		{"screen truecolor degrades to 256", map[string]string{"TERM": "screen", "COLORTERM": "truecolor"}, true, termenv.ANSI256},
		{"tmux screen truecolor", map[string]string{"TERM": "screen", "COLORTERM": "truecolor", "TERM_PROGRAM": "tmux"}, true, termenv.TrueColor},
		{"direct suffix is truecolor", map[string]string{"TERM": "xterm-direct"}, true, termenv.TrueColor},
		{"kitty is truecolor", map[string]string{"TERM": "xterm-kitty"}, true, termenv.TrueColor},
		{"wezterm is truecolor", map[string]string{"TERM": "wezterm"}, true, termenv.TrueColor},
		{"linux is ANSI", map[string]string{"TERM": "linux"}, true, termenv.ANSI},
		{"ansi term", map[string]string{"TERM": "vt100-ansi"}, true, termenv.ANSI},
		{"dumb terminal", map[string]string{"TERM": "dumb"}, true, termenv.Ascii},
		{"empty term", map[string]string{}, true, termenv.Ascii},
		{"no color", map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1"}, true, termenv.Ascii},
		{"clicolor disabled", map[string]string{"TERM": "xterm-256color", "CLICOLOR": "0"}, true, termenv.Ascii},
		{"clicolor forced", map[string]string{"TERM": "xterm", "CLICOLOR": "0", "CLICOLOR_FORCE": "1"}, true, termenv.ANSI},
		{"non-tty is ascii", map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"}, false, termenv.Ascii},
		{"google cloud shell", map[string]string{"TERM": "xterm", "GOOGLE_CLOUD_SHELL": "true"}, true, termenv.TrueColor},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := detectColorProfile(envFromMap(tc.env), tc.isTTY); got != tc.want {
				t.Fatalf("detectColorProfile(%v, %v) = %v, want %v", tc.env, tc.isTTY, got, tc.want)
			}
		})
	}
}

func TestANSIProfileRendersHeaderAndStatus(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	th, err := Load("default", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []Role{Header, Status, Footer, Cursor} {
		rendered := th.Style(role).Render("sample")
		if !strings.Contains(rendered, "\x1b[") {
			t.Errorf("%s did not render ANSI escapes under ANSI profile: %q", RoleName(role), rendered)
		}
	}
}
