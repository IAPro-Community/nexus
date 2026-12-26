package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	coreprovider "github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

// usageRefreshTimeout caps live provider probes so TUI quit / HTTP cancel
// always terminate quota fetches.
const usageRefreshTimeout = 15 * time.Second

// Historical observations are kept in the scoped cache for diagnostics, but
// percentages older than one day are not meaningful current capacity.
// In particular a 25-day-old Codex weekly quota must never be rendered as a
// current estimate or used to select a profile.
const usageDisplayHistoryTTL = 24 * time.Hour

// ErrUsageGenerationSuperseded reports that a usage observation was captured
// for a profile generation that no longer owns the profile root: the profile
// was deleted, recreated under the same name, renamed or re-authenticated
// while the read was in flight. The observation is discarded instead of
// persisted, so a late answer never becomes the cache of a new generation.
var ErrUsageGenerationSuperseded = errors.New("usage generation superseded")

// saveUsageForScopeCurrent persists a snapshot only while scope is still the
// durable identity generation of an existing profile.
//
// The revalidation and the write run as one critical section across processes
// (usagegen.Guard). Batch refreshes, the AGY adapter and SaveUsageForExecution
// funnel through usagegen.Persist with the same protocol, so a delete,
// recreation, rename or re-login in another Nexus process cannot slip between
// the check and the rename of usage.json.
//
// A profile that stopped owning the root is reported as
// ErrUsageGenerationSuperseded; nothing is written in that case.
func saveUsageForScopeCurrent(eng *quota.Engine, scope model.AccountScope, snap model.UsageSnapshot) error {
	err := usagegen.Guard(scope, func() error {
		return eng.SaveUsageForScope(scope, snap)
	})
	if errors.Is(err, usagegen.ErrSuperseded) {
		return ErrUsageGenerationSuperseded
	}
	return err
}

// persistUsageSnapshot never returns an observation rejected by the generation
// guard as current evidence, even if the profile changed after the last probe.
func persistUsageSnapshot(eng *quota.Engine, scope model.AccountScope, snap model.UsageSnapshot) model.UsageSnapshot {
	if errors.Is(saveUsageForScopeCurrent(eng, scope, snap), ErrUsageGenerationSuperseded) {
		return supersededSnapshot(scope.ProviderID, scope.ProfileID, "ao persistir a observação")
	}
	if observe := usageObserver.Load(); observe != nil && snap.Status == model.UsageLive {
		(*observe)(snap)
	}
	return snap
}

var usageObserver atomic.Pointer[func(model.UsageSnapshot)]

// SetUsageObserver registers the reader of accepted live observations. The app
// uses it to keep quota history without this package depending on the store.
func SetUsageObserver(observe func(model.UsageSnapshot)) {
	if observe == nil {
		usageObserver.Store(nil)
		return
	}
	usageObserver.Store(&observe)
}

func usageHistoryRenderable(snap model.UsageSnapshot) bool {
	if snap.FetchedAt.IsZero() {
		return false
	}
	age := time.Since(snap.FetchedAt)
	return age >= -time.Minute && age <= usageDisplayHistoryTTL
}

type LimitWindow struct {
	PercentLeft float64 `json:"percent_left"`
	ResetsIn    string  `json:"resets_in"`
	ResetTime   string  `json:"reset_time"`
	ProgressBar string  `json:"progress_bar"`
	Status      string  `json:"status,omitempty"`
}

type QuotaDetails struct {
	Provider    string      `json:"provider"`
	ProfileName string      `json:"profile_name"`
	Account     string      `json:"account"`
	Plan        string      `json:"plan"`
	Status      string      `json:"status"`
	ModelName   string      `json:"model_name"`
	FiveHour    LimitWindow `json:"five_hour"`
	Weekly      LimitWindow `json:"weekly"`
	ClaudeFiveH LimitWindow `json:"claude_five_hour,omitempty"`
	ClaudeWeek  LimitWindow `json:"claude_weekly,omitempty"`
}

// GetUsageSnapshot returns cached/last-known quota only. It never spawns a
// provider CLI, HTTP probe, or Codex app-server — interactive surfaces such as
// `nexus usage` and Web ListResources must stay responsive. Use
// RefreshUsageSnapshot for live probes.
func GetUsageSnapshot(providerName, name string) model.UsageSnapshot {
	return loadUsageSnapshot(context.Background(), providerName, name, false, true)
}

// PeekUsageSnapshot returns last-known/cached quota without spawning a provider
// CLI or Codex app-server. Launch paths use this so `nexus agy` / `nexus codex`
// start instead of looking frozen while quota probes run.
func PeekUsageSnapshot(providerName, name string) model.UsageSnapshot {
	return loadUsageSnapshot(context.Background(), providerName, name, false, true)
}

// RefreshUsageSnapshot forces a provider fetch and persists the result when live.
func RefreshUsageSnapshot(providerName, name string) model.UsageSnapshot {
	return RefreshUsageSnapshotContext(context.Background(), providerName, name)
}

// RefreshUsageSnapshotContext forces a live provider fetch bounded by ctx and
// an overall usageRefreshTimeout.
func RefreshUsageSnapshotContext(ctx context.Context, providerName, name string) model.UsageSnapshot {
	if ctx == nil {
		ctx = context.Background()
	}
	return loadUsageSnapshot(ctx, providerName, name, true, false)
}

// RefreshUsageSnapshotForGeneration forces a live provider fetch only while
// generation still owns the profile root, revalidating it before any
// credential is inspected. Interactive reads dispatch it with the generation
// they captured, so a profile removed or recreated in between is never probed
// with the credentials that replaced it.
func RefreshUsageSnapshotForGeneration(ctx context.Context, providerName, name string, generation UsageGeneration) model.UsageSnapshot {
	return refreshUsageSnapshotForGeneration(ctx, providerName, name, generation)
}

