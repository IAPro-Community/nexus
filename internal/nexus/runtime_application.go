package nexus

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// RuntimeLaunchPort is the infrastructure boundary used by the runtime
// application service. Keeping it narrower than launcher.Launcher allows the
// application contract to be tested without spawning a provider process.
type RuntimeLaunchPort interface {
	Launch(context.Context, launcher.LaunchOptions) (*registry.RuntimeSession, error)
}

// RuntimeApplicationService owns transport-facing runtime record operations.
// Provider process details remain in launcher/registry; this service composes
// them for CLI, Web and Desktop consumers without duplicating lifecycle rules.
type RuntimeApplicationService struct {
	registry *registry.Registry
	launcher RuntimeLaunchPort
	drivers  *driver.Registry
}

func NewRuntimeApplicationService(reg *registry.Registry, launch RuntimeLaunchPort, drivers *driver.Registry) *RuntimeApplicationService {
	if reg == nil {
		reg = registry.DefaultRegistry()
	}
	// Startup reconciliation is read/registry-only: it never starts a
	// successor. In-flight operations owned by a live process are left alone;
	// abandoned and identifiable registered successors are reconciled, while
	// ambiguous launches remain reserved and are surfaced in the log.
	if _, err := handoff.NewService(handoff.Dependencies{
		Registry: reg,
		Drivers:  drivers,
		Launcher: launch,
	}).ReconcilePendingContinuities(); err != nil {
		slog.Warn("continuity recovery requires explicit operator review", "error", err)
	}
	return &RuntimeApplicationService{registry: reg, launcher: launch, drivers: drivers}
}

func (s *RuntimeApplicationService) ready(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s == nil || s.registry == nil {
		return fmt.Errorf("runtime service is unavailable")
	}
	return nil
}

// List returns the current runtime records after removing stale entries.
func (s *RuntimeApplicationService) List(ctx context.Context) ([]registry.RuntimeSession, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	_, _ = s.registry.CleanupStale()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.registry.List(), nil
}

// RecoverLiveStaleRuntimes verifies STALE rows whose SessionHost process is
// still alive and restores the operational state reported by that host. The
// process identity is proven over IPC (RuntimeID, PID and generations), so a
// row marked STALE only because the Nexus binary changed can be recovered
// without recreating the running provider session. It is best-effort and
// bounded by ctx; dead or unresponsive hosts remain STALE.
func (s *RuntimeApplicationService) RecoverLiveStaleRuntimes(ctx context.Context) int {
	if s == nil || s.registry == nil {
		return 0
	}
	recovered := 0
	for _, sess := range s.registry.List() {
		if sess.State != registry.StateStale || sess.Transport == "mock" || !sess.HostLive() {
			continue
		}
		if err := ctx.Err(); err != nil {
			break
		}
		probeCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		client, err := protocol.NewClientContext(probeCtx, sess.RuntimeID)
		if err != nil {
			cancel()
			continue
		}
		status, statusErr := client.PingStatusContext(probeCtx)
		_ = client.Close()
		cancel()
		if statusErr != nil || registry.ValidateLiveProcessIdentity(sess, status) != nil {
			continue
		}
		hostState := registry.RuntimeState(status.State)
		if !hostState.IsActive() {
			continue
		}
		if ok, err := s.registry.RecoverStaleLiveRuntime(sess.RuntimeID, sess, hostState); err == nil && ok {
			recovered++
		}
	}
	return recovered
}

// ListVisible returns runtime sessions meant for dashboards and HUD surfaces.
// Provider-scoped terminal plumbing is excluded; List keeps every record for
// CLI, TUI and diagnostics.
func (s *RuntimeApplicationService) ListVisible(ctx context.Context) ([]registry.RuntimeSession, error) {
	all, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	visible := make([]registry.RuntimeSession, 0, len(all))
	for _, session := range all {
		if session.IsProviderScoped() {
			continue
		}
		visible = append(visible, session)
	}
	return visible, nil
}

