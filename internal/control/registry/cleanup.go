package registry

import (
	"os"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

// CleanupStale scans registered active sessions, checks if their process/endpoint is dead,
// marks dead sessions as STALE, and removes orphaned socket files.
func (r *Registry) CleanupStale() (int, error) {
	r.mu.Lock()
	var candidates []RuntimeSession
	for _, s := range r.sessions {
		if s.IsActive() {
			candidates = append(candidates, s)
		}
	}
	r.mu.Unlock()

	cleaned := 0
	for _, s := range candidates {
		// A responsive IPC endpoint is the strongest liveness proof. On Windows
		// a provider child can survive a dead SessionHost, so child PID alone must
		// never keep a stale runtime generation alive.
		client, err := protocol.NewClient(s.RuntimeID)
		if err == nil {
			_ = client.Close()
			continue
		}

		if s.HostLive() {
			continue
		}

		_ = os.Remove(protocol.EndpointPath(s.RuntimeID))

		r.mu.Lock()
		current, ok := r.sessions[s.RuntimeID]
		if ok && current.IsActive() {
			cleaned++
		}
		_ = r.saveLocked(func(fresh map[string]RuntimeSession) {
			if cur, ok := fresh[s.RuntimeID]; ok && cur.IsActive() {
				cur.State = StateStale
				cur.UpdatedAt = time.Now()
				fresh[s.RuntimeID] = cur
			}
		})
		r.mu.Unlock()
	}

	return cleaned, nil
}

// PurgeInactive permanently removes STALE, FAILED, STOPPED and settled HANDOFF
// sessions once the SessionHost identity is dead. HostGeneration belongs to
// HostPID, never to the provider child PID.
//
// HANDOFF is an active lifecycle state, but it is also where every settled
// handoff parks its origin: the successful path, the rollback path and
// successor adoption all restore the source to HANDOFF. Excluding it here left
// a refused handoff (source PID still alive, row restored to HANDOFF) in the
// registry until a CleanupStale sweep relabelled it, so cleanup must treat it
// as a purge candidate and let the continuity journal decide.
//
// A HANDOFF origin can also have a provider child that never stopped: a refused
// handoff whose SessionHost died afterwards, a reconcile that restored HANDOFF
// while the provider was still a possible writer, or a stop that timed out. A
// terminal journal does not prove that writer is gone, so HANDOFF rows keep
// blocking while their provider is still verifiably live. Other inactive states
// keep their historical contract: the SessionHost is the owner and its death
// allows purge even when a provider child survives.
func (r *Registry) PurgeInactive() (int, error) {
	r.mu.Lock()
	var candidates []RuntimeSession
	for _, s := range r.sessions {
		if (s.IsActive() && s.State != StateHandoff) ||
			(s.State == StateHandoff && s.ProviderLive()) {
			continue
		}
		candidates = append(candidates, s)
	}
	r.mu.Unlock()

	purged := 0
	for _, s := range candidates {
		if !s.HostLive() {
			r.mu.Lock()
			removed := false
			saveErr := r.saveLocked(func(fresh map[string]RuntimeSession) {
				current, ok := fresh[s.RuntimeID]
				// A row that another actor reactivated after this sweep snapshotted
				// it must survive; HANDOFF is the exception, because that is where
				// every settled handoff parks its dead origin and the journal below
				// is what proves the handoff ended. A HANDOFF origin whose provider
				// is still a verifiable writer is never purgeable, even with a
				// terminal journal.
				if !ok || current.HostLive() || hasUnresolvedContinuity(current) ||
					(current.IsActive() && current.State != StateHandoff) ||
					(current.State == StateHandoff && current.ProviderLive()) {
					return
				}
				// saveLocked still owns the shared registry lock here, so a concurrent
				// Register cannot publish a fresh row between this check and unlink.
				_ = os.Remove(protocol.EndpointPath(s.RuntimeID))
				delete(fresh, s.RuntimeID)
				removed = true
			})
			r.mu.Unlock()
			if saveErr != nil {
				return purged, saveErr
			}
			if removed {
				purged++
			}
		}
	}

	return purged, nil
}
