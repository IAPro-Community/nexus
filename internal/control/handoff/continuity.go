package handoff

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/extensions"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// ContinuityOptions configures the single persistent reservation that guards a
// handoff. The zero value makes the service acquire and own a fresh token.
type ContinuityOptions struct {
	// Token is a reservation token already acquired by the caller. When empty
	// the service claims the runtime itself (manual, terminal and monitor
	// paths all converge on this single reservation).
	Token string
	// Reason is recorded on the reservation for diagnostics.
	Reason string
	// Guard revalidates caller-owned preconditions (automatic consent, agent
	// generation, quota exhaustion evidence) after the reservation is held and
	// immediately before the origin runtime is stopped. A guard error aborts
	// the handoff with the origin runtime preserved.
	Guard func(ctx context.Context, source registry.RuntimeSession, targetProvider, targetProfile string) error
	// SuccessorLabels builds the labels the successor runtime must be born
	// with. It runs after the guard's final revalidation and before the origin
	// is stopped, so evidence observed in that revalidation reaches the
	// runtime row in the same registration that creates it. Persisting those
	// labels only after the launch would leave a window where the replacement
	// exists with stale evidence, and a failure there would strand a running
	// successor without restrictions the caller could not preserve.
	//
	// An error refuses the handoff while the origin is still running: a
	// successor that cannot carry the observed restrictions must not replace
	// the origin at all.
	SuccessorLabels func() (map[string]string, error)
}

var continuityTokenSeq atomic.Uint64

func newContinuityToken() string {
	return fmt.Sprintf("%d-%d-%d", os.Getpid(), time.Now().UnixNano(), continuityTokenSeq.Add(1))
}

// continuityReservation tracks the single reservation held for one handoff.
// On failure it is released with its own token; on success it is kept in
// place (the origin is replaced and must not accept a second handoff).
type continuityReservation struct {
	reg       *registry.Registry
	runtimeID string
	token     string
	completed bool
}

func (r *continuityReservation) complete() {
	if r != nil {
		r.completed = true
	}
}

func (r *continuityReservation) begin(operation registry.ContinuityOperation) error {
	if r == nil || r.reg == nil {
		return fmt.Errorf("continuity reservation is unavailable")
	}
	operation.Token = r.token
	operation.SourceRuntimeID = r.runtimeID
	return r.reg.BeginContinuity(operation)
}

func (r *continuityReservation) advance(operation registry.ContinuityOperation) error {
	if r == nil || r.reg == nil || r.token == "" {
		return fmt.Errorf("continuity reservation is unavailable")
	}
	return r.reg.UpdateContinuity(r.runtimeID, r.token, operation)
}

func (r *continuityReservation) release() {
	if r == nil || r.completed || r.token == "" {
		return
	}
	_ = r.reg.AbortContinuity(r.runtimeID, r.token)
}

func activeContinuityState(state registry.RuntimeState) bool {
	switch state {
	case registry.StateRunning, registry.StateWaiting, registry.StateStarting, registry.StateDetached:
		return true
	default:
		return false
	}
}

// reserveContinuity acquires the single reservation for the runtime or adopts
// one already held by the caller's token. Either way the returned session is
// the fresh registry value after the reservation is recorded.
func (s *Service) reserveContinuity(runtimeID string, opts ContinuityOptions) (*continuityReservation, registry.RuntimeSession, error) {
	reason := strings.TrimSpace(opts.Reason)
	if opts.Token == "" {
		current, err := s.registry.GetAuthoritative(runtimeID)
		if err != nil {
			return nil, registry.RuntimeSession{}, fmt.Errorf("read runtime before continuity retry: %w", err)
		}
		if current.Labels["nexus.continuity_operation"] != "" {
			if _, err := s.ReconcileContinuity(runtimeID); err != nil {
				return nil, registry.RuntimeSession{}, fmt.Errorf("resolve prior continuity operation before retry: %w", err)
			}
		}
		token := newContinuityToken()
		claimed, err := s.registry.ClaimContinuity(runtimeID, token, reason)
		if err != nil {
			return nil, registry.RuntimeSession{}, err
		}
		return &continuityReservation{reg: s.registry, runtimeID: runtimeID, token: token}, claimed, nil
	}
	// Caller supplied token: verify the reservation is still held by it before
	// any external effect.
	session, err := s.registry.GetAuthoritative(runtimeID)
	if err != nil {
		return nil, registry.RuntimeSession{}, err
	}
	if session.Labels["nexus.continuity_pending"] != "true" || session.Labels["nexus.continuity_claim"] != opts.Token {
		return nil, registry.RuntimeSession{}, fmt.Errorf("continuity reservation for runtime %s is not held by the caller", runtimeID)
	}
	if !activeContinuityState(session.State) {
		return nil, registry.RuntimeSession{}, fmt.Errorf("runtime %q is not active", runtimeID)
	}
	return &continuityReservation{reg: s.registry, runtimeID: runtimeID, token: opts.Token}, session, nil
}

