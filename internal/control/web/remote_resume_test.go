package web

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestRemoteResumeOnStableOriginRotatesAndSurvivesRestart(t *testing.T) {
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", "nexus.stable-test.example")
	t.Setenv("NEXUS_TUNNEL_TOKEN", "eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ")
	originpolicy.RegisterTunnelHost("nexus.stable-test.example")
	defer originpolicy.UnregisterTunnelHost("nexus.stable-test.example")

	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Instance 1 pairs a remote device and issues a resume cookie.
	auth1, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	auth1.SetTunnelActive(true)
	srv1 := &Server{auth: auth1, api: NewAPIHandler(auth1), remoteResume: st}
	sess1, err := auth1.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	auth1.AnnotateDevice(sess1.ID, "Phone", "mobile")

	rec1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "https://nexus.stable-test.example/api/v1/auth/pair", nil)
	req1.Host = "nexus.stable-test.example"
	req1.TLS = &tls.ConnectionState{}
	srv1.maybeIssueRemoteResumeGrant(rec1, req1, sess1)

	var resumeCookie *http.Cookie
	for _, c := range rec1.Result().Cookies() {
		if c.Name == remoteResumeCookieName {
			resumeCookie = c
		}
	}
	if resumeCookie == nil || !resumeCookie.HttpOnly || !resumeCookie.Secure {
		t.Fatalf("expected HttpOnly+Secure resume cookie, got %+v", resumeCookie)
	}

	// Instance 2 simulates a restart: empty in-memory sessions, same SQLite store.
	auth2, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	auth2.SetTunnelActive(true)
	api2 := NewAPIHandler(auth2)
	srv2 := &Server{auth: auth2, api: api2, remoteResume: st}
	api2.resumeSession = srv2.tryResumeRemoteSession

	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "https://nexus.stable-test.example/api/v1/session", nil)
	req2.Host = "nexus.stable-test.example"
	req2.TLS = &tls.ConnectionState{}
	req2.AddCookie(resumeCookie)
	api2.handleSession(rec2, req2)

	var body struct {
		Authenticated bool   `json:"authenticated"`
		CSRFToken     string `json:"csrf_token"`
		Resumed       bool   `json:"resumed"`
	}
	if err := json.NewDecoder(rec2.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Authenticated || !body.Resumed || body.CSRFToken == "" {
		t.Fatalf("expected silent resume after restart, got %+v", body)
	}

	// Replay of the old resume cookie must fail and clear it.
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "https://nexus.stable-test.example/api/v1/session", nil)
	req3.Host = "nexus.stable-test.example"
	req3.TLS = &tls.ConnectionState{}
	req3.AddCookie(resumeCookie)
	api2.handleSession(rec3, req3)
	var replay struct {
		Authenticated bool `json:"authenticated"`
	}
	_ = json.NewDecoder(rec3.Body).Decode(&replay)
	if replay.Authenticated {
		t.Fatal("replayed resume cookie must be rejected")
	}

	// Quick Tunnel hostnames must never receive a resume cookie.
	recQuick := httptest.NewRecorder()
	reqQuick := httptest.NewRequest(http.MethodPost, "https://ephemeral.trycloudflare.com/api/v1/auth/pair", nil)
	reqQuick.Host = "ephemeral.trycloudflare.com"
	reqQuick.TLS = &tls.ConnectionState{}
	srv1.maybeIssueRemoteResumeGrant(recQuick, reqQuick, sess1)
	if len(recQuick.Result().Cookies()) != 0 {
		t.Fatal("ephemeral quick tunnel must not issue a resume cookie")
	}
	_ = context.Background()
}

