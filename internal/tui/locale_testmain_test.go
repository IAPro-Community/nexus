package tui

import (
	"os"
	"testing"

	"github.com/IAPro-Community/nexus/internal/localization"
)

// The strings asserted across this package are the Brazilian Portuguese
// catalog ("Reset em", "1/3 lançáveis", the help chrome). Pin the locale here
// instead of letting the host LANG decide; per-language behaviour is covered
// explicitly by TestUsageTableFollowsTheLocale.
func TestMain(m *testing.M) {
	localization.Set("pt-BR")
	os.Exit(m.Run())
}
