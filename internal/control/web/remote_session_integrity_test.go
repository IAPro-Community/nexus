package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
)

func TestRemoteRotationPreservesDeviceAndRole(t *testing.T) {
	a, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	a.SetTunnelActive(true)
	token, _, err := a.IssueTunnelInvitationWithRole("example.trycloudflare.com", RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	old, ok := a.ExchangeBootstrapTokenForHost(token, "example.trycloudflare.com")
	if !ok {
		t.Fatal("pairing failed")
	}
	device, ok := a.AnnotateDevice(old.ID, "Phone", "mobile")
	if !ok {
		t.Fatal("annotation failed")
	}
	revoked, cleanup, ok := a.WatchSession(old.ID)
	defer cleanup()
	if !ok {
		t.Fatal("session not active")
	}
	next, err := a.RotateSession(old.ID)
	if err != nil {
		t.Fatal(err)
	}
	if next.ID == old.ID || next.CSRFToken == old.CSRFToken || !next.Remote || !next.NonPersistable ||
		next.DeviceID != device || next.DeviceLabel != "Phone" || next.DeviceKind != "mobile" ||
		next.Role != RoleViewer || next.CanControl() {
		t.Fatal("rotation changed remote authorization or failed to renew credentials")
	}
	select {
	case <-revoked:
		t.Fatal("rotation interrupted an already-open session watcher")
	default:
	}
	if _, err := a.RotateSession(old.ID); err == nil {
		t.Fatal("revoked session could rotate again")
	}
	if !a.RevokeDevice(device) || a.SessionActive(next.ID) {
		t.Fatal("device revocation did not reach renewed session")
	}
	select {
	case <-revoked:
	default:
		t.Fatal("device revocation did not invalidate the old session watcher")
	}
}

func TestTunnelStopRevokesRemoteSessionsOnly(t *testing.T) {
	a, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	local, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	a.SetTunnelActive(true)
	remote, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.AnnotateDevice(remote.ID, "Phone", "mobile"); !ok {
		t.Fatal("annotation failed")
	}
	ch, cleanup, ok := a.WatchSession(remote.ID)
	defer cleanup()
	if !ok {
		t.Fatal("remote session not active")
	}
	a.SetTunnelActive(false)
	if a.SessionActive(remote.ID) || !a.SessionActive(local.ID) {
		t.Fatal("tunnel stop failed to isolate remote sessions")
	}
	select {
	case <-ch:
	default:
		t.Fatal("remote connection watcher not closed")
	}
}

func TestRevokeDeviceClosesAllBoundSessions(t *testing.T) {
	a, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	a.SetTunnelActive(true)
	first, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	id, ok := a.AnnotateDevice(first.ID, "Phone", "mobile")
	if !ok {
		t.Fatal("annotation failed")
	}
	second, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	second.Remote = true
	second.NonPersistable = true
	second.DeviceID = id
	second.Role = RoleController
	a.mu.Unlock()
	if !a.RevokeDevice(id) || a.SessionActive(first.ID) || a.SessionActive(second.ID) {
		t.Fatal("revocation left a session bound to the device")
	}
}

func TestTunnelManagementRequiresLocalOwner(t *testing.T) {
	const host = "owner-test.trycloudflare.com"
	originpolicy.RegisterTunnelHost(host)
	defer originpolicy.UnregisterTunnelHost(host)
	a, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	local, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	a.SetTunnelActive(true)
	remote, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.AnnotateDevice(remote.ID, "Phone", "mobile"); !ok {
		t.Fatal("annotation failed")
	}
	s := &Server{auth: a}
	h := s.authMiddleware(s.requireLocalTunnelOwner(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		name string
		url  string
		sess *Session
		want int
	}{
		{"local owner", "http://127.0.0.1", local, http.StatusNoContent},
		{"remote controller", "https://" + host, remote, http.StatusForbidden},
		{"remote controller on local origin", "http://127.0.0.1", remote, http.StatusForbidden},
		{"owner token on public origin", "https://" + host, local, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tc.url+"/api/v1/tunnel/invite", nil)
			r.Header.Set("Origin", tc.url)
			r.Header.Set(csrfHeaderName, tc.sess.CSRFToken)
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tc.sess.ID})
			w := httptest.NewRecorder()
			h(w, r)
			if w.Code != tc.want {
				t.Fatalf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
}
