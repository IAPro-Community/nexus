package nexus

import "testing"

func TestEvaluateNexSpendGuard(t *testing.T) {
	costOK := &HUDCostSummary{BudgetLevel: "OK", KnownMicroUSD: 1_000_000}
	if d := EvaluateNexSpendGuard(costOK, NexSpendPolicy{DailyCapMicroUSD: 5_000_000, AllowPaidFallback: false}, true); d.Allowed || d.Code != "paid_fallback_denied" {
		t.Fatalf("expected paid fallback denied by default, got %+v", d)
	}

	costExceeded := &HUDCostSummary{BudgetLevel: "EXCEEDED", KnownMicroUSD: 100}
	if d := EvaluateNexSpendGuard(costExceeded, NexSpendPolicy{AllowPaidFallback: true}, false); d.Allowed || d.Code != "spend_cap_exceeded" {
		t.Fatalf("expected exceeded budget denial, got %+v", d)
	}

	if d := EvaluateNexSpendGuard(costOK, NexSpendPolicy{DailyCapMicroUSD: 1_000_000}, false); d.Allowed || d.Code != "spend_cap_exceeded" {
		t.Fatalf("expected daily cap denial, got %+v", d)
	}

	if d := EvaluateNexSpendGuard(costOK, NexSpendPolicy{DailyCapMicroUSD: 5_000_000, AllowPaidFallback: false}, false); !d.Allowed {
		t.Fatalf("expected within-cap non-fallback request to succeed, got %+v", d)
	}
}

func TestNexBudgetLevels(t *testing.T) {
	for _, cost := range []*HUDCostSummary{nil, {}, {BudgetLevel: "future"}, {BudgetLevel: CostBudgetHard}, {BudgetLevel: CostBudgetEmergency}, {BudgetLevel: CostBudgetUnknown}, {BudgetLevel: CostBudgetSoft, RequiresConfirmation: true}} {
		if d := EvaluateNexSpendGuard(cost, NexSpendPolicy{}, false); d.Allowed {
			t.Errorf("allowed %+v", cost)
		}
	}
	for _, level := range []CostBudgetLevel{CostBudgetDisabled, CostBudgetSoft, CostBudgetOK} {
		if d := EvaluateNexSpendGuard(&HUDCostSummary{BudgetLevel: level}, NexSpendPolicy{}, false); !d.Allowed {
			t.Errorf("blocked %s", level)
		}
	}
}

func TestNexChatSpendMissingServiceDeniesDispatch(t *testing.T) {
	for _, service := range []*CostApplicationService{nil, NewCostApplicationService(nil)} {
		if got := service.CheckNexChatSpend(t.Context(), "", NexChatRoute{}); got.Allowed || got.Code != "spend_confirmation_required" {
			t.Fatalf("unexpected decision without cost service: %+v", got)
		}
		if got := service.CheckNexChatSpend(t.Context(), "", NexChatRoute{Fallback: true}); got.Allowed || got.Code != "paid_fallback_denied" {
			t.Fatalf("fallback policy must still apply without cost service: %+v", got)
		}
	}
}