// UsageGeneration is the durable identity generation of a profile root,
// captured when a usage read is requested. Refreshes carry it from dispatch to
// the probe, so a profile that is deleted, recreated under the same name,
// renamed or re-authenticated while waiting for a wave slot is never probed
// with the credentials of the generation that replaced it.
//
// A legacy root without a durable account ID must receive one before a read is
// dispatched. Otherwise deletion and recreation cannot be distinguished from
// the read itself initializing the record.
type UsageGeneration struct {
	Scope model.AccountScope
	Known bool
}

// CaptureUsageGeneration anchors legacy roots under the lifecycle lock before
// dispatch. It only initializes local scope metadata, never credentials. A
// record with an account ID but no durable identity version is normalized to a
// stable version, so the interactive read keeps its scoped cache instead of
// degrading to a live-only read. Failure to anchor a root leaves the generation
// unknown and fails closed.
func CaptureUsageGeneration(provider, name string) UsageGeneration {
	scope, ok := ReadProfileGeneration(provider, name)
	if ok && scope.Verifiable() {
		return UsageGeneration{Scope: scope, Known: true}
	}
	err := usagegen.WithLock(func() error {
		if !Exists(provider, name) {
			return os.ErrNotExist
		}
		scope, ok = usagegen.ReadGenerationWithin(provider, name)
		if ok && scope.Verifiable() {
			return nil
		}
		if _, err := usagegen.ScopeWithin(provider, name, ""); err != nil {
			return err
		}
		scope, ok = usagegen.ReadGenerationWithin(provider, name)
		return nil
	})
	return UsageGeneration{Scope: scope, Known: err == nil && ok && scope.Verifiable()}
}

// Superseded reports whether the captured generation no longer owns the
// profile root. An unchanged generation is still current; a removed root, a
// replaced account record (recreation) or a bumped identity version (re-login)
// supersedes the observation captured before it.
func (g UsageGeneration) Superseded(provider, name string) bool {
	if !g.Known || g.Scope.AccountID == "" {
		return true
	}
	scope, ok := ReadProfileGeneration(provider, name)
	if !ok {
		return true
	}
	return g.Scope.AccountID != scope.AccountID || g.Scope.IdentityVersion != scope.IdentityVersion
}

// refreshUsageSnapshotForGeneration forces a live provider fetch only while the
// generation captured when the request was dispatched still owns the profile
// root. The check runs before any credential is inspected, so a profile removed
// and recreated while queued is never probed with the new generation's
// credentials and no new one is ever queried on behalf of the old request.
func refreshUsageSnapshotForGeneration(ctx context.Context, providerName, name string, expected UsageGeneration) model.UsageSnapshot {
	if ctx == nil {
		ctx = context.Background()
	}
	return loadUsageSnapshotFor(ctx, providerName, name, true, false, expected, true)
}

func loadUsageSnapshot(ctx context.Context, providerName, name string, refresh, skipLive bool) model.UsageSnapshot {
	return loadUsageSnapshotFor(ctx, providerName, name, refresh, skipLive, CaptureUsageGeneration(providerName, name), true)
}

