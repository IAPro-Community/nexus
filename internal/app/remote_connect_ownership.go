package app

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/IAPro-Community/nexus/internal/control/web"
)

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
	release, err := h.lock()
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
