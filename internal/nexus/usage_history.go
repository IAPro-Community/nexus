package nexus

import (
	"log/slog"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus/capacitymonitor"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// UsageHistory keeps the quota readings Nexus already makes. It never starts a
// probe: continuous collection stays an explicit choice in the Manager.
type UsageHistory struct {
	st    *store.Store
	prune sync.Once
}

// OpenUsageHistory opens the store for a short-lived command. A command that
// cannot open it still works, without history or forecasts.
func OpenUsageHistory() (*UsageHistory, error) {
	st, err := OpenStore()
	if err != nil {
		return nil, err
	}
	return &UsageHistory{st: st}, nil
}

// NewUsageHistory reuses the store of a running Nexus process.
func NewUsageHistory(st *store.Store) *UsageHistory { return &UsageHistory{st: st} }

// Observe records every live reading accepted by the profile package.
func (h *UsageHistory) Observe() {
	if h == nil || h.st == nil {
		return
	}
	profile.SetUsageObserver(func(snap model.UsageSnapshot) {
		if err := h.record(snap, time.Now()); err != nil {
			slog.Warn("quota history was not recorded", "provider", snap.ProviderID, "error", err)
		}
	})
}

// Close stops recording and releases a store opened by OpenUsageHistory.
func (h *UsageHistory) Close() error {
	if h == nil || h.st == nil {
		return nil
	}
	profile.SetUsageObserver(nil)
	return h.st.Close()
}

func (h *UsageHistory) record(snap model.UsageSnapshot, now time.Time) error {
	h.prune.Do(func() {
		if _, err := h.st.PruneCapacityPaceSamples(now.Add(-capacitymonitor.PaceRetention)); err != nil {
			slog.Warn("old quota history was not pruned", "error", err)
		}
	})
	return capacitymonitor.RecordPace(h.st, snap, now)
}

// Forecasts projects the windows of a reading from the recorded history.
func (h *UsageHistory) Forecasts(snap model.UsageSnapshot, now time.Time) map[string]quota.WindowForecast {
	if h == nil || h.st == nil {
		return nil
	}
	return capacitymonitor.ForecastsForSnapshot(h.st, snap, now)
}

// Insight is the shared account reading, enriched with history when available.
func (h *UsageHistory) Insight(view quota.QuotaView, snap model.UsageSnapshot, acc model.AccountInfo, now time.Time) quota.AccountInsight {
	return quota.BuildInsight(view, quota.InsightInput{
		Authenticated: acc.Authenticated, Health: string(acc.Health), Now: now, Forecasts: h.Forecasts(snap, now),
	})
}

// trendPoints is the resolution of the terminal sparkline.
const trendPoints = 24

// Trend returns the remaining percentages of the current cycle of each window,
// oldest first, keyed by quota.ForecastKey.
func (h *UsageHistory) Trend(snap model.UsageSnapshot, now time.Time) map[string][]float64 {
	trends := map[string][]float64{}
	if h == nil || h.st == nil || !snap.AccountScope.Verifiable() {
		return trends
	}
	for _, window := range snap.Windows {
		if window.ResetTime == nil || !window.ResetTime.After(now) {
			continue
		}
		samples, err := h.st.ListCapacityPaceSamplesForResource(store.ObservationRecord{
			Provider: snap.ProviderID, Profile: snap.ProfileID, AccountScope: snap.AccountScope.Key(),
			QuotaGroup: window.Group, WindowKind: window.Kind,
		}, now.Add(-7*24*time.Hour))
		if err != nil {
			continue
		}
		values := make([]float64, 0, len(samples))
		for i := len(samples) - 1; i >= 0; i-- {
			if store.SameCapacityCycle(samples[i].ResetAt, *window.ResetTime) {
				values = append(values, 100-samples[i].UsedPercent)
			}
		}
		if len(values) > trendPoints {
			reduced := make([]float64, trendPoints)
			for i := range reduced {
				reduced[i] = values[i*(len(values)-1)/(trendPoints-1)]
			}
			values = reduced
		}
		trends[quota.ForecastKey(window.Group, window.Kind)] = values
	}
	return trends
}
