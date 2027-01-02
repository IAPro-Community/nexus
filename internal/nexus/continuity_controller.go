package nexus

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/core/telemetry"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type ContinuityReason string

const (
	ContinuityQuotaExhausted      ContinuityReason = "QUOTA_EXHAUSTED"
	ContinuityRateLimited         ContinuityReason = "RATE_LIMITED"
	ContinuityAuthLost            ContinuityReason = "AUTH_LOST"
	ContinuityResourceUnavailable ContinuityReason = "RESOURCE_UNAVAILABLE"
)

type ContinuityDecision struct {
	Reason           ContinuityReason
	SourceRuntimeID  string
	SourceProvider   string
	SourceProfile    string
	TargetProvider   string
	TargetProfile    string
	Mode             string
	CapacityEvidence string
	CreatedAt        time.Time
}

// ContinuityController is independent from Mission routing. It only replaces
// the execution resource of an existing supervised runtime.
type ContinuityController struct {
	nexus *Nexus
}

func NewContinuityController(n *Nexus) *ContinuityController {
	return &ContinuityController{nexus: n}
}

// ContinueRuntime prefers another account on the same provider. If no such
// resource is eligible, it falls back to a context handoff on another provider.
// The existing handoff service remains the authority for checkpoint, quiesce,
// resume, rollback and the no-two-writers invariant.
func (c *ContinuityController) ContinueRuntime(ctx context.Context, runtimeID string, reason ContinuityReason) (*registry.RuntimeSession, ContinuityDecision, error) {
	decision := ContinuityDecision{
		Reason:          reason,
		SourceRuntimeID: strings.TrimSpace(runtimeID),
		CreatedAt:       time.Now().UTC(),
	}
	if c == nil || c.nexus == nil {
		return nil, decision, fmt.Errorf("continuity controller is unavailable")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, decision, err
	}
	preventive := reason == ContinuityApproachingLimit
	if preventive {
		if !preventiveSwitchingEnabled() {
			return nil, decision, fmt.Errorf("preventive account switching is disabled or configuration is unavailable")
		}
	} else if !automaticContinuityEnabled() {
		return nil, decision, fmt.Errorf("automatic account switching is disabled or configuration is unavailable")
	}
	cooldownTracker := cooldown.NewTracker()

	reg := c.nexus.runtimeRegistry()
	source, ok := reg.Get(decision.SourceRuntimeID)
	if !ok {
		return nil, decision, fmt.Errorf("source runtime %q not found", decision.SourceRuntimeID)
	}
	// Interactive terminal runtimes are user-attached sessions. For them,
	// continuity must stay a same-provider account handoff with a known
	// provider session id: transparently moving a user's TUI to another
	// provider (or attempting a handoff that is guaranteed to refuse) would be
	// a surprise, not continuity. Agent runtimes keep the cross-provider
	// fallback for unattended work.
	interactiveTerminal := source.ControlLevel == registry.ControlLevelTerminal
	if interactiveTerminal && strings.TrimSpace(source.ProviderSessionID) == "" {
		return nil, decision, fmt.Errorf("continuity unavailable for interactive runtime %s: provider session id is unknown", source.RuntimeID)
	}
	// An inferred session binding came from scanning the provider's files, not
	// from the provider acknowledging the session. Unattended switches are
	// refused: resuming the wrong conversation is worse than stopping.
	if binding := strings.ToLower(strings.TrimSpace(source.Labels["nexus.session_binding"])); binding == "inferred" {
		return nil, decision, fmt.Errorf("continuity refused for runtime %s: session binding is inferred (%s), not confirmed by the provider",
			source.RuntimeID, source.Labels["nexus.session_binding_source"])
	}
	if continuityPending(source) {
		// A continuity handoff is already in flight for this runtime (the
		// scheduled monitor and a PTY pattern trigger can race). One handoff
		// at a time keeps the hop chain and labels consistent.
		return nil, decision, fmt.Errorf("continuity already in flight for runtime %s", source.RuntimeID)
	}
	if source.AgentID != "" {
		unlock, lockErr := c.nexus.lockAgentLifecycle(ctx, source.AgentID)
		if lockErr != nil {
			return nil, decision, lockErr
		}
		defer unlock()
		st, storeErr := c.nexus.OpenProject()
		if storeErr != nil {
			return nil, decision, storeErr
		}
		agent, agentErr := st.GetAgent(source.AgentID, "")
		if agentErr != nil {
			return nil, decision, agentErr
		}
		current, generationErr := st.CurrentGeneration(source.AgentID)
		if agent.Status == store.AgentStopped || agent.Status == store.AgentStopping ||
			generationErr != nil || current.RuntimeID != source.RuntimeID || current.StoppedAt != nil {
			return nil, decision, fmt.Errorf("continuity source runtime %s is no longer the active Agent generation", source.RuntimeID)
		}
	}
	decision.SourceProvider = source.ProviderID
	decision.SourceProfile = source.ProfileID
	if preventive {
		if err := preventiveSwitchAllowed(source, c.turnIdle(source), time.Now()); err != nil {
			return nil, decision, err
		}
	}
	source = continuityWithinWindow(source, time.Now())
	hops := continuityHopCount(source)
	if hops >= continuityMaxHops {
		return nil, decision, fmt.Errorf("continuity hop limit reached for runtime %s", source.RuntimeID)
	}

	accounts, err := c.nexus.ListResourcesContext(ctx)
	if err != nil {
		return nil, decision, fmt.Errorf("discover continuity resources: %w", err)
	}
	// The label naming a cooldown is written when a successor is born, so a
	// timer that started after that handoff is only in the shared tracker. Read
	// it into the origin row of this hop once, so selection, the pre-handoff
	// guard and the successor labels share the same lineage.
	source = continuityWithTrackedCooldowns(source, time.Now(), cooldownTracker)
	pool := accounts
	if preventive {
		pool = accountsWithMargin(accounts, switchAtUsedPercent())
	}
	target, ok := selectContinuityTarget(source, pool, interactiveTerminal)
	if !ok {
		reset := "unknown"
		if at := nextQuotaReset(source.ProviderID, accounts, time.Now()); !at.IsZero() {
			reset = at.Format(time.RFC3339)
		}
		err := fmt.Errorf("no eligible continuity target for %s:%s; next known reset: %s", source.ProviderID, source.ProfileID, reset)
		if !preventive {
			events.DefaultBus().Publish(events.NewEvent(source.RuntimeID, source.ProviderID, source.ProfileID,
				events.EventQuotaFailoverFailed, err.Error(), map[string]any{"reason": string(reason), "next_reset": reset}))
		}
		return nil, decision, err
	}
	decision.TargetProvider = target.Provider
	decision.TargetProfile = target.Profile
	if target.Eligibility != nil {
		decision.CapacityEvidence = target.Eligibility.CapacityEvidence
	}

	claimToken := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	claimed, claimErr := reg.ClaimContinuity(source.RuntimeID, claimToken, string(reason))
	if claimErr != nil {
		return nil, decision, claimErr
	}
	completed := false
	defer func() {
		if !completed {
			if err := reg.ReleaseContinuity(source.RuntimeID, claimToken); err != nil {
				slog.Warn("continuity claim release failed", "runtime_id", source.RuntimeID, "error", security.Redact(err.Error()))
			}
		}
	}()
	if claimed.ProviderID != source.ProviderID || claimed.ProfileID != source.ProfileID || claimed.AccountScope != source.AccountScope {
		return nil, decision, fmt.Errorf("runtime identity changed during continuity selection")
	}
	source = continuityWithTrackedCooldowns(continuityWithinWindow(claimed, time.Now()), time.Now(), cooldownTracker)

	bus := events.DefaultBus()
	bus.Publish(events.NewEvent(
		source.RuntimeID,
		source.ProviderID,
		source.ProfileID,
		events.EventQuotaFailoverRequested,
		fmt.Sprintf("Continuity requested for %s:%s -> %s:%s", source.ProviderID, source.ProfileID, target.Provider, target.Profile),
		map[string]any{
			"reason":            string(reason),
			"target_provider":   target.Provider,
			"target_profile":    target.Profile,
			"source_runtime_id": source.RuntimeID,
		},
	))

	runtimes := NewRuntimeApplicationService(reg, c.nexus.launcher, c.nexus.controlDrivers())
	evidence := &continuityFinalEvidence{}
	guard := c.continuityGuard(interactiveTerminal, reason, evidence, cooldownTracker)
	// The guard's final revalidation is the last inventory observed before the
	// origin stops, and the successor must be born with it. Building the labels
	// before the stop means the runtime row is created already carrying the
	// restrictions, instead of being corrected after a launch that already
	// replaced the origin. Evidence that was not captured therefore refuses the
	// handoff while the origin is still running, instead of stranding a running
	// successor without the restrictions the guard observed.
	//
	// The result is memoized: the same labels that the launch carries are the
	// ones re-applied to the persisted successor, so a second observation can
	// never diverge from what the runtime actually started with.
	var bornLabels map[string]string
	var bornLabelsErr error
	successorLabels := func() (map[string]string, error) {
		if bornLabels != nil || bornLabelsErr != nil {
			return bornLabels, bornLabelsErr
		}
		finalAccounts, finalCaptured := evidence.snapshot()
		if evidence.wasInvoked() && !finalCaptured {
			bornLabelsErr = fmt.Errorf("continuity cannot preserve the restrictions observed before stopping the origin: final inventory was not captured")
			return nil, bornLabelsErr
		}
		// Merge the guard's final revalidation with the selection inventory so a
		// restriction that appeared during the handoff reaches the successor:
		// once the profile that reported it disappears, these labels are the
		// only durable evidence.
		labelledAccounts := continuityMergeAccounts(accounts, finalAccounts)
		now := time.Now()
		// The tracker is read again here: a cooldown recorded while the handoff
		// was in flight must reach the successor too, not only the one the
		// selection inventory already observed.
		bornCooldowns := continuityCooldownLabel(continuityWithTrackedCooldowns(source, now, cooldownTracker), labelledAccounts, now)
		labels := map[string]string{
			"nexus.continuity_pending":          "false",
			"nexus.continuity_reason":           string(reason),
			"nexus.continuity_replaces_runtime": source.RuntimeID,
			"nexus.continuity_hops":             strconv.Itoa(hops + 1),
			"nexus.continuity_window_start":     continuityWindowStart(source, now),
			"nexus.continuity_switched_at":      now.UTC().Format(time.RFC3339),
			registry.LabelInputDraft:            "false",
			"nexus.continuity_excluded":         continuityExcludedLabel(source),
			"nexus.continuity_excluded_scopes":  continuityExcludedScopeLabel(source, labelledAccounts),
			"nexus.continuity_cooldowns":        bornCooldowns,
			"nexus.continuity_blocked":          continuityBlockedEvidenceLabel(source, labelledAccounts),
		}
		if strings.EqualFold(target.Provider, source.ProviderID) {
			// Same conversation on another account: nothing yet proves the
			// provider resumed it, and the screens must say so.
			labels["continuity"] = string(handoff.HandoffContinuityUnverified)
		} else {
			labels["continuity"] = "CONTEXT_HANDOFF"
		}
		bornLabels = labels
		return bornLabels, nil
	}
	opts := handoff.ContinuityOptions{
		Token:           claimToken,
		Reason:          string(reason),
		Guard:           guard,
		SuccessorLabels: successorLabels,
	}
	var next *registry.RuntimeSession
	if strings.EqualFold(target.Provider, source.ProviderID) {
		decision.Mode = "ACCOUNT_HANDOFF"
		next, err = runtimes.AccountHandoffWithOptions(ctx, source.RuntimeID, target.Provider+":"+target.Profile, opts)
	} else {
		decision.Mode = "CONTEXT_HANDOFF"
		next, err = runtimes.ContextHandoffWithOptions(ctx, source.RuntimeID, target.Provider, target.Profile, opts)
	}
	if err != nil {
		bus.Publish(events.NewEvent(
			source.RuntimeID,
			source.ProviderID,
			source.ProfileID,
			events.EventQuotaFailoverFailed,
			fmt.Sprintf("Continuity failed for %s:%s: %s", source.ProviderID, source.ProfileID, security.Redact(err.Error())),
			map[string]any{
				"reason":          string(reason),
				"target_provider": target.Provider,
				"target_profile":  target.Profile,
			},
		))
		return nil, decision, err
	}
	completed = true

	// The successor is already carrying the labels it was born with. Re-apply
	// the memoized snapshot defensively in case a launcher normalizes labels:
	// the evidence is part of the runtime, not an afterthought.
	if next.Labels == nil {
		next.Labels = map[string]string{}
	}
	preservedLabels, labelErr := successorLabels()
	if labelErr != nil {
		return next, decision, fmt.Errorf("continuity successor %s cannot preserve the restrictions observed before stopping %s: %w", next.RuntimeID, source.RuntimeID, labelErr)
	}
	for key, value := range preservedLabels {
		next.Labels[key] = value
	}
	if persistErr := reg.Register(*next); persistErr != nil {
		// The replacement is already running. Keep the source claim in place so
		// a metadata failure cannot trigger a second handoff from the old runtime.
		return next, decision, fmt.Errorf("continuity replacement started but its metadata could not be persisted: %w", persistErr)
	}

	if source.AgentID != "" {
		if persistErr := c.nexus.persistInteractiveContinuityReplacement(ctx, source, next); persistErr != nil {
			return nil, decision, fmt.Errorf("persist continuity replacement: %w", persistErr)
		}
		c.nexus.notifyRuntimeChanged(source.AgentID, source.RuntimeID, next.RuntimeID, next.ProviderID, next.ProfileID, next.Labels["continuity"])
		c.nexus.notifyContinuity(source.AgentID, next.Labels["continuity"])
	}

	sourceName := c.lookupManagerName(ctx, source.AccountScope)
	targetScope := next.AccountScope
	if !targetScope.Verifiable() {
		targetScope = target.Scope
	}
	targetName := c.lookupManagerName(ctx, targetScope)
	sourceLabel := formatAccountWithManagerName(source.ProviderID, source.ProfileID, sourceName)
	targetLabel := formatAccountWithManagerName(next.ProviderID, next.ProfileID, targetName)

	replaceSummary := fmt.Sprintf("Runtime replaced %s -> %s", source.RuntimeID, next.RuntimeID)
	if sourceName != "" || targetName != "" {
		replaceSummary = fmt.Sprintf("Runtime replaced %s -> %s (%s -> %s)", source.RuntimeID, next.RuntimeID, sourceLabel, targetLabel)
	}
	replaceData := map[string]any{
		"old_runtime_id":  source.RuntimeID,
		"new_runtime_id":  next.RuntimeID,
		"reason":          string(reason),
		"continuity_mode": decision.Mode,
		"provider":        next.ProviderID,
		"profile":         next.ProfileID,
		"agent_id":        source.AgentID,
	}
	if sourceName != "" {
		replaceData["source_account_name"] = sourceName
	}
	if targetName != "" {
		replaceData["target_account_name"] = targetName
	}
	bus.Publish(events.NewEventWithCorrelation(
		next.LineageID,
		next.RuntimeID,
		next.ProviderID,
		next.ProfileID,
		events.EventRuntimeReplaced,
		replaceSummary,
		replaceData,
	))
	failoverData := map[string]any{
		"source_runtime_id": source.RuntimeID,
		"source_provider":   source.ProviderID,
		"source_profile":    source.ProfileID,
		"target_provider":   next.ProviderID,
		"target_profile":    next.ProfileID,
		"reason":            string(reason),
		"mode":              decision.Mode,
	}
	if sourceName != "" {
		failoverData["source_account_name"] = sourceName
	}
	if targetName != "" {
		failoverData["target_account_name"] = targetName
	}
	bus.Publish(events.NewEvent(
		next.RuntimeID,
		next.ProviderID,
		next.ProfileID,
		events.EventQuotaFailoverCompleted,
		fmt.Sprintf("Continuity completed on %s", targetLabel),
		failoverData,
	))
	slog.Info("account switch completed",
		"runtime_id", next.RuntimeID,
		"from", sourceLabel,
		"to", targetLabel,
		"from_account_name", sourceName,
		"to_account_name", targetName,
		"reason", string(reason),
		"mode", decision.Mode,
	)
	if source.Transport != "mock" && next.Transport != "mock" {
		_ = telemetry.LogEvent(telemetry.Event{
			Type:                 telemetry.EventFallbackTriggered,
			ProviderID:           source.ProviderID,
			ProfileID:            source.ProfileID,
			AccountName:          sourceName,
			FallbackProfile:      next.ProfileID,
			FallbackAccountName:  targetName,
			Workspace:            next.Workspace,
			Reason:               string(reason),
			AccountScope:         source.AccountScope,
			FallbackAccountScope: targetScope,
		})
	}

	// Account switches are governance decisions: record them in the append-only
	// chain, with the reason and the proof the resume actually produced. A
	// failure to audit never blocks a switch that already happened, but it is
	// logged rather than swallowed.
	c.auditContinuitySwitch(source, *next, decision, reason)

	return next, decision, nil
}

