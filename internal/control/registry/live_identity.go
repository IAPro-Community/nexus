package registry

import (
	"fmt"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

// ValidateLiveProcessIdentity verifies that a live SessionHost status reply
// belongs to the exact runtime generation recorded in the registry. Binary
// fingerprints remain recorded provenance for diagnostics, but they are never
// an attach gate: a running host survives a Nexus upgrade while its PID and
// generation still prove it is the recorded process.
func ValidateLiveProcessIdentity(session RuntimeSession, status protocol.StatusData) error {
	if status.RuntimeID != session.RuntimeID {
		return fmt.Errorf("runtime host answered for %q instead of %q", status.RuntimeID, session.RuntimeID)
	}
	if session.PID <= 0 || status.PID != session.PID {
		return fmt.Errorf("runtime provider PID %d does not match recorded PID %d", status.PID, session.PID)
	}
	if status.ProviderGeneration != session.ProviderGeneration {
		return fmt.Errorf("runtime provider generation changed")
	}
	if status.HostPID != session.HostPID {
		return fmt.Errorf("runtime host PID %d does not match recorded PID %d", status.HostPID, session.HostPID)
	}
	if status.HostGeneration != session.HostGeneration {
		return fmt.Errorf("runtime host generation changed")
	}
	return nil
}