func loadUsageSnapshotFor(ctx context.Context, providerName, name string, refresh, skipLive bool, expected UsageGeneration, hasExpected bool) model.UsageSnapshot {
	// The dispatch-time generation is revalidated before anything reads the
	// profile root, including the identity probes used for attribution. A
	// profile replaced while it waited for a wave slot must not be probed.
	if hasExpected && expected.Superseded(providerName, name) {
		return supersededSnapshot(providerName, name, "antes da consulta")
	}
	debug := os.Getenv("NEXUS_AGY_DEBUG") == "1" || os.Getenv("NEXUS_DEBUG") == "1"
	if debug {
		slog.Debug("loadUsageSnapshot: starting", "provider", providerName, "profile", name, "refresh", refresh, "skipLive", skipLive)
	}

	qEng := quota.NewEngine(5 * time.Minute)
	expectedAccount := expectedProfileAccount(providerName, name)
	scope, scopeOK := usageScope(providerName, name, expectedAccount, expected, hasExpected)
	if hasExpected && expected.Superseded(providerName, name) {
		return supersededSnapshot(providerName, name, "durante a inspeção de identidade")
	}
	var lastKnown model.UsageSnapshot
	var hasLastKnown bool
	if scopeOK {
		lastKnown, hasLastKnown = qEng.GetLastKnownUsageForScope(scope)
	}
	if !hasLastKnown {
		fallback, ok := qEng.GetLastKnownUsage(providerName, name)
		if ok && snapshotBelongsToProfile(fallback, providerName, name, expectedAccount) {
			lastKnown, hasLastKnown = fallback, true
		}
	}
	if hasLastKnown && (!snapshotBelongsToProfile(lastKnown, providerName, name, expectedAccount) || !usageHistoryRenderable(lastKnown) || codexLegacyAmbiguousCache(providerName, lastKnown)) {
		// Preserve the historical file; discard only its use as a current
		// quota observation. A refresh can replace it with validated evidence.
		lastKnown = model.UsageSnapshot{ProviderID: providerName, ProfileID: name, Status: model.UsageUnknown, Source: model.SourceNone}
		hasLastKnown = false
	}
	if debug {
		slog.Debug("loadUsageSnapshot: GetLastKnownUsage", "provider", providerName, "profile", name, "hasLastKnown", hasLastKnown, "lastKnownStatus", lastKnown.Status, "lastKnownFetchedAt", lastKnown.FetchedAt, "lastKnownWindows", len(lastKnown.Windows))
	}

	var snap model.UsageSnapshot
	var found bool
	if scopeOK {
		snap, found = qEng.GetCachedUsageForScope(scope)
	}
	if found && (!snapshotBelongsToProfile(snap, providerName, name, expectedAccount) || codexLegacyAmbiguousCache(providerName, snap)) {
		snap = model.UsageSnapshot{ProviderID: providerName, ProfileID: name, Status: model.UsageUnknown, Source: model.SourceNone}
		found = false
	}
	if debug {
		slog.Debug("loadUsageSnapshot: GetCachedUsage", "provider", providerName, "profile", name, "found", found, "snapStatus", snap.Status, "snapFetchedAt", snap.FetchedAt, "snapWindows", len(snap.Windows), "snapAccount", snap.Account)
	}

	// AGY profiles are per-Google-account. Reject cached snapshots whose
	// recorded account does not match the profile's authenticated email.
	// This prevents stale cross-profile cache from being served.
	if providerName == "agy" && found && snap.Account != "" {
		authEmail := expectedAccount
		if debug {
			slog.Debug("loadUsageSnapshot: AGY account check", "provider", providerName, "profile", name, "cacheAccount", snap.Account, "authEmail", authEmail)
		}
		if authEmail != "" && !strings.EqualFold(authEmail, snap.Account) {
			if debug {
				slog.Debug("loadUsageSnapshot: AGY account mismatch, rejecting cache", "provider", providerName, "profile", name, "cacheAccount", snap.Account, "authEmail", authEmail)
			}
			snap = model.UsageSnapshot{
				ProviderID: providerName,
				ProfileID:  name,
				Status:     model.UsageUnknown,
				Source:     model.SourceNone,
			}
			found = false
		}
	}

	authExpiredCache := !refresh && found &&
		snap.Status == model.UsageError &&
		strings.EqualFold(strings.TrimSpace(snap.DiagnosticCode), "AUTH_REQUIRED") &&
		!snap.FetchedAt.IsZero() &&
		time.Since(snap.FetchedAt) <= quota.DefaultTTL
	useCache := authExpiredCache || (!refresh && found && len(snap.Windows) > 0 && snap.Status != model.UsageUnknown && qEng.Trustworthy(snap))
	if debug {
		slog.Debug("loadUsageSnapshot: cache decision", "provider", providerName, "profile", name, "useCache", useCache, "trustworthy", qEng.Trustworthy(snap))
	}

	if useCache {
		if snap.Status == model.UsageLive {
			snap.Status = model.UsageCached
		}
		return snap
	}
	if skipLive || !refresh {
		if hasLastKnown && len(lastKnown.Windows) > 0 {
			lastKnown.ProviderID = providerName
			lastKnown.ProfileID = name
			if lastKnown.Status != model.UsageRateLimited {
				lastKnown.Status = model.UsageEstimated
				if lastKnown.Error == "" {
					lastKnown.Error = fmt.Sprintf("última observação conhecida de %s", quota.FormatFreshness(lastKnown.FetchedAt))
				}
			}
			return lastKnown
		}
		// Cache miss with no last-known: UNSUPPORTED providers stay honest.
		if provSpec, ok := spec.Get(providerName); ok && provSpec.Quota == spec.QuotaUnsupported {
			return model.UsageSnapshot{
				ProviderID:     providerName,
				ProfileID:      name,
				Status:         model.UsageUnsupported,
				Source:         model.SourceNone,
				DiagnosticCode: string(sdkproviders.ProbeUnsupported),
				FetchedAt:      time.Now(),
			}
		}
		return model.UsageSnapshot{
			ProviderID: providerName,
			ProfileID:  name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
			FetchedAt:  time.Now(),
		}
	}

	if ctx == nil {
		ctx = context.Background()
	}
	probeCtx, cancel := context.WithTimeout(ctx, usageRefreshTimeout)
	defer cancel()
	p := model.Profile{Provider: providerName, Name: name, AccountScope: scope}
	if adapter, ok := Registry().Get(providerName); ok {
		if refresher, ok := any(adapter).(coreprovider.UsageRefresher); ok {
			snap = refresher.RefreshUsage(probeCtx, p)
		} else {
			snap = model.UsageSnapshot{
				ProviderID:     providerName,
				ProfileID:      name,
				Status:         model.UsageUnsupported,
				Source:         model.SourceNone,
				DiagnosticCode: string(sdkproviders.ProbeUnsupported),
				FetchedAt:      time.Now(),
			}
		}
	} else {
		snap = model.UsageSnapshot{
			ProviderID: providerName,
			ProfileID:  name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
			FetchedAt:  time.Now(),
		}
	}
	if snap.DiagnosticCode == "" {
		snap.DiagnosticCode = string(classifySnapshotProbeCode(snap, probeCtx.Err()))
	}
	if scopeOK && !snap.AccountScope.Verifiable() {
		snap.AccountScope = scope
	}
	if !snapshotBelongsToProfile(snap, providerName, name, expectedAccount) {
		snap = model.UsageSnapshot{ProviderID: providerName, ProfileID: name, Status: model.UsageUnknown, Source: model.SourceNone, FetchedAt: time.Now()}
	}
	// A profile can be deleted, recreated under the same name, renamed or
	// re-authenticated while the probe is in flight. The generation captured
	// when the read was dispatched must still own the profile root; otherwise
	// this observation belongs to credentials that are gone and must be neither
	// persisted nor returned as current evidence.
	if hasExpected && expected.Superseded(providerName, name) {
		if debug {
			slog.Debug("loadUsageSnapshot: discarding superseded observation", "provider", providerName, "profile", name)
		}
		return supersededSnapshot(providerName, name, "durante a consulta")
	}
	if scopeOK && !usageGenerationCurrent(scope) {
		if debug {
			slog.Debug("loadUsageSnapshot: discarding superseded observation", "provider", providerName, "profile", name)
		}
		return supersededSnapshot(providerName, name, "durante a consulta")
	}
	if debug {
		slog.Debug("loadUsageSnapshot: after adapter", "provider", providerName, "profile", name, "status", snap.Status, "source", snap.Source, "fetchedAt", snap.FetchedAt, "windows", len(snap.Windows), "account", snap.Account)
	}

	if snap.Status == model.UsageError && strings.EqualFold(strings.TrimSpace(snap.DiagnosticCode), "AUTH_REQUIRED") {
		if scopeOK {
			snap.AccountScope = scope
			snap = persistUsageSnapshot(qEng, scope, snap)
		}
		if debug {
			slog.Debug("loadUsageSnapshot: preserving AUTH_REQUIRED error", "provider", providerName, "profile", name)
		}
		return snap
	}
	// Quarantine applies to the live answer too: an adapter that returns a
	// marker-less observation must not become LIVE or be persisted merely
	// because it arrived outside the cache path.
	if codexLegacyAmbiguousCache(providerName, snap) {
		snap = model.UsageSnapshot{
			ProviderID: providerName,
			ProfileID:  name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
			FetchedAt:  time.Now(),
		}
	}

	// Reject stale snapshots from adapters: a quota file older than the
	// trust window is not evidence of live capacity. Keep processing below so
	// the last-known fallback can preserve context without treating it as live.
	if snap.Status != model.UsageUnknown && snap.Status != model.UsageError && len(snap.Windows) > 0 {
		// An adapter that already labeled its observation ESTIMATED is telling
		// the truth about freshness. Discarding it would turn real evidence into
		// SEM DADOS for any observation just past the trust window.
		if snap.Status == model.UsageEstimated && usageHistoryRenderable(snap) && withinLastKnownWindow(snap.FetchedAt) {
			if snap.Error == "" {
				snap.Error = fmt.Sprintf("observação de %s", quota.FormatFreshness(snap.FetchedAt))
			}
			if scopeOK {
				snap.AccountScope = scope
				snap = persistUsageSnapshot(qEng, scope, snap)
			}
			if debug {
				slog.Debug("loadUsageSnapshot: preserving adapter ESTIMATED", "provider", providerName, "profile", name, "fetchedAt", snap.FetchedAt)
			}
			return snap
		}
		if !qEng.Trustworthy(snap) {
			if debug {
				slog.Debug("loadUsageSnapshot: rejecting stale adapter snapshot", "provider", providerName, "profile", name, "fetchedAt", snap.FetchedAt, "age", time.Since(snap.FetchedAt))
			}
			snap.Status = model.UsageUnknown
			snap.Source = model.SourceNone
			snap.Windows = nil
		} else {
			// Persist only trustworthy data so the scheduler and other
			// consumers read current quota instead of stale cache files.
			if scopeOK {
				snap.AccountScope = scope
				eng := quota.NewEngine(5 * time.Minute)
				snap = persistUsageSnapshot(eng, scope, snap)
			}
			if debug {
				slog.Debug("loadUsageSnapshot: returning trustworthy adapter snapshot", "provider", providerName, "profile", name, "status", snap.Status)
			}
			return snap
		}
	}

	// An adapter can return very old rollout evidence from a 30-day scan.
	// Retain it in session history, never treat it as current quota.
	if !usageHistoryRenderable(snap) && (snap.Status == model.UsageEstimated || snap.Status == model.UsageCached || snap.Status == model.UsageLive) {
		snap = model.UsageSnapshot{
			ProviderID: providerName,
			ProfileID:  name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
			FetchedAt:  time.Now(),
		}
	}

	// A failed refresh must not destroy the last successful observation. Keep
	// official RATE_LIMITED blocks intact so AUTO/PREFER cannot select a
	// backend-blocked account. Other last-known snapshots are shown as
	// ESTIMATED with an explicit diagnostic.
	if hasLastKnown && len(lastKnown.Windows) > 0 {
		lastKnown.ProviderID = providerName
		lastKnown.ProfileID = name
		if lastKnown.Status == model.UsageRateLimited {
			if lastKnown.Error == "" {
				lastKnown.Error = fmt.Sprintf("official rate limit still in effect from %s", quota.FormatFreshness(lastKnown.FetchedAt))
			}
			if scopeOK && !quota.CodexEvidenceExpired(lastKnown, time.Now()) {
				lastKnown = persistUsageSnapshot(qEng, scope, lastKnown)
			}
			if debug {
				slog.Debug("loadUsageSnapshot: preserving RATE_LIMITED lastKnown", "provider", providerName, "profile", name, "lastKnownFetchedAt", lastKnown.FetchedAt)
			}
			return lastKnown
		}
		lastKnown.Status = model.UsageEstimated
		// Keep why the read failed next to the old numbers. A generic message
		// made an expired login, a rate limit and a network error look alike.
		lastKnown.DiagnosticCode = snap.DiagnosticCode
		lastKnown.Error = staleUsageMessage(snap.Error, lastKnown.FetchedAt)
		if scopeOK && !quota.CodexEvidenceExpired(lastKnown, time.Now()) {
			lastKnown = persistUsageSnapshot(qEng, scope, lastKnown)
		}
		if debug {
			slog.Debug("loadUsageSnapshot: returning lastKnown as ESTIMATED", "provider", providerName, "profile", name, "lastKnownFetchedAt", lastKnown.FetchedAt, "lastKnownAccount", lastKnown.Account)
		}
		return lastKnown
	}
	if debug {
		slog.Debug("loadUsageSnapshot: returning final snap", "provider", providerName, "profile", name, "status", snap.Status)
	}
	return snap
}

