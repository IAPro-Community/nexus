package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestManagerHistoryRejectsAnonymousAndViewer(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	_, code, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	viewer, ok := auth.ExchangeAccessCode(code, "example.trycloudflare.com")
	if !ok {
		t.Fatal("viewer session unavailable")
	}
	h := &NexusHandler{auth: auth}
	for _, cookie := range []string{"", viewer.ID} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/manager/history", nil)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: cookie})
		}
		rec := httptest.NewRecorder()
		h.handleManagerHistory(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	}
}

func TestManagerHistoryCarriesSessionAuditProvenanceWithoutHumanIdentity(t *testing.T) {
	account := managerSyntheticAccount("history", "history-account")
	fixture := newManagerSubscriptionFixture(t, account)
	ctx := store.WithAuditActor(context.Background(), "session:manager-fixture role=manager")
	if _, err := fixture.store.PutManagerAssignment(ctx, store.ManagerAssignment{
		ScopeKey: account.Scope.Key(), Ownership: "company", AssignedTo: "Equipe atual", Team: "Platform",
	}, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	assignmentRequest := httptest.NewRequest(http.MethodGet, "/api/v1/manager/history", nil)
	assignmentRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.ID})
	assignmentResponse := httptest.NewRecorder()
	fixture.handler.handleManagerHistory(assignmentResponse, assignmentRequest)
	if assignmentResponse.Code != http.StatusOK {
		t.Fatalf("assignment history status=%d: %s", assignmentResponse.Code, assignmentResponse.Body.String())
	}
	var assignments []managerAssignmentHistoryResponse
	if err := json.Unmarshal(assignmentResponse.Body.Bytes(), &assignments); err != nil {
		t.Fatal(err)
	}
	if len(assignments) != 1 || assignments[0].AuditActor != "session:manager-fixture role=manager" ||
		assignments[0].AuditSequence == 0 || assignments[0].AuditEntryHash == "" ||
		assignments[0].AuditAction != "manager.assignment.created" {
		t.Fatalf("assignment history provenance = %+v", assignments)
	}

	amount := int64(1200)
	manual := store.ManualSubscription{
		Name: "Declared plan", Provider: "codex", Ownership: "unknown",
		Subscription: store.ManagerSubscription{MonthlyCostMinor: &amount, Currency: "USD"},
	}
	created := fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, manual))
	if created.Code != http.StatusOK {
		t.Fatalf("manual subscription status=%d: %s", created.Code, created.Body.String())
	}
	manualHistory := fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions/history", "")
	if manualHistory.Code != http.StatusOK {
		t.Fatalf("manual subscription history status=%d: %s", manualHistory.Code, manualHistory.Body.String())
	}
	var manualRows []managerSubscriptionHistoryResponse
	if err := json.Unmarshal(manualHistory.Body.Bytes(), &manualRows); err != nil {
		t.Fatal(err)
	}
	if len(manualRows) != 1 || !strings.HasPrefix(manualRows[0].AuditActor, "session:") ||
		manualRows[0].AuditSequence == 0 || manualRows[0].AuditEntryHash == "" {
		t.Fatalf("manual history provenance = %+v", manualRows)
	}
}

func TestManagerHistoryShowsAuditEvidenceForLinkedSubscriptions(t *testing.T) {
	account := managerSyntheticAccount("linked", "linked-account")
	fixture := newManagerSubscriptionFixture(t, account)
	ctx := store.WithAuditActor(context.Background(), "session:link role=manager")
	now := time.Now().UTC()
	manual, err := fixture.store.PutManualSubscription(ctx, store.ManualSubscription{
		Name: "Declared plan", Provider: "codex", Ownership: "company",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := fixture.store.LinkManualSubscription(ctx, manual.ID, manual.Revision, account.Scope.Key(), 0, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/manager/history", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.ID})
	rec := httptest.NewRecorder()
	fixture.handler.handleManagerHistory(rec, req)
	var assignments []managerAssignmentHistoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &assignments); err != nil {
		t.Fatal(err)
	}
	if len(assignments) != 1 || assignments[0].AuditAction != "manager.assignment.created" || assignments[0].AuditEntryHash == "" {
		t.Fatalf("assignment provenance = %+v", assignments)
	}

	var subscriptions []managerSubscriptionHistoryResponse
	body := fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions/history", "").Body.Bytes()
	if err := json.Unmarshal(body, &subscriptions); err != nil {
		t.Fatal(err)
	}
	actions := map[int64]string{}
	for _, row := range subscriptions {
		actions[row.Revision] = row.AuditAction
	}
	if len(actions) != 2 || actions[1] != "manager.subscription.created" || actions[2] != "manager.subscription.link" {
		t.Fatalf("subscription provenance by revision = %v", actions)
	}
}

func TestManagerAuditRevisionReadsEarlierLinkRecords(t *testing.T) {
	for reason, want := range map[string]int64{
		"revision 3 scope=codex/id/1":   3,
		"scope=codex/id/1 revision=2":   3,
		"scope=codex/id/1 revision=bad": 0,
		"scope=codex/id/1":              0,
	} {
		if got, ok := managerAuditRevision(reason); ok != (want > 0) || (ok && got != want) {
			t.Errorf("managerAuditRevision(%q)=%d,%v, want %d", reason, got, ok, want)
		}
	}
}
