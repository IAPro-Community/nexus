package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestManagerSubscriptionsRejectViewerAndAnonymous(t *testing.T) {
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
		t.Fatal("viewer unavailable")
	}
	h := &NexusHandler{auth: auth}
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodPost} {
		for _, id := range []string{"", viewer.ID} {
			req := httptest.NewRequest(method, "/api/v1/manager/subscriptions", strings.NewReader("{}"))
			if id != "" {
				req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: id})
			}
			rec := httptest.NewRecorder()
			h.handleManagerSubscriptions(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("method=%s code=%d", method, rec.Code)
			}
		}
	}
}

// managerSyntheticAccounts is the minimal resource reader the Manager handlers
// need. It returns verified synthetic identities only, so these tests never
// read host credentials or launch a provider CLI.
type managerSyntheticAccounts struct {
	accounts []nexus.ProviderAccount
}

func (r *managerSyntheticAccounts) ListResources() ([]nexus.ProviderAccount, error) {
	return r.accounts, nil
}

func (r *managerSyntheticAccounts) AllocateResource(context.Context, string, string, string, nexus.SchedulerPolicy) (*nexus.ResourceAllocation, error) {
	return nil, nil
}

type managerSubscriptionFixture struct {
	handler *NexusHandler
	store   *store.Store
	reader  *managerSyntheticAccounts
	session *Session
}

func newManagerSubscriptionFixture(t *testing.T, accounts ...nexus.ProviderAccount) *managerSubscriptionFixture {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatalf("new auth manager: %v", err)
	}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	reader := &managerSyntheticAccounts{accounts: accounts}
	handler := &NexusHandler{
		auth:      auth,
		nexus:     nexus.NewWithStoreAndExecutor(st, nil),
		resources: nexus.NewResourceApplicationService(reader),
	}
	return &managerSubscriptionFixture{handler: handler, store: st, reader: reader, session: session}
}

func managerSyntheticAccount(profile, accountID string) nexus.ProviderAccount {
	return nexus.ProviderAccount{
		ID:            "codex:" + profile,
		Provider:      "codex",
		Profile:       profile,
		DisplayName:   "codex (" + profile + ")",
		Authenticated: true,
		Scope: model.AccountScope{
			ProviderID:      "codex",
			ProfileID:       profile,
			AccountID:       accountID,
			IdentityVersion: "1",
		},
	}
}

func (f *managerSubscriptionFixture) request(t *testing.T, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: f.session.ID})
	rec := httptest.NewRecorder()
	switch path := req.URL.Path; {
	case path == "/api/v1/manager/subscriptions" || strings.HasPrefix(path, "/api/v1/manager/subscriptions/"):
		f.handler.handleManagerSubscriptions(rec, req)
	case path == "/api/v1/manager/report":
		f.handler.handleManagerReport(rec, req)
	case path == "/api/v1/manager/assignments":
		f.handler.handleManagerAssignments(rec, req)
	default:
		t.Fatalf("unhandled test route %s", path)
	}
	return rec
}

func managerSubscriptionJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	return string(raw)
}

func decodeManagerSubscription(t *testing.T, rec *httptest.ResponseRecorder) store.ManualSubscription {
	t.Helper()
	var saved store.ManualSubscription
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("decode subscription %q: %v", rec.Body.String(), err)
	}
	return saved
}

func decodeManagerSubscriptions(t *testing.T, rec *httptest.ResponseRecorder) []store.ManualSubscription {
	t.Helper()
	var rows []store.ManualSubscription
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode subscriptions %q: %v", rec.Body.String(), err)
	}
	return rows
}

type managerReportResponse struct {
	Days           int                    `json:"days"`
	Accounts       []managerReportAccount `json:"accounts"`
	ManualAccounts []managerReportAccount `json:"manual_accounts"`
}

