package app

import (
	"log/slog"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// The official launcher and Registry share this origin. Never send a
// publisher credential to an origin supplied by a remote caller.
const remoteRegistryOrigin = "https://connect.nexus.iapro.club"

func defaultRemotePresence(st *store.Store) web.RemotePresencePublisher {
	dir, err := config.DataDir()
	if err != nil || st == nil {
		slog.Warn("remote connect local storage unavailable")
		return nil
	}
	vault, err := newRemoteEnrollmentVault(dir)
	if err != nil {
		slog.Warn("remote connect credential vault unavailable")
		return nil
	}
	registry, err := remoteconnect.NewRegistryClient(remoteRegistryOrigin, nil)
	if err != nil {
		slog.Warn("remote connect registry configuration invalid")
		return nil
	}
	return &enrolledPresence{
		vault: vault, store: st, registry: registry,
		lock: func() (func(), error) { return security.LockRemotePresence(dir) },
	}
}