func staleUsageMessage(cause string, observedAt time.Time) string {
	message := "live usage refresh failed; showing last known observation from " + quota.FormatFreshness(observedAt)
	if cause = strings.TrimSpace(cause); cause != "" {
		message += ": " + cause
	}
	return message
}

// withinLastKnownWindow bounds how old an explicitly ESTIMATED observation may
// be before it stops being useful context at all.
func withinLastKnownWindow(at time.Time) bool {
	if at.IsZero() {
		return false
	}
	age := time.Since(at)
	return age >= -time.Minute && age <= quota.LastKnownTTL
}

func expectedProfileAccount(providerName, profileName string) string {
	if providerName == "agy" {
		if email := resolveAGYAuthenticatedEmail(profileName); email != "" {
			return email
		}
	}
	adapter, ok := Registry().Get(providerName)
	if !ok {
		return ""
	}
	auth, ok := any(adapter).(coreprovider.AuthProvider)
	if !ok {
		return ""
	}
	// Inspect without GetAccountInfo: that method also persists identity and
	// could rewrite a replacement profile before generation revalidation.
	info := auth.InspectAuth(context.Background(), model.Profile{Provider: providerName, Name: profileName})
	if providerName == "codex" && strings.TrimSpace(info.ExternalAccountID) != "" {
		return strings.TrimSpace(info.ExternalAccountID)
	}
	return strings.TrimSpace(info.Email)
}

