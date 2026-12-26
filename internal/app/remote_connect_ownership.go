package app

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

// remoteConnectLockWait bounds how long a starting presence waits for short
// offline owner requests (the panel polls every 1.5s). Without it a poll that
// happens to hold the lock makes the only publication attempt fail silently.
const remoteConnectLockWait = 5 * time.Second

// lockedRemoteConnectHost is a product adapter for installation-level OS
// ownership. The SDK continues to own session admission and grant effects.
// An offline revocation must not mutate a ledger owned by another process
// with active sessions, which would leave that process's gate unaware.
type lockedRemoteConnectHost struct {
	web.RemoteConnectHost
	lock func() (func(), error)

	mu      sync.Mutex
	running bool
}

func (h *lockedRemoteConnectHost) Run(ctx context.Context, address string, observe func(error)) error {
	if ctx == nil || ctx.Err() != nil || h.lock == nil {
		return errors.New("remote connect installation ownership unavailable")
	}
	h.mu.Lock()
	if h.running {
		h.mu.Unlock()
		return errors.New("remote connect installation already running")
	}
	release, err := h.acquire(ctx)
	if err != nil {
		h.mu.Unlock()
		return err
	}
	h.running = true
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		// Run includes the SDK withdrawal and reconciliation shutdown.
		// Wait for an in-flight owner request before releasing ownership.
		h.running = false
		release()
	}()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return h.RemoteConnectHost.Run(ctx, address, observe)
}

// acquire waits for the installation lock while short-lived owner requests
// hold it, bounded by remoteConnectLockWait and the caller context. Any other
// failure (unsafe directory, unsupported platform) is returned immediately.
func (h *lockedRemoteConnectHost) acquire(ctx context.Context) (func(), error) {
	deadline := time.Now().Add(remoteConnectLockWait)
	for {
		release, err := h.lock()
		if err == nil {
			return release, nil
		}
		if !security.RemotePresenceLockBusy(err) || !time.Now().Before(deadline) {
			return nil, err
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// Available reports whether this process may publish the installation now.
// The automatic connection asks before opening a public tunnel, so a second
// Nexus process does not expose an address that can never admit a device.
func (h *lockedRemoteConnectHost) Available() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running {
		return true
	}
	if h.lock == nil {
		return false
	}
	release, err := h.lock()
	if err != nil {
		return false
	}
	release()
	return true
}

func (h *lockedRemoteConnectHost) ownerHandler(owner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.mu.Lock()
		defer h.mu.Unlock()
		if r.Context().Err() != nil || h.lock == nil {
			http.Error(w, "remote connect installation ownership unavailable", http.StatusServiceUnavailable)
			return
		}
		if !h.running {
			release, err := h.lock()
			if err != nil {
				http.Error(w, "remote connect installation ownership unavailable", http.StatusServiceUnavailable)
				return
			}
			defer release()
		}
		owner.ServeHTTP(w, r)
	})
}

var _ web.RemoteConnectHost = (*lockedRemoteConnectHost)(nil)
