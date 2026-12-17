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
	} else {
		// Legacy accounts without a QuotaView remain routable when Available;
		// do not invent UNKNOWN (that would hard-block AUTO allocation).
		if acc.Available {
			view.Status = string(model.UsageCached)
		}
	}
	// Account-level availability/reasons are authoritative for routing. QuotaView
	// fixtures often omit ComputeAvailability(), leaving Available=false.
	view.Available = acc.Available
	if acc.AvailReasons != nil {
		view.AvailReasons = *acc.AvailReasons
	}
	if strings.TrimSpace(view.Status) == "" && acc.Available {
		view.Status = string(model.UsageCached)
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
	inCooldown := acc.CooldownUntil != nil && time.Now().Before(*acc.CooldownUntil)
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
