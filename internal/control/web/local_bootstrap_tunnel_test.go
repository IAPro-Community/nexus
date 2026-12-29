package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func tunnelBootstrap(srv *Server, host, remoteAddr string, headers map[string]string) (*httptest.ResponseRecorder, *Session) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/bootstrap", strings.NewReader(`{"token":"`+srv.bootstrap+`"}`))
	req.RemoteAddr = remoteAddr
	req.Host = host
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res := httptest.NewRecorder()
	srv.Handler().ServeHTTP(res, req)
	for _, c := range res.Result().Cookies() {
		if c.Name == sessionCookieName {
			next := httptest.NewRequest(http.MethodGet, "/", nil)
			next.AddCookie(c)
			return res, srv.auth.AuthenticateRequest(next)
		}
	}
	return res, nil
}

// With the connection always on, opening Nexus on the computer itself must
// keep working and keep the owner's permissions.
func TestLocalBootstrapKeepsOwnerWhileTunnelIsActive(t *testing.T) {
	srv := newLoopbackTestServer(t)
	srv.auth.SetTunnelActive(true)
	srv.auth.bootstrapCreatedAt = time.Now().Add(-remoteBootstrapTTL - time.Minute)
	for range 2 {
		res, sess := tunnelBootstrap(srv, loopbackHost(t, srv), "127.0.0.1:54321", nil)
		if res.Code != http.StatusOK || sess == nil || sess.Remote || !sess.NonPersistable {
			t.Fatalf("local login refused or treated as remote: %d %+v", res.Code, sess)
		}
		for _, c := range res.Result().Cookies() {
			if c.Name == sessionCookieName && c.Secure {
				t.Fatal("plain HTTP on loopback cannot keep a Secure cookie in every browser")
			}
		}
	}
	srv.auth.bootstrapCreatedAt = time.Now().Add(-loopbackBootstrapTTL - time.Second)
	if res, _ := tunnelBootstrap(srv, loopbackHost(t, srv), "127.0.0.1:54321", nil); res.Code != http.StatusUnauthorized {
		t.Fatalf("expired bootstrap accepted: %d", res.Code)
	}
}

// Everything that may come from outside keeps the one-time remote rules.
func TestProxiedBootstrapNeverBecomesLocalOwner(t *testing.T) {
	for name, header := range map[string]string{
		"cloudflare": "CF-Connecting-IP", "forwarded": "X-Forwarded-For", "standard": "Forwarded",
	} {
		t.Run(name, func(t *testing.T) {
			srv := newLoopbackTestServer(t)
			srv.auth.SetTunnelActive(true)
			host := loopbackHost(t, srv)
			headers := map[string]string{header: "192.0.2.1", "Origin": "https://" + host}
			res, sess := tunnelBootstrap(srv, host, "127.0.0.1:54321", headers)
			if res.Code != http.StatusOK || sess == nil || !sess.Remote {
				t.Fatalf("proxied login was not remote: %d %+v", res.Code, sess)
			}
			if res, _ := tunnelBootstrap(srv, loopbackHost(t, srv), "127.0.0.1:54321", headers); res.Code != http.StatusUnauthorized {
				t.Fatalf("proxied bootstrap was reusable: %d", res.Code)
			}
		})
	}
	srv := newLoopbackTestServer(t)
	for _, r := range []struct{ host, addr string }{
		{"example.trycloudflare.com", "127.0.0.1:1"}, {"127.0.0.1", "192.168.1.9:1"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host, req.RemoteAddr = r.host, r.addr
		if srv.auth.directLocalRequest(req) {
			t.Fatalf("%s from %s treated as local", r.host, r.addr)
		}
	}
}

// Adding a project works on the computer itself while connected, and never
// from a proxied request or a paired device.
func TestProjectRegistrationWhileTunnelIsActive(t *testing.T) {
	srv := newLoopbackTestServer(t)
	srv.auth.SetTunnelActive(true)
	h := NewNexusHandler(srv.auth)
	h.setHostFilesystemEnabled(true)
	h.setRemoteExposureProbe(func() bool { return true })
	_, local := tunnelBootstrap(srv, loopbackHost(t, srv), "127.0.0.1:54321", nil)
	remote, err := srv.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := srv.auth.AnnotateDevice(remote.ID, "Phone", "mobile"); !ok {
		t.Fatal("remote session unavailable")
	}
	for _, c := range []struct {
		name, session, host, proxy string
		want                       bool
	}{
		{"owner on this computer", local.ID, loopbackHost(t, srv), "", true},
		{"no session", "", loopbackHost(t, srv), "", false},
		{"paired device", remote.ID, loopbackHost(t, srv), "", false},
		{"through a proxy", local.ID, loopbackHost(t, srv), "192.0.2.1", false},
		{"tunnel host", local.ID, "example.trycloudflare.com", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/fs/browse?path="+t.TempDir(), nil)
			req.RemoteAddr, req.Host = "127.0.0.1:54321", c.host
			if c.session != "" {
				req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: c.session})
			}
			if c.proxy != "" {
				req.Header.Set("CF-Connecting-IP", c.proxy)
			}
			res := httptest.NewRecorder()
			h.handleFSBrowse(res, req)
			if (res.Code == http.StatusOK) != c.want {
				t.Fatalf("browse status=%d", res.Code)
			}
			if h.projectRegistrationAllowed(req) != c.want {
				t.Fatal("registration gate differs from the folder browser")
			}
			res = httptest.NewRecorder()
			h.handleFSMkdir(res, req)
			if res.Code != http.StatusForbidden {
				t.Fatalf("folder creation allowed while connected: %d", res.Code)
			}
		})
	}
}
