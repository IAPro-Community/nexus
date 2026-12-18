package web

import (
	"net/http"
	"net/http/httptest"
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
		t.Fatal("manager session must be recognised as manager-only")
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
		{http.MethodGet, "/api/v1/manager/report"},
		{http.MethodGet, "/api/v1/session"},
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