func TestRemoteResumeRequiresVerifiedHTTPS(t *testing.T) {
	const host = "nexus.stable-test.example"
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", host)
	t.Setenv("NEXUS_TUNNEL_TOKEN", "eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ")
	originpolicy.RegisterTunnelHost(host)
	defer originpolicy.UnregisterTunnelHost(host)

	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	sess, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := auth.AnnotateDevice(sess.ID, "Phone", "mobile"); !ok {
		t.Fatal("remote session was not annotated")
	}
	srv := &Server{auth: auth, remoteResume: &resumeStoreFixture{}}

	for _, tc := range []struct {
		name       string
		remoteAddr string
		origin     string
		forwarded  string
	}{
		{name: "plain HTTP without Origin", remoteAddr: "192.0.2.20:43100"},
		{name: "forged HTTPS Origin from remote peer", remoteAddr: "192.0.2.20:43100", origin: "https://" + host},
		{name: "forwarded proto without trusted proxy", remoteAddr: "192.0.2.20:43100", forwarded: "https"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/v1/auth/pair", nil)
			req.Host = host
			req.RemoteAddr = tc.remoteAddr
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.forwarded != "" {
				req.Header.Set("X-Forwarded-Proto", tc.forwarded)
			}
			rec := httptest.NewRecorder()
			srv.maybeIssueRemoteResumeGrant(rec, req, sess)
			if got := rec.Result().Cookies(); len(got) != 0 {
				t.Fatalf("insecure request received resume bearer cookie: %+v", got)
			}
		})
	}

	t.Run("verified direct TLS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "https://"+host+"/api/v1/auth/pair", nil)
		req.Host = host
		req.TLS = &tls.ConnectionState{}
		rec := httptest.NewRecorder()
		srv.maybeIssueRemoteResumeGrant(rec, req, sess)
		if got := rec.Result().Cookies(); len(got) != 1 || got[0].Name != remoteResumeCookieName || !got[0].Secure {
			t.Fatalf("verified TLS did not receive resume bearer cookie: %+v", got)
		}
	})

	t.Run("trusted local TLS proxy", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/v1/auth/pair", nil)
		req.Host = host
		req.RemoteAddr = "127.0.0.1:43100"
		req.Header.Set("Origin", "https://"+host)
		rec := httptest.NewRecorder()
		srv.maybeIssueRemoteResumeGrant(rec, req, sess)
		if got := rec.Result().Cookies(); len(got) != 1 || got[0].Name != remoteResumeCookieName || !got[0].Secure {
			t.Fatalf("trusted local TLS proxy did not receive resume bearer cookie: %+v", got)
		}
	})
}

func TestBootstrapAndPairRejectUnverifiedRemoteHTTPBeforeConsumingInvitation(t *testing.T) {
	const host = "nexus.stable-test.example"
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", host)
	t.Setenv("NEXUS_TUNNEL_TOKEN", "eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ")
	originpolicy.RegisterTunnelHost(host)
	defer originpolicy.UnregisterTunnelHost(host)

	for _, endpoint := range []string{"bootstrap", "pair"} {
		t.Run(endpoint, func(t *testing.T) {
			auth, _, err := NewAuthManager("127.0.0.1", "13000")
			if err != nil {
				t.Fatal(err)
			}
			auth.SetTunnelActive(true)
			token, code, err := auth.IssueTunnelInvitation(host)
			if err != nil {
				t.Fatal(err)
			}
			resumeStore := &resumeStoreFixture{}
			srv := &Server{auth: auth, remoteResume: resumeStore}
			var body string
			var handler http.HandlerFunc
			if endpoint == "bootstrap" {
				body = `{"token":"` + token + `"}`
				handler = srv.handleAuthBootstrap
			} else {
				body = `{"code":"` + code + `"}`
				handler = srv.handleAuthPair
			}
			req := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/v1/auth/"+endpoint,
				strings.NewReader(body))
			req.Host = host
			req.RemoteAddr = "192.0.2.20:43100"
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != http.StatusUpgradeRequired {
				t.Fatalf("pairing status=%d body=%s", rec.Code, rec.Body.String())
			}
			for _, cookie := range rec.Result().Cookies() {
				if cookie.Name == remoteResumeCookieName {
					t.Fatalf("%s issued a long-lived resume bearer over unverified HTTP", endpoint)
				}
			}
			if resumeStore.createCalls != 0 {
				t.Fatalf("%s persisted %d resume grants over unverified HTTP", endpoint, resumeStore.createCalls)
			}
			if endpoint == "bootstrap" {
				if sess, ok := auth.ExchangeBootstrapTokenForHost(token, host); !ok || sess == nil {
					t.Fatal("rejected HTTP bootstrap consumed the one-time token")
				}
			} else if sess, ok := auth.ExchangeAccessCode(code, host); !ok || sess == nil {
				t.Fatal("rejected HTTP pairing consumed the access code")
			}
		})
	}
}

type resumeStoreFixture struct {
	revokeErr    error
	consumeCalls int
	createCalls  int
}

func (f *resumeStoreFixture) CreateRemoteResumeGrant(context.Context, store.RemoteResumeGrant) error {
	f.createCalls++
	return nil
}