func formatAccountWithManagerName(provider, profile, managerName string) string {
	base := fmt.Sprintf("%s:%s", provider, profile)
	if name := strings.TrimSpace(managerName); name != "" {
		return fmt.Sprintf("%s (%s)", base, name)
	}
	return base
}

func (c *ContinuityController) lookupManagerName(ctx context.Context, scope model.AccountScope) string {
	if c == nil || c.nexus == nil || !scope.Verifiable() {
		return ""
	}
	st := c.nexus.Store()
	if st == nil {
		return ""
	}
	return st.LookupManagerAssignedName(ctx, scope.Key())
}

// auditContinuitySwitch appends the account/context switch to the governance
// chain. The entry records the decision and the proof level, never prompt
// content. It is best-effort by design: the switch already happened, so a
// missing store must not turn a completed handoff into an error.
func (c *ContinuityController) auditContinuitySwitch(source registry.RuntimeSession, successor registry.RuntimeSession, decision ContinuityDecision, reason ContinuityReason) {
	if c == nil || c.nexus == nil {
		return
	}
	st := c.nexus.Store()
	if st == nil {
		return
	}
	proofLevel := successor.Labels["nexus.continuity_proof"]
	if proofLevel == "" {
		proofLevel = "NONE"
	}
	ctx := context.Background()
	sourceName := c.lookupManagerName(ctx, source.AccountScope)
	targetScope := successor.AccountScope
	if !targetScope.Verifiable() {
		targetScope = registeredAccountScope(successor.ProviderID, successor.ProfileID)
	}
	targetName := c.lookupManagerName(ctx, targetScope)
	if _, err := st.AppendAuditEntry(store.AuditAppendRequest{
		Actor:    "continuity-controller",
		Action:   "continuity.switch",
		Subject:  successor.RuntimeID,
		Decision: decision.Mode,
		Reason: fmt.Sprintf("reason=%s from=%s to=%s proof=%s",
			reason,
			formatAccountWithManagerName(source.ProviderID, source.ProfileID, sourceName),
			formatAccountWithManagerName(successor.ProviderID, successor.ProfileID, targetName),
			proofLevel),
	}); err != nil {
		slog.Warn("continuity switch audit append failed",
			"runtime_id", successor.RuntimeID, "error", security.Redact(err.Error()))
	}
}

