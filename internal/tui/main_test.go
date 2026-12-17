package tui

import (
	"os"
	"testing"

	"github.com/semigodking/clisesh/internal/i18n"
)

// TestMain pins the default test locale to English so existing assertions do
// not depend on the developer's LANG. Localization tests explicitly switch
// languages and restore the previous value.
func TestMain(m *testing.M) {
	i18n.SetLanguage(i18n.English)
	os.Exit(m.Run())
}
