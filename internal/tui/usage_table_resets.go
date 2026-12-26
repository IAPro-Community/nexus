package tui

import (
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// resetsSoonWindow is how close a quota reset must be for the usage table to
// flag it. The scheduler weighs reset time itself; this is only the cue.
const resetsSoonWindow = time.Hour

// groupResetsSoon reports whether a window that still has capacity resets
// within resetsSoonWindow, meaning that quota is best spent before it renews.
func groupResetsSoon(windows []quota.Window, now time.Time) bool {
	for _, w := range windows {
		if w.ResetTime == nil || w.Remaining <= 0 {
			continue
		}
		if until := w.ResetTime.Sub(now); until > 0 && until <= resetsSoonWindow {
			return true
		}
	}
	return false
}
