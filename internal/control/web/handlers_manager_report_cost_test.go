package web

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// The manager report must answer "who consumed what, on which account, at what
// cost" without inventing a bill. Three evidence classes stay separate, every
// amount names its source, and costs observed before the current assignment
// began are never attributed to the new person.
func TestManagerReportSeparatesCostEvidenceAndAttribution(t *testing.T) {
	f := newManagerSubscriptionFixture(t, managerSyntheticAccount("work", "acct-work"))
	account := managerSyntheticAccount("work", "acct-work")
	scope := account.Scope.Key()
	now := time.Now().UTC()

	assignedAt := now.Add(-24 * time.Hour)
	if _, err := f.store.PutManagerAssignment(context.Background(), store.ManagerAssignment{
		ScopeKey: scope, Ownership: "company", AssignedTo: "Ana", Team: "Plataforma",
		Revision: 0,
	}, assignedAt); err != nil {
		t.Fatalf("put assignment: %v", err)
	}

	reported := int64(1200)
	equivalent := int64(500)
	before := int64(9999)
	record := func(obs store.CostObservation) {
		t.Helper()
		if _, err := f.store.RecordCostObservation(obs); err != nil {
			t.Fatalf("record cost observation: %v", err)
		}
	}
	record(store.CostObservation{
		Provider: "codex", Profile: "work", AccountScope: scope,
		CostMicroUSD: &reported, CostKind: store.CostKindProviderReported,
		Source: "provider_usage_api", ObservedAt: now.Add(-2 * time.Hour),
	})
	record(store.CostObservation{
		Provider: "codex", Profile: "work", AccountScope: scope,
		CostMicroUSD: &equivalent, CostKind: store.CostKindAPIEquivalentEstimate,
		Source: "price_book", ObservedAt: now.Add(-3 * time.Hour),
	})
	// Observed before this assignment began: it belongs to the previous holder.
	record(store.CostObservation{
		Provider: "codex", Profile: "work", AccountScope: scope,
		CostMicroUSD: &before, CostKind: store.CostKindProviderReported,
		Source: "provider_usage_api", ObservedAt: now.Add(-48 * time.Hour),
	})
	// No verified scope: a shared account Nexus did not launch.
	record(store.CostObservation{
		Provider: "codex", Profile: "shared", CostKind: store.CostKindUnknown,
		Source: "runtime_observation", ObservedAt: now.Add(-2 * time.Hour),
	})

	rec := f.request(t, http.MethodGet, "/api/v1/manager/report?days=7", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("report status = %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Accounts []struct {
			CostEvidence       *managerCostEvidence `json:"cost_evidence"`
			MeasuredCostStatus string               `json:"measured_cost_status"`
		} `json:"accounts"`
		Unattributed   *managerCostEvidence `json:"unattributed_cost"`
		PreAttribution *managerCostEvidence `json:"pre_attribution_cost"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(body.Accounts) != 1 {
		t.Fatalf("accounts = %d, want 1", len(body.Accounts))
	}
	row := body.Accounts[0]
	if row.CostEvidence == nil {
		t.Fatal("account cost evidence missing")
	}
	if row.CostEvidence.ProviderReportedMicroUSD != reported {
		t.Errorf("provider-reported = %d, want %d (pre-assignment cost must not be attributed)",
			row.CostEvidence.ProviderReportedMicroUSD, reported)
	}
	if row.CostEvidence.APIEquivalentMicroUSD != equivalent {
		t.Errorf("api-equivalent = %d, want %d", row.CostEvidence.APIEquivalentMicroUSD, equivalent)
	}
	if row.CostEvidence.Currency != "USD" || row.CostEvidence.ObservationCount != 2 {
		t.Errorf("unexpected evidence envelope: %+v", row.CostEvidence)
	}
	wantSources := map[string]bool{"price_book": true, "provider_usage_api": true}
	for _, source := range row.CostEvidence.Sources {
		delete(wantSources, source)
	}
	if len(wantSources) != 0 {
		t.Errorf("missing sources %v in %v", wantSources, row.CostEvidence.Sources)
	}
	if row.MeasuredCostStatus != "reported" {
		t.Errorf("measured status = %q, want reported", row.MeasuredCostStatus)
	}

	if body.Unattributed == nil || body.Unattributed.ObservationCount != 1 ||
		body.Unattributed.UnknownObservations != 1 {
		t.Fatalf("unattributed bucket must be explicit, got %+v", body.Unattributed)
	}
	if body.Unattributed.ProviderReportedMicroUSD != 0 {
		t.Errorf("unattributed bucket must not invent measured cost: %+v", body.Unattributed)
	}
	if body.PreAttribution == nil || body.PreAttribution.ObservationCount != 1 ||
		body.PreAttribution.ProviderReportedMicroUSD != before {
		t.Errorf("historical pre-attribution cost must be counted separately: %+v", body.PreAttribution)
	}
}

// An account with no ledger evidence must not report a zero bill: status stays
// not_reported and no evidence block is emitted.
func TestManagerReportWithoutCostEvidenceStaysUnknown(t *testing.T) {
	f := newManagerSubscriptionFixture(t, managerSyntheticAccount("work", "acct-work"))
	rec := f.request(t, http.MethodGet, "/api/v1/manager/report?days=7", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("report status = %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Accounts []struct {
			CostEvidence       *managerCostEvidence `json:"cost_evidence"`
			MeasuredCostStatus string               `json:"measured_cost_status"`
		} `json:"accounts"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(body.Accounts) != 1 {
		t.Fatalf("accounts = %d, want 1", len(body.Accounts))
	}
	if body.Accounts[0].CostEvidence != nil {
		t.Errorf("no observations must not produce evidence: %+v", body.Accounts[0].CostEvidence)
	}
	if body.Accounts[0].MeasuredCostStatus != "not_reported" {
		t.Errorf("measured status = %q, want not_reported", body.Accounts[0].MeasuredCostStatus)
	}
}
