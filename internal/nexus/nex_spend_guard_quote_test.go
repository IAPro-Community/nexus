package nexus

import (
	"fmt"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestNexSpendQuoteUsesOnlyComparableProviderHistory(t *testing.T) {
	st := openTestNexusStore(t)
	service := NewCostApplicationService(st)
	route := NexChatRoute{Provider: "codex", Profile: "backup", Model: "model", Fallback: true, AllowPaidFallback: true}
	now := time.Now().Add(-time.Minute)
	observation := func(id int, project, provider, profile, model, kind, status string, amount int64, at time.Time) {
		t.Helper()
		_, err := st.RecordCostObservation(store.CostObservation{ID: fmt.Sprint(id), ProjectID: project, Provider: provider, Profile: profile, Model: model, CostMicroUSD: &amount, CostKind: kind, Source: "fixture", Status: status, ObservedAt: at})
		if err != nil {
			t.Fatal(err)
		}
	}
	reported := store.CostKindProviderReported
	observation(1, "p", "codex", "backup", "model", store.CostKindAPIEquivalentEstimate, "COMPLETED", 5, now)
	observation(2, "p", "codex", "other", "model", reported, "COMPLETED", 5, now)
	observation(3, "p", "codex", "backup", "model", reported, "FAILED", 5, now)
	observation(4, "p", "codex", "backup", "model", reported, "COMPLETED", 5, now.AddDate(0, 0, -8))
	observation(5, "p", "codex", "backup", "other", reported, "COMPLETED", 5, now)
	observation(6, "other", "codex", "backup", "model", reported, "COMPLETED", 5, now)
	observation(7, "p", "other", "backup", "model", reported, "COMPLETED", 5, now)
	for _, project := range []string{"p", ""} {
		q := service.QuoteNexChatSpend(t.Context(), project, route)
		if q.Estimate.Source != "unknown" || q.Estimate.EstimatedMicroUSD != nil {
			t.Fatalf("misattributed amount: %+v", q)
		}
	}
	for i, amount := range []int64{1000, 400, 5} {
		observation(i+10, "p", "codex", "backup", "model", reported, "COMPLETED", amount, now)
	}
	q := service.QuoteNexChatSpend(t.Context(), "p", route)
	if q.Estimate.Source != "provider_history" || q.Estimate.Samples != 3 || q.Estimate.EstimatedMicroUSD == nil || *q.Estimate.EstimatedMicroUSD != 400 {
		t.Fatalf("wrong historical estimate: %+v", q)
	}
	route.AllowPaidFallback = false
	if q := service.QuoteNexChatSpend(t.Context(), "p", route); q.Decision.Allowed || q.Decision.Code != "paid_fallback_denied" {
		t.Fatalf("policy bypass: %+v", q)
	}
}

func TestNexSpendQuoteGuardsEstimatedOverrun(t *testing.T) {
	st := openTestNexusStore(t)
	prefs := store.DefaultCostPreferences()
	prefs.HardLimitMicroUSD = 150
	if err := st.PutCostPreferences(prefs); err != nil {
		t.Fatal(err)
	}
	cost := int64(100)
	if _, err := st.RecordCostObservation(store.CostObservation{ID: "nex-estimate", Provider: "codex", Profile: "backup", Model: "m", CostMicroUSD: &cost, CostKind: store.CostKindProviderReported, Source: "fixture", Status: "COMPLETED", ObservedAt: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	decision := NewCostApplicationService(st).CheckNexChatSpend(t.Context(), "", NexChatRoute{Provider: "codex", Profile: "backup", Model: "m", Fallback: true, AllowPaidFallback: true})
	if decision.Allowed || decision.Code != "spend_cap_exceeded" {
		t.Fatalf("would exceed limit: %+v", decision)
	}
}
