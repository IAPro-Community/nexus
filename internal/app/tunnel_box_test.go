package app

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/localization"
)

// The tunnel summary is a fixed-width box. Translating the labels (or using a
// longer URL) must not push a row past the frame, so each generated line has to
// keep exactly the same rune width as the borders.
func TestTunnelBoxKeepsItsFrame(t *testing.T) {
	previous := localization.Current()
	t.Cleanup(func() { localization.Set(previous) })

	const frameWidth = 65
	for _, locale := range []string{"pt-BR", "en", "es"} {
		localization.Set(locale)
		label := localization.T("tunnel.publicURL")
		line := tunnelBoxLine(label, "https://abcdefghijklmnopqrstuvwxyz.trycloudflare.com")
		if got := utf8.RuneCountInString(line); got != frameWidth {
			t.Fatalf("%s: line width %d, want %d: %q", locale, got, frameWidth, line)
		}
		if !strings.Contains(line, label) {
			t.Fatalf("%s: line lost the label: %q", locale, line)
		}
		if !strings.HasPrefix(line, "║") || !strings.HasSuffix(line, "║") {
			t.Fatalf("%s: line lost its frame: %q", locale, line)
		}
	}

	overflow := tunnelBoxLine("Invite:", strings.Repeat("a", 200))
	if got := utf8.RuneCountInString(overflow); got != frameWidth {
		t.Fatalf("overflow line width %d, want %d: %q", got, frameWidth, overflow)
	}
	if !strings.Contains(overflow, "...") {
		t.Fatalf("overflow must be elided, got %q", overflow)
	}
}
