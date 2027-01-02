package nexus

import (
	"context"
	"slices"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type NexSpendPolicy struct {
	DailyCapMicroUSD  int64 `json:"daily_cap_microusd"`
	AllowPaidFallback bool  `json:"allow_paid_fallback"`
}

type NexSpendDecision struct {
	Allowed bool   `json:"allowed"`
	Code    string `json:"code"`
	Reason  string `json:"reason,omitempty"`
}

// NexCostEstimate is a historical reference per comparable operation. A missing
// amount is unknown, never a zero price or a promise about the next invoice.
type NexCostEstimate struct {
	Provider          string `json:"provider"`
	Profile           string `json:"profile,omitempty"`
	Model             string `json:"model,omitempty"`
	Fallback          bool   `json:"fallback"`
	Source            string `json:"source"`
	EstimatedMicroUSD *int64 `json:"estimated_microusd,omitempty"`
	Samples           int    `json:"samples"`
}

type NexSpendQuote struct {
	Estimate NexCostEstimate
	Decision NexSpendDecision
	// Retain the stable budget inputs for binding consent, never ledger rows.
	Budget     CostBudgetAssessment
	Limits     [3]int64
	WindowDays int
}

func (s *CostApplicationService) CheckNexChatSpend(ctx context.Context, projectID string, route NexChatRoute) NexSpendDecision {
	return s.QuoteNexChatSpend(ctx, projectID, route).Decision
}

// QuoteNexChatSpend always reads the configured ledger window. A cached HUD
// summary may cover a different period. Authorization is checked again on confirmation.
func (s *CostApplicationService) QuoteNexChatSpend(ctx context.Context, projectID string, route NexChatRoute) NexSpendQuote {
	policy := NexSpendPolicy{AllowPaidFallback: route.AllowPaidFallback}
	quote := NexSpendQuote{Estimate: NexCostEstimate{
		Provider: route.Provider, Profile: route.Profile, Model: route.Model, Fallback: route.Fallback, Source: "unknown",
	}}
	deny := EvaluateNexSpendGuard(nil, policy, route.Fallback)
	summary, err := s.Summary(ctx, projectID, 0)
	if err != nil {
		quote.Decision = deny
		return quote
	}
	quote.Budget = summary.Budget
	prefs := summary.Preferences
	quote.WindowDays = prefs.WindowDays
	quote.Limits = [3]int64{prefs.SoftLimitMicroUSD, prefs.HardLimitMicroUSD, prefs.EmergencyLimitMicroUSD}
	quote.Decision = EvaluateNexSpendGuard(&HUDCostSummary{
		BudgetLevel:          summary.Budget.Level,
		RequiresConfirmation: summary.Budget.RequiresConfirmation,
		KnownMicroUSD:        summary.Budget.KnownCostMicroUSD,
	}, policy, route.Fallback)
	if !quote.Decision.Allowed || route.Provider == "" || route.Model == "" || route.Profile == "" {
		return quote
	}
	rows, err := s.st.ListCostObservations(store.CostObservationFilter{
		ProjectID: summary.ProjectID, Provider: route.Provider, Profile: route.Profile, Since: summary.Since, Until: summary.GeneratedAt, Limit: 1000,
	})
	if err != nil || ctx.Err() != nil {
		quote.Decision = deny
		return quote
	}
	// Only current, completed observations from this project and exact target.
	// CLI defaults and API-equivalent estimates cannot establish a unit price.
	var amounts []int64
	for _, row := range rows {
		if row.ProjectID != summary.ProjectID || row.Model != route.Model || row.CostKind != store.CostKindProviderReported || row.Status != "COMPLETED" || row.CostMicroUSD == nil {
			continue
		}
		amounts = append(amounts, *row.CostMicroUSD)
		if len(amounts) == 21 {
			break
		}
	}
	if len(amounts) == 0 {
		return quote
	}
	slices.Sort(amounts)
	median := amounts[len(amounts)/2]
	if median <= 0 {
		return quote
	}
	quote.Estimate.Source = "provider_history"
	quote.Estimate.EstimatedMicroUSD = &median
	quote.Estimate.Samples = len(amounts)
	if prefs.Enabled {
		for _, limit := range []int64{prefs.HardLimitMicroUSD, prefs.EmergencyLimitMicroUSD} {
			if limit > 0 && median > limit-summary.Budget.KnownCostMicroUSD {
				quote.Decision = NexSpendDecision{Code: "spend_cap_exceeded", Reason: "The estimated operation would exceed the configured limit."}
			}
		}
	}
	return quote
}

// EvaluateNexSpendGuard enforces fail-closed spend limits and denies silent
// automatic paid model fallback unless explicitly enabled by user policy.
func EvaluateNexSpendGuard(cost *HUDCostSummary, policy NexSpendPolicy, usingFallback bool) NexSpendDecision {
	if usingFallback && !policy.AllowPaidFallback {
		return NexSpendDecision{
			Allowed: false,
			Code:    "paid_fallback_denied",
			Reason:  "Automatic paid model fallback is disabled by policy.",
		}
	}
	unknown := NexSpendDecision{Code: "spend_confirmation_required", Reason: "Budget evidence requires an explicit decision."}
	if cost == nil {
		return unknown
	}
	switch CostBudgetLevel(strings.ToUpper(strings.TrimSpace(string(cost.BudgetLevel)))) {
	case CostBudgetEmergency, CostBudgetHard, "EXCEEDED":
		return NexSpendDecision{Code: "spend_cap_exceeded", Reason: "Configured spend budget is exceeded."}
	case CostBudgetDisabled, CostBudgetOK, CostBudgetSoft:
		if cost.RequiresConfirmation {
			return unknown
		}
	default:
		return unknown
	}
	if policy.DailyCapMicroUSD > 0 && cost.KnownMicroUSD >= policy.DailyCapMicroUSD {
		return NexSpendDecision{Code: "spend_cap_exceeded", Reason: "Daily Nex spend cap reached."}
	}
	return NexSpendDecision{
		Allowed: true,
		Code:    "allowed",
	}
}