// revalidateBeforeStop re-checks the reservation, origin identity, target and
// caller guard immediately before the origin runtime is stopped. A stale
// observation or a lost reservation aborts the handoff with the origin intact.
//
// It also acquires the target profile's execution admission and returns it, so
// the reservation is held for the whole window between the policy read and the
// successor owning the runtime. Monitoring activation is refused while a
// reservation exists for the profile; without this, another instance could
// reserve the target after the marker was read and leave a stopped origin with
// no successor. The caller owns the returned reservation until it passes it to
// Launch (which adopts and releases it) and must release it on every path that
// never reaches Launch.
//
// requireProviderSession is true for the resumable account handoff, which
// resumes the same provider session and therefore cannot promise continuity
// without its id. A context handoff starts a fresh session from a checkpoint
// and must stay available when that id is unknown.

func (s *Service) revalidateBeforeStop(ctx context.Context, res *continuityReservation, source registry.RuntimeSession, targetProvider, targetProfile string, requireProviderSession bool, opts ContinuityOptions) (*profilepolicy.Admission, map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	current, err := s.registry.GetAuthoritative(source.RuntimeID)
	if err != nil {
		return nil, nil, fmt.Errorf("continuity revalidation read failed before stopping origin: %w", err)
	}
	if current.Labels["nexus.continuity_pending"] != "true" || current.Labels["nexus.continuity_claim"] != res.token {
		return nil, nil, fmt.Errorf("continuity reservation for runtime %s was lost before stopping the origin", source.RuntimeID)
	}
	if current.ProviderID != source.ProviderID || current.ProfileID != source.ProfileID ||
		current.ProviderSessionID != source.ProviderSessionID || current.AccountScope != source.AccountScope ||
		current.RuntimeID != source.RuntimeID {
		return nil, nil, fmt.Errorf("origin runtime %s identity changed during continuity", source.RuntimeID)
	}
	if !activeContinuityState(current.State) {
		return nil, nil, fmt.Errorf("origin runtime %s is no longer active", source.RuntimeID)
	}
	if requireProviderSession && strings.TrimSpace(current.ProviderSessionID) == "" {
		return nil, nil, fmt.Errorf("handoff unavailable: source provider session ID is unknown. Cannot guarantee session continuity")
	}
	info := profile.GetAccountInfo(targetProvider, targetProfile)
	if !info.Authenticated {
		return nil, nil, fmt.Errorf("target profile %s:%s is not authenticated", targetProvider, targetProfile)
	}
	if err := launcher.EnsureProfileExecutable(targetProvider, targetProfile); err != nil {
		return nil, nil, fmt.Errorf("handoff aborted before stopping source: %w", err)
	}
	targetAdmission, err := reserveTargetAdmission(targetProvider, targetProfile)
	if err != nil {
		return nil, nil, fmt.Errorf("handoff aborted before stopping source: target profile %s:%s cannot start work: %w", targetProvider, targetProfile, err)
	}
	if opts.Guard != nil {
		if guardErr := opts.Guard(ctx, current, targetProvider, targetProfile); guardErr != nil {
			_ = targetAdmission.Release()
			return nil, nil, guardErr
		}
	}
	// The successor labels are built here, after the guard's final revalidation
	// and before the origin stops, so the runtime is registered with them
	// instead of being corrected afterwards.
	var successorLabels map[string]string
	if opts.SuccessorLabels != nil {
		successorLabels, err = opts.SuccessorLabels()
		if err != nil {
			_ = targetAdmission.Release()
			return nil, nil, err
		}
	}
	return targetAdmission, successorLabels, nil
}

// reserveTargetAdmission holds the target profile's execution admission across
// the window between revalidating the destination and starting the successor.
// Monitoring activation is refused while a reservation exists for the profile.
// Without it, another instance can reserve the target for monitoring after the
// marker was read and before the launch, leaving the origin stopped with no
// successor.
//
// It fails closed: a target that cannot be reserved (already monitoring, busy
// from another generation, or unreadable admission state) aborts the handoff
// while the origin is still running. The returned reservation is owned by the
// caller until it is passed to Launch, which adopts and releases it; release it
// directly on every path where Launch is never called.
func reserveTargetAdmission(provider, profileName string) (*profilepolicy.Admission, error) {
	extensions.Prepare(context.Background(), provider, profileName)
	admission, err := profilepolicy.AdmitExecution(provider, profileName)
	if err != nil {
		return nil, err
	}
	return admission, nil
}

// continuityReservationLabels returns a copy of labels without the origin's
// continuity reservation. A successor must never inherit the origin's token
// or pending flag; it is a fresh runtime generation.
func continuityReservationLabels(labels map[string]string) map[string]string {
	out := make(map[string]string, len(labels))
	for key, value := range labels {
		switch key {
		case "nexus.continuity_pending", "nexus.continuity_claim", "nexus.continuity_reason",
			"nexus.continuity_operation":
			continue
		default:
			out[key] = value
		}
	}
	return out
}