func usageScope(provider, name, identity string, expected UsageGeneration, hasExpected bool) (model.AccountScope, bool) {
	identity = strings.TrimSpace(identity)
	if identity == "" {
		return model.AccountScope{}, false
	}
	var scope model.AccountScope
	var err error
	if hasExpected {
		err = usagegen.WithLock(func() error {
			if !usagegen.IsCurrentWithin(expected.Scope) {
				return usagegen.ErrSuperseded
			}
			scope, err = usagegen.ScopeWithin(provider, name, identity)
			return err
		})
	} else {
		scope, err = AccountScope(provider, name, identity)
	}
	return scope, err == nil && scope.Verifiable()
}

func snapshotBelongsToProfile(snap model.UsageSnapshot, providerName, profileName, expectedAccount string) bool {
	if snap.ProviderID != "" && snap.ProviderID != providerName {
		return false
	}
	if snap.ProfileID != "" && snap.ProfileID != profileName {
		return false
	}
	// A resolved account may only consume snapshots carrying the exact same
	// identity scope. Legacy files without this metadata remain untrusted and
	// must be refreshed before they can become account-owned usage.
	if scope, ok := currentAccountScope(providerName, profileName); ok {
		// Fresh adapter observations often omit AccountScope. Reject only when
		// a verifiable scope is present and belongs to a different identity.
		if snap.AccountScope.Verifiable() && snap.AccountScope.Key() != scope.Key() {
			// Codex may bump IdentityVersion when migrating email → chatgpt_account_id,
			// but only a persisted historical identity can prove continuity.
			sameDurable := providerName == "codex" &&
				snap.AccountScope.AccountID == scope.AccountID &&
				snap.AccountScope.ProviderID == scope.ProviderID &&
				snap.AccountScope.ProfileID == scope.ProfileID
			if !sameDurable || !persistedScopeContainsIdentity(providerName, profileName, scope.AccountID, snap.Account) {
				return false
			}
		}
	}
	if expectedAccount == "" {
		// Without an authenticated identity, no snapshot can be attributed.
		return false
	}
	if snap.Account == "" {
		// Snapshot omitted account but already passed provider/profile/scope checks.
		return true
	}
	if strings.EqualFold(expectedAccount, snap.Account) {
		return true
	}
	// A current-version snapshot may still carry the previous Codex identity
	// after it was re-associated with the current durable account scope.
	if providerName == "codex" {
		if scope, ok := currentAccountScope(providerName, profileName); ok &&
			snap.AccountScope.Verifiable() &&
			snap.AccountScope.ProviderID == scope.ProviderID &&
			snap.AccountScope.ProfileID == scope.ProfileID &&
			snap.AccountScope.AccountID == scope.AccountID &&
			persistedScopeContainsIdentity(providerName, profileName, scope.AccountID, snap.Account) {
			return true
		}
	}
	return false
}

