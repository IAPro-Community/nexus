package registry

import (
	"fmt"
	"time"
)

const (
	continuityPendingLabel = "nexus.continuity_pending"
	continuityClaimLabel   = "nexus.continuity_claim"
	continuityReasonLabel  = "nexus.continuity_reason"
)

// ClaimContinuity atomically reserves a runtime for one handoff, whether it
// was requested manually, by a terminal action or by the quota monitor. The
// reservation lives in the shared registry file, so it is coordinated across
// processes. Only the holder of the returned token may release it.
func (r *Registry) ClaimContinuity(runtimeID, token, reason string) (RuntimeSession, error) {
	if runtimeID == "" || token == "" {
		return RuntimeSession{}, fmt.Errorf("runtime and claim token are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var claimed RuntimeSession
	var claimErr error
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		session, ok := fresh[runtimeID]
		if !ok {
			claimErr = fmt.Errorf("runtime %q not found", runtimeID)
			return
		}
		// Fail closed on any pending flag or orphan token: a reservation
		// without a recorded owner is recovered explicitly by task 12, never
		// silently adopted by a new actor.
		if session.Labels != nil && (session.Labels[continuityPendingLabel] == "true" || session.Labels[continuityClaimLabel] != "") {
			claimErr = fmt.Errorf("continuity already in flight for runtime %s", runtimeID)
			return
		}
		switch session.State {
		case StateRunning, StateWaiting, StateStarting, StateDetached:
		default:
			claimErr = fmt.Errorf("runtime %q is not active", runtimeID)
			return
		}
		if session.Labels == nil {
			session.Labels = map[string]string{}
		}
		session.Labels[continuityPendingLabel] = "true"
		session.Labels[continuityClaimLabel] = token
		session.Labels[continuityReasonLabel] = reason
		session.UpdatedAt = time.Now()
		fresh[runtimeID] = session
		claimed = cloneRuntimeSession(session)
	})
	if err != nil {
		return RuntimeSession{}, err
	}
	if claimErr != nil {
		return RuntimeSession{}, claimErr
	}
	return claimed, nil
}

// ReleaseContinuity clears only the reservation made by this token. A missing
// runtime or a foreign/empty token is a no-op so a failed cleanup never
// disturbs another actor's claim or the origin runtime identity.
func (r *Registry) ReleaseContinuity(runtimeID, token string) error {
	if runtimeID == "" || token == "" {
		return fmt.Errorf("runtime and claim token are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.saveLocked(func(fresh map[string]RuntimeSession) {
		session, ok := fresh[runtimeID]
		if !ok || session.Labels[continuityClaimLabel] != token {
			return
		}
		session.Labels[continuityPendingLabel] = "false"
		delete(session.Labels, continuityClaimLabel)
		delete(session.Labels, continuityReasonLabel)
		session.UpdatedAt = time.Now()
		fresh[runtimeID] = session
	})
}

// GetAuthoritative reads the runtime session straight from the shared
// registry file under the cross-process lock. Unlike Get, it never falls back
// to the in-memory cache: a read or decode error (including a corrupt JSON
// file) is propagated so continuity callers fail closed and preserve the
// origin runtime instead of trusting a stale observation.
func (r *Registry) GetAuthoritative(runtimeID string) (RuntimeSession, error) {
	if runtimeID == "" {
		return RuntimeSession{}, fmt.Errorf("runtime ID is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.filePath == "" {
		session, ok := r.sessions[runtimeID]
		if !ok {
			return RuntimeSession{}, fmt.Errorf("runtime %q not found", runtimeID)
		}
		return cloneRuntimeSession(session), nil
	}
	unlock, err := acquireFileLock(r.filePath)
	if err != nil {
		return RuntimeSession{}, err
	}
	defer unlock()
	fresh, err := loadFromDisk(r.filePath)
	if err != nil {
		return RuntimeSession{}, fmt.Errorf("failed to read registry from disk: %w", err)
	}
	session, ok := fresh[runtimeID]
	if !ok {
		return RuntimeSession{}, fmt.Errorf("runtime %q not found", runtimeID)
	}
	// Refresh the cache with the authoritative snapshot; never persist here.
	r.sessions = fresh
	return cloneRuntimeSession(session), nil
}