// continuityGuard revalidates, immediately before the handoff stops the origin
// runtime, every precondition the automatic path owns: the opt-in consent, the
// active Agent generation, fresh exhaustion evidence and the selected target.
// It also records the inventory it validated against so the successor can
// inherit restrictions that appeared after the selection discovery.
// It never applies to manual handoffs; they run without a guard.
func (c *ContinuityController) continuityGuard(interactiveTerminal bool, reason ContinuityReason, evidence *continuityFinalEvidence, trackers ...*cooldown.Tracker) func(context.Context, registry.RuntimeSession, string, string) error {
	return func(ctx context.Context, current registry.RuntimeSession, targetProvider, targetProfile string) error {
		if evidence != nil {
			evidence.begin()
		}
		if reason == ContinuityApproachingLimit {
			if !preventiveSwitchingEnabled() {
				return fmt.Errorf("preventive account switching consent was revoked before stopping the origin runtime")
			}
		} else if !automaticContinuityEnabled() {
			return fmt.Errorf("automatic account switching consent was revoked before stopping the origin runtime")
		}
		if current.ControlLevel == registry.ControlLevelTerminal {
			if !strings.EqualFold(targetProvider, current.ProviderID) {
				return fmt.Errorf("interactive runtime %s must not switch providers before stopping the origin", current.RuntimeID)
			}
			if strings.TrimSpace(current.ProviderSessionID) == "" {
				return fmt.Errorf("interactive runtime %s has no provider session id to guarantee continuity", current.RuntimeID)
			}
		}
		if current.AgentID != "" {
			// The Agent lifecycle lock is already held by ContinueRuntime.
			st, stErr := c.nexus.OpenProject()
			if stErr != nil {
				return stErr
			}
			agent, agentErr := st.GetAgent(current.AgentID, "")
			if agentErr != nil {
				return agentErr
			}
			gen, genErr := st.CurrentGeneration(current.AgentID)
			if agent.Status == store.AgentStopped || agent.Status == store.AgentStopping ||
				genErr != nil || gen.RuntimeID != current.RuntimeID || gen.StoppedAt != nil {
				return fmt.Errorf("continuity source runtime %s is no longer the active Agent generation", current.RuntimeID)
			}
		}
		accounts, err := c.nexus.ListResourcesContext(ctx)
		if err != nil {
			return fmt.Errorf("discover continuity resources: %w", err)
		}
		if evidence != nil {
			evidence.record(accounts)
		}
		target, found := continuityFindAccount(accounts, targetProvider, targetProfile)
		if !found {
			return fmt.Errorf("continuity target %s:%s is no longer available", targetProvider, targetProfile)
		}
		// Same lineage the selection read: a cooldown recorded after the
		// successor was born only lives in the tracker, not in this row's label.
		if err := continuityValidateTarget(continuityWithTrackedCooldowns(current, time.Now(), trackers...), target, accounts, interactiveTerminal); err != nil {
			return err
		}
		switch reason {
		case ContinuityApproachingLimit:
			// The user may have started a turn since the selection.
			if err := preventiveSwitchAllowed(current, c.turnIdle(current), time.Now()); err != nil {
				return err
			}
			if gap := quotaEvidenceGap(current.AccountScope, current.ProviderID, current.ProfileID, 100-switchAtUsedPercent(), time.Now()); gap != "" {
				return fmt.Errorf("quota evidence for %s:%s no longer reaches the switch threshold (%s); origin preserved", current.ProviderID, current.ProfileID, gap)
			}
		case ContinuityQuotaExhausted, ContinuityRateLimited:
			// A confirmed exhaustion reading must still authorize the switch.
			// A collection error, unknown or stale evidence is never zero
			// balance: the origin runtime is preserved.
			if gap := quotaEvidenceGap(current.AccountScope, current.ProviderID, current.ProfileID, quotaEvidenceZeroTolerance, time.Now()); gap != "" {
				return fmt.Errorf("quota evidence for %s:%s no longer confirms exhaustion (%s); origin preserved", current.ProviderID, current.ProfileID, gap)
			}
		}
		return nil
	}
}