// GetQuotaDetails returns usage and quota metrics without fabricating 100% data.
func GetQuotaDetails(providerName, name, plan, email string) QuotaDetails {
	// Keep the legacy details panel consistent with the canonical TUI/Web
	// projection: historical and identity-mismatched Codex limits are UNKNOWN.
	snap := GetSanitizedUsageSnapshot(providerName, name, email)

	q := QuotaDetails{
		Provider:    providerName,
		ProfileName: name,
		Account:     email,
		Plan:        plan,
		Status:      string(snap.Status),
		ModelName:   snap.ModelName,
	}

	if q.ModelName == "" {
		switch providerName {
		case "codex":
			q.ModelName = "gpt-5.6-sol"
		case "agy":
			q.ModelName = "Gemini 2.5 Flash / Pro"
		case "claude":
			q.ModelName = "Claude 3.7 Sonnet"
		case "opencode":
			q.ModelName = "OpenCode Provider"
		}
	}

	// Map windows if present
	for _, w := range snap.Windows {
		var pct float64
		if w.RemainingPercent != nil {
			pct = *w.RemainingPercent
		}
		bar := quota.RenderProgressBar(snap.Status, w.RemainingPercent, 10)
		if snap.Status == model.UsageLive || snap.Status == model.UsageCached {
			bar = fmt.Sprintf("%s %2.0f%%", bar, pct)
		}
		lw := LimitWindow{
			PercentLeft: pct,
			ResetTime:   w.ResetDescription,
			ResetsIn:    w.ResetDescription,
			ProgressBar: bar,
			Status:      string(snap.Status),
		}
		switch w.Kind {
		case "5h", "daily":
			q.FiveHour = lw
		case "weekly":
			q.Weekly = lw
		case "claude_5h", "claude_five_hour":
			q.ClaudeFiveH = lw
		case "claude_weekly":
			q.ClaudeWeek = lw
		}
	}

	if len(snap.Windows) == 0 {
		q.FiveHour = LimitWindow{
			ProgressBar: quota.RenderProgressBar(snap.Status, nil, 10),
			Status:      string(snap.Status),
			ResetTime:   "Status: " + string(snap.Status),
		}
		q.Weekly = LimitWindow{
			ProgressBar: quota.RenderProgressBar(snap.Status, nil, 10),
			Status:      string(snap.Status),
			ResetTime:   "Status: " + string(snap.Status),
		}
	}

	return q
}

// GetSanitizedUsageSnapshot returns the exact quota evidence allowed to reach
// public capacity surfaces. It preserves GetUsageSnapshot's non-blocking
// behavior while applying account-identity and freshness guards before the
// snapshot is projected into either QuotaView or resource_channels.
func GetSanitizedUsageSnapshot(providerName, name, email string) model.UsageSnapshot {
	debug := os.Getenv("NEXUS_AGY_DEBUG") == "1" || os.Getenv("NEXUS_DEBUG") == "1"
	if debug {
		slog.Debug("GetSanitizedUsageSnapshot: starting", "provider", providerName, "profile", name, "email", email)
	}

	snap := GetUsageSnapshot(providerName, name)
	if debug {
		slog.Debug("GetSanitizedUsageSnapshot: after GetUsageSnapshot", "provider", providerName, "profile", name, "status", snap.Status, "account", snap.Account, "windows", len(snap.Windows))
	}

	// A cached quota can outlive an account switch. Do not show or score data
	// whose recorded identity differs from the profile's authenticated identity.
	if snapshotAccount := strings.TrimSpace(snap.Account); snapshotAccount != "" && strings.TrimSpace(email) != "" && !strings.EqualFold(snapshotAccount, strings.TrimSpace(email)) {
		mismatch := true
		if providerName == "codex" {
			info := GetAccountInfo(providerName, name)
			if info.ExternalAccountID != "" && strings.EqualFold(snapshotAccount, info.ExternalAccountID) {
				mismatch = false
			}
			if info.Email != "" && strings.EqualFold(snapshotAccount, info.Email) {
				mismatch = false
			}
		}
		if mismatch {
			if debug {
				slog.Debug("GetSanitizedUsageSnapshot: account mismatch detected", "provider", providerName, "profile", name, "snapshotAccount", snapshotAccount, "profileEmail", email)
			}
			snap.Status = model.UsageUnknown
			snap.Source = model.SourceNone
			snap.Windows = nil
			snap.Error = fmt.Sprintf("quota belongs to %s, profile is authenticated as %s", snapshotAccount, strings.TrimSpace(email))
		}
	}

	// Stale local files must not score as fresh CACHED (e.g. August quota.json).
	qEng := quota.NewEngine(quota.DefaultTTL)
	if len(snap.Windows) > 0 && snap.Status != model.UsageUnknown && !qEng.Trustworthy(snap) {
		if debug {
			slog.Debug("GetSanitizedUsageSnapshot: marking stale as ESTIMATED", "provider", providerName, "profile", name, "fetchedAt", snap.FetchedAt, "age", time.Since(snap.FetchedAt))
		}
		if snap.Status == model.UsageCached || snap.Status == model.UsageLive {
			snap.Status = model.UsageEstimated
		}
	}

	// An attributable observation can stay in last-known storage without
	// remaining actionable for routing, the Web API or the TUI.
	if quota.CodexEvidenceExpired(snap, time.Now()) {
		snap.Status = model.UsageUnknown
		snap.Source = model.SourceNone
		snap.Windows = nil
		snap.Error = "historical Codex quota expired; refresh or inspect Codex /status"
	}

	// Apply default model names when the adapter didn't set one.
	if snap.ModelName == "" {
		snap.ModelName = defaultModelName(providerName)
	}

	return snap
}

// codexLegacyAmbiguousCache quarantines rollout snapshots created before
// measured-evidence confidence was recorded. Older decoders inferred window
// duration from slot position as well as treating missing percentages as zero,
// so a nonzero measurement alone cannot make their duration trustworthy.
//
// Current decoders always mark observed windows: HIGH when every window is
// measured, MEDIUM when only some are and LOW when none are. Only an absent or
// explicit UNKNOWN marker is legacy; a partial current observation must keep
// routing on the window it measured. The historical file remains intact and a
// fresh probe can replace it.
func codexLegacyAmbiguousCache(providerName string, snap model.UsageSnapshot) bool {
	return providerName == "codex" && snap.Source == model.SourceObservation &&
		len(snap.Windows) > 0 &&
		(snap.Confidence == "" || snap.Confidence == model.UsageConfidenceUnknown)
}

