package web

import (
	"net/http"
	"testing"
	"time"
)

// A service that stays up for days must keep letting the Desktop sign in.
func TestRenewedLocalBootstrapKeepsLocalSignInWorking(t *testing.T) {
	srv := newLoopbackTestServer(t)
	old := srv.BootstrapToken()
	srv.auth.bootstrapCreatedAt = time.Now().Add(-loopbackBootstrapTTL - time.Second)
	if err := srv.renewLocalBootstrap(); err != nil {
		t.Fatal(err)
	}
	state, err := ListenStateForURL(srv.URL())
	if err == nil && state.BootstrapToken == old {
		t.Fatal("the renewed token was not published")
	}
	if srv.BootstrapToken() == old {
		t.Fatal("token was not replaced")
	}
	if _, ok := srv.auth.ExchangeBootstrapToken(old); ok {
		t.Fatal("the replaced token still signs in")
	}
	for range 2 {
		if _, ok := srv.auth.ExchangeBootstrapToken(srv.BootstrapToken()); !ok {
			t.Fatal("the renewed token does not sign in locally")
		}
	}
}

func TestRenewedLocalBootstrapNeverPairsARemoteDevice(t *testing.T) {
	srv := newLoopbackTestServer(t)
	srv.auth.SetTunnelActive(true)
	if err := srv.renewLocalBootstrap(); err != nil {
		t.Fatal(err)
	}
	host := loopbackHost(t, srv)
	if res, sess := tunnelBootstrap(srv, host, "127.0.0.1:54321", nil); res.Code != http.StatusOK || sess == nil || sess.Remote {
		t.Fatalf("local sign-in refused: %d %+v", res.Code, sess)
	}
	headers := map[string]string{"X-Forwarded-For": "192.0.2.1", "Origin": "https://" + host}
	if res, _ := tunnelBootstrap(srv, host, "127.0.0.1:54321", headers); res.Code != http.StatusUnauthorized {
		t.Fatalf("a renewed local token paired a remote device: %d", res.Code)
	}
}
