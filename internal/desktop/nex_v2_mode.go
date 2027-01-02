package desktop

import "github.com/IAPro-Community/nexus/internal/nexus"

// NexV2DesktopEnabled reports whether the native HUD runs. Nex 2.0 is the only
// HUD, so turning it off leaves the Desktop without one.
func NexV2DesktopEnabled() bool {
	return nexus.NexV2Enabled()
}
