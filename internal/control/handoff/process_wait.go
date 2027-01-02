package handoff

import (
	"context"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const (
	processStopPollInterval = 50 * time.Millisecond
	sourceStopDialTimeout   = 5 * time.Second
)

// requestSourceStop asks the source host to stop. Connecting to a missing
// endpoint can retry until the dial deadline (named pipes on Windows), so the
// dial follows the caller's context: a canceled handoff returns promptly and
// never sends a stop request afterwards.
func requestSourceStop(ctx context.Context, runtimeID string) {
	dialCtx, cancel := context.WithTimeout(ctx, sourceStopDialTimeout)
	defer cancel()
	client, err := protocol.NewClientContext(dialCtx, runtimeID)
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()
	if ctx.Err() != nil {
		return
	}
	_ = client.Stop()
}

// waitForProcessStop waits for the source process to stop without hiding
// cancellation from the caller. A false result means the deadline or context
// ended while the process was still alive.
func waitForProcessStop(ctx context.Context, pid int, timeout time.Duration) bool {
	if !registry.IsProcessAlive(pid) {
		return true
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(processStopPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return !registry.IsProcessAlive(pid)
		case <-ticker.C:
			if !registry.IsProcessAlive(pid) {
				return true
			}
		}
	}
}
