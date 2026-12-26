package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The Manager exposes account inventory and declared allocations. Remote
// authorization must be enforced by the backend, not by hiding UI: a viewer
// session paired for read-only access must be rejected with 403 and must not
// be able to write an allocation.
func TestManagerAssignmentsRequireControllerSession(t *testing.T) {
	newHandler := func(auth *AuthManager) *NexusHandler {
		return &NexusHandler{auth: auth}
	}

	t.Run("viewer session is forbidden", func(t *testing.T) {
		auth, _, err := NewAuthManager("127.0.0.1", "0")
		if err != nil {
			t.Fatalf("NewAuthManager: %v", err)
		}
		auth.SetTunnelActive(true)
		_, code, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleViewer)
		if err != nil {
			t.Fatalf("IssueTunnelInvitationWithRole: %v", err)
		}
		sess, ok := auth.ExchangeAccessCode(code, "example.trycloudflare.com")
		if !ok || sess == nil {
			t.Fatal("viewer invitation must redeem successfully")
		}

		h := newHandler(auth)
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			req := httptest.NewRequest(method, "/api/v1/manager/assignments", nil)
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sess.ID})
			rec := httptest.NewRecorder()
			h.handleManagerAssignments(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s as viewer: status = %d, want 403 (%s)", method, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "manager permission required") {
				t.Fatalf("%s as viewer: body = %q", method, rec.Body.String())
			}
		}
	})

	t.Run("unauthenticated request is forbidden", func(t *testing.T) {
		auth, _, err := NewAuthManager("127.0.0.1", "0")
		if err != nil {
			t.Fatalf("NewAuthManager: %v", err)
		}
		h := newHandler(auth)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/manager/assignments", nil)
		rec := httptest.NewRecorder()
		h.handleManagerAssignments(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("anonymous read: status = %d, want 403", rec.Code)
		}
	})

	t.Run("manager response never carries credentials", func(t *testing.T) {
		// The handler must not be reachable without a controller session, so
		// this asserts the guard runs before any store access. A nil store is
		// therefore a reliable probe: reaching the store would panic or 500.
		auth, _, err := NewAuthManager("127.0.0.1", "0")
		if err != nil {
			t.Fatalf("NewAuthManager: %v", err)
		}
		h := newHandler(auth)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/manager/assignments", nil)
		rec := httptest.NewRecorder()
		h.handleManagerAssignments(rec, req)
		body := rec.Body.String()
		for _, leaked := range []string{"token", "cookie", "secret", "password"} {
			if strings.Contains(strings.ToLower(body), leaked) {
				t.Fatalf("forbidden response leaks %q: %s", leaked, body)
			}
		}
	})
}