// continuityFinalEvidence holds the inventory the guard re-discovered
// immediately before the origin runtime was stopped. The successor labels are
// derived from the merged inventory (selection + final revalidation): a
// restriction that appeared during the handoff must survive the profile that
// reported it, otherwise the next hop loses it.
//
// The guard runs synchronously inside the handoff call, on the goroutine that
// drives ContinueRuntime, so the mutex only documents and protects that
// hand-off of the snapshot.
type continuityFinalEvidence struct {
	mu       sync.Mutex
	invoked  bool
	captured bool
	accounts []ProviderAccount
}

func (e *continuityFinalEvidence) begin() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.invoked = true
}

func (e *continuityFinalEvidence) record(accounts []ProviderAccount) {
	copied := make([]ProviderAccount, len(accounts))
	copy(copied, accounts)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.invoked = true
	e.captured = true
	e.accounts = copied
}

// snapshot reports the captured inventory and whether it was captured at all.
// An empty but captured inventory is valid: it means no profile was visible.
func (e *continuityFinalEvidence) snapshot() ([]ProviderAccount, bool) {
	if e == nil {
		return nil, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.captured {
		return nil, false
	}
	copied := make([]ProviderAccount, len(e.accounts))
	copy(copied, e.accounts)
	return copied, true
}

func (e *continuityFinalEvidence) wasInvoked() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.invoked
}

// continuityMergeAccounts unions the inventory that selected the destination
// with the guard's final revalidation. Two observations of the same profile
// only describe the same account while the identity scope matches: a re-login
// (A -> B) produces a different scope, and the previous account's evidence
// must stay bound to the previous scope instead of being overwritten by — or
// transferred to — the new identity.
//
// Observations that share a scope are reconciled by continuityNewestAccount,
// which keeps every restriction either observation reported.
func continuityMergeAccounts(initial, final []ProviderAccount) []ProviderAccount {
	if len(final) == 0 {
		return initial
	}
	merged := make([]ProviderAccount, 0, len(initial)+len(final))
	position := make(map[string]int, len(initial)+len(final))
	add := func(account ProviderAccount) {
		key := continuityAccountMergeKey(account)
		index, seen := position[key]
		if !seen {
			position[key] = len(merged)
			merged = append(merged, account)
			return
		}
		merged[index] = continuityNewestAccount(merged[index], account)
	}
	for _, account := range initial {
		add(account)
	}
	for _, account := range final {
		add(account)
	}
	return merged
}

// continuityAccountMergeKey identifies the account an observation belongs to.
// The profile label alone is not an identity: a re-authenticated profile is a
// new upstream account, so a verifiable scope pins the entry to that account
// generation and the two identities are merged separately.
func continuityAccountMergeKey(account ProviderAccount) string {
	key := strings.ToLower(strings.TrimSpace(account.Provider)) + ":" + strings.ToLower(strings.TrimSpace(account.Profile))
	if account.Scope.Verifiable() {
		return key + "#" + account.Scope.Key()
	}
	return key
}

