package web

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

type managerResourceReader struct {
	calls        atomic.Int32
	managerCalls atomic.Int32
}

func (r *managerResourceReader) ListResources() ([]nexus.ProviderAccount, error) {
	r.calls.Add(1)
	return []nexus.ProviderAccount{{Provider: "codex", Profile: "team"}}, nil
}

func (r *managerResourceReader) ListManagerResourcesContext(context.Context) ([]nexus.ProviderAccount, error) {
	r.managerCalls.Add(1)
	return []nexus.ProviderAccount{{Provider: "codex", Profile: "team"}}, nil
}

func (r *managerResourceReader) AllocateResource(context.Context, string, string, string, nexus.SchedulerPolicy) (*nexus.ResourceAllocation, error) {
	return nil, nil
}

func TestManagerResourceInventoryReusesShortLivedSnapshot(t *testing.T) {
	reader := &managerResourceReader{}
	handler := &NexusHandler{
		resources:       nexus.NewResourceApplicationService(reader),
		managerInternal: true,
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/resources", nil)
	handler.handleManagerResourcesList(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("first inventory read returned %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Accounts []nexus.ProviderAccount `json:"accounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode manager inventory: %v", err)
	}
	if len(response.Accounts) != 1 || response.Accounts[0].Profile != "team" {
		t.Fatalf("unexpected manager inventory: %+v", response.Accounts)
	}

	for range 8 {
		accounts, err := handler.listManagerResources(context.Background())
		if err != nil {
			t.Fatalf("cached manager inventory read: %v", err)
		}
		if len(accounts) != 1 || accounts[0].Profile != "team" {
			t.Fatalf("cached manager inventory changed: %+v", accounts)
		}
	}
	if calls := reader.managerCalls.Load(); calls != 1 {
		t.Fatalf("passive resource discovery ran %d times inside one cache interval, want 1", calls)
	}
	if calls := reader.calls.Load(); calls != 0 {
		t.Fatalf("manager cache called active resource discovery %d times, want 0", calls)
	}

	handler.managerResourceCache.mu.Lock()
	handler.managerResourceCache.loadedAt = handler.managerResourceCache.loadedAt.Add(-2 * managerResourceSnapshotTTL)
	handler.managerResourceCache.mu.Unlock()
	if _, err := handler.listManagerResources(context.Background()); err != nil {
		t.Fatalf("refresh expired manager inventory: %v", err)
	}
	if calls := reader.managerCalls.Load(); calls != 2 {
		t.Fatalf("expired snapshot refresh count=%d, want 2", calls)
	}
}

func TestManagerResourceDTOAllowsOnlyManagerFields(t *testing.T) {
	account := nexus.ProviderAccount{
		ID: "codex:team", Provider: "codex", Profile: "team", DisplayName: "Team",
		Authenticated: true,
		Scope: model.AccountScope{
			ProviderID: "codex", ProfileID: "team", AccountID: "opaque-account", IdentityVersion: "v2",
		},
		AuthSource:   &model.AuthSource{Origin: "host", AccountIDHash: "private-auth-hash", Plan: "Pro"},
		Capabilities: map[string]string{"private-capability": "enabled"},
	}

	encoded, err := json.Marshal(toManagerResourceDTO(account))
	if err != nil {
		t.Fatalf("marshal manager resource: %v", err)
	}
	body := string(encoded)
	for _, forbidden := range []string{
		"auth_source", "account_id_hash", "private-auth-hash", "capabilities",
		"private-capability", "credential_scope", "scope_key", "account_warning",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("Manager resource DTO leaked %q: %s", forbidden, body)
		}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatalf("decode manager resource allowlist: %v", err)
	}
	allowed := map[string]bool{
		"id": true, "provider": true, "profile": true, "display_name": true,
		"authenticated": true, "rate_limited": true, "account_scope": true, "identity_verified": true,
	}
	if len(fields) != len(allowed) {
		t.Fatalf("manager resource keys=%v, want only %v", fields, allowed)
	}
	for key := range fields {
		if !allowed[key] {
			t.Errorf("unexpected manager resource key %q", key)
		}
	}
	if !strings.Contains(body, `"identity_verified":true`) {
		t.Fatalf("verified account scope not represented: %s", body)
	}
}

func TestNonInternalManagerInventoryDoesNotUseSnapshotCache(t *testing.T) {
	reader := &managerResourceReader{}
	handler := &NexusHandler{resources: nexus.NewResourceApplicationService(reader)}
	for range 2 {
		if _, err := handler.listManagerResources(context.Background()); err != nil {
			t.Fatalf("workspace manager inventory read: %v", err)
		}
	}
	if calls := reader.calls.Load(); calls != 2 {
		t.Fatalf("ordinary Workspace inventory calls=%d, want independent reads", calls)
	}
	if calls := reader.managerCalls.Load(); calls != 0 {
		t.Fatalf("ordinary Workspace called passive inventory %d times, want 0", calls)
	}
}

func TestManagerInternalResourcesRouteUsesSnapshot(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	reader := &managerResourceReader{}
	h := NewNexusHandler(srv.auth)
	h.resources = nexus.NewResourceApplicationService(reader)
	h.managerInternal = true
	mux := http.NewServeMux()
	registerManagerInternalRoutes(mux, routeDependencies{server: srv, api: srv.api, nexusHandler: h})
	handler := srv.managerInternalBoundary(srv.withSecurityHeaders(withGzip(mux)))
	host := net.JoinHostPort("127.0.0.1", port)
	for range 2 {
		req := managerBoundaryRequest(http.MethodGet, host, "/api/v1/resources", "127.0.0.1:50123", "")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("manager inventory endpoint returned %d: %s", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Set-Cookie") != "" {
			t.Fatal("manager inventory request issued a reusable cookie")
		}
	}
	if calls := reader.managerCalls.Load(); calls != 1 {
		t.Fatalf("two Manager /resources requests triggered %d inventory discoveries, want 1", calls)
	}
}

// blockingManagerReader mimics account discovery: an ended context degrades to
// a disconnected account without reporting an error.
type blockingManagerReader struct {
	managerResourceReader
	started chan struct{}
	release chan struct{}
}

func (r *blockingManagerReader) ListManagerResourcesContext(ctx context.Context) ([]nexus.ProviderAccount, error) {
	r.managerCalls.Add(1)
	close(r.started)
	<-r.release
	return []nexus.ProviderAccount{{Provider: "codex", Profile: "team", Authenticated: ctx.Err() == nil}}, nil
}

func TestManagerInventorySurvivesTheRequestThatStartedIt(t *testing.T) {
	reader := &blockingManagerReader{started: make(chan struct{}), release: make(chan struct{})}
	handler := &NexusHandler{resources: nexus.NewResourceApplicationService(reader), managerInternal: true}

	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() {
		_, err := handler.listManagerResources(ctx)
		first <- err
	}()
	<-reader.started
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted caller returned %v, want context.Canceled", err)
	}
	close(reader.release)

	accounts, err := handler.listManagerResources(context.Background())
	if err != nil || len(accounts) != 1 || !accounts[0].Authenticated {
		t.Fatalf("another client received accounts=%+v err=%v, want the connected account", accounts, err)
	}
	if calls := reader.managerCalls.Load(); calls != 1 {
		t.Fatalf("inventory reads=%d, want 1 shared read", calls)
	}
}

