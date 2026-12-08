//go:build !windows

package app

import (
	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// The SDK HostRuntime has not been wired into normal startup on these targets.
// Do not expose presence until canonical runtime composition is available.
func defaultRemotePresence(_ *store.Store) web.RemotePresencePublisher {
	return nil
}
