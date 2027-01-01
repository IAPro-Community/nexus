package quota

import (
	"strings"
	"time"

	sdkspec "github.com/IAPro-Community/IAPro-SDK/providers/spec"
	sdkquota "github.com/IAPro-Community/IAPro-SDK/quota"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// QuotaProjection and GroupTier re-export canonical SDK types so CLI, TUI,
// Web, and Scheduler consume one shared quota truth contract.
type QuotaProjection = sdkquota.QuotaProjection
type GroupTier = sdkspec.GroupTier

const (
	GroupTierPrimary   = sdkspec.GroupTierPrimary
	GroupTierAuxiliary = sdkspec.GroupTierAuxiliary

	TruthConfirmed       = sdkquota.TruthConfirmed
	TruthStale           = sdkquota.TruthStale
	TruthUnknown         = sdkquota.TruthUnknown
	TruthUnsupported     = sdkquota.TruthUnsupported
	TruthRateLimited     = sdkquota.TruthRateLimited
	TruthExhausted       = sdkquota.TruthExhausted
	TruthUnauthenticated = sdkquota.TruthUnauthenticated
)

// QuotaView is the omnibus view model for quota display and scoring.
// Consumed by TUI, Web API, CLI, and Scheduler.
type QuotaView struct {
	Provider          string       `json:"provider"`
	Profile           string       `json:"profile"`
	Account           string       `json:"account"`
	Plan              string       `json:"plan"`
	Status            string       `json:"status"`
	Source            string       `json:"source"`
	DiagnosticCode    string       `json:"diagnostic_code,omitempty"`
	DiagnosticMessage string       `json:"diagnostic_message,omitempty"`
	ModelGroups       []ModelGroup `json:"model_groups"`
	FetchedAt         time.Time    `json:"fetched_at"`
	Available         bool         `json:"available"`
	AvailReasons      AvailReasons `json:"avail_reasons"`
}

// AvailReasons holds structured reasons for availability status.
type AvailReasons = sdkquota.AvailReasons

// ModelGroup clusters usage windows by model family.
// A provider like AGY exposes two groups (Gemini, Claude/GPT).
// Simpler providers have a single unnamed group.
type ModelGroup = sdkquota.ModelGroup

// Window is a display-ready usage window within a model group.
type Window = sdkquota.Window

// Bottleneck returns the minimum remaining percentage across ALL windows and groups.
// The second return value identifies the bottleneck window kind.
// This is the tightest window for warnings ("Gemini 5h 0%"), not the account score.
// Prefer BestGroupRemaining for scheduling / quota_remaining.
func (qv *QuotaView) Bottleneck() (float64, string) {
	shared := sdkView(*qv)
	return shared.Bottleneck()
}

// GroupRemaining returns the capacity of one model group: min of its known
// windows (5h and weekly stack in the same pool). ok is false when the group
// has no scorable windows. Windows whose reset time is already past are ignored
// (the quota window has rolled over; stale used% must not look like exhaustion).
// BestGroupRemaining returns the best usable pool capacity: max of each
// group's GroupRemaining. Independent families (AGY Gemini vs Claude) do not
// cancel each other; a single-pool provider (Codex) collapses to min(5h, weekly).
func (qv *QuotaView) BestGroupRemaining() (remaining float64, ok bool) {
	shared := sdkView(*qv)
	return shared.BestGroupRemaining()
}

// UsableGroupCount returns how many model groups still have capacity (> 0).
func (qv *QuotaView) UsableGroupCount() int {
	shared := sdkView(*qv)
	return shared.UsableGroupCount()
}

// TotalGroupRemaining sums each group's GroupRemaining (zeros included when
// the group has scorable windows). Used with UsableGroupCount for scheduling.
func (qv *QuotaView) TotalGroupRemaining() (total float64, groups int) {
	shared := sdkView(*qv)
	return shared.TotalGroupRemaining()
}

// EffectiveCapacityScore encodes tier-first availability for scheduling:
// primary quotas always outrank auxiliary-only quotas.
func (qv *QuotaView) EffectiveCapacityScore() (score float64, ok bool) {
	shared := sdkView(*qv)
	return shared.EffectiveCapacityScore()
}

// EffectiveCapacityRatio normalizes the internal multi-pool ranking signal
// to 0-1. It is not literal remaining quota and must not back public
// quota_remaining fields; use BestGroupRemaining for that contract.
func (qv *QuotaView) EffectiveCapacityRatio() (ratio float64, ok bool) {
	shared := sdkView(*qv)
	return shared.EffectiveCapacityRatio()
}

// PrimaryGroupRemaining returns the minimum remaining percentage across primary groups.
func (qv *QuotaView) PrimaryGroupRemaining() (float64, bool) {
	shared := sdkView(*qv)
	return shared.PrimaryGroupRemaining()
}

// AuxiliaryGroupRemaining returns the best remaining percentage across auxiliary groups.
func (qv *QuotaView) AuxiliaryGroupRemaining() (float64, bool) {
	shared := sdkView(*qv)
	return shared.AuxiliaryGroupRemaining()
}

// NeedsResetReprobe returns true when any tracked window has passed its reset time.
func (qv *QuotaView) NeedsResetReprobe() bool {
	shared := sdkView(*qv)
	return shared.NeedsResetReprobeAt(time.Now())
}

// ProjectionAt computes the canonical tier-aware QuotaProjection shared across CLI, TUI, and Web.
func (qv *QuotaView) ProjectionAt(now time.Time, ttl time.Duration, authenticated bool, health string) QuotaProjection {
	shared := sdkView(*qv)
	return shared.ProjectionAt(now, ttl, authenticated, health)
}

// CompactGroupSummary lists each group's capacity for compact UIs
// ("Gemini 0% · Claude 100%" or "5h 70% · weekly 95%" for a single pool).
// Formatting, label rules and invalid-measurement filtering are the shared
// SDK implementation.
func (qv *QuotaView) CompactGroupSummary() string {
	if qv == nil {
		return ""
	}
	shared := displayView(*qv)
	return shared.CompactGroupSummary()
}

// AllWindows returns a flat list of all windows across all groups.
// Used by scheduler for multi-window bottleneck scoring.
func (qv *QuotaView) AllWindows() []Window {
	shared := displayView(*qv)
	return shared.AllWindows()
}

// HasMultipleGroups returns true when the provider exposes separate model families.
func (qv *QuotaView) HasMultipleGroups() bool {
	shared := sdkView(*qv)
	return shared.HasMultipleGroups()
}

// IsAvailable returns true if at least one model group can accept work RIGHT NOW.
// A caller selecting a specific model must still verify that model's group.
// An agent is unavailable when every known quota pool is exhausted or when
// rate-limited. This matters for providers such as AGY, which exposes separate
// Gemini and Claude/GPT capacity pools.
// UNKNOWN quota is a hard gate for automatic allocation / Mission routing —
// missing evidence is never treated as capacity.
func (qv *QuotaView) IsAvailable() bool {
	shared := sdkView(*qv)
	return shared.IsAvailable()
}

// AvailabilityLabel returns a human-readable availability status.
func (qv *QuotaView) AvailabilityLabel() string {
	shared := sdkView(*qv)
	return shared.AvailabilityLabel()
}

// AvailabilityLabelKey maps the SDK availability label to its catalog key so
// every surface (TUI, CLI, launch warnings) renders it in the UI language. The
// SDK is an external module and its labels are fixed strings; matching them
// here keeps the vocabulary single-sourced.
func (qv *QuotaView) AvailabilityLabelKey() string {
	switch qv.AvailabilityLabel() {
	case "SEM DADOS":
		return "quota.availability.noData"
	case "DISPONIVEL":
		return "quota.availability.available"
	case "RATE LIMITED":
		return "quota.availability.rateLimited"
	case "QUOTA ESGOTADA":
		return "quota.availability.exhausted"
	case "SEM AUTENTICACAO":
		return "quota.availability.noAuth"
	default:
		return "quota.availability.unavailable"
	}
}

// ComputeAvailability analyzes all windows and sets Available + AvailReasons.
func (qv *QuotaView) ComputeAvailability() {
	qv.computeAvailabilityAt(time.Now())
}

func (qv *QuotaView) computeAvailabilityAt(now time.Time) {
	applySDKAvailability(qv, now)
	qv.applyAuthRequiredDiagnostic()
}

// applyAuthRequiredDiagnostic is host policy: an expired session is not
// capacity, even when the SDK view only sees a generic status.
func (qv *QuotaView) applyAuthRequiredDiagnostic() {
	if strings.EqualFold(strings.TrimSpace(qv.DiagnosticCode), "AUTH_REQUIRED") {
		qv.Available = false
		qv.AvailReasons.AuthRequired = true
		qv.AvailReasons.UnknownQuota = false
	}
}

// RenderBar renders a progress bar for a given remaining percentage.
func RenderBar(remaining float64, status string, width int) string {
	return sdkquota.RenderBar(remaining, status, width)
}

// RenderBarWithPercent renders a progress bar with a percentage label.
func RenderBarWithPercent(remaining float64, status string, width int) string {
	return sdkquota.RenderBarWithPercent(remaining, status, width)
}

// WindowLabel returns the display label for a window kind.
func WindowLabel(kind string) string { return sdkquota.WindowLabel(kind) }

// GroupDisplayName returns the display name for a model group.
func GroupDisplayName(groupKey string) string { return sdkquota.GroupDisplayName(groupKey) }

// SortModelGroups orders model groups for consistent display.
func SortModelGroups(groups []ModelGroup) { sdkquota.SortModelGroups(groups) }

// GroupKeys returns a sorted slice of unique group keys from windows.
func GroupKeys(windows []model.UsageWindow) []string { return sdkquota.GroupKeys(windows) }

// SchedulingPointsAt ranks the account inside the first model tier that still
// has capacity: remaining percentage scaled up to 2x when the limiting window
// resets soon. Compare points only between accounts that report the same tier.
func (qv *QuotaView) SchedulingPointsAt(now time.Time) (points float64, tier GroupTier, ok bool) {
	shared := sdkView(*qv)
	return shared.SchedulingPointsAt(now)
}

// ReplenishUrgencyForTierAt returns 0..1 for how soon the limiting window of
// the best group in a tier resets. Zero means unknown or far away.
func (qv *QuotaView) ReplenishUrgencyForTierAt(tier GroupTier, now time.Time) float64 {
	shared := sdkView(*qv)
	return shared.ReplenishUrgencyForTierAt(tier, now)
}
