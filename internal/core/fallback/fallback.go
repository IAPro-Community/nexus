package fallback

import (
	"context"
	"errors"
	"fmt"

	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/extensions"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

// Typed fallback causes — never report everything as rate limit. Callers can
// use errors.Is to distinguish the terminal cause.
var (
	ErrFallbackExhausted       = errors.New("fallback exhausted: no usable profiles left in this execution cycle")
	ErrFallbackRateLimited     = errors.New("fallback rate limited")
	ErrFallbackQuotaExhausted  = errors.New("fallback quota exhausted")
	ErrFallbackUnauthenticated = errors.New("fallback unauthenticated")
	ErrFallbackUnknownQuota    = errors.New("fallback unknown quota")
	ErrFallbackNetwork         = errors.New("fallback network failure")
	ErrFallbackNoCandidates    = errors.New("fallback has no candidate profiles")
	ErrFallbackUnsafeReplay    = errors.New("automatic retry refused because provider execution outcome is ambiguous")
)

// Executor manages execution with automatic failover between accounts on rate-limit/quota errors.
type Executor struct {
	OnQuotaBlocked func(context.Context, model.AccountScope) bool
	selector       *scheduler.Selector
	cooldown       *cooldown.Tracker
}

// NewExecutor creates a new Fallback Executor.
func NewExecutor(s *scheduler.Selector, cd *cooldown.Tracker) *Executor {
	if cd == nil {
		cd = cooldown.NewTracker()
	}
	return &Executor{
		selector: s,
		cooldown: cd,
	}
}

// RunWithFallback retains the historical call shape but does not replay a
// provider operation after dispatch. Quota/rate-limit output does not prove
// the provider produced no output or external effects. Initial account
// selection still uses the selector's quota and identity evidence.
func (e *Executor) RunWithFallback(
	ctx context.Context,
	provider string,
	workspace string,
	initialProfile string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	allowFallback bool,
	runFn func(p model.Profile) (model.Failure, error),
) error {
	return e.RunWithFallbackStrategy(ctx, provider, workspace, initialProfile, candidates, accounts, allowFallback, false, runFn)
}

// RunWithFallbackStrategy optionally balances initial account selection.
// allowFallback is retained for compatibility: opted-in callers get a typed
// unsafe-replay error after a quota/rate-limit result, never a second dispatch.
func (e *Executor) RunWithFallbackStrategy(
	ctx context.Context,
	provider string,
	workspace string,
	initialProfile string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	allowFallback bool,
	balanced bool,
	runFn func(p model.Profile) (model.Failure, error),
	requirements ...scheduler.SelectionRequirements,
) error {
	if runFn == nil {
		return errors.New("fallback execution callback is required")
	}
	return e.RunWithFallbackStrategyContext(
		ctx,
		provider,
		workspace,
		initialProfile,
		candidates,
		accounts,
		allowFallback,
		balanced,
		func(_ context.Context, profile model.Profile) (model.Failure, error) {
			return runFn(profile)
		},
		requirements...,
	)
}

// RunWithFallbackStrategyContext is the context-aware direct execution path.
// It binds the exact reservation to the callback so a runtime can install
// verified containment for its provider child. This layer starts no process
// itself and therefore never marks an arbitrary callback opaque without a
// containment token.
func (e *Executor) RunWithFallbackStrategyContext(
	ctx context.Context,
	provider string,
	workspace string,
	initialProfile string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	allowFallback bool,
	balanced bool,
	runFn func(context.Context, model.Profile) (model.Failure, error),
	requirements ...scheduler.SelectionRequirements,
) error {
	if runFn == nil {
		return errors.New("fallback execution callback is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	pool := make([]model.Profile, 0, len(candidates))
	seen := make(map[string]bool)
	for _, p := range candidates {
		if p.Provider != provider {
			continue
		}
		if seen[p.Name] {
			continue
		}
		seen[p.Name] = true
		pool = append(pool, p)
	}
	if len(pool) == 0 {
		return fmt.Errorf("%w for provider %s", ErrFallbackNoCandidates, provider)
	}
	currentProfileName := initialProfile
	if currentProfileName == "" {
		res, err := e.selectProfile(ctx, provider, workspace, candidates, accounts, nil, balanced, requirements...)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrFallbackExhausted, err)
		}
		if res == nil || res.SelectedProfile == nil {
			return fmt.Errorf("%w for provider %s", ErrFallbackExhausted, provider)
		}
		currentProfileName = res.SelectedProfile.Name
	}

	var currentProfile model.Profile
	found := false
	for _, p := range pool {
		if p.Name == currentProfileName {
			currentProfile = p
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("profile %s:%s does not exist", provider, currentProfileName)
	}
	if currentProfile.MonitoringOnly {
		return profilepolicy.ErrMonitoringOnly
	}
	if err := profilepolicy.CheckExecution(provider, currentProfile.Name); err != nil {
		return err
	}
	// The runtime decides whether it can install a containment primitive. Keep
	// this admission traceable until then so a preparation or resolution error
	// cannot leave an opaque reservation without a supervisor token. Without a
	// containment primitive the reservation is attributable to this process:
	// Release frees it when every recorded provider identity is proven dead and
	// reconciliation frees it when the owner dies. An opaque reservation would
	// never release, because no primitive owns the subtree and nothing could
	// ever prove its descendants empty — every direct run would fence the
	// profile permanently.
	// Same-generation executions may run concurrently. The durable reservation
	// fences account-generation changes and monitoring activation, while the
	// provider remains responsible for its own quota and concurrency limits.
	extensions.Prepare(ctx, provider, currentProfile.Name)
	admission, err := profilepolicy.AdmitExecution(provider, currentProfile.Name)
	if err != nil {
		return err
	}
	failure, err := runFn(profilepolicy.WithAdmission(ctx, admission), currentProfile)
	releaseErr := admission.Release()
	pending, pendingErr := admission.Pending()
	if releaseErr != nil {
		err = errors.Join(err, fmt.Errorf("release execution reservation: %w", releaseErr))
	}
	if pendingErr != nil {
		err = errors.Join(err, fmt.Errorf("verify execution reservation: %w", pendingErr))
	} else if pending {
		err = errors.Join(err, fmt.Errorf(
			"execution reservation %s remains blocked: absence of the provider subtree is unproven; inspect with `nexus control admission --list --verify`, then, only when the verdict proves it empty, clear with `nexus control admission --clear %s --confirm`",
			admission.ID(), admission.ID()))
	}
	if err == nil && (failure.Kind == model.FailureNone || failure.Kind == "") {
		return nil
	}
	if failure.Kind == model.FailureRateLimit || failure.Kind == model.FailureQuota {
		if failure.Kind == model.FailureQuota && e.OnQuotaBlocked != nil && currentProfile.AccountScope.Verifiable() && e.OnQuotaBlocked(ctx, currentProfile.AccountScope) {
			// The task may have produced effects. Restore capacity without replaying it.
			return fmt.Errorf("%w: %w", ErrFallbackUnsafeReplay, typedTerminalError(failure, err))
		}
		if currentProfile.AccountScope.Verifiable() {
			e.cooldown.RecordFailureForScope(currentProfile.AccountScope, failure, failure.Message)
		} else {
			e.cooldown.RecordFailure(provider, currentProfileName, failure, failure.Message)
		}
		if allowFallback {
			return fmt.Errorf("%w: %w", ErrFallbackUnsafeReplay, typedTerminalError(failure, err))
		}
	}
	return typedTerminalError(failure, err)
}
func (e *Executor) selectProfile(ctx context.Context, provider, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excluded []string, balanced bool, requirements ...scheduler.SelectionRequirements) (*scheduler.SelectionResult, error) {
	if balanced {
		return e.selector.SelectNextBalancedProfile(ctx, provider, workspace, candidates, accounts, excluded, requirements...)
	}
	return e.selector.SelectBestProfile(ctx, provider, workspace, candidates, accounts, excluded, requirements...)
}

func causeForKind(kind model.FailureKind) error {
	switch kind {
	case model.FailureQuota:
		return ErrFallbackQuotaExhausted
	case model.FailureRateLimit:
		return ErrFallbackRateLimited
	case model.FailureAuth:
		return ErrFallbackUnauthenticated
	case model.FailureNetwork:
		return ErrFallbackNetwork
	case model.FailureUnknown:
		return ErrFallbackUnknownQuota
	default:
		return ErrFallbackExhausted
	}
}

func typedTerminalError(failure model.Failure, runErr error) error {
	cause := causeForKind(failure.Kind)
	// Preserve the provider message alongside the typed cause.
	if runErr != nil {
		// Keep both the typed cause and the underlying execution error.
		return fmt.Errorf("%w: %s: %w", cause, failure.Message, runErr)
	}
	if failure.Message != "" {
		return fmt.Errorf("%w: %s", cause, failure.Message)
	}
	return cause
}
