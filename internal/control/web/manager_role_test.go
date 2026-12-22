package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A narrow manager session exists so a remote manager can read the account
// inventory and edit declared allocations *without* receiving workspace
// access. These tests are the security contract: the backend must refuse
// everything outside the manager allowlist, so hiding UI is never the control.
func TestManagerRoleIsConfinedToManagerAllowlist(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatalf("NewAuthManager: %v", err)
	}
	auth.SetTunnelActive(true)
	_, code, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleManager)
	if err != nil {
		t.Fatalf("IssueTunnelInvitationWithRole(manager): %v", err)
	}
	sess, ok := auth.ExchangeAccessCode(code, "example.trycloudflare.com")
	if !ok || sess == nil {
		t.Fatal("manager invitation must redeem successfully")
	}

	if got := sessionRole(sess); got != RoleManager {
		t.Fatalf("session role = %q, want %q", got, RoleManager)
	}
	if !sess.IsManagerOnly() {
		t.Fatal("manager session must be recognized as manager-only")
	}
	if sess.CanControl() {
		t.Fatal("a manager session must never control the workspace")
	}
	if !sess.CanManage() {
		t.Fatal("a manager session must be allowed to manage declared allocations")
	}

	// Routes that must be refused: terminals, agents, dispatch, files, system.
	denied := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/runtimes"},
		{http.MethodGet, "/api/v1/projects"},
		{http.MethodGet, "/api/v1/projects/prj_1"},
		{http.MethodPost, "/api/v1/projects/prj_1/shell"},
		{http.MethodGet, "/api/v1/agents/agent_1"},
		{http.MethodPost, "/api/v1/agents/agent_1/prompt"},
		{http.MethodGet, "/api/v1/events"},
		{http.MethodGet, "/api/v1/system/doctor"},
		{http.MethodGet, "/api/v1/system/info"},
		{http.MethodGet, "/api/v1/workspaces"},
		{http.MethodPost, "/api/v1/plans/plan_1/run"},
		{http.MethodGet, "/api/v1/maestro"},
		{http.MethodPost, "/api/v1/resources/refresh"},
		{http.MethodPut, "/api/v1/manager/report"},
		{http.MethodPut, "/api/v1/manager/history"},
		{http.MethodPut, "/api/v1/manager/subscriptions/history"},
		{http.MethodGet, "/api/v1/remote/devices"},
	}
	for _, tc := range denied {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		if enforceControl(sess, rec, req) {
			t.Errorf("%s %s must be refused for a manager session", tc.method, tc.path)
			continue
		}
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: status = %d, want 403", tc.method, tc.path, rec.Code)
		}
	}

	// Routes that must be allowed: the manager inventory and its read-only
	// evidence. GET and PUT on assignments are both required.
	allowed := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/manager/assignments"},
		{http.MethodPut, "/api/v1/manager/assignments"},
		{http.MethodGet, "/api/v1/manager/metrics"},
		{http.MethodGet, "/api/v1/manager/history"},
		{http.MethodGet, "/api/v1/manager/subscriptions"},
		{http.MethodGet, "/api/v1/manager/subscriptions/history"},
		{http.MethodPut, "/api/v1/manager/subscriptions"},
		{http.MethodPost, "/api/v1/manager/subscriptions/link"},
		{http.MethodGet, "/api/v1/manager/report"},
		{http.MethodGet, "/api/v1/session"},
		{http.MethodPost, "/api/v1/session/logout"},
		{http.MethodPost, "/api/v1/session/rotate"},
		{http.MethodGet, "/api/v1/capacity/status"},
		{http.MethodGet, "/api/v1/capacity/history"},
		{http.MethodGet, "/api/v1/cost/summary"},
		{http.MethodGet, "/api/v1/resources"},
	}
	for _, tc := range allowed {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		if !enforceControl(sess, rec, req) {
			t.Errorf("%s %s must be allowed for a manager session (status %d: %s)",
				tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// Exactness: a route that merely shares an allowed prefix must not inherit
	// manager access. A prefix rule would silently expose a future sibling
	// route to a restricted device without review.
	nearMisses := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/resources/refresh"},
		{http.MethodGet, "/api/v1/resources/select"},
		{http.MethodGet, "/api/v1/cost/summary/extra"},
		{http.MethodGet, "/api/v1/capacity/status/extra"},
		{http.MethodGet, "/api/v1/manager/report/extra"},
		{http.MethodGet, "/api/v1/manager/assignments/extra"},
		{http.MethodGet, "/api/v1/session/extra"},
		{http.MethodPost, "/api/v1/session/extra"},
	}
	for _, tc := range nearMisses {
		if managerPathAllowed(tc.path) {
			t.Errorf("%s shares a prefix with the manager allowlist and must stay denied", tc.path)
			continue
		}
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		if enforceControl(sess, rec, req) {
			t.Errorf("%s %s must be refused for a manager session", tc.method, tc.path)
			continue
		}
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: status = %d, want 403", tc.method, tc.path, rec.Code)
		}
	}
}

