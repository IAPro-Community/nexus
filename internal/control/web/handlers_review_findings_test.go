package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReadOnlySessionCannotForceAProbe(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/updates?refresh=1&x=2", nil)
	if !enforceControl(&Session{Remote: true, Role: RoleViewer}, httptest.NewRecorder(), req) {
		t.Fatal("reading stays allowed")
	}
	if req.URL.Query().Has("refresh") || req.URL.Query().Get("x") != "2" {
		t.Fatalf("query = %q, want the refresh removed and the rest kept", req.URL.RawQuery)
	}
}

func TestOnlyUploadRoutesEscapeTheBodyLimit(t *testing.T) {
	for path, upload := range map[string]bool{
		"/api/v1/runtimes/r/attachments":                           true,
		"/api/v1/composer-sessions/c/attachments":                  true,
		"/api/v1/projects/p/workspace-chat/sessions/s/attachments": true,
		"/api/v1/voice/transcribe":                                 true,
		"/api/v1/workspaces":                                       false,
	} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(""))
		req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
		if isUpload(req) != upload {
			t.Errorf("isUpload(%s) = %v, want %v", path, !upload, upload)
		}
	}
}

func TestRotatingAReadOnlySessionDoesNotExtendIt(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	_, code, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	session, ok := auth.ExchangeAccessCode(code, "example.trycloudflare.com")
	if !ok {
		t.Fatal("pairing failed")
	}
	expires := session.ExpiresAt
	auth.clock = func() time.Time { return time.Now().Add(time.Hour) }
	next, err := auth.RotateSession(session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if next.ExpiresAt.After(expires) {
		t.Fatalf("a read-only device extended its own access: %s > %s", next.ExpiresAt, expires)
	}
}

func TestAGrantIsRevokedOnlyThroughItsProject(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	first := createCollisionProject(t, owner, srv.URL(), t.TempDir(), csrf)
	second := createCollisionProject(t, owner, srv.URL(), t.TempDir(), csrf)
	grant := createShareGrant(t, owner, srv.URL(), second, csrf)

	req, _ := http.NewRequest(http.MethodDelete, srv.URL()+"/api/v1/projects/"+first+"/shares/"+grant.ID, nil)
	req.Header.Set(csrfHeaderName, csrf)
	res, err := owner.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("revoke through another project = %d, want 404", res.StatusCode)
	}
}
