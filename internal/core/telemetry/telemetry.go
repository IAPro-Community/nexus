package telemetry

import (
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

var (
	logMu sync.Mutex
)

// EventType represents the category of a telemetry event.
type EventType string

const (
	EventProfileSelected   EventType = "PROFILE_SELECTED"
	EventSessionStarted    EventType = "SESSION_STARTED"
	EventRateLimitDetected EventType = "RATE_LIMIT_DETECTED"
	EventFallbackTriggered EventType = "FALLBACK_TRIGGERED"
	EventQuotaRefreshed    EventType = "QUOTA_REFRESHED"
)

// Event records local audit information.
type Event struct {
	Timestamp            time.Time          `json:"timestamp"`
	Type                 EventType          `json:"type"`
	ProviderID           string             `json:"provider_id"`
	ProfileID            string             `json:"profile_id"`
	AccountName          string             `json:"account_name,omitempty"`
	Workspace            string             `json:"workspace,omitempty"`
	Reason               string             `json:"reason,omitempty"`
	DurationMs           int64              `json:"duration_ms,omitempty"`
	FailureKind          model.FailureKind  `json:"failure_kind,omitempty"`
	FallbackProfile      string             `json:"fallback_profile,omitempty"`
	FallbackAccountName  string             `json:"fallback_account_name,omitempty"`
	AccountScope         model.AccountScope `json:"account_scope,omitempty"`
	FallbackAccountScope model.AccountScope `json:"fallback_account_scope,omitempty"`
}

// StatsSummary aggregates local metrics for the given lookback period.
type StatsSummary struct {
	PeriodDays      int            `json:"period_days"`
	TotalSessions   int            `json:"total_sessions"`
	TotalFallbacks  int            `json:"total_fallbacks"`
	TotalRateLimits int            `json:"total_rate_limits"`
	ByProvider      map[string]int `json:"by_provider"`
	ByProfile       map[string]int `json:"by_profile"`
	RateLimits      map[string]int `json:"rate_limits_by_profile"`
}

// ComputeStats aggregates historical metrics over a lookback duration.
func ComputeStats(lookback time.Duration) (StatsSummary, error) {
	events, err := ReadRecentEvents(0)
	if err != nil {
		return StatsSummary{}, err
	}

	cutoff := time.Now().Add(-lookback)
	summary := StatsSummary{
		PeriodDays: int(lookback.Hours() / 24),
		ByProvider: make(map[string]int),
		ByProfile:  make(map[string]int),
		RateLimits: make(map[string]int),
	}

	for _, ev := range events {
		if ev.Timestamp.Before(cutoff) {
			continue
		}
		k := "UNATTRIBUTED"
		if ev.AccountScope.Verifiable() {
			k = ev.AccountScope.Key()
		}
		switch ev.Type {
		case EventSessionStarted:
			summary.TotalSessions++
			summary.ByProvider[ev.ProviderID]++
			summary.ByProfile[k]++
		case EventFallbackTriggered:
			summary.TotalFallbacks++
		case EventRateLimitDetected:
			summary.TotalRateLimits++
			summary.RateLimits[k]++
		}
	}

	return summary, nil
}
