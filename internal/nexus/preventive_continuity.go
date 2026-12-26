package nexus

import (
	"fmt"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// ContinuityApproachingLimit moves an idle session before its account runs out.
const ContinuityApproachingLimit ContinuityReason = "APPROACHING_LIMIT"

const (
	// continuityWindow is the shortest quota window: after it, accounts tried
	// earlier may be used again.
	continuityWindow  = 5 * time.Hour
	continuityMaxHops = 12
	// preventiveSwitchInterval and preventiveTargetMargin keep preventive
	// switching from bouncing between nearly exhausted accounts.
	preventiveSwitchInterval = 10 * time.Minute
	preventiveTargetMargin   = 10.0
)

func switchAtUsedPercent() float64 {
	cfg, err := config.LoadConfig()
	if err != nil || cfg.SwitchAtUsedPercent <= 0 || cfg.SwitchAtUsedPercent > 100 {
		return config.DefaultSwitchAtUsedPercent
	}
	return cfg.SwitchAtUsedPercent
}

func preventiveSwitchingEnabled() bool {
	cfg, err := config.LoadConfig()
	return err == nil && cfg.PreventiveSwitching
}

// quotaApproachingLimit reports a fresh measured reading past the threshold.
func quotaApproachingLimit(view quota.QuotaView, usedPercent float64, now time.Time) bool {
	age := now.Sub(view.FetchedAt)
	if view.FetchedAt.IsZero() || age < -time.Minute || age > quota.DefaultTTL || view.Status != string(model.UsageLive) {
		return false
	}
	remaining, ok := view.BestGroupRemaining()
	return ok && remaining <= 100-usedPercent
}

// preventiveSwitchAllowed refuses to interrupt anything: the provider must be
// between turns, with no prompt waiting and no unsent text.
func preventiveSwitchAllowed(session registry.RuntimeSession, idle func() bool, now time.Time) error {
	switch {
	case session.State == registry.StateApproval:
		return fmt.Errorf("runtime %s is waiting for an approval", session.RuntimeID)
	case session.Labels[registry.LabelInputDraft] == "true":
		return fmt.Errorf("runtime %s has unsent input", session.RuntimeID)
	}
	if at, err := time.Parse(time.RFC3339, session.Labels["nexus.continuity_switched_at"]); err == nil && now.Sub(at) < preventiveSwitchInterval {
		return fmt.Errorf("runtime %s switched accounts recently", session.RuntimeID)
	}
	if !idle() {
		return fmt.Errorf("runtime %s is not idle", session.RuntimeID)
	}
	return nil
}

func (c *ContinuityController) turnIdle(session registry.RuntimeSession) func() bool {
	return func() bool {
		d, err := c.nexus.controlDrivers().Get(session.ProviderID)
		if err != nil {
			return false
		}
		prover, ok := d.(driver.TurnIdleProver)
		return ok && prover.TurnIdle(model.Profile{Name: session.ProfileID, Provider: session.ProviderID}, session.PID)
	}
}

// accountsWithMargin keeps destinations clearly better off than the source.
func accountsWithMargin(accounts []ProviderAccount, usedPercent float64) []ProviderAccount {
	floor := 100 - usedPercent + preventiveTargetMargin
	var out []ProviderAccount
	for _, account := range accounts {
		if account.QuotaView == nil {
			continue
		}
		if remaining, ok := account.QuotaView.BestGroupRemaining(); ok && remaining >= floor {
			out = append(out, account)
		}
	}
	return out
}

// continuityWithinWindow drops the switch history once the window that produced
// it has passed. The given session is not modified.
func continuityWithinWindow(session registry.RuntimeSession, now time.Time) registry.RuntimeSession {
	started, err := time.Parse(time.RFC3339, session.Labels["nexus.continuity_window_start"])
	if err != nil || now.Sub(started) < continuityWindow {
		return session
	}
	labels := make(map[string]string, len(session.Labels))
	for key, value := range session.Labels {
		switch key {
		case "nexus.continuity_hops", "nexus.continuity_excluded", "nexus.continuity_excluded_scopes", "nexus.continuity_window_start":
		default:
			labels[key] = value
		}
	}
	session.Labels = labels
	return session
}

func continuityWindowStart(session registry.RuntimeSession, now time.Time) string {
	if value := session.Labels["nexus.continuity_window_start"]; value != "" {
		return value
	}
	return now.UTC().Format(time.RFC3339)
}

// nextQuotaReset is the soonest known renewal among the provider's accounts.
func nextQuotaReset(provider string, accounts []ProviderAccount, now time.Time) time.Time {
	var next time.Time
	for _, account := range accounts {
		if !strings.EqualFold(account.Provider, provider) || account.QuotaView == nil {
			continue
		}
		for _, group := range account.QuotaView.ModelGroups {
			for _, window := range group.Windows {
				if window.ResetTime != nil && window.ResetTime.After(now) && (next.IsZero() || window.ResetTime.Before(next)) {
					next = *window.ResetTime
				}
			}
		}
	}
	return next
}