func TestManagerInternalMiddlewareIsCIDRScopedAndKeepsManagerOnlyRole(t *testing.T) {
	srv, err := NewServer(ServerOptions{
		Host: "127.0.0.1", Port: 0, NoOpen: true,
		ManagerInternal: true, ManagerAllowCIDRs: []string{"127.0.0.0/8"},
	})
	if err != nil {
		t.Fatalf("NewServer(manager internal): %v", err)
	}
	defer srv.Shutdown(context.Background())

	called := false
	protected := srv.managerInternalMiddleware(func(w http.ResponseWriter, r *http.Request) {
		called = true
		session := srv.auth.AuthenticateRequest(r)
		if session == nil || !session.IsManagerOnly() || !session.CanManage() || session.CanControl() {
			t.Errorf("unexpected network manager session: %+v", session)
		}
		if r.Header.Get("Cookie") != "" {
			t.Errorf("network manager test request unexpectedly carries a cookie")
		}
		w.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/api/v1/manager/report", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder := httptest.NewRecorder()
	protected.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent || !called {
		t.Fatalf("allowed manager request returned %d, called=%v", recorder.Code, called)
	}

	called = false
	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/api/v1/manager/report", nil)
	request.RemoteAddr = "192.168.1.12:50123"
	recorder = httptest.NewRecorder()
	protected.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || called {
		t.Fatalf("outside-CIDR request returned %d, called=%v", recorder.Code, called)
	}

	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/api/v1/projects", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder = httptest.NewRecorder()
	protected.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("workspace route returned %d, want 403", recorder.Code)
	}
}

func TestManagerInternalMutationRequiresSameOriginAndCSRF(t *testing.T) {
	srv, err := NewServer(ServerOptions{
		Host: "127.0.0.1", Port: 0, NoOpen: true,
		ManagerInternal: true, ManagerAllowCIDRs: []string{"127.0.0.0/8"},
	})
	if err != nil {
		t.Fatalf("NewServer(manager internal): %v", err)
	}
	defer srv.Shutdown(context.Background())
	protected := srv.managerInternalMiddleware(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodPut, "http://127.0.0.1:13000/api/v1/manager/assignments", strings.NewReader("{}"))
	request.RemoteAddr = "127.0.0.1:50123"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://127.0.0.1:13000")
	request.Header.Set(csrfHeaderName, srv.managerLANCSRF)
	recorder := httptest.NewRecorder()
	protected.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("valid manager mutation returned %d: %s", recorder.Code, recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodPut, "http://127.0.0.1:13000/api/v1/manager/assignments", strings.NewReader("{}"))
	request.RemoteAddr = "127.0.0.1:50123"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://attacker.invalid")
	request.Header.Set(csrfHeaderName, srv.managerLANCSRF)
	recorder = httptest.NewRecorder()
	protected.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("cross-origin manager mutation returned %d, want 403", recorder.Code)
	}
}