// continuityNewestAccount reconciles two observations of the same account.
// Only a newer attributable measurement may replace the older one — the same
// rule the persisted blocking evidence uses — so an ESTIMATED, UNKNOWN or
// ERROR reading never clears a measured block. A cooldown is an independent
// timer: whichever observation carries the later deadline keeps it, so a
// fresher quota reading can never shorten the rate-limit window.
func continuityNewestAccount(previous, next ProviderAccount) ProviderAccount {
	out := previous
	if continuityQuotaObservationWins(previous, next) {
		out = next
	}
	if !out.Scope.Verifiable() {
		switch {
		case previous.Scope.Verifiable():
			out.Scope = previous.Scope
		case next.Scope.Verifiable():
			out.Scope = next.Scope
		}
	}
	// Assign unconditionally: when out is already next, the shorter deadline
	// would otherwise survive the later one.
	out.CooldownUntil = laterCooldownUntil(previous.CooldownUntil, next.CooldownUntil)
	return out
}

// laterCooldownUntil returns the later of two optional cooldown deadlines.
func laterCooldownUntil(previous, next *time.Time) *time.Time {
	switch {
	case previous == nil:
		return next
	case next == nil:
		return previous
	case next.After(*previous):
		return next
	default:
		return previous
	}
}

// continuityQuotaObservationWins reports whether next is a newer measurement
// that is allowed to replace previous as the account's quota evidence. An
// untrustworthy reading only replaces an older untrustworthy one: it never
// supersedes attributable evidence.
func continuityQuotaObservationWins(previous, next ProviderAccount) bool {
	if next.QuotaView == nil {
		return false
	}
	if previous.QuotaView == nil {
		return true
	}
	if !next.QuotaView.FetchedAt.After(previous.QuotaView.FetchedAt) {
		return false
	}
	if continuityTrustworthyObservation(previous) && !continuityTrustworthyObservation(next) {
		return false
	}
	return true
}

// continuityTrustworthyObservation reports whether a discovered account
// carries attributable, measured quota evidence.
func continuityTrustworthyObservation(account ProviderAccount) bool {
	if account.QuotaView == nil || account.QuotaView.FetchedAt.IsZero() {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(account.QuotaView.Status)) {
	case string(model.UsageLive), string(model.UsageCached), string(model.UsageRateLimited):
	default:
		return false
	}
	source := strings.ToUpper(strings.TrimSpace(account.QuotaView.Source))
	return source != "" && source != strings.ToUpper(string(model.SourceNone))
}

func continuityFindAccount(accounts []ProviderAccount, provider, profileName string) (ProviderAccount, bool) {
	for _, account := range accounts {
		if strings.EqualFold(account.Provider, provider) && strings.EqualFold(account.Profile, profileName) {
			return account, true
		}
	}
	return ProviderAccount{}, false
}

// continuityValidateTarget checks the selected destination still satisfies the
// same gates selectContinuityTarget applies, without requiring it to remain the
// top-ranked candidate. An ineligible target aborts before the origin stops.
func continuityValidateTarget(source registry.RuntimeSession, account ProviderAccount, accounts []ProviderAccount, interactiveTerminal bool) error {
	if !account.Authenticated {
		return fmt.Errorf("continuity target %s:%s is not authenticated", account.Provider, account.Profile)
	}
	if account.MonitoringOnly {
		return fmt.Errorf("continuity target %s:%s is reserved for monitoring", account.Provider, account.Profile)
	}
	if account.Eligibility == nil || !account.Eligibility.Eligible {
		reason := "UNKNOWN"
		if account.Eligibility != nil {
			reason = string(account.Eligibility.Reason)
		}
		return fmt.Errorf("continuity target %s:%s is not eligible (%s)", account.Provider, account.Profile, reason)
	}
	if interactiveTerminal && !strings.EqualFold(account.Provider, source.ProviderID) {
		return fmt.Errorf("interactive runtime %s must not switch providers", source.RuntimeID)
	}
	excluded := continuityExcludedResources(source)
	key := strings.ToLower(strings.TrimSpace(account.Provider)) + ":" + strings.ToLower(strings.TrimSpace(account.Profile))
	if _, blocked := excluded[key]; blocked {
		return fmt.Errorf("continuity target %s:%s was already attempted", account.Provider, account.Profile)
	}
	if account.Scope.Verifiable() {
		scopeKey := continuityScopeKey(account.Scope)
		excludedScopes := continuityExcludedScopes(source, accounts)
		if _, blocked := excludedScopes[scopeKey]; blocked {
			return fmt.Errorf("continuity target %s:%s shares an already attempted account scope", account.Provider, account.Profile)
		}
		cooldowns := continuityCooldowns(source, accounts, time.Now())
		if _, blocked := cooldowns[scopeKey]; blocked {
			return fmt.Errorf("continuity target %s:%s is cooling down", account.Provider, account.Profile)
		}
		blockedObs, blockedErr := continuityBlockedEvidence(source, accounts, time.Now())
		if blockedErr != nil {
			return fmt.Errorf("continuity target %s:%s blocked evidence unreadable: %w", account.Provider, account.Profile, blockedErr)
		}
		if blockedAt, blocked := blockedObs[scopeKey]; blocked && !continuityObservationSupersedes(account, blockedAt) {
			return fmt.Errorf("continuity target %s:%s has a measured blocked observation", account.Provider, account.Profile)
		}
	}
	if !continuityModelGroupAvailable(source, account) {
		return fmt.Errorf("continuity target %s:%s cannot serve the source model", account.Provider, account.Profile)
	}
	return nil
}

func automaticContinuityEnabled() bool {
	cfg, err := config.LoadConfig()
	return err == nil && cfg.AutomaticFallback
}

func selectContinuityTarget(source registry.RuntimeSession, accounts []ProviderAccount, interactiveTerminal bool) (ProviderAccount, bool) {
	return selectContinuityTargetAt(source, accounts, interactiveTerminal, time.Now())
}

