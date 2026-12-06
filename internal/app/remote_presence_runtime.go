package app

import (
	"context"
	"errors"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// The official launcher and Registry share this origin. Never send a
// publisher credential to an origin supplied by a remote caller.
const remoteRegistryOrigin = "https://connect.nexus.iapro.club"

// enrolledPresence is lazy: starting the local application never provisions
// an identity or opens a tunnel. Only the existing ready-tunnel lifecycle
// invokes Run, which checks the previously approved local enrollment.
type enrolledPresence struct {
	vault    remoteconnect.IdentityVault
	store    *store.Store
	registry *remoteconnect.RegistryClient
	lock     func() (func(), error)
}

func (p *enrolledPresence) Run(ctx context.Context, address string, observe func(error)) error {
	if p.store == nil || p.registry == nil || p.vault == nil || p.lock == nil {
		return errors.New("remote connect dependencies unavailable")
	}
	if err := remoteconnect.ValidateQuickTunnelURL(address); err != nil {
		return err
	}
	identity, err := remoteconnect.LoadIdentity(ctx, p.vault)
	if errors.Is(err, remoteconnect.ErrIdentityMissing) {
		// No owner-approved installation identity yet. Preserve the existing
		// local and one-time invitation flows without publishing presence.
		return nil
	}
	if err != nil {
		return err
	}
	release, err := p.lock()
	if err != nil {
		return err
	}
	defer release()
	enrollment, err := identity.Enrollment()
	if err != nil {
		return err
	}
	var exists int
	if err := p.store.DB().QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM remoteconnect_sequences WHERE host_id = ?)", enrollment.HostID).Scan(&exists); err != nil || exists != 1 {
		return errors.New("remote connect sequence unavailable")
	}
	if err := identity.CheckEnrollment(ctx, p.registry); err != nil {
		return err
	}
	sequences, err := p.store.RemoteConnectSequences()
	if err != nil {
		return err
	}
	publisher, err := identity.Publisher(p.registry, sequences)
	if err != nil {
		return err
	}
	return publisher.Run(ctx, address, observe)
}