func TestManagerInternalSessionBootstrapDoesNotIssueReusableCookie(t *testing.T) {
	srv, err := NewServer(ServerOptions{
		Host: "127.0.0.1", Port: 0, NoOpen: true,
		ManagerInternal: true, ManagerAllowCIDRs: []string{"127.0.0.0/8"},
	})
	if err != nil {
		t.Fatalf("NewServer(manager internal): %v", err)
	}
	defer srv.Shutdown(context.Background())

	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/api/v1/session", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("manager session bootstrap returned %d: %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("Set-Cookie") != "" {
		t.Fatalf("passwordless manager bootstrap must not issue a reusable cookie: %s", recorder.Header().Get("Set-Cookie"))
	}
	var session struct {
		Authenticated bool   `json:"authenticated"`
		Role          string `json:"role"`
		CSRFToken     string `json:"csrf_token"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &session); err != nil {
		t.Fatalf("decode manager session: %v", err)
	}
	if !session.Authenticated || session.Role != RoleManager || session.CSRFToken != srv.managerLANCSRF {
		t.Fatalf("unexpected manager session bootstrap: %+v", session)
	}

	request = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:13000/api/v1/session/rotate", strings.NewReader("{}"))
	request.RemoteAddr = "127.0.0.1:50123"
	request.Header.Set("Origin", "http://127.0.0.1:13000")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(csrfHeaderName, srv.managerLANCSRF)
	recorder = httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Header().Get("Set-Cookie") != "" || !strings.Contains(recorder.Body.String(), `"role":"manager"`) {
		t.Fatalf("ephemeral manager session rotate returned %d, cookies=%q body=%s", recorder.Code, recorder.Header().Get("Set-Cookie"), recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:13000/api/v1/session/logout", strings.NewReader("{}"))
	request.RemoteAddr = "127.0.0.1:50123"
	request.Header.Set("Origin", "http://127.0.0.1:13000")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(csrfHeaderName, srv.managerLANCSRF)
	recorder = httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent || recorder.Header().Get("Set-Cookie") != "" {
		t.Fatalf("ephemeral manager logout returned %d and cookie=%q, want empty 204", recorder.Code, recorder.Header().Get("Set-Cookie"))
	}

	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/api/v1/workspaces", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder = httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("network manager access to workspace returned %d, want 401", recorder.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:13000/api/v1/tunnel/start", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder = httptest.NewRecorder()
	srv.handleTunnelStart(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("internal-only manager mode tunnel start returned %d, want 403", recorder.Code)
	}

	pageCalled := false
	pageGate := srv.managerInternalPageGate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		pageCalled = true
		w.WriteHeader(http.StatusOK)
	}))
	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder = httptest.NewRecorder()
	pageGate.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound || pageCalled {
		t.Fatalf("workspace SPA root returned %d and next=%v, want 404", recorder.Code, pageCalled)
	}

	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/index.html", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder = httptest.NewRecorder()
	pageGate.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound || pageCalled {
		t.Fatalf("direct workspace index returned %d and next=%v, want 404", recorder.Code, pageCalled)
	}

	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/bundle.js", nil)
	request.RemoteAddr = "192.168.1.45:50123"
	recorder = httptest.NewRecorder()
	pageGate.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || pageCalled {
		t.Fatalf("static asset from a peer outside the configured CIDR returned %d and next=%v, want 403", recorder.Code, pageCalled)
	}

	request = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:13000/bundle.js", nil)
	request.RemoteAddr = "127.0.0.1:50123"
	recorder = httptest.NewRecorder()
	pageGate.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !pageCalled {
		t.Fatalf("static asset from an allowed manager peer returned %d and next=%v, want 200", recorder.Code, pageCalled)
	}
}

// A manager invitation must not leak controller or viewer rights, and a
// controller session must keep its full access after the narrow role exists.
func TestManagerRoleDoesNotAffectOtherRoles(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatalf("NewAuthManager: %v", err)
	}
	auth.SetTunnelActive(true)

	_, viewerCode, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleViewer)
	if err != nil {
		t.Fatalf("viewer invitation: %v", err)
	}
	viewer, ok := auth.ExchangeAccessCode(viewerCode, "example.trycloudflare.com")
	if !ok || viewer == nil {
		t.Fatal("viewer invitation must redeem")
	}
	if viewer.CanManage() {
		t.Fatal("a viewer must not manage allocations")
	}
	if viewer.IsManagerOnly() {
		t.Fatal("a viewer is not a manager session")
	}

	_, controllerCode, err := auth.IssueTunnelInvitation("example.trycloudflare.com")
	if err != nil {
		t.Fatalf("controller invitation: %v", err)
	}
	controller, ok := auth.ExchangeAccessCode(controllerCode, "example.trycloudflare.com")
	if !ok || controller == nil {
		t.Fatal("controller invitation must redeem")
	}
	if !controller.CanControl() || !controller.CanManage() {
		t.Fatal("a controller must keep full control and manager access")
	}
	// A controller is not narrowed by the manager allowlist.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	if !enforceControl(controller, httptest.NewRecorder(), req) {
		t.Fatal("a controller must keep workspace access")
	}
}

// A manager-only session must be able to end itself through the real HTTP
// middleware (origin, CSRF and enforceControl), not only through the internal
// helper. Before the fix the route returned 403 and the restricted device had
// no way out before the idle TTL.
func TestManagerSessionCanEndItselfOverHTTP(t *testing.T) {
	srv := newStartedTestServer(t)
	srv.auth.SetTunnelActive(true)
	_, code, err := srv.auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleManager)
	if err != nil {
		t.Fatalf("manager invitation: %v", err)
	}
	sess, ok := srv.auth.ExchangeAccessCode(code, "example.trycloudflare.com")
	if !ok || sess == nil {
		t.Fatal("manager invitation must redeem")
	}
	origin := srv.URL()

	do := func(method, path string) *http.Response {
		req, reqErr := http.NewRequest(method, origin+path, nil)
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		req.Header.Set("Origin", origin)
		req.Header.Set(csrfHeaderName, sess.CSRFToken)
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sess.ID})
		resp, doErr := http.DefaultClient.Do(req)
		if doErr != nil {
			t.Fatal(doErr)
		}
		return resp
	}

	// The narrow role still cannot reach the workspace.
	if resp := do(http.MethodGet, "/api/v1/projects"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("manager must not read projects, got %d", resp.StatusCode)
	}

	resp := do(http.MethodPost, "/api/v1/session/logout")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("manager logout must revoke its own session, got %d", resp.StatusCode)
	}
	if srv.auth.SessionActive(sess.ID) {
		t.Fatal("session must be revoked after the manager logged out")
	}
}

// The unsupported-role guard must still reject unknown values, so a crafted
// invitation cannot invent a role with broader meaning later.
func TestUnknownRemoteRoleIsRejected(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatalf("NewAuthManager: %v", err)
	}
	auth.SetTunnelActive(true)
	if _, _, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", "admin"); err == nil {
		t.Fatal("unsupported roles must be rejected")
	}
}
