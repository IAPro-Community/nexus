package quota

import (
	"strings"
	"time"

	sdkquota "github.com/IAPro-Community/IAPro-SDK/quota"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// EligibilityReason is a stable machine-readable gate outcome.
type EligibilityReason string

const (
	ReasonOK               EligibilityReason = "OK"
	ReasonUnknownQuota     EligibilityReason = "UNKNOWN_QUOTA"
	ReasonStaleQuota       EligibilityReason = EligibilityReason(sdkquota.ReasonStaleQuota)
	ReasonUnsupportedQuota EligibilityReason = "UNSUPPORTED_QUOTA"
	ReasonExhausted        EligibilityReason = "EXHAUSTED"
	ReasonRateLimited      EligibilityReason = "RATE_LIMITED"
	ReasonAuthRequired     EligibilityReason = "AUTH_REQUIRED"
	ReasonUnavailable      EligibilityReason = "UNAVAILABLE"
	ReasonCooldown         EligibilityReason = "COOLDOWN"
	ReasonNotAuthenticated EligibilityReason = "NOT_AUTHENTICATED"
)

// Eligibility is the single routing gate shared by CLI scheduler, Mission
// RecommendResources, runtime routing and manual validation.
type Eligibility struct {
	Eligible         bool              `json:"eligible"`
	Reason           EligibilityReason `json:"reason"`
	Confidence       string            `json:"confidence"`
	CapacityEvidence string            `json:"capacity_evidence"` // MEASURED | OPAQUE | UNKNOWN
	Message          string            `json:"message,omitempty"`
}

// EligibilityInput carries the facts needed to evaluate a provider account.
type EligibilityInput struct {
	View              QuotaView
	Authenticated     bool
	Health            string
	NetworkError      bool
	InCooldown        bool
	ExplicitSelection bool
}

// EvaluateEligibility applies hard gates in a single canonical order.
func EvaluateEligibility(in EligibilityInput) Eligibility {
	// The shared SDK gate owns authentication, provider health, cooldown and
	// quota eligibility. Probe its operational gates first with a neutral quota
	// view so Nexus can preserve its established precedence: a stale quota must
	// not hide a current auth/network/provider failure.
	preflight := evaluateSharedEligibility(in, sdkquota.QuotaView{
		Status:    string(model.UsageLive),
		Available: true,
	})
	switch preflight.Reason {
	case sdkquota.ReasonNotAuthenticated, sdkquota.ReasonNetworkError,
		sdkquota.ReasonAuthRequired, sdkquota.ReasonRateLimited,
		sdkquota.ReasonUnavailable, sdkquota.ReasonCooldown:
		return adaptSharedEligibility(in, preflight)
	}

	if strings.EqualFold(strings.TrimSpace(in.View.DiagnosticCode), "AUTH_REQUIRED") {
		return Eligibility{
			Reason:           ReasonAuthRequired,
			Confidence:       "LIVE",
			CapacityEvidence: capacityEvidenceOf(in.View.Status),
			Message:          "Sessão expirada — faça login novamente",
		}
	}

	// A LIVE/CACHED label alone is not attributable quota evidence.
	if !in.ExplicitSelection &&
		(strings.EqualFold(in.View.Status, string(model.UsageLive)) || strings.EqualFold(in.View.Status, string(model.UsageCached))) &&
		(strings.TrimSpace(in.View.Source) == "" || strings.EqualFold(in.View.Source, string(model.SourceNone)) || in.View.FetchedAt.IsZero()) {
		return Eligibility{Reason: ReasonUnknownQuota, Confidence: "UNKNOWN", CapacityEvidence: "UNKNOWN", Message: "Quota sem fonte ou instante verificável"}
	}

	// Display history may outlive its routing validity by weeks. Only recent,
	// attributable observations can drive automatic capacity decisions. A
	// stale RATE_LIMITED signal must likewise not block an account forever.
	// Existing synthetic/legacy views without FetchedAt remain handled by
	// their status gates below, without inventing a new timestamp.
	if !in.View.FetchedAt.IsZero() && !strings.EqualFold(in.View.Status, string(model.UsageUnsupported)) {
		age := time.Since(in.View.FetchedAt)
		if age < -time.Minute || age > DefaultTTL {
			// Whoever picks the account by hand may use it with an old reading,
			// unless that reading proves a limit that has not been renewed yet.
			if in.ExplicitSelection && !exhaustionStillHolds(in.View, time.Now()) {
				return Eligibility{
					Eligible:         true,
					Reason:           ReasonUnknownQuota,
					Confidence:       "UNKNOWN",
					CapacityEvidence: "UNKNOWN",
					Message:          "Quota desatualizada; conta usada por escolha manual",
				}
			}
			if in.ExplicitSelection {
				return Eligibility{
					Reason:           ReasonExhausted,
					Confidence:       "UNKNOWN",
					CapacityEvidence: "MEASURED",
					Message:          "Limite esgotado até a próxima renovação",
				}
			}
			return Eligibility{
				Reason:           ReasonUnknownQuota,
				Confidence:       "UNKNOWN",
				CapacityEvidence: "UNKNOWN",
				Message:          "Quota desatualizada; atualize antes de selecionar automaticamente",
			}
		}
	}

	// Codex windows constrain the same pool. A duration-unknown window with a
	// measured percentage cannot establish that the pool has capacity: the SDK
	// skips unknown windows while calculating its best remaining percentage.
	// A window with no measurement at all is already UNKNOWN and contributes no
	// capacity, so it must not veto a measured window from the same observation.
	if strings.EqualFold(in.View.Provider, "codex") {
		for _, group := range in.View.ModelGroups {
			for _, window := range group.Windows {
				if window.Kind == "unknown" && !strings.EqualFold(window.Status, string(model.UsageUnknown)) {
					return Eligibility{Reason: ReasonUnknownQuota, Confidence: "UNKNOWN", CapacityEvidence: "UNKNOWN", Message: "Quota incompleta; atualize antes de selecionar automaticamente"}
				}
			}
		}
	}

	view := sdkView(in.View)
	if strings.EqualFold(in.View.Status, string(model.UsageUnsupported)) {
		// UNSUPPORTED is opaque evidence, not exhaustion. Normalize the view so
		// the SDK returns its dedicated unsupported reason; its gate then permits
		// only explicit selection and never treats the missing quota as measured.
		view.Available = true
		view.AvailReasons.ExhaustedWindows = nil
		view.AvailReasons.UnknownQuota = false
		view.AvailReasons.AllOK = false
	}
	return adaptSharedEligibility(in, sdkquota.EvaluateEligibility(sdkquota.EligibilityInput{
		View:              view,
		Authenticated:     in.Authenticated,
		Health:            in.Health,
		NetworkError:      in.NetworkError,
		InCooldown:        in.InCooldown,
		ExplicitSelection: in.ExplicitSelection,
		Require5hWindows:  strings.EqualFold(in.View.Provider, "agy"),
	}))
}

// exhaustionStillHolds reports a used-up window that renews only later. The
// account is usable when another model group still has capacity.
func exhaustionStillHolds(view QuotaView, now time.Time) bool {
	if view.Available {
		return false
	}
	for _, group := range view.ModelGroups {
		for _, window := range group.Windows {
			if window.Kind != "unknown" && window.Remaining <= 0 && window.ResetTime != nil && window.ResetTime.After(now) &&
				!strings.EqualFold(window.Status, string(model.UsageUnknown)) {
				return true
			}
		}
	}
	return false
}

func evaluateSharedEligibility(in EligibilityInput, view sdkquota.QuotaView) sdkquota.Eligibility {
	return sdkquota.EvaluateEligibility(sdkquota.EligibilityInput{
		View:              view,
		Authenticated:     in.Authenticated,
		Health:            in.Health,
		NetworkError:      in.NetworkError,
		InCooldown:        in.InCooldown,
		ExplicitSelection: in.ExplicitSelection,
	})
}

func adaptSharedEligibility(in EligibilityInput, shared sdkquota.Eligibility) Eligibility {
	// Map SDK's ReasonStaleQuota to Nexus's ReasonUnknownQuota to preserve
	// existing Nexus routing/scheduler gate expectations.
	reason := EligibilityReason(shared.Reason)
	if shared.Reason == sdkquota.ReasonStaleQuota {
		reason = ReasonUnknownQuota
	}
	return Eligibility{
		Eligible:         shared.Eligible,
		Reason:           reason,
		Confidence:       shared.Confidence,
		CapacityEvidence: capacityEvidenceOf(in.View.Status),
		Message:          shared.Message,
	}
}

func capacityEvidenceOf(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case string(model.UsageLive), string(model.UsageCached), string(model.UsageRateLimited):
		return "MEASURED"
	case string(model.UsageUnsupported):
		return "OPAQUE"
	default:
		return "UNKNOWN"
	}
}
