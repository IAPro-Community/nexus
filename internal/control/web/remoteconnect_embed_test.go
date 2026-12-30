package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
)

func TestOnlyConnectMayFrameTheActiveTunnel(t *testing.T) {
	srv := connectTestServer(t)
	page := srv.withSecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	headers := func(host string) http.Header {
		w := httptest.NewRecorder()
		page.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil))
		return w.Header()
	}
	remote := headers("fixture.trycloudflare.com")
	if !strings.Contains(remote.Get("Content-Security-Policy"), "frame-ancestors "+connectAppOrigin+";") {
		t.Fatalf("Connect cannot frame the tunnel: %s", remote.Get("Content-Security-Policy"))
	}
	if remote.Get("X-Frame-Options") != "" {
		t.Fatal("X-Frame-Options would still block the Connect frame")
	}
	for _, host := range []string{"127.0.0.1:13000", "localhost:13000", "other.trycloudflare.com"} {
		h := headers(host)
		if !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none';") || h.Get("X-Frame-Options") != "DENY" {
			t.Fatalf("%s became frameable: %v", host, h)
		}
	}
}

// exchange posts a bootstrap token the way the framed page does.
func exchange(t *testing.T, srv *Server, token string, embedded bool) *http.Cookie {
	t.Helper()
	body, err := json.Marshal(map[string]any{"token": token, "embedded": embedded})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "https://fixture.trycloudflare.com/api/v1/auth/bootstrap", strings.NewReader(string(body)))
	r.RemoteAddr = "127.0.0.1:50000"
	r.Header.Set("Origin", connectTestURL)
	w := httptest.NewRecorder()
	srv.handleAuthBootstrap(w, r)
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == sessionCookieName {
			return cookie
		}
	}
	t.Fatalf("no session cookie: %d %s", w.Code, w.Body.String())
	return nil
}

func TestFramedConnectSessionGetsAPartitionedCookie(t *testing.T) {
	originpolicy.RegisterTunnelHost("fixture.trycloudflare.com")
	defer originpolicy.UnregisterTunnelHost("fixture.trycloudflare.com")
	srv := connectTestServer(t)
	open := func() string {
		opened, err := srv.OpenConnectSession(RoleController, "device", "")
		if err != nil {
			t.Fatal(err)
		}
		return connectToken(t, opened)
	}

	framed := exchange(t, srv, open(), true)
	if framed.SameSite != http.SameSiteNoneMode || !framed.Secure || !framed.Partitioned || !framed.HttpOnly {
		t.Fatalf("framed cookie = %+v", framed)
	}
	top := exchange(t, srv, open(), false)
	if top.SameSite != http.SameSiteStrictMode || top.Partitioned {
		t.Fatalf("top-level cookie = %+v", top)
	}
}

func TestOnlyConnectSessionsCanBeMarkedEmbedded(t *testing.T) {
	srv := connectTestServer(t)
	sess, err := srv.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if srv.auth.MarkEmbedded(sess.ID) || sess.Embedded {
		t.Fatal("a session that did not come from Connect was marked embedded")
	}
}
