package nexus

import (
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func accountEligibilityInput(acc ProviderAccount, explicit bool) quota.EligibilityInput {
	view := quota.QuotaView{}
	if acc.QuotaView != nil {
		view = *acc.QuotaView
	}
	// Account-level availability/reasons are authoritative for routing. QuotaView
	// fixtures often omit ComputeAvailability(), leaving Available=false.
	view.Available = acc.Available
	if acc.AvailReasons != nil {
		view.AvailReasons = *acc.AvailReasons
	}
	inCooldown := acc.CooldownUntil != nil && time.Now().Before(*acc.CooldownUntil)
	// A profile reserved for quota monitoring is a read-only quota source: it
	// can never become an execution target. The reservation is a hard gate
	// independent of availability and of the quota evidence, so it is decided
	// before the explicit-selection relaxation below — otherwise an opaque
	// quota view would flip Available back on and resurrect the account.
	// Discovery is the single place that reads the persisted policy (fail
	// closed) and projects it here; read-only quota queries never use this
	// bridge, so monitoring keeps working.
	if acc.MonitoringOnly {
		// Availability and the explicit-relaxation branch are irrelevant: the
		// account is barred from executing regardless of its quota evidence.
		view.Available = false
		view.AvailReasons.AllOK = false
		return quota.EligibilityInput{
			View:          view,
			Authenticated: acc.Authenticated,
			Health:        acc.Health,
			NetworkError:  acc.NetworkError,
			InCooldown:    inCooldown,
		}
	}
	// Explicit selection is the user choosing a concrete provider/profile.
	// When the account's quota view reports opaque evidence (UNKNOWN with
	// only placeholder windows, or UNSUPPORTED), the quota gate must not
	// present it as "UNKNOWN quota" blocked: the shared gate's explicit
	// branch allows opaque quota (UNSUPPORTED), and the view's
	// Available=false there is quota-derived, not an account-level block.
	// Auth, health, cooldown, rate-limit and capability gates remain hard,
	// and measured evidence (real windows, exhaustion) keeps its meaning.
	// An EMPTY status is different: there is no quota evidence at all, so
	// account-level availability stays authoritative (Available=false blocks
	// even an explicit allocation).
	if explicit && !hasMeasuredQuotaWindows(view) && !view.AvailReasons.RateLimited && !view.AvailReasons.AuthRequired && len(view.AvailReasons.ExhaustedWindows) == 0 &&
		(strings.EqualFold(view.Status, string(model.UsageUnknown)) || strings.EqualFold(view.Status, string(model.UsageUnsupported))) {
		view.Status = string(model.UsageUnsupported)
		view.Available = true
	}
	if acc.RateLimited {
		view.AvailReasons.RateLimited = true
		if strings.TrimSpace(view.Status) == "" || strings.EqualFold(view.Status, string(model.UsageCached)) || strings.EqualFold(view.Status, string(model.UsageLive)) {
			view.Status = string(model.UsageRateLimited)
		}
	}
	return quota.EligibilityInput{
		View:              view,
		Authenticated:     acc.Authenticated,
		Health:            acc.Health,
		NetworkError:      acc.NetworkError,
		InCooldown:        inCooldown,
		ExplicitSelection: explicit,
	}
}

// monitoringReservationMessage is the single explanation for a profile whose
// persisted policy reserves it for quota monitoring. It must never be phrased
// as a quota/capacity problem: the account may have full measured capacity and
// still be barred from executing work.
const monitoringReservationMessage = "Perfil reservado para monitoramento de cota; não executável"

// accountEligibility is the canonical eligibility projection of a discovered
// account: the shared gate plus the reservation policy. Reserved profiles stay
// visible for quota reads but are never eligible, independent of availability
// and of the quota evidence.
func accountEligibility(acc ProviderAccount, explicit bool) quota.Eligibility {
	elig := quota.EvaluateEligibility(accountEligibilityInput(acc, explicit))
	if acc.MonitoringOnly {
		elig.Eligible = false
		elig.Reason = quota.ReasonUnavailable
		elig.Message = monitoringReservationMessage
	}
	return elig
}

// hasMeasuredQuotaWindows reports whether the quota view carries at least one
// real (non-"unknown") usage window. Providers without quota (e.g. OpenCode)
// synthesize a single UNKNOWN window to display "SEM DADOS": that is not
// evidence of capacity, but it also is not evidence of exhaustion, so an
// explicit user selection may proceed on the opaque-quota branch.
func hasMeasuredQuotaWindows(view quota.QuotaView) bool {
	for _, group := range view.ModelGroups {
		for _, window := range group.Windows {
			if !strings.EqualFold(strings.TrimSpace(window.Kind), "unknown") {
				return true
			}
		}
	}
	return false
}