func (f *resumeStoreFixture) ConsumeAndRotateRemoteResumeGrant(context.Context, string, string, string, int64, int64) (store.RemoteResumeGrant, error) {
	f.consumeCalls++
	return store.RemoteResumeGrant{}, errors.New("not configured")
}

func (f *resumeStoreFixture) RevokeRemoteResumeGrantsByDevice(context.Context, string, int64) error {
	return f.revokeErr
}

func (f *resumeStoreFixture) RevokeRemoteResumeGrantsByConnectDevice(context.Context, string, int64) error {
	return f.revokeErr
}

func TestRemoteResumeRevocationFailureIsNotReportedAsSuccess(t *testing.T) {
	storeFailure := errors.New("sqlite unavailable")
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	hostSession, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	remoteSession, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := auth.AnnotateDevice(remoteSession.ID, "Phone", "mobile"); !ok {
		t.Fatal("remote session was not annotated")
	}
	srv := &Server{auth: auth, remoteResume: &resumeStoreFixture{revokeErr: storeFailure}}

	deviceRequest := httptest.NewRequest(http.MethodDelete, "/api/v1/remote/devices?device_id="+remoteSession.DeviceID, nil)
	deviceRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: hostSession.ID})
	deviceResponse := httptest.NewRecorder()
	srv.handleRemoteDevices(deviceResponse, deviceRequest)
	if deviceResponse.Code != http.StatusServiceUnavailable || strings.Contains(deviceResponse.Body.String(), `"revoked"`) {
		t.Fatalf("persistent revocation failure looked successful: status=%d body=%s", deviceResponse.Code, deviceResponse.Body.String())
	}
	if auth.SessionActive(remoteSession.ID) {
		t.Fatal("failed persistent revocation should still invalidate the in-memory session")
	}

	remoteConnectResponse := httptest.NewRecorder()
	owner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"revoked":true}`))
	})
	srv.serveRemoteConnectOwner(owner, remoteConnectResponse, httptest.NewRequest(http.MethodPost,
		remoteConnectOwnerPath+"revoke", strings.NewReader(`{"device_id":"phone"}`)))
	if remoteConnectResponse.Code != http.StatusServiceUnavailable || strings.Contains(remoteConnectResponse.Body.String(), `"revoked":true`) {
		t.Fatalf("Remote Connect persistent revocation failure looked successful: status=%d body=%s", remoteConnectResponse.Code, remoteConnectResponse.Body.String())
	}

	logoutSession, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := auth.AnnotateDevice(logoutSession.ID, "Phone", "mobile"); !ok {
		t.Fatal("logout remote session was not annotated")
	}
	logoutRequest := httptest.NewRequest(http.MethodPost, "/api/v1/session/logout", nil)
	logoutRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: logoutSession.ID})
	logoutResponse := httptest.NewRecorder()
	srv.handleSessionLogout(logoutResponse, logoutRequest)
	if logoutResponse.Code != http.StatusServiceUnavailable {
		t.Fatalf("logout persistent revocation failure status=%d body=%s", logoutResponse.Code, logoutResponse.Body.String())
	}
	if auth.SessionActive(logoutSession.ID) {
		t.Fatal("logout must still remove the in-memory session when store revocation fails")
	}
}

func TestRemoteResumeDoesNotRotateOverUnverifiedHTTP(t *testing.T) {
	const host = "nexus.stable-test.example"
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", host)
	t.Setenv("NEXUS_TUNNEL_TOKEN", "eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ")
	originpolicy.RegisterTunnelHost(host)
	defer originpolicy.UnregisterTunnelHost(host)

	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	store := &resumeStoreFixture{}
	srv := &Server{auth: auth, remoteResume: store}
	req := httptest.NewRequest(http.MethodGet, "http://"+host+"/api/v1/session", nil)
	req.Host = host
	req.RemoteAddr = "192.0.2.20:43100"
	req.Header.Set("Origin", "https://"+host)
	req.AddCookie(&http.Cookie{Name: remoteResumeCookieName, Value: strings.Repeat("a", 64)})
	rec := httptest.NewRecorder()
	if sess, ok := srv.tryResumeRemoteSession(rec, req); ok || sess != nil {
		t.Fatal("resume token was accepted over unverified HTTP")
	}
	if store.consumeCalls != 0 {
		t.Fatalf("insecure request consumed or rotated a token %d times", store.consumeCalls)
	}
}
