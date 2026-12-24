package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/IAPro-SDK/remoteconnect/wsadapter"

	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/control/workspace"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// The canonical publication origin shared by the launcher and the Registry.
// This is the same origin used by the existing enrollment path; the SDK host
// never accepts an origin supplied by a remote caller.
const remoteConnectSDKOrigin = "https://connect.nexus.iapro.club"

// remoteConnectSDKEnabled gates the SDK Remote Connect composition. Owner
// decision (2026-12-08): the SDK flow is the default remote access path, so
// composition is always enabled; NEXUS_REMOTE_CONNECT_SDK=0 is the explicit
// kill-switch for recovery or diagnosis. Without an enrolled identity the
// composition still fails closed and the legacy flow keeps serving.
func remoteConnectSDKEnabled() bool {
	return os.Getenv("NEXUS_REMOTE_CONNECT_SDK") != "0"
}

// composeRemoteConnectHost builds the SDK host runtime and owner API for the
// explicit opt-in path. It loads the durable host identity (provisioning it
// only under the explicit flag and registering its sequence), binds the
// read-only product operation, the WebSocket upgrade adapter and the owner
// approval queue. Any failure leaves the legacy flow untouched.
func composeRemoteConnectHost(ctx context.Context, st *store.Store, services web.RemoteConnectServices) (web.RemoteConnectHost, http.Handler, error) {
	if st == nil {
		return nil, nil, errors.New("remote connect project store unavailable")
	}
	dir, err := config.DataDir()
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect data dir: %w", err)
	}
	vault, err := newRemoteEnrollmentVault(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect vault: %w", err)
	}
	return composeRemoteConnectHostWithLock(ctx, st, vault, services, func() (func(), error) {
		return lockRemoteConnectInstallation(dir)
	})
}

// composeRemoteConnectHostWithLock is the testable installation boundary: the
// platform vault and the installation lock are injected, so tests prove the
// ownership wrapper and the offline-owner fence are actually installed instead
// of only exercising the unwrapped composition.
func composeRemoteConnectHostWithLock(ctx context.Context, st *store.Store, vault remoteconnect.IdentityVault, services web.RemoteConnectServices, lock func() (func(), error)) (web.RemoteConnectHost, http.Handler, error) {
	host, owner, err := composeRemoteConnectHostWithVault(ctx, vault, st, services)
	if err != nil {
		return nil, nil, err
	}
	// One OS-owned installation lock protects both live sessions and
	// offline owner mutations, including when another Nexus process exists.
	locked := &lockedRemoteConnectHost{
		RemoteConnectHost: host,
		lock:              lock,
	}
	return locked, locked.ownerHandler(owner), nil
}

// composeRemoteConnectHostWithVault is the testable composition boundary: the
// platform credential store is injected so the durable identity and sequence
// contract can be exercised without touching the OS keyring.
func composeRemoteConnectHostWithVault(ctx context.Context, vault remoteconnect.IdentityVault, st *store.Store, services web.RemoteConnectServices) (web.RemoteConnectHost, http.Handler, error) {
	if st == nil || vault == nil {
		return nil, nil, errors.New("remote connect project store unavailable")
	}
	// Enrollment stays an explicit local owner action (`nexus tunnel
	// provision`). Startup never mints an identity silently: a missing key or
	// an unregistered sequence keeps the legacy remote access flow untouched,
	// and localEnrollment verifies the durable high-water mark.
	if _, err := localEnrollment(ctx, vault, st, false); err != nil {
		return nil, nil, fmt.Errorf("remote connect enrollment unavailable; run 'nexus tunnel provision': %w", err)
	}
	identity, err := remoteconnect.LoadIdentity(ctx, vault)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect identity: %w", err)
	}

	sequences, err := st.RemoteConnectSequences()
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect sequences: %w", err)
	}
	ledger, err := st.RemoteConnectDeviceGrants()
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect device grants: %w", err)
	}
	registry, err := remoteconnect.NewRegistryClient(remoteConnectSDKOrigin, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect registry: %w", err)
	}
	operations, err := web.RemoteConnectOperations(workspace.DefaultStore(), services)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect operations: %w", err)
	}
	router, err := remoteconnect.NewOperationRouter(operations)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect operation router: %w", err)
	}
	upgrade, err := wsadapter.Upgrade(remoteConnectSDKOrigin)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect transport: %w", err)
	}
	queue := remoteconnect.NewOwnerApprovalQueue()
	host, err := remoteconnect.NewHostRuntime(identity, ledger, registry, sequences,
		remoteConnectSDKOrigin, upgrade, router, queue.Request)
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect host runtime: %w", err)
	}
	owner, err := remoteconnect.NewOwnerHandler(host, queue, []string{web.RoleViewer, web.RoleController})
	if err != nil {
		return nil, nil, fmt.Errorf("remote connect owner handler: %w", err)
	}
	return host, owner, nil
}

// composeRemoteConnectForStartup composes the SDK host when explicitly
// enabled and installs it into the already-listening server. Logging never
// includes identity material or credentials.
func composeRemoteConnectForStartup(ctx context.Context, srv *web.Server, st *store.Store) {
	if srv == nil || !remoteConnectSDKEnabled() || ctx.Err() != nil {
		return
	}
	// Bounded deadline for every step that honors context. The native
	// credential store itself may still block without a deadline; running in
	// this goroutine keeps that pathology isolated from server readiness.
	composeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	go func() {
		defer cancel()
		host, owner, err := composeRemoteConnectHost(composeCtx, st, web.RemoteConnectServices{Open: srv.OpenConnectSession, Push: srv})
		if err != nil {
			slog.Warn("remote connect SDK composition unavailable; keeping legacy remote access", "error", err)
			return
		}
		if composeCtx.Err() != nil {
			host.Deactivate()
			return
		}
		if err := srv.InstallRemoteConnect(host, owner); err != nil {
			host.Deactivate()
			slog.Warn("remote connect SDK host installation refused", "error", err)
			return
		}
		slog.Info("remote connect SDK host installed")
	}()
}