func TestManagerReportDeduplicatesAliasesAndKeepsTeamOnlyHistory(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	older := managerSyntheticAccount("older", "acc_shared")
	older.QuotaView = &quota.QuotaView{Status: "LIVE", FetchedAt: now.Add(-2 * time.Minute)}
	newer := managerSyntheticAccount("newer", "acc_shared")
	newer.QuotaView = &quota.QuotaView{Status: "LIVE", FetchedAt: now.Add(-time.Minute)}
	fixture := newManagerSubscriptionFixture(t, older, newer)

	assignment, err := fixture.store.PutManagerAssignment(context.Background(), store.ManagerAssignment{
		ScopeKey: older.Scope.Key(), Team: "Platform", Ownership: "company",
	}, now.Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	reset := now.Add(-time.Hour)
	for _, observed := range []time.Time{reset.Add(-40 * time.Minute), reset.Add(-20 * time.Minute)} {
		if err := fixture.store.RecordCapacityPaceSample(store.CapacityPaceSample{
			Provider: "codex", Profile: "older", AccountScope: older.Scope.Key(),
			QuotaGroup: "primary", WindowKind: "5h", ResetAt: reset,
			ObservedAt: observed, UsedPercent: 40, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	if assignment.Team == "" {
		t.Fatal("team-only assignment fixture must persist its team")
	}

	report := decodeManagerReport(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", ""))
	if len(report.Accounts) != 1 {
		t.Fatalf("same verified identity should yield one report account: %+v", report.Accounts)
	}
	row := report.Accounts[0]
	if row.Name != newer.DisplayName || row.Team != "Platform" || row.Connected == nil || !*row.Connected ||
		row.ObservedAt == "" || len(row.Windows) != 1 || row.MeasuredCostStatus != "not_reported" {
		t.Fatalf("latest alias/team-only report row = %+v", row)
	}
}

func TestManagerReportKeepsOfflineAssignmentsAndUnassignedHistoryAcrossNinetyDays(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	offline := managerSyntheticAccount("offline", "acc_offline")
	offline.Authenticated = false
	offline.AccountWarning = "provider session unavailable"
	unassigned := managerSyntheticAccount("unassigned", "acc_unassigned")
	fixture := newManagerSubscriptionFixture(t, offline, unassigned)

	amount := int64(4900)
	assignment, err := fixture.store.PutManagerAssignment(context.Background(), store.ManagerAssignment{
		ScopeKey: offline.Scope.Key(), Ownership: "company", AssignedTo: "Ana", Team: "Platform",
		Subscription: &store.ManagerSubscription{
			MonthlyCostMinor: &amount, Currency: "USD", RenewalDate: now.AddDate(0, 0, 10).Format("2006-01-02"),
		},
	}, now.Add(-70*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if assignment.AssignedTo == "" {
		t.Fatal("offline account assignment was not stored")
	}

	cycles := []store.CapacityPaceSample{
		{
			Provider: "codex", Profile: offline.Profile, AccountScope: offline.Scope.Key(),
			QuotaGroup: "primary", WindowKind: "5h", ResetAt: now.Add(-60*24*time.Hour + 5*time.Hour),
			ObservedAt: now.Add(-60 * 24 * time.Hour), UsedPercent: 65, Source: "OFFICIAL_API",
		},
		{
			Provider: "codex", Profile: unassigned.Profile, AccountScope: unassigned.Scope.Key(),
			QuotaGroup: "primary", WindowKind: "5h", ResetAt: now.Add(-80*24*time.Hour + 5*time.Hour),
			ObservedAt: now.Add(-80 * 24 * time.Hour), UsedPercent: 45, Source: "OFFICIAL_API",
		},
	}
	for _, cycle := range cycles {
		for sampleIndex := 0; sampleIndex < 2; sampleIndex++ {
			sample := cycle
			sample.ObservedAt = cycle.ObservedAt.Add(time.Duration(sampleIndex) * time.Hour)
			if err := fixture.store.RecordCapacityPaceSample(sample); err != nil {
				t.Fatal(err)
			}
		}
	}

	report := decodeManagerReport(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=90", ""))
	if report.Days != 90 || len(report.Accounts) != 2 {
		t.Fatalf("90-day report omitted scopes: %+v", report)
	}
	byName := make(map[string]managerReportAccount, len(report.Accounts))
	for _, row := range report.Accounts {
		byName[row.Name] = row
	}
	offlineRow, ok := byName[offline.DisplayName]
	if !ok || offlineRow.Connected == nil || *offlineRow.Connected || offlineRow.Person != "Ana" ||
		offlineRow.Team != "Platform" || offlineRow.ObservedAt != "" ||
		offlineRow.Subscription == nil || len(offlineRow.Windows) != 1 {
		t.Fatalf("offline assignment/history disappeared from report: %+v", offlineRow)
	}
	unassignedRow, ok := byName[unassigned.DisplayName]
	if !ok || unassignedRow.Connected == nil || !*unassignedRow.Connected ||
		unassignedRow.Person != "" || unassignedRow.ObservedAt != "" || len(unassignedRow.Windows) != 1 {
		t.Fatalf("unassigned provider history disappeared from report: %+v", unassignedRow)
	}
}

func decodeManagerReport(t *testing.T, rec *httptest.ResponseRecorder) managerReportResponse {
	t.Helper()
	var body managerReportResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode report %q: %v", rec.Body.String(), err)
	}
	return body
}

// managerReportCostTotals applies the same financial rule the Web report uses:
// one contribution per verified account plus one per active declaration.
func managerReportCostTotals(t *testing.T, body managerReportResponse) map[string]int64 {
	t.Helper()
	totals := map[string]int64{}
	for _, row := range append(append([]managerReportAccount{}, body.Accounts...), body.ManualAccounts...) {
		if row.Subscription == nil || row.Subscription.MonthlyCostMinor == nil {
			continue
		}
		totals[row.Subscription.Currency] += *row.Subscription.MonthlyCostMinor
	}
	return totals
}

func requireManagerReportTotal(t *testing.T, rec *httptest.ResponseRecorder, currency string, want int64) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("report status = %d: %s", rec.Code, rec.Body.String())
	}
	totals := managerReportCostTotals(t, decodeManagerReport(t, rec))
	if got := totals[currency]; got != want {
		t.Fatalf("report %s total = %d, want %d (totals %v)", currency, got, want, totals)
	}
	for other, minor := range totals {
		if other != currency && minor != 0 {
			t.Fatalf("report mixes currency %s=%d into a %s total: %v", other, minor, currency, totals)
		}
	}
}

const managerSyntheticScopeA = "codex/acc_synthetic/1"

func managerSubscriptionLinkJSON(id string, revision, assignmentRevision int64, profile, scope string) string {
	return managerSubscriptionJSONValues(map[string]any{
		"id":                  id,
		"revision":            revision,
		"provider":            "codex",
		"profile":             profile,
		"scope_key":           scope,
		"assignment_revision": assignmentRevision,
	})
}

func managerSubscriptionJSONValues(value map[string]any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

// TestManagerSubscriptionLifecycleKeepsSingleCost covers the declared USD 12
// lifecycle over the authenticated API and the disposable database: create,
// edit, stale revision, archive (0), reactivate (12) and link to a verified
// synthetic account (12, never 24). The offline account keeps the linked price
// through the account record instead of duplicating the declaration.
func TestManagerSubscriptionLifecycleKeepsSingleCost(t *testing.T) {
	fixture := newManagerSubscriptionFixture(t, managerSyntheticAccount("synthetic", "acc_synthetic"))
	amount := int64(1200)
	created := store.ManualSubscription{
		Name:       "Plano sintético",
		Provider:   "codex",
		AssignedTo: "Pessoa Sintética",
		Team:       "Equipe Sintética",
		PlanLabel:  "Team",
		Ownership:  "company",
		Subscription: store.ManagerSubscription{
			MonthlyCostMinor: &amount,
			Currency:         "USD",
			RenewalDate:      "2027-01-01",
		},
	}
	rec := fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, created))
	if rec.Code != http.StatusOK {
		t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
	}
	saved := decodeManagerSubscription(t, rec)
	if saved.Revision != 1 || saved.ID == "" || saved.Archived || saved.LinkedScope != "" {
		t.Fatalf("created subscription = %+v", saved)
	}
	requireManagerReportTotal(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", ""), "USD", amount)
	report := decodeManagerReport(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", ""))
	if len(report.ManualAccounts) != 1 || len(report.ManualAccounts[0].Windows) != 0 {
		t.Fatalf("manual report row = %+v, want one declaration without measured windows", report.ManualAccounts)
	}

	edited := saved
	edited.Name = "Plano sintético editado"
	rec = fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, edited))
	if rec.Code != http.StatusOK {
		t.Fatalf("edit status = %d: %s", rec.Code, rec.Body.String())
	}
	current := decodeManagerSubscription(t, rec)
	if current.Revision != 2 || current.Name != "Plano sintético editado" {
		t.Fatalf("edited subscription = %+v", current)
	}

	// A stale revision must be refused without touching the stored record.
	rec = fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, edited))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "reload") {
		t.Fatalf("stale edit status = %d: %s, want 409 with reload guidance", rec.Code, rec.Body.String())
	}
	rows := decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	if len(rows) != 1 || rows[0].Revision != 2 || rows[0].Name != "Plano sintético editado" {
		t.Fatalf("state after refused stale edit = %+v", rows)
	}

	// Archive removes the declared cost, reactivation restores exactly one.
	archived := current
	archived.Archived = true
	rec = fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, archived))
	if rec.Code != http.StatusOK {
		t.Fatalf("archive status = %d: %s", rec.Code, rec.Body.String())
	}
	current = decodeManagerSubscription(t, rec)
	if !current.Archived || current.Revision != 3 {
		t.Fatalf("archived subscription = %+v", current)
	}
	requireManagerReportTotal(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", ""), "USD", 0)
	if report := decodeManagerReport(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", "")); len(report.ManualAccounts) != 0 {
		t.Fatalf("archived declaration still reported: %+v", report.ManualAccounts)
	}

	restored := current
	restored.Archived = false
	rec = fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, restored))
	if rec.Code != http.StatusOK {
		t.Fatalf("reactivate status = %d: %s", rec.Code, rec.Body.String())
	}
	current = decodeManagerSubscription(t, rec)
	requireManagerReportTotal(t, fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", ""), "USD", amount)

	// The account exists but has no price yet; only its current revision links.
	account, err := fixture.store.PutManagerAssignment(context.Background(), store.ManagerAssignment{
		ScopeKey:   managerSyntheticScopeA,
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Team:       "Equipe Sintética",
	}, time.Now())
	if err != nil {
		t.Fatalf("seed account assignment: %v", err)
	}
	rec = fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
		managerSubscriptionLinkJSON(current.ID, current.Revision, account.Revision+9, "synthetic", managerSyntheticScopeA))
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale account revision link = %d: %s, want 409", rec.Code, rec.Body.String())
	}
	rows = decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	if len(rows) != 1 || rows[0].Archived || rows[0].LinkedScope != "" || rows[0].Revision != current.Revision {
		t.Fatalf("declaration changed by the refused link: %+v", rows)
	}

	// A link that carries an older declaration revision is refused too: the
	// operator must reload instead of moving a price over a newer edit.
	rec = fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
		managerSubscriptionLinkJSON(current.ID, current.Revision-1, account.Revision, "synthetic", managerSyntheticScopeA))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "reload") {
		t.Fatalf("stale declaration revision link = %d: %s, want 409", rec.Code, rec.Body.String())
	}
	rows = decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	if len(rows) != 1 || rows[0].Archived || rows[0].LinkedScope != "" || rows[0].Revision != current.Revision {
		t.Fatalf("stale declaration link changed the record: %+v", rows)
	}
	assignments, err := fixture.store.ListManagerAssignments(context.Background())
	if err != nil || len(assignments) != 1 || assignments[0].Subscription == nil ||
		assignments[0].Subscription.MonthlyCostMinor != nil || assignments[0].Revision != account.Revision {
		t.Fatalf("stale declaration link changed the account: %+v %v", assignments, err)
	}

	rec = fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
		managerSubscriptionLinkJSON(current.ID, current.Revision, account.Revision, "synthetic", managerSyntheticScopeA))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"linked":true`) {
		t.Fatalf("link status = %d: %s", rec.Code, rec.Body.String())
	}
	rows = decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	if len(rows) != 1 || !rows[0].Archived || rows[0].LinkedScope != managerSyntheticScopeA || rows[0].Revision != current.Revision+1 {
		t.Fatalf("linked declaration = %+v", rows)
	}
	history := decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions/history", ""))
	if len(history) != 5 {
		t.Fatalf("manual history rows = %d, want 5 (create, edit, archive, reactivate, link)", len(history))
	}
	// One contribution only: the account carries the price and the archived
	// declaration is deduplicated, so the total stays 12 and never becomes 24.
	rec = fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", "")
	requireManagerReportTotal(t, rec, "USD", amount)
	linked := decodeManagerReport(t, rec)
	if len(linked.ManualAccounts) != 0 {
		t.Fatalf("linked declaration reported as a manual row: %+v", linked.ManualAccounts)
	}
	priced := 0
	for _, row := range linked.Accounts {
		if row.Subscription != nil && row.Subscription.MonthlyCostMinor != nil {
			priced++
		}
	}
	if priced != 1 {
		t.Fatalf("priced report accounts = %d, want 1", priced)
	}

	// Offline account: the verified identity disappears from the inventory.
	fixture.reader.accounts = nil
	rec = fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", "")
	requireManagerReportTotal(t, rec, "USD", amount)
	offline := decodeManagerReport(t, rec)
	if len(offline.Accounts) != 0 || len(offline.ManualAccounts) != 1 ||
		offline.ManualAccounts[0].Subscription == nil || offline.ManualAccounts[0].Subscription.MonthlyCostMinor == nil ||
		*offline.ManualAccounts[0].Subscription.MonthlyCostMinor != amount || len(offline.ManualAccounts[0].Windows) != 0 {
		t.Fatalf("offline report = %+v, want the current account price once", offline)
	}
	// An account whose identity changed is kept out of the report but its
	// declaration still shows the current price once.
	changed := managerSyntheticAccount("synthetic", "acc_synthetic")
	changed.AccountWarning = nexus.AccountWarningHostChanged
	fixture.reader.accounts = []nexus.ProviderAccount{changed}
	rec = fixture.request(t, http.MethodGet, "/api/v1/manager/report?days=30", "")
	requireManagerReportTotal(t, rec, "USD", amount)
}

// TestManagerSubscriptionLinkRejectsExistingPriceAndKeepsBothRecords covers the
// priced account and the injected write failure. In both cases the declaration
// and the account keep the values they had before the attempt.
func TestManagerSubscriptionLinkRejectsExistingPriceAndKeepsBothRecords(t *testing.T) {
	accountB := managerSyntheticAccount("priced", "acc_priced")
	scopeB := accountB.Scope.Key()
	fixture := newManagerSubscriptionFixture(t, accountB)
	amountB := int64(5000)
	existing, err := fixture.store.PutManagerAssignment(context.Background(), store.ManagerAssignment{
		ScopeKey:   scopeB,
		Ownership:  "company",
		AssignedTo: "Outra Pessoa",
		Team:       "Equipe Sintética",
		Subscription: &store.ManagerSubscription{
			MonthlyCostMinor: &amountB,
			Currency:         "USD",
		},
	}, time.Now())
	if err != nil {
		t.Fatalf("seed priced assignment: %v", err)
	}
	amount := int64(1200)
	manual := store.ManualSubscription{
		Name:       "Plano concorrente",
		Provider:   "codex",
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Subscription: store.ManagerSubscription{
			MonthlyCostMinor: &amount,
			Currency:         "USD",
		},
	}
	rec := fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, manual))
	if rec.Code != http.StatusOK {
		t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
	}
	created := decodeManagerSubscription(t, rec)
	rec = fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
		managerSubscriptionLinkJSON(created.ID, created.Revision, existing.Revision, "priced", scopeB))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "reload") {
		t.Fatalf("existing price link = %d: %s, want 409", rec.Code, rec.Body.String())
	}
	rows := decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	if len(rows) != 1 || rows[0].Archived || rows[0].LinkedScope != "" || rows[0].Revision != 1 {
		t.Fatalf("declaration changed by the priced-account refusal: %+v", rows)
	}
	assignments, err := fixture.store.ListManagerAssignments(context.Background())
	if err != nil || len(assignments) != 1 || assignments[0].Revision != existing.Revision ||
		assignments[0].Subscription == nil || assignments[0].Subscription.MonthlyCostMinor == nil ||
		*assignments[0].Subscription.MonthlyCostMinor != amountB {
		t.Fatalf("priced account changed by the refusal: %+v %v", assignments, err)
	}
	if history := decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions/history", "")); len(history) != 1 {
		t.Fatalf("manual history after refusal = %d rows, want the single declaration", len(history))
	}

	// Inject a failure between the two writes of the link transaction. The
	// account must not appear and the declaration must stay untouched.
	accountC := managerSyntheticAccount("failure", "acc_failure")
	scopeC := accountC.Scope.Key()
	fixture.reader.accounts = []nexus.ProviderAccount{accountB, accountC}
	if _, err := fixture.store.DB().ExecContext(context.Background(), `CREATE TRIGGER synthetic_link_failure BEFORE INSERT ON manager_assignment_history
		WHEN NEW.scope_key = '`+scopeC+`'
		BEGIN SELECT RAISE(ABORT, 'synthetic failure between writes'); END`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
	rec = fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, store.ManualSubscription{
		Name:       "Plano com falha",
		Provider:   "codex",
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Subscription: store.ManagerSubscription{
			MonthlyCostMinor: &amount,
			Currency:         "USD",
		},
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("create failure declaration status = %d: %s", rec.Code, rec.Body.String())
	}
	failing := decodeManagerSubscription(t, rec)
	rec = fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
		managerSubscriptionLinkJSON(failing.ID, failing.Revision, 0, "failure", scopeC))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("link with injected failure = %d: %s, want 500", rec.Code, rec.Body.String())
	}
	rows = decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	if len(rows) != 2 {
		t.Fatalf("declarations after injected failure = %d, want 2", len(rows))
	}
	for _, row := range rows {
		if row.ID == failing.ID && (row.Archived || row.LinkedScope != "" || row.Revision != 1) {
			t.Fatalf("failed link changed the declaration: %+v", row)
		}
	}
	assignments, err = fixture.store.ListManagerAssignments(context.Background())
	if err != nil || len(assignments) != 1 || assignments[0].ScopeKey != scopeB {
		t.Fatalf("failed link created an account: %+v %v", assignments, err)
	}
	if history, err := fixture.store.ListManualSubscriptionHistory(context.Background()); err != nil || len(history) != 2 {
		t.Fatalf("manual history after injected failure = %d (err %v), want 2 declarations", len(history), err)
	}
	if history, err := fixture.store.ListManagerHistory(context.Background()); err != nil || len(history) != 1 {
		t.Fatalf("account history after injected failure = %d (err %v), want the single seeded revision", len(history), err)
	}
	if _, err := fixture.store.DB().ExecContext(context.Background(), `DROP TRIGGER synthetic_link_failure`); err != nil {
		t.Fatalf("drop failure trigger: %v", err)
	}
	// The retry commits the whole link once the injected failure is gone.
	rec = fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
		managerSubscriptionLinkJSON(failing.ID, failing.Revision, 0, "failure", scopeC))
	if rec.Code != http.StatusOK {
		t.Fatalf("retry link status = %d: %s", rec.Code, rec.Body.String())
	}
	rows = decodeManagerSubscriptions(t, fixture.request(t, http.MethodGet, "/api/v1/manager/subscriptions", ""))
	for _, row := range rows {
		if row.ID == failing.ID && (!row.Archived || row.LinkedScope != scopeC) {
			t.Fatalf("retried link did not archive and link the declaration: %+v", row)
		}
	}
}

// TestManagerSubscriptionConcurrentLinkCommitsOne races two authenticated link
// requests. The API must answer one success and one conflict, and the database
// must hold a single owner for the verified account.
func TestManagerSubscriptionConcurrentLinkCommitsOne(t *testing.T) {
	account := managerSyntheticAccount("parallel", "acc_parallel")
	scope := account.Scope.Key()
	fixture := newManagerSubscriptionFixture(t, account)
	amount := int64(1200)
	create := func(name string) store.ManualSubscription {
		t.Helper()
		rec := fixture.request(t, http.MethodPut, "/api/v1/manager/subscriptions", managerSubscriptionJSON(t, store.ManualSubscription{
			Name:       name,
			Provider:   "codex",
			Ownership:  "company",
			AssignedTo: name,
			Subscription: store.ManagerSubscription{
				MonthlyCostMinor: &amount,
				Currency:         "USD",
			},
		}))
		if rec.Code != http.StatusOK {
			t.Fatalf("create %s status = %d: %s", name, rec.Code, rec.Body.String())
		}
		return decodeManagerSubscription(t, rec)
	}
	first, second := create("Primeira declaração"), create("Segunda declaração")
	type linkOutcome struct {
		code int
		body string
	}
	outcomes := make(chan linkOutcome, 2)
	var wg sync.WaitGroup
	for _, manual := range []store.ManualSubscription{first, second} {
		wg.Add(1)
		go func(manual store.ManualSubscription) {
			defer wg.Done()
			rec := fixture.request(t, http.MethodPost, "/api/v1/manager/subscriptions/link",
				managerSubscriptionLinkJSON(manual.ID, manual.Revision, 0, "parallel", scope))
			outcomes <- linkOutcome{code: rec.Code, body: rec.Body.String()}
		}(manual)
	}
	wg.Wait()
	close(outcomes)
	successes, conflicts := 0, 0
	for outcome := range outcomes {
		switch outcome.code {
		case http.StatusOK:
			successes++
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("concurrent link status = %d: %s", outcome.code, outcome.body)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent links: successes=%d conflicts=%d, want one of each", successes, conflicts)
	}
	manuals, err := fixture.store.ListManualSubscriptions(context.Background())
	if err != nil || len(manuals) != 2 {
		t.Fatalf("manuals after concurrent link: %+v %v", manuals, err)
	}
	linked := 0
	for _, manual := range manuals {
		if manual.LinkedScope == scope {
			linked++
		}
	}
	if linked != 1 {
		t.Fatalf("declarations linked to %s = %d, want 1", scope, linked)
	}
	assignments, err := fixture.store.ListManagerAssignments(context.Background())
	if err != nil || len(assignments) != 1 || assignments[0].Revision != 1 ||
		assignments[0].Subscription == nil || assignments[0].Subscription.MonthlyCostMinor == nil ||
		*assignments[0].Subscription.MonthlyCostMinor != amount {
		t.Fatalf("account after concurrent link = %+v %v", assignments, err)
	}
}

func TestManagerSubscriptionsRejectInvalidRequests(t *testing.T) {
	fixture := newManagerSubscriptionFixture(t, managerSyntheticAccount("synthetic", "acc_synthetic"))
	cases := []struct {
		name   string
		method string
		target string
		body   string
		want   int
	}{
		{"unknown field", http.MethodPut, "/api/v1/manager/subscriptions", `{"name":"x","unknown":true}`, http.StatusBadRequest},
		{"trailing document", http.MethodPut, "/api/v1/manager/subscriptions", `{"name":"x"} {}`, http.StatusBadRequest},
		{"malformed link", http.MethodPost, "/api/v1/manager/subscriptions/link", `{"id":`, http.StatusBadRequest},
		{"unverified account", http.MethodPost, "/api/v1/manager/subscriptions/link",
			managerSubscriptionLinkJSON("00112233445566778899aabbccddeeff", 1, 0, "synthetic", "codex/acc_other/1"), http.StatusConflict},
		{"method not allowed", http.MethodDelete, "/api/v1/manager/subscriptions", "{}", http.StatusMethodNotAllowed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := fixture.request(t, tc.method, tc.target, tc.body)
			if rec.Code != tc.want {
				t.Fatalf("status = %d: %s, want %d", rec.Code, rec.Body.String(), tc.want)
			}
		})
	}
}