func TestManagerInventoryDoesNotCacheAnEndedContext(t *testing.T) {
	reader := &managerResourceReader{}
	cache := &managerResourceCache{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	refresh := &managerResourceRefresh{done: make(chan struct{})}
	cache.load(ctx, nexus.NewResourceApplicationService(reader), refresh)
	if refresh.err == nil || !cache.loadedAt.IsZero() {
		t.Fatalf("partial inventory was cached: err=%v loadedAt=%v", refresh.err, cache.loadedAt)
	}
}

func TestWorkspaceResourcesReportIdentityVerification(t *testing.T) {
	verified := managerSyntheticAccount("verified", "acc_verified")
	warned := managerSyntheticAccount("warned", "acc_warned")
	warned.AccountWarning = "identity mismatch"
	fixture := newManagerSubscriptionFixture(t, verified, warned)
	rec := httptest.NewRecorder()
	fixture.handler.handleResourcesList(rec, httptest.NewRequest(http.MethodGet, "/api/v1/resources", nil))
	var body struct {
		Accounts []struct {
			Profile          string  `json:"profile"`
			Health           *string `json:"health"`
			IdentityVerified *bool   `json:"identity_verified"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Accounts) != 2 {
		t.Fatalf("accounts=%+v", body.Accounts)
	}
	for _, account := range body.Accounts {
		if account.IdentityVerified == nil || *account.IdentityVerified != (account.Profile == "verified") {
			t.Fatalf("%s identity_verified=%v", account.Profile, account.IdentityVerified)
		}
		if account.Health == nil {
			t.Fatalf("%s lost its Workspace fields: %s", account.Profile, rec.Body.String())
		}
	}
}
