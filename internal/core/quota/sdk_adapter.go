package quota

import (
	"slices"
	"strings"
	"time"

	sdkquota "github.com/IAPro-Community/IAPro-SDK/quota"
)

// sdkView adapts the public Nexus projection to the SDK's shared quota rules.
// AccountScope is intentionally omitted: the Nexus view is serialized by
// product APIs and must not acquire new identity fields through this adapter.
func sdkView(view QuotaView) sdkquota.QuotaView {
	result := sdkquota.QuotaView{
		Provider:          view.Provider,
		Profile:           view.Profile,
		Account:           view.Account,
		Plan:              view.Plan,
		Status:            view.Status,
		Source:            view.Source,
		DiagnosticCode:    view.DiagnosticCode,
		DiagnosticMessage: view.DiagnosticMessage,
		FetchedAt:         view.FetchedAt,
		Available:         view.Available,
		AvailReasons: sdkquota.AvailReasons{
			ExhaustedWindows: append([]string(nil), view.AvailReasons.ExhaustedWindows...),
			RateLimited:      view.AvailReasons.RateLimited,
			UnknownQuota:     view.AvailReasons.UnknownQuota,
			AuthRequired:     view.AvailReasons.AuthRequired,
			AllOK:            view.AvailReasons.AllOK,
		},
		ModelGroups: capacityGroups(view),
	}
	return result
}

// displayView keeps the groups as the provider reported them, for text that
// lists each window once.
func displayView(view QuotaView) sdkquota.QuotaView {
	shared := sdkView(view)
	shared.ModelGroups = view.ModelGroups
	return shared
}

// accountWideWindows returns the windows that limit every model of a Claude
// account. Claude reports them without a group, next to the extra Opus and
// Sonnet limits. Other providers' groups are independent pools.
func accountWideWindows(view QuotaView) []Window {
	if len(view.ModelGroups) < 2 || !strings.EqualFold(strings.TrimSpace(view.Provider), "claude") {
		return nil
	}
	for _, group := range view.ModelGroups {
		if group.Key == "" {
			return group.Windows
		}
	}
	return nil
}

// capacityGroups applies the account-wide windows to each model group, so that
// an exhausted 5h window is not hidden by an almost unused Sonnet limit.
func capacityGroups(view QuotaView) []ModelGroup {
	shared := accountWideWindows(view)
	if len(shared) == 0 {
		return view.ModelGroups
	}
	groups := make([]ModelGroup, len(view.ModelGroups))
	for i, group := range view.ModelGroups {
		if group.Key != "" {
			group.Windows = append(append([]Window(nil), group.Windows...), shared...)
		}
		groups[i] = group
	}
	return groups
}

func applySDKAvailability(view *QuotaView, now time.Time) {
	shared := sdkView(*view)
	shared.ComputeAvailabilityAt(now)
	exhausted := append([]string(nil), shared.AvailReasons.ExhaustedWindows...)
	if len(accountWideWindows(*view)) > 0 {
		// The same account window was counted once per model group.
		slices.Sort(exhausted)
		exhausted = slices.Compact(exhausted)
	}
	view.Available = shared.Available
	view.AvailReasons = AvailReasons{
		ExhaustedWindows: exhausted,
		RateLimited:      shared.AvailReasons.RateLimited,
		UnknownQuota:     shared.AvailReasons.UnknownQuota,
		AuthRequired:     shared.AvailReasons.AuthRequired,
		AllOK:            shared.AvailReasons.AllOK,
	}
}

// RoutingView projects observed quota without synthesizing a new snapshot.
func RoutingView(view QuotaView) sdkquota.QuotaView { return sdkView(view) }