func selectContinuityTargetAt(source registry.RuntimeSession, accounts []ProviderAccount, interactiveTerminal bool, now time.Time) (ProviderAccount, bool) {
	excluded := continuityExcludedResources(source)
	excludedScopes := continuityExcludedScopes(source, accounts)
	blockedObservations, blockedErr := continuityBlockedEvidence(source, accounts, now)
	if blockedErr != nil {
		// Malformed persisted exclusion history fails closed: no target is
		// authorized until an attributable observation replaces the record.
		return ProviderAccount{}, false
	}
	cooldowns := continuityCooldowns(source, accounts, now)
	candidates := make([]ProviderAccount, 0, len(accounts))
	for _, account := range accounts {
		key := strings.ToLower(strings.TrimSpace(account.Provider)) + ":" + strings.ToLower(strings.TrimSpace(account.Profile))
		if _, blocked := excluded[key]; blocked {
			continue
		}
		// Multiple profiles can share one upstream capacity pool, including
		// accounts attempted in earlier hops.
		if account.Scope.Verifiable() {
			scopeKey := continuityScopeKey(account.Scope)
			if _, blocked := excludedScopes[scopeKey]; blocked {
				continue
			}
			if _, blocked := cooldowns[scopeKey]; blocked {
				continue
			}
			if blockedAt, blocked := blockedObservations[scopeKey]; blocked && !continuityObservationSupersedes(account, blockedAt) {
				continue
			}
		}
		if !continuityModelGroupAvailable(source, account) {
			continue
		}
		// The guard revalidates the destination against its discovered
		// eligibility; selection must read the same projection, otherwise a
		// barred account can win by score and the handoff aborts after the
		// origin was already chosen.
		if !continuityAccountEligible(account, now) {
			continue
		}
		candidates = append(candidates, account)
	}

	pick := func(pool []ProviderAccount) (ProviderAccount, bool) {
		if len(pool) == 0 {
			return ProviderAccount{}, false
		}
		rec := RecommendResources(pool, TaskRequirements{TaskKind: "coding"}, PolicyBalanced)
		if rec.Recommended == nil {
			return ProviderAccount{}, false
		}
		return rec.Recommended.Account, true
	}

	sameProvider := make([]ProviderAccount, 0, len(candidates))
	for _, account := range candidates {
		if strings.EqualFold(account.Provider, source.ProviderID) {
			sameProvider = append(sameProvider, account)
		}
	}
	if target, ok := pick(sameProvider); ok {
		return target, true
	}
	// An interactive terminal session never jumps providers: the user is
	// attached to this provider's TUI and a provider switch would replace
	// their whole workspace view without consent.
	if interactiveTerminal {
		return ProviderAccount{}, false
	}
	return pick(candidates)
}

// continuityAccountEligible applies the same gate the pre-handoff guard
// revalidates: authenticated, not monitoring-only, and eligible under the
// shared projection. A discovery-projected Eligibility is authoritative;
// accounts built without one are evaluated by the shared gate at the same
// instant, so selection and guard cannot disagree.
func continuityAccountEligible(account ProviderAccount, now time.Time) bool {
	// The guard refuses unauthenticated destinations before reading their
	// projection, so selection must not offer one even when that projection
	// still reads eligible.
	if !account.Authenticated || account.MonitoringOnly {
		return false
	}
	if account.Eligibility != nil {
		return account.Eligibility.Eligible
	}
	input := accountEligibilityInput(account, false)
	input.InCooldown = account.CooldownUntil != nil && now.Before(*account.CooldownUntil)
	return quota.EvaluateEligibility(input).Eligible
}

// continuityObservationSupersedes reports whether an attributable, trustworthy
// measured observation is provably newer than a recorded blocking observation.
// An unknown/error/estimated reading never supersedes a block, and an elapsed
// reset time alone proves nothing.
func continuityObservationSupersedes(account ProviderAccount, blockedAt time.Time) bool {
	if !account.Scope.Verifiable() || account.QuotaView == nil || account.QuotaView.FetchedAt.IsZero() {
		return false
	}
	if !account.QuotaView.FetchedAt.After(blockedAt) {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(account.QuotaView.Status)) {
	case string(model.UsageLive), string(model.UsageCached), string(model.UsageRateLimited):
	default:
		return false
	}
	source := strings.ToUpper(strings.TrimSpace(account.QuotaView.Source))
	return source != "" && source != strings.ToUpper(string(model.SourceNone))
}

