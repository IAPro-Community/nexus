package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