// GetQuotaView returns the omnibus QuotaView for any consumer (TUI, Web, CLI, Scheduler).
// This is the preferred entry point for quota display and scoring.
func GetQuotaView(providerName, name, plan, email string) quota.QuotaView {
	snap := GetSanitizedUsageSnapshot(providerName, name, email)
	return quota.BuildQuotaView(snap, email, plan)
}

// defaultModelName returns a fallback model name for providers that don't set one.
func defaultModelName(provider string) string {
	if s, ok := spec.Get(provider); ok {
		if len(s.ModelGroups) > 0 && strings.TrimSpace(s.ModelGroups[0].DisplayName) != "" {
			return s.ModelGroups[0].DisplayName
		}
		if strings.TrimSpace(s.DisplayName) != "" {
			return s.DisplayName
		}
	}
	return provider
}

// RefreshUsageBatch executes bounded parallel live quota refreshes using the
// shared SDK UsageCoordinator and returns typed diagnostic outcomes. The
// identity generation is captured when the collection starts.
func RefreshUsageBatch(ctx context.Context, targets []model.Profile, opts sdkproviders.BatchOptions) []sdkproviders.ProbeOutcome {
	return RefreshUsageBatchFrom(ctx, targets, nil, opts)
}

// RefreshUsageBatchFrom is RefreshUsageBatch for callers that captured the
// durable generation when they dispatched the request. Targets missing from
// generations are captured when the collection starts, which is the latest
// safe moment: a profile recreated after that point must not be probed with
// the credentials of the new generation.
func RefreshUsageBatchFrom(ctx context.Context, targets []model.Profile, generations map[string]UsageGeneration, opts sdkproviders.BatchOptions) []sdkproviders.ProbeOutcome {
	if len(targets) == 0 {
		return nil
	}
	if opts.MaxConcurrency <= 0 {
		opts.MaxConcurrency = 4
	}
	if opts.PerProbeTimeout <= 0 {
		opts.PerProbeTimeout = 8 * time.Second
	}
	if opts.GlobalTimeout <= 0 {
		waves := (len(targets) + opts.MaxConcurrency - 1) / opts.MaxConcurrency
		globalTimeout := time.Duration(waves)*opts.PerProbeTimeout + 4*time.Second
		if globalTimeout < 12*time.Second {
			globalTimeout = 12 * time.Second
		}
		if globalTimeout > 30*time.Second {
			globalTimeout = 30 * time.Second
		}
		opts.GlobalTimeout = globalTimeout
	}
	// A profile removed before the collection starts is not eligible: it must
	// neither be probed nor counted in the batch summary. The existence check
	// is the last point before the coordinator fans out.
	eligible := make([]model.Profile, 0, len(targets))
	for _, p := range targets {
		if !Exists(p.Provider, p.Name) {
			continue
		}
		eligible = append(eligible, p)
	}
	if len(eligible) == 0 {
		return nil
	}
	targets = eligible
	// Fill in any target whose dispatch-time generation the caller did not
	// provide, then revalidate immediately before each probe starts. A profile
	// waiting for a wave slot can be removed, recreated, renamed or
	// re-authenticated while queued; the probe must be refused before it
	// queries the credentials of the new generation.
	expected := make(map[string]UsageGeneration, len(targets))
	for _, p := range targets {
		key := p.Provider + ":" + p.Name
		generation, provided := generations[key]
		if !provided {
			generation = CaptureUsageGeneration(p.Provider, p.Name)
		}
		expected[key] = generation
	}
	refuseSuperseded := func(acc sdkproviders.Account, moment string) (model.UsageSnapshot, error) {
		snap := supersededSnapshot(acc.Scope.ProviderID, acc.Scope.ProfileID, moment)
		snap.AccountScope = acc.Scope
		return snap, &sdkproviders.ProbeError{Code: sdkproviders.ProbeUnknownError, Message: snap.Error}
	}
	coord, err := sdkproviders.NewDirectCoordinator(func(probeCtx context.Context, acc sdkproviders.Account) (model.UsageSnapshot, error) {
		// The coordinator may win its semaphore select after a cancellation
		// released a wave slot. Never query credentials with a probe context
		// that is already done: cancellation must stop new probes, not only
		// unblock the in-flight ones.
		if probeCtx != nil {
			if ctxErr := probeCtx.Err(); ctxErr != nil {
				return model.UsageSnapshot{}, ctxErr
			}
		}
		key := acc.Scope.ProviderID + ":" + acc.Scope.ProfileID
		generation, known := expected[key]
		if !known {
			generation = CaptureUsageGeneration(acc.Scope.ProviderID, acc.Scope.ProfileID)
		}
		if generation.Superseded(acc.Scope.ProviderID, acc.Scope.ProfileID) {
			return refuseSuperseded(acc, "antes da consulta")
		}
		snap := refreshUsageSnapshotForGeneration(probeCtx, acc.Scope.ProviderID, acc.Scope.ProfileID, generation)
		code := classifySnapshotProbeCode(snap, probeCtx.Err())
		if code != sdkproviders.ProbeOK {
			if snap.DiagnosticCode == "" {
				snap.DiagnosticCode = string(code)
			}
			return snap, &sdkproviders.ProbeError{Code: code, Message: snap.Error}
		}
		return snap, nil
	})
	if err != nil {
		return nil
	}
	accounts := make([]sdkproviders.Account, 0, len(targets))
	for _, p := range targets {
		key := p.Provider + ":" + p.Name
		scope := p.AccountScope
		if scope.ProviderID == "" {
			scope.ProviderID = p.Provider
		}
		if scope.ProfileID == "" {
			scope.ProfileID = p.Name
		}
		if !scope.Verifiable() && !expected[key].Superseded(p.Provider, p.Name) {
			identity := expectedProfileAccount(p.Provider, p.Name)
			var resolved model.AccountScope
			scopeErr := usagegen.WithLock(func() error {
				// Identity inspection can outlive the dispatched profile.
				// Revalidate under the lifecycle lock before mutating metadata.
				if !usagegen.IsCurrentWithin(expected[key].Scope) {
					return usagegen.ErrSuperseded
				}
				var err error
				resolved, err = usagegen.ScopeWithin(p.Provider, p.Name, identity)
				return err
			})
			if scopeErr == nil && resolved.Verifiable() {
				scope = resolved
			}
		}
		ownerID := strings.TrimSpace(scope.AccountID)
		if ownerID == "" {
			ownerID = scope.ProviderID + ":" + scope.ProfileID
		}
		accounts = append(accounts, sdkproviders.Account{
			OwnerID: ownerID,
			Scope:   scope,
		})
	}
	return coord.RefreshBatch(ctx, accounts, opts)
}