// continuityBlockedEvidence merges measured exhaustion/rate-limit blocks from
// the current inventory with the blocking evidence persisted along the
// lineage. Persisted evidence is keyed by the pseudonymized scope (including
// IdentityVersion) with its observation time, so it keeps excluding an alias
// after the profile that reported it disappears and across further hops.
// Elapsed validity never clears a block by itself: only an attributable
// observation provably newer than the recorded time supersedes it. Malformed
// persisted history fails closed (error) instead of authorizing a target.
func continuityBlockedEvidence(source registry.RuntimeSession, accounts []ProviderAccount, now time.Time) (map[string]time.Time, error) {
	blocked := continuityBlockedObservations(source, accounts)
	if source.Labels == nil {
		return blocked, nil
	}
	raw := strings.TrimSpace(source.Labels["nexus.continuity_blocked"])
	if raw == "" {
		return blocked, nil
	}
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		fields := strings.Split(entry, "=")
		if len(fields) != 3 {
			return nil, fmt.Errorf("malformed continuity blocking evidence")
		}
		scopeKey := strings.TrimSpace(fields[0])
		observedNanos, err := strconv.ParseInt(strings.TrimSpace(fields[1]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("malformed continuity blocking evidence")
		}
		validNanos, err := strconv.ParseInt(strings.TrimSpace(fields[2]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("malformed continuity blocking evidence")
		}
		if scopeKey == "" || observedNanos <= 0 || validNanos < observedNanos {
			return nil, fmt.Errorf("malformed continuity blocking evidence")
		}
		observed := time.Unix(0, observedNanos)
		// Validity only qualifies the observation; expiry never unblocks.
		_ = time.Unix(0, validNanos)
		if observed.After(now) {
			return nil, fmt.Errorf("continuity blocking evidence is from the future")
		}
		// Even if no current account resolves to this scope, the persisted
		// block stays in force for the lineage.
		if previous, ok := blocked[scopeKey]; !ok || observed.After(previous) {
			blocked[scopeKey] = observed
		}
	}
	return blocked, nil
}

func continuityBlockedObservations(source registry.RuntimeSession, accounts []ProviderAccount) map[string]time.Time {
	blocked := make(map[string]time.Time)
	for _, account := range accounts {
		if account.MonitoringOnly || !account.Scope.Verifiable() || account.QuotaView == nil || account.QuotaView.FetchedAt.IsZero() {
			continue
		}
		// A cooldown is its own timer and is recorded separately. The shared
		// gate short-circuits on it, which would hide the measured exhaustion
		// this evidence exists to preserve, so the quota reading is evaluated
		// on its own: an account can be both cooling down and exhausted.
		input := accountEligibilityInput(account, false)
		input.InCooldown = false
		eligibility := quota.EvaluateEligibility(input)
		isBlocked := eligibility.Reason == quota.ReasonExhausted || eligibility.Reason == quota.ReasonRateLimited
		// A remaining auxiliary pool does not justify resuming a model whose own
		// pool is exhausted.
		if eligibility.Eligible && strings.EqualFold(source.ProviderID, account.Provider) && strings.TrimSpace(source.Model) != "" {
			available, known := quota.ModelGroupCapacity(account.Provider, source.Model, *account.QuotaView)
			if known && !available {
				isBlocked = true
			}
		}
		if isBlocked {
			key := continuityScopeKey(account.Scope)
			if previous, ok := blocked[key]; !ok || account.QuotaView.FetchedAt.After(previous) {
				blocked[key] = account.QuotaView.FetchedAt
			}
		}
	}
	return blocked
}

// continuityBlockedEvidenceLabel persists blocking observations by
// pseudonymized scope key (no account identity) with observation time and the
// observation's validity horizon (qualifier only, never a recovery timer).
func continuityBlockedEvidenceLabel(source registry.RuntimeSession, accounts []ProviderAccount) string {
	observedByScope := make(map[string]time.Time)
	validByScope := make(map[string]time.Time)
	for scopeKey, observed := range continuityBlockedObservations(source, accounts) {
		observedByScope[scopeKey] = observed
		validByScope[scopeKey] = observed.Add(quota.DefaultTTL)
	}
	// Merge persisted lineage entries: keep the newest blocking observation per
	// scope and drop an entry only when an attributable observation provably
	// newer than it exists in the current inventory (whether blocked or
	// positive, a newer measurement supersedes the older one).
	if source.Labels != nil {
		if raw := strings.TrimSpace(source.Labels["nexus.continuity_blocked"]); raw != "" {
			for _, entry := range strings.Split(raw, ",") {
				entry = strings.TrimSpace(entry)
				if entry == "" {
					continue
				}
				fields := strings.Split(entry, "=")
				if len(fields) != 3 {
					// Preserve malformed history verbatim so the reader keeps
					// failing closed instead of silently dropping the block.
					observedByScope["invalid:"+entry] = time.Time{}
					continue
				}
				scopeKey := fields[0]
				observedNanos, err := strconv.ParseInt(fields[1], 10, 64)
				validNanos, validErr := strconv.ParseInt(fields[2], 10, 64)
				if err != nil || validErr != nil || scopeKey == "" {
					observedByScope["invalid:"+entry] = time.Time{}
					continue
				}
				observed := time.Unix(0, observedNanos)
				superseded := false
				for _, account := range accounts {
					if account.Scope.Verifiable() && continuityScopeKey(account.Scope) == scopeKey &&
						continuityObservationSupersedes(account, observed) {
						superseded = true
						break
					}
				}
				if superseded {
					continue
				}
				if previous, ok := observedByScope[scopeKey]; !ok || observed.After(previous) {
					observedByScope[scopeKey] = observed
					validByScope[scopeKey] = time.Unix(0, validNanos)
				}
			}
		}
	}
	items := make([]string, 0, len(observedByScope))
	for scopeKey, observed := range observedByScope {
		if strings.HasPrefix(scopeKey, "invalid:") {
			items = append(items, strings.TrimPrefix(scopeKey, "invalid:"))
			continue
		}
		valid, ok := validByScope[scopeKey]
		if !ok {
			valid = observed.Add(quota.DefaultTTL)
		}
		items = append(items, scopeKey+"="+strconv.FormatInt(observed.UnixNano(), 10)+"="+strconv.FormatInt(valid.UnixNano(), 10))
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

// A remaining auxiliary pool cannot justify resuming a model whose own pool is
// exhausted. Cross-provider handoffs resolve their model separately.
func continuityModelGroupAvailable(source registry.RuntimeSession, account ProviderAccount) bool {
	if !strings.EqualFold(source.ProviderID, account.Provider) || strings.TrimSpace(source.Model) == "" {
		return true
	}
	return account.QuotaView != nil && quota.ModelGroupAvailable(account.Provider, source.Model, *account.QuotaView)
}

func continuityHopCount(session registry.RuntimeSession) int {
	if session.Labels == nil {
		return 0
	}
	value, _ := strconv.Atoi(strings.TrimSpace(session.Labels["nexus.continuity_hops"]))
	if value < 0 {
		return 0
	}
	return value
}

func continuityExcludedResources(session registry.RuntimeSession) map[string]struct{} {
	out := map[string]struct{}{}
	if session.Labels != nil {
		for _, item := range strings.Split(session.Labels["nexus.continuity_excluded"], ",") {
			item = strings.ToLower(strings.TrimSpace(item))
			if item != "" {
				out[item] = struct{}{}
			}
		}
	}
	current := strings.ToLower(strings.TrimSpace(session.ProviderID)) + ":" + strings.ToLower(strings.TrimSpace(session.ProfileID))
	if current != ":" {
		out[current] = struct{}{}
	}
	return out
}

func continuityExcludedLabel(session registry.RuntimeSession) string {
	items := make([]string, 0)
	for item := range continuityExcludedResources(session) {
		items = append(items, item)
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

func continuityScopeKey(scope model.AccountScope) string {
	sum := sha256.Sum256([]byte(scope.Key()))
	return hex.EncodeToString(sum[:])
}

func continuityExcludedScopes(session registry.RuntimeSession, accounts []ProviderAccount) map[string]struct{} {
	out := make(map[string]struct{})
	if session.Labels != nil {
		for _, key := range strings.Split(session.Labels["nexus.continuity_excluded_scopes"], ",") {
			if key = strings.TrimSpace(key); key != "" {
				out[key] = struct{}{}
			}
		}
	}
	if session.AccountScope.Verifiable() {
		out[continuityScopeKey(session.AccountScope)] = struct{}{}
	}
	// Upgrade older name-only histories while their profiles can still be
	// resolved, and persist the recovered identities for subsequent hops.
	excluded := continuityExcludedResources(session)
	for _, account := range accounts {
		key := strings.ToLower(strings.TrimSpace(account.Provider)) + ":" + strings.ToLower(strings.TrimSpace(account.Profile))
		if _, blocked := excluded[key]; blocked && account.Scope.Verifiable() {
			out[continuityScopeKey(account.Scope)] = struct{}{}
		}
	}
	return out
}

func continuityExcludedScopeLabel(session registry.RuntimeSession, accounts []ProviderAccount) string {
	keys := make([]string, 0)
	for key := range continuityExcludedScopes(session, accounts) {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

// continuityCooldownDeadlines parses the pseudonymized cooldown label and keeps
// only deadlines that are still in the future at the reference instant.
func continuityCooldownDeadlines(label string, now time.Time) map[string]time.Time {
	out := make(map[string]time.Time)
	for _, entry := range strings.Split(label, ",") {
		key, rawUntil, ok := strings.Cut(entry, "=")
		nanos, err := strconv.ParseInt(rawUntil, 10, 64)
		if !ok || key == "" || err != nil {
			continue
		}
		until := time.Unix(0, nanos)
		if until.After(now) {
			out[key] = until
		}
	}
	return out
}

func continuityCooldownEncoding(deadlines map[string]time.Time) string {
	items := make([]string, 0, len(deadlines))
	for key, until := range deadlines {
		items = append(items, key+"="+strconv.FormatInt(until.UnixNano(), 10))
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

// continuityCooldowns keeps active cooldowns by verified identity through the
// lineage, even if the profile that reported the cooldown disappears before a
// subsequent hop.
func continuityCooldowns(session registry.RuntimeSession, accounts []ProviderAccount, now time.Time) map[string]time.Time {
	out := make(map[string]time.Time)
	if session.Labels != nil {
		for key, until := range continuityCooldownDeadlines(session.Labels["nexus.continuity_cooldowns"], now) {
			out[key] = until
		}
	}
	for _, account := range accounts {
		if !account.Scope.Verifiable() || account.CooldownUntil == nil || !account.CooldownUntil.After(now) {
			continue
		}
		key := continuityScopeKey(account.Scope)
		if existing, ok := out[key]; !ok || account.CooldownUntil.After(existing) {
			out[key] = *account.CooldownUntil
		}
	}
	return out
}

func continuityCooldownLabel(session registry.RuntimeSession, accounts []ProviderAccount, now time.Time) string {
	return continuityCooldownEncoding(continuityCooldowns(session, accounts, now))
}

// continuityWithTrackedCooldowns returns the session with every cooldown the
// shared tracker still reports active merged into its lineage label.
//
// The cooldown label is written when a successor is born, so a timer that
// started after that handoff — or for an identity the inventory no longer
// reports — is absent from the origin row of the current hop. The tracker is
// the durable authority for those deadlines: enriching the session once, at the
// hop boundary, makes selection, the pre-handoff guard and the successor label
// read the same lineage, so a fresher positive reading cannot revive an
// identity the provider is still rate-limiting.
func continuityWithTrackedCooldowns(session registry.RuntimeSession, now time.Time, trackers ...*cooldown.Tracker) registry.RuntimeSession {
	label := ""
	if session.Labels != nil {
		label = session.Labels["nexus.continuity_cooldowns"]
	}
	deadlines := continuityCooldownDeadlines(label, now)
	changed := false
	var tracker *cooldown.Tracker
	if len(trackers) > 0 {
		tracker = trackers[0]
	}
	if tracker == nil {
		tracker = cooldown.NewTracker()
	}
	for _, record := range tracker.ListActive() {
		if !record.AccountScope.Verifiable() || !record.ResetAt.After(now) {
			continue
		}
		key := continuityScopeKey(record.AccountScope)
		if previous, ok := deadlines[key]; ok && !record.ResetAt.After(previous) {
			continue
		}
		deadlines[key] = record.ResetAt
		changed = true
	}
	if !changed {
		return session
	}
	out := session
	out.Labels = make(map[string]string, len(session.Labels)+1)
	for key, value := range session.Labels {
		out.Labels[key] = value
	}
	out.Labels["nexus.continuity_cooldowns"] = continuityCooldownEncoding(deadlines)
	return out
}

func (n *Nexus) persistInteractiveContinuityReplacement(ctx context.Context, source registry.RuntimeSession, target *registry.RuntimeSession) error {
	if n == nil || target == nil || source.AgentID == "" {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	agent, err := st.GetAgent(source.AgentID, "")
	if err != nil {
		return err
	}
	agent, err = n.configureInteractiveLead(st, agent, target.ProviderID, target.ProfileID)
	if err != nil {
		return err
	}
	if oldGen, genErr := st.GenerationByRuntimeID(source.RuntimeID); genErr == nil && oldGen.StoppedAt == nil {
		_ = st.StopGeneration(oldGen.ID, time.Now().UTC())
	}
	continuity := strings.TrimSpace(target.Labels["continuity"])
	if continuity == "" {
		continuity = store.ContinuityNewSession
	}
	if _, genErr := st.GenerationByRuntimeID(target.RuntimeID); genErr != nil {
		if _, addErr := st.AddGeneration(store.RuntimeGeneration{
			AgentID:         agent.ID,
			RevisionID:      agent.CurrentRevisionID,
			RuntimeID:       target.RuntimeID,
			Provider:        target.ProviderID,
			Profile:         target.ProfileID,
			ProviderSession: target.ProviderSessionID,
			Continuity:      continuity,
			StartedAt:       time.Now().UTC(),
			State:           "RUNNING",
		}); addErr != nil {
			return addErr
		}
	}
	agent.Status = store.AgentWorking
	agent.ContinuityStatus = continuity
	now := time.Now().UTC()
	agent.LastStartedAt = &now
	return st.UpdateAgent(agent)
}

func ContinuityReasonForFailure(failure model.Failure) (ContinuityReason, bool) {
	switch failure.Kind {
	case model.FailureQuota:
		return ContinuityQuotaExhausted, true
	case model.FailureRateLimit:
		return ContinuityRateLimited, true
	case model.FailureAuth:
		return ContinuityAuthLost, true
	case model.FailureProvider, model.FailureNetwork:
		return ContinuityResourceUnavailable, true
	default:
		return "", false
	}
}

func (n *Nexus) wireQuotaContinuity(service *QuotaMonitorService) {
	if n == nil || service == nil {
		return
	}
	service.SetContinuityHandler(func(ctx context.Context, runtimeID string, reason ContinuityReason) {
		if reason == ContinuityApproachingLimit {
			if !preventiveSwitchingEnabled() {
				return
			}
		} else if !automaticContinuityEnabled() {
			return
		}
		if _, _, err := NewContinuityController(n).ContinueRuntime(ctx, runtimeID, reason); err != nil {
			// A preventive switch waiting for a safe moment is routine.
			level := slog.LevelWarn
			if reason == ContinuityApproachingLimit {
				level = slog.LevelDebug
			}
			slog.Log(ctx, level, "quota continuity failed", "runtime_id", runtimeID, "reason", reason, "error", security.Redact(err.Error()))
		}
	})
}
