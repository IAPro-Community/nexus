//go:build !windows

package app

import (
	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Native vaults for Linux and macOS remain a separate prerequisite.
// Do not silently use a plaintext credential store.
func defaultRemotePresence(_ *store.Store) web.RemotePresencePublisher {
	return nil
}