// Cleanup removes stale and inactive runtime records without exposing
// registry maintenance details to a transport adapter.
func (s *RuntimeApplicationService) Cleanup(ctx context.Context) (cleaned, purged int, err error) {
	if err := s.ready(ctx); err != nil {
		return 0, 0, err
	}
	cleaned, _ = s.registry.CleanupStale()
	if err := ctx.Err(); err != nil {
		return cleaned, 0, err
	}
	cleaned += launcher.ReapOrphanHosts(s.registry.List())
	if err := ctx.Err(); err != nil {
		return cleaned, 0, err
	}
	// Persist any discovered provider session IDs into SQLite before inactive
	// registry rows are purged, so post-reboot recovery never loses continuity.
	if s.registry != nil && Default() != nil && Default().st != nil {
		st := Default().st
		for _, sess := range s.registry.List() {
			if sess.IsActive() || strings.TrimSpace(sess.ProviderSessionID) == "" || strings.TrimSpace(sess.RuntimeID) == "" {
				continue
			}
			_ = st.UpdateGenerationProviderSession(sess.RuntimeID, sess.ProviderSessionID)
		}
	}
	purged, err = s.registry.PurgeInactive()
	return cleaned, purged, err
}

// WaitForExit observes process liveness after a control-plane stop request.
// The bounded wait belongs to the runtime application contract so HTTP and
// future CLI/Desktop consumers share cancellation behavior.
func (s *RuntimeApplicationService) WaitForExit(ctx context.Context, runtimeID string, timeout time.Duration) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	if timeout <= 0 {
		return nil
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		sess, ok := s.registry.Get(runtimeID)
		if !ok || sess.PID <= 0 || !registry.IsProcessAlive(sess.PID) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return nil
		case <-tick.C:
		}
	}
}

// Start delegates process creation to the supervised launcher.
func (s *RuntimeApplicationService) Start(ctx context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	if s.launcher == nil {
		return nil, fmt.Errorf("runtime launcher is unavailable")
	}
	return s.launcher.Launch(ctx, opts)
}

// Get reads one runtime record from the live registry.
func (s *RuntimeApplicationService) Get(ctx context.Context, runtimeID string) (registry.RuntimeSession, error) {
	if err := s.ready(ctx); err != nil {
		return registry.RuntimeSession{}, err
	}
	sess, ok := s.registry.Get(runtimeID)
	if !ok {
		return registry.RuntimeSession{}, fmt.Errorf("runtime %q not found", runtimeID)
	}
	return sess, nil
}

// Detail combines a runtime record with truthful provider capabilities when
// the driver registry is available. A missing driver is not an application
// error because legacy runtimes may outlive an installed provider.
func (s *RuntimeApplicationService) Detail(ctx context.Context, runtimeID string) (registry.RuntimeSession, *driver.EffectiveCapabilities, error) {
	sess, err := s.Get(ctx, runtimeID)
	if err != nil {
		return registry.RuntimeSession{}, nil, err
	}
	if s.drivers == nil {
		return sess, nil, nil
	}
	d, err := s.drivers.Get(sess.ProviderID)
	if err != nil || d == nil {
		return sess, nil, nil
	}
	caps := d.EffectiveCaps(ctx, modelProfile(sess))
	return sess, &caps, nil
}

func modelProfile(sess registry.RuntimeSession) model.Profile {
	return model.Profile{Name: sess.ProfileID, Provider: sess.ProviderID}
}

func (s *RuntimeApplicationService) UpdateTitle(ctx context.Context, runtimeID, title string) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	return s.registry.UpdateTitle(runtimeID, title)
}

// Stop requests a graceful stop over the existing runtime protocol. Callers
// may deliberately treat a missing IPC endpoint as best-effort cleanup, as the
// legacy HTTP contract did.
func (s *RuntimeApplicationService) Stop(ctx context.Context, runtimeID string) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		return err
	}
	stopErr := client.StopContext(ctx)
	closeErr := client.Close()
	if stopErr != nil {
		return stopErr
	}
	return closeErr
}

func (s *RuntimeApplicationService) MarkStopped(ctx context.Context, runtimeID string) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	return s.registry.TransitionState(runtimeID, registry.StateStopped)
}

// ErrAttentionInput indicates an unsafe or malformed single-turn quick reply.
var ErrAttentionInput = errors.New("invalid quick response input")

// ErrAttentionDeliveryUncertain means the operation is reserved and must not
// be resent. Retrying it only reads the persisted delivery outcome.
var ErrAttentionDeliveryUncertain = errors.New("attention delivery uncertain")

// ErrAttentionHostIncompatible means the running SessionHost does not support
// the requested attention-response command, so the revision stays usable.
var ErrAttentionHostIncompatible = errors.New("runtime host does not support attention responses")

