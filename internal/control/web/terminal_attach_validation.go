package web

import (
	"context"
	"fmt"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const terminalHostHandshakeTimeout = 3 * time.Second

type terminalAttachFailure struct {
	code string
	data string
}

// validateTerminalAttachSession proves that the control endpoint belongs to
// the recorded runtime process generation. Binary fingerprints are diagnostic
// provenance, not an attach gate, so upgrading Nexus never invalidates a live
// host. A live host whose row was marked STALE by an older gate is restored to
// the operational state it reports over IPC.
func validateTerminalAttachSession(
	sess registry.RuntimeSession,
	client *protocol.Client,
	reg *registry.Registry,
) (registry.RuntimeSession, *terminalAttachFailure) {
	if sess.Transport == "mock" {
		return sess, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), terminalHostHandshakeTimeout)
	status, err := client.PingStatusContext(ctx)
	cancel()
	if err != nil {
		// A handshake timeout is not proof that the host generation changed.
		// Leave the registry row active and let clients reconnect instead of
		// hiding a transient slow host as STALE. Avoid the "no longer
		// responding" phrase here so the UI retries instead of failing
		// permanently, while a real CmdAttach failure still stops it below.
		return sess, &terminalAttachFailure{
			code: "RUNTIME_ATTACH_UNAVAILABLE",
			data: "Failed to attach: runtime host did not answer the process identity handshake (" + err.Error() + ").",
		}
	}
	current, ok := reg.Get(sess.RuntimeID)
	if !ok {
		return sess, &terminalAttachFailure{
			code: "RUNTIME_NOT_ACTIVE",
			data: "runtime not found",
		}
	}
	if err := registry.ValidateLiveProcessIdentity(current, status); err != nil {
		_, _ = reg.MarkStaleIfProcessIdentity(sess.RuntimeID, sess)
		return current, &terminalAttachFailure{
			code: "RUNTIME_ATTACH_INCOMPATIBLE",
			data: "Runtime compatibility validation failed.",
		}
	}
	hostState := registry.RuntimeState(status.State)
	if current.State == registry.StateStale {
		if !hostState.IsActive() {
			return current, &terminalAttachFailure{
				code: "RUNTIME_NOT_ACTIVE",
				data: fmt.Sprintf("Runtime host is not running (state %s).", status.State),
			}
		}
		recovered, recoverErr := reg.RecoverStaleLiveRuntime(sess.RuntimeID, current, hostState)
		if recoverErr != nil {
			return current, &terminalAttachFailure{
				code: "RUNTIME_ATTACH_UNAVAILABLE",
				data: "Failed to attach: runtime state could not be recovered (" + recoverErr.Error() + ").",
			}
		}
		if recovered {
			current.State = hostState
			return current, nil
		}
		// Another attachment may have recovered or transitioned the row while
		// this handshake was in flight; accept only a still-matching active row.
		latest, ok := reg.Get(sess.RuntimeID)
		if !ok {
			return current, &terminalAttachFailure{data: "runtime not found"}
		}
		if !latest.IsActive() {
			return latest, &terminalAttachFailure{
				code: "RUNTIME_NOT_ACTIVE",
				data: fmt.Sprintf("Runtime host is not running (state %s).", latest.State),
			}
		}
		if err := registry.ValidateLiveProcessIdentity(latest, status); err != nil {
			return latest, &terminalAttachFailure{
				code: "RUNTIME_ATTACH_INCOMPATIBLE",
				data: "Runtime compatibility validation failed.",
			}
		}
		return latest, nil
	}
	if !current.IsActive() {
		return current, &terminalAttachFailure{
			code: "RUNTIME_NOT_ACTIVE",
			data: fmt.Sprintf("Runtime host is not running (state %s).", current.State),
		}
	}
	if !hostState.IsActive() {
		if status.State != "" {
			_ = reg.UpdateState(current.RuntimeID, hostState)
		}
		return current, &terminalAttachFailure{
			code: "RUNTIME_NOT_ACTIVE",
			data: fmt.Sprintf("Runtime host is not running (state %s).", status.State),
		}
	}
	return current, nil
}