// supersededSnapshot is the honest UNKNOWN returned when the generation
// captured for a read no longer owns the profile root. The observation belongs
// to credentials that are gone: it must never be persisted or served.
func supersededSnapshot(providerName, name, moment string) model.UsageSnapshot {
	return model.UsageSnapshot{
		ProviderID:     providerName,
		ProfileID:      name,
		Status:         model.UsageUnknown,
		Source:         model.SourceNone,
		FetchedAt:      time.Now(),
		Error:          "observação descartada: a identidade do perfil mudou " + moment,
		DiagnosticCode: string(sdkproviders.ProbeUnknownError),
	}
}

func classifySnapshotProbeCode(snap model.UsageSnapshot, ctxErr error) sdkproviders.ProbeCode {
	if ctxErr == context.DeadlineExceeded {
		return sdkproviders.ProbeTimeout
	}
	// A cause already identified by the adapter wins over reading the message.
	switch code := sdkproviders.ProbeCode(strings.ToUpper(strings.TrimSpace(snap.DiagnosticCode))); code {
	case "AUTH_REQUIRED":
		return sdkproviders.ProbeAuthExpired
	case "RENEWAL_FAILED":
		return sdkproviders.ProbeUnknownError
	case sdkproviders.ProbeAuthExpired, sdkproviders.ProbeTimeout, sdkproviders.ProbeProfileLocked,
		sdkproviders.ProbeRateLimited, sdkproviders.ProbeParseFailed, sdkproviders.ProbeBinaryMissing,
		sdkproviders.ProbeUnsupported, sdkproviders.ProbeNetworkError, sdkproviders.ProbeUnknownError:
		return code
	}
	switch snap.Status {
	case model.UsageLive, model.UsageCached:
		return sdkproviders.ProbeOK
	case model.UsageRateLimited:
		return sdkproviders.ProbeRateLimited
	case model.UsageUnsupported:
		return sdkproviders.ProbeUnsupported
	}
	lower := strings.ToLower(snap.Error)
	switch {
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline"):
		return sdkproviders.ProbeTimeout
	case strings.Contains(lower, "lock") || strings.Contains(lower, "ocupado") || strings.Contains(lower, "tui"):
		return sdkproviders.ProbeProfileLocked
	case strings.Contains(lower, "auth") || strings.Contains(lower, "login") || strings.Contains(lower, "token") || strings.Contains(lower, "mismatch"):
		return sdkproviders.ProbeAuthExpired
	case strings.Contains(lower, "not found") || strings.Contains(lower, "não encontrado") || strings.Contains(lower, "binary"):
		return sdkproviders.ProbeBinaryMissing
	case strings.Contains(lower, "parse") || strings.Contains(lower, "json"):
		return sdkproviders.ProbeParseFailed
	case strings.Contains(lower, "network") || strings.Contains(lower, "connection") || strings.Contains(lower, "http"):
		return sdkproviders.ProbeNetworkError
	case snap.Status == model.UsageError || snap.Status == model.UsageUnknown:
		if snap.Error != "" {
			return sdkproviders.ProbeUnknownError
		}
	}
	return sdkproviders.ProbeOK
}

// RenderBar generates a clean progress bar.
func RenderBar(percent float64, width int) string {
	p := percent
	return quota.RenderProgressBar(model.UsageLive, &p, width)
}

func RenderShortBar(percent float64) string {
	p := percent
	return quota.RenderShortStatus(model.UsageLive, &p, 10)
}

var emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)

// resolveAGYAuthenticatedEmail reads the actual Google account email for an
// AGY profile from google_accounts.json or jetski_state.pbtxt.
// Returns "" when no authoritative email can be determined.
func resolveAGYAuthenticatedEmail(profileName string) string {
	root, err := config.ProfileRoot("agy", profileName)
	if err != nil {
		return ""
	}
	home := filepath.Join(root, "home")

	// 1. google_accounts.json in profile home.
	accountsFile := filepath.Join(home, ".gemini", "google_accounts.json")
	if email := readActiveEmailFromAccountsFile(accountsFile); email != "" {
		return email
	}

	// 2. jetski_state.pbtxt in profile home.
	jetskiFile := filepath.Join(home, ".gemini", "antigravity-cli", "jetski_state.pbtxt")
	if email := readEmailFromJetski(jetskiFile); email != "" {
		return email
	}

	return ""
}

func readActiveEmailFromAccountsFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var acc struct {
		Active string `json:"active"`
	}
	if json.Unmarshal(data, &acc) == nil {
		return acc.Active
	}
	return ""
}

func readEmailFromJetski(path string) string {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return ""
	}
	if matches := emailRegex.FindAllString(string(data), -1); len(matches) > 0 {
		return matches[0]
	}
	return ""
}