func attentionOperationDigest(expected registry.AttentionResponseExpectation, operation registry.AttentionOperation, value string) string {
	encoded, _ := json.Marshal(struct {
		Expectation registry.AttentionResponseExpectation
		Operation   registry.AttentionOperation
		Value       string
	}{expected, operation, value})
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

// ErrAttentionDraft is the refusal the person can act on: send or erase what is
// typed in the terminal.
var ErrAttentionDraft = fmt.Errorf("%w: unsent text in the terminal", registry.ErrAttentionConflict)

func attentionRefusal(resp protocol.Response) error {
	if resp.Error == "ATTENTION_INPUT_DRAFT" {
		return ErrAttentionDraft
	}
	return fmt.Errorf("%w: %s", registry.ErrAttentionConflict, resp.Error)
}

// attentionRefusedByHost reports an answer the host declined to type because
// the terminal has moved since the question appeared.
func attentionRefusedByHost(resp protocol.Response) bool {
	return resp.Error == "ATTENTION_ANSWERED_AT_TERMINAL" || resp.Error == "ATTENTION_INPUT_DRAFT"
}

// attentionCommandUnsupported reports whether a failed attention RPC means
// the live host predates that command. Older hosts reply "unknown command";
// structured interactions may additionally reply that the feature is
// unavailable. Neither outcome proves the answer was delivered, so callers
// must release the pending claim and leave the revision usable.
func attentionCommandUnsupported(resp protocol.Response, err error, structured bool) bool {
	if err == nil || resp.OK || resp.Version == 0 {
		return false
	}
	message := strings.ToLower(resp.Error)
	if message == "" {
		message = strings.ToLower(err.Error())
	}
	if strings.Contains(message, "unknown command") {
		return true
	}
	return structured && strings.Contains(message, "structured_interaction_unavailable")
}

func replayAttentionOutcome(claim registry.AttentionSubmissionClaim) error {
	if claim.Status == registry.AttentionSubmissionSubmitted {
		return nil
	}
	return ErrAttentionDeliveryUncertain
}

// RespondToAttention is separate from the legacy raw terminal input endpoint.
// It reserves exactly one revision under the cross-process registry lock, and
// does not optimistically mark the provider request as resolved. On uncertain
// IPC delivery the reservation stays consumed to prevent replay into a new turn.
func (s *RuntimeApplicationService) RespondToAttention(
	ctx context.Context, runtimeID string, expected registry.AttentionResponseExpectation, input string,
) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(input) == "" || len(input) > 4096 {
		return ErrAttentionInput
	}
	for _, ch := range input {
		if unicode.IsControl(ch) {
			return ErrAttentionInput
		}
	}
	sess, err := s.Get(ctx, runtimeID)
	if err != nil {
		return fmt.Errorf("%w: runtime not found", registry.ErrAttentionConflict)
	}
	if sess.AttentionSubmittedRevision != expected.Revision {
		if err := registry.ValidateAttentionResponse(sess, expected); err != nil {
			return err
		}
		if sess.PromptKind == "yn" && !strings.EqualFold(input, "y") && !strings.EqualFold(input, "n") {
			return ErrAttentionInput
		}
		// Compatibility with an upgraded or older SessionHost is decided by the
		// live RPC outcome below. A pre-response-command host returns
		// "unknown command", which releases the revision without consuming it;
		// recorded binary fingerprints are provenance, not a gate.
	}
	digest := attentionOperationDigest(expected, registry.AttentionOperationResponse, input)
	claim, err := s.registry.ClaimAttentionOperation(runtimeID, expected, registry.AttentionOperationResponse, digest, "")
	if err != nil {
		return err
	}
	if !claim.Dispatch {
		return replayAttentionOutcome(claim)
	}
	// Persist the claim before opening the transport. A concurrent retry only
	// reads this operation; it cannot type into this or a later question.
	client, err := protocol.NewClientContext(ctx, runtimeID)
	if err != nil {
		_ = s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionUncertain)
		return fmt.Errorf("%w: %v", ErrAttentionDeliveryUncertain, err)
	}
	defer client.Close()
	resp, err := client.SendContext(ctx, protocol.CmdRespondToAttention, protocol.AttentionResponsePayload{Text: input})
	if err != nil {
		if attentionCommandUnsupported(resp, err, false) {
			_ = s.registry.ReleaseAttentionOperation(runtimeID, expected, digest)
			return fmt.Errorf("%w: %v", ErrAttentionHostIncompatible, err)
		}
		if attentionRefusedByHost(resp) {
			// Nothing was typed: the revision was not consumed.
			_ = s.registry.ReleaseAttentionOperation(runtimeID, expected, digest)
			return attentionRefusal(resp)
		}
		_ = s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionUncertain)
		return fmt.Errorf("%w: %v", ErrAttentionDeliveryUncertain, err)
	}
	if err := s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionSubmitted); err != nil {
		return fmt.Errorf("%w: cannot persist delivery outcome: %v", ErrAttentionDeliveryUncertain, err)
	}
	return nil
}

