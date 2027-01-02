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
// An inactive runtime can still have a provider child that never stopped: a
// refused handoff, host crash or timed-out stop can leave it as a possible
// writer. Keep every inactive row while that provider process is verifiably
// live so Mission reconciliation and operator cleanup retain its identity.
func (r *Registry) PurgeInactive() (int, error) {
	r.mu.Lock()
	var candidates []RuntimeSession
	for _, s := range r.sessions {
		if (s.IsActive() && s.State != StateHandoff) || s.ProviderLive() {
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
				// it must survive. Any surviving provider child may still write to
				// its workspace, regardless of the registry state.
				if !ok || current.HostLive() || current.ProviderLive() || hasUnresolvedContinuity(current) ||
					(current.IsActive() && current.State != StateHandoff) {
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
