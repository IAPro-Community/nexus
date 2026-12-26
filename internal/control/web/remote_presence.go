package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

// RemotePresencePublisher is implemented by the shared SDK publisher of an
// explicitly enrolled host. It neither starts a tunnel nor grants sessions.
type RemotePresencePublisher interface {
	Run(context.Context, string, func(error)) error
}

// RemoteConnectHost is the SDK host runtime, not a second authentication
// implementation. Its stream is available only for the owned generation.
// Deactivate closes admission synchronously; it must not call back into
// tunnelManager or wait for a network request.
type RemoteConnectHost interface {
	RemotePresencePublisher
	http.Handler
	Deactivate()
}

// startPresenceLocked is called only for a ready, owned tunnel generation.
// Keep the previous done channel even after cancellation: a replacement
// must not publish until the old signed withdrawal has finished.
func (tm *tunnelManager) startPresenceLocked(p RemotePresencePublisher, address string) {
	tm.cancelPresenceLocked()
	if p == nil || tm.closed || remoteconnect.ValidateQuickTunnelURL(address) != nil {
		return
	}
	previous := tm.presenceDone
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	tm.presenceCancel = cancel
	tm.presenceDone = done
	if host, ok := p.(RemoteConnectHost); ok {
		tm.presenceHost = host
		tm.connectURL.Store(&address)
	}
	go func() {
		defer close(done)
		defer cancel()
		if previous != nil {
			<-previous
		}
		if ctx.Err() != nil {
			return
		}
		if err := p.Run(ctx, address, nil); err != nil && !errors.Is(err, context.Canceled) {
			// The error is the only diagnostic for a failed publication
			// (lock busy, admission blocked, failed signed withdrawal).
			slog.Warn("remote connect presence synchronization ended with an error", "error", err)
		}
	}()
}

// cancelPresenceLocked must run under tm.mu; never wait while holding it.
// It is safe to repeat during shutdown, explicit stop or process exit.
func (tm *tunnelManager) cancelPresenceLocked() {
	tm.connectURL.Store(nil)
	if tm.presenceCancel != nil {
		tm.presenceCancel()
		tm.presenceCancel = nil
	}
	if tm.presenceHost != nil {
		tm.presenceHost.Deactivate()
		tm.presenceHost = nil
	}
}

var _ RemotePresencePublisher = (*remoteconnect.Publisher)(nil)
