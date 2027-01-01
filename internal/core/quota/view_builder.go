package quota

import (
	"math"
	"time"

	sdkquota "github.com/IAPro-Community/IAPro-SDK/quota"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// BuildQuotaView transforms a UsageSnapshot into a QuotaView.
// Group detection, display labels, tiers, bars and availability are the shared
// SDK projection; the host only keeps its own evidence-expiry policy and the
// public API shape of the Nexus view.
func BuildQuotaView(snap model.UsageSnapshot, account, plan string) QuotaView {
	// The 30-day last-known store is historical context, never 30-day capacity.
	// Both the TUI and all schedulers consume this same canonical projection.
	if CodexEvidenceExpired(snap, time.Now()) {
		snap.Status = model.UsageUnknown
		snap.Source = model.SourceNone
		snap.Windows = nil
	}
	return quotaViewFromSDK(sdkquota.BuildQuotaView(snap, account, plan), snap.Windows)
}

// BuildQuotaViewFromDetails constructs a QuotaView from legacy quota details.
// The projection itself is the shared SDK builder.
func BuildQuotaViewFromDetails(provider, profile, account, plan, status, modelName string, windows []model.UsageWindow) QuotaView {
	shared := sdkquota.BuildQuotaViewFromDetails(provider, profile, account, plan, status, modelName, windows)
	return quotaViewFromSDK(shared, windows)
}

// quotaViewFromSDK projects the shared SDK view into the Nexus public shape.
// The identity/expiry fields of the SDK view are intentionally not exposed:
// the product API contract keeps them out of the quota payload.
func quotaViewFromSDK(shared sdkquota.QuotaView, sourceWindows []model.UsageWindow) QuotaView {
	view := QuotaView{
		Provider:          shared.Provider,
		Profile:           shared.Profile,
		Account:           shared.Account,
		Plan:              shared.Plan,
		Status:            shared.Status,
		Source:            shared.Source,
		DiagnosticCode:    shared.DiagnosticCode,
		DiagnosticMessage: shared.DiagnosticMessage,
		ModelGroups:       shared.ModelGroups,
		FetchedAt:         shared.FetchedAt,
		Available:         shared.Available,
		AvailReasons:      shared.AvailReasons,
	}
	// The SDK preserves RATE_LIMITED when a percentage is absent, but its
	// preformatted bar still treats that absence as zero. Match each projected
	// window to the source in its group; a real measured zero remains a bar.
	for gi := range view.ModelGroups {
		group := &view.ModelGroups[gi]
		if len(sourceWindows) == 0 {
			for wi := range group.Windows {
				window := &group.Windows[wi]
				window.Bar = sdkquota.RenderProgressBar(model.UsageStatus(window.Status), nil, 10)
			}
			continue
		}
		index := 0
		for _, source := range sourceWindows {
			if source.Group != group.Key {
				continue
			}
			if index >= len(group.Windows) {
				break
			}
			window := &group.Windows[index]
			index++
			value := source.RemainingPercent
			if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 || *value > 100 {
				window.Bar = sdkquota.RenderProgressBar(model.UsageStatus(window.Status), nil, 10)
			}
		}
	}
	if len(accountWideWindows(view)) > 0 {
		applySDKAvailability(&view, time.Now())
	}
	view.applyAuthRequiredDiagnostic()
	return view
}

// BottleneckScore computes an effective capacity score for scheduling.
// Returns (effectiveCapacity, bottleneckKind, avgRemaining). The scoring
// policy is the shared SDK projection; the host only adapts its view type.
func BottleneckScore(qv *QuotaView) (float64, string, float64) {
	if qv == nil {
		return 50.0, "", 50.0
	}
	shared := sdkView(*qv)
	return sdkquota.BottleneckScore(&shared)
}