// ChooseAttention submits one exact option from a structured provider
// interaction. The selected ID is never sent through the terminal PTY.
func (s *RuntimeApplicationService) ChooseAttention(
	ctx context.Context, runtimeID string, expected registry.AttentionResponseExpectation, optionID string,
) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(optionID) == "" || len(optionID) > 200 {
		return ErrAttentionInput
	}
	for _, ch := range optionID {
		if unicode.IsControl(ch) {
			return ErrAttentionInput
		}
	}
	digest := attentionOperationDigest(expected, registry.AttentionOperationChoice, optionID)
	claim, err := s.registry.ClaimAttentionOperation(runtimeID, expected, registry.AttentionOperationChoice, digest, optionID)
	if err != nil {
		return err
	}
	if !claim.Dispatch {
		return replayAttentionOutcome(claim)
	}
	client, err := protocol.NewClientContext(ctx, runtimeID)
	if err != nil {
		_ = s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionUncertain)
		return fmt.Errorf("%w: %v", ErrAttentionDeliveryUncertain, err)
	}
	defer client.Close()
	response, err := client.SendContext(ctx, protocol.CmdChooseInteraction, protocol.ChooseInteractionPayload{
		InteractionID: expected.InteractionID,
		OptionID:      optionID,
	})
	if err != nil {
		if attentionCommandUnsupported(response, err, true) {
			_ = s.registry.ReleaseAttentionOperation(runtimeID, expected, digest)
			return fmt.Errorf("%w: %v", ErrAttentionHostIncompatible, err)
		}
		_ = s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionUncertain)
		return fmt.Errorf("%w: %v", ErrAttentionDeliveryUncertain, err)
	}
	if !response.OK {
		_ = s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionUncertain)
		return ErrAttentionDeliveryUncertain
	}
	if err := s.registry.CompleteAttentionOperation(runtimeID, expected, digest, registry.AttentionSubmissionSubmitted); err != nil {
		return fmt.Errorf("%w: cannot persist delivery outcome: %v", ErrAttentionDeliveryUncertain, err)
	}
	return nil
}

func (s *RuntimeApplicationService) AccountHandoff(ctx context.Context, runtimeID, target string) (*registry.RuntimeSession, error) {
	return s.AccountHandoffWithOptions(ctx, runtimeID, target, handoff.ContinuityOptions{Reason: "MANUAL"})
}

// AccountHandoffWithOptions runs the account handoff under an explicit
// continuity reservation (owned token and pre-stop revalidation guard).
func (s *RuntimeApplicationService) AccountHandoffWithOptions(ctx context.Context, runtimeID, target string, opts handoff.ContinuityOptions) (*registry.RuntimeSession, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	return handoff.NewService(handoff.Dependencies{
		Registry: s.registry,
		Drivers:  s.drivers,
		Launcher: s.launcher,
	}).PerformAccountHandoffWithOptions(ctx, runtimeID, target, opts)
}

func (s *RuntimeApplicationService) ContextHandoff(ctx context.Context, runtimeID, provider, profile string) (*registry.RuntimeSession, error) {
	return s.ContextHandoffWithOptions(ctx, runtimeID, provider, profile, handoff.ContinuityOptions{Reason: "MANUAL"})
}

// ContextHandoffWithOptions runs the context handoff under an explicit
// continuity reservation (owned token and pre-stop revalidation guard).
func (s *RuntimeApplicationService) ContextHandoffWithOptions(ctx context.Context, runtimeID, provider, profile string, opts handoff.ContinuityOptions) (*registry.RuntimeSession, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	return handoff.NewService(handoff.Dependencies{
		Registry: s.registry,
		Drivers:  s.drivers,
		Launcher: s.launcher,
	}).PerformContextHandoffWithOptions(ctx, runtimeID, provider, profile, opts)
}

func (s *RuntimeApplicationService) Delete(ctx context.Context, runtimeID string) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	return s.registry.Delete(runtimeID)
}
