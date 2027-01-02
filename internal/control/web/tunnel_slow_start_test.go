package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Publishing the address can outlive the request that asked for it: the page
// gets an answer, the startup continues, and Stop still cancels it.
func TestSlowTunnelStartOutlivesItsRequest(t *testing.T) {
	t.Setenv(tunnelTokenEnv, "")
	t.Setenv(tunnelHostnameEnv, "")
	started, wait := startQuickTunnel, tunnelStartResponseWait
	t.Cleanup(func() { startQuickTunnel, tunnelStartResponseWait = started, wait })
	tunnelStartResponseWait = 20 * time.Millisecond
	launched := make(chan context.Context, 1)
	startQuickTunnel = func(ctx context.Context, _ int) (*Tunnel, error) {
		launched <- ctx
		<-ctx.Done()
		return nil, ctx.Err()
	}
	srv := newLoopbackTestServer(t)
	reqCtx, leave := context.WithCancel(context.Background())
	res := httptest.NewRecorder()
	srv.handleTunnelStart(res, httptest.NewRequest(http.MethodPost, "/api/v1/tunnel/start", nil).WithContext(reqCtx))
	var body TunnelStatusResponse
	if res.Code != http.StatusAccepted || json.Unmarshal(res.Body.Bytes(), &body) != nil || !body.Starting {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	startup := <-launched
	leave()
	if startup.Err() != nil {
		t.Fatal("leaving the page canceled the startup")
	}
	srv.handleTunnelStop(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/tunnel/stop", nil))
	select {
	case <-startup.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("stop did not cancel the startup")
	}
}

func TestReadinessTimeoutFollowsTheTransport(t *testing.T) {
	if (&Tunnel{URL: "https://a.trycloudflare.com"}).ReadinessTimeout() != quickTunnelReadinessTimeout {
		t.Fatal("a Quick Tunnel must wait for slow DNS publication")
	}
	if (&Tunnel{URL: "https://nexus.example.com"}).ReadinessTimeout() != tunnelReadinessTimeout {
		t.Fatal("a named tunnel must fail fast")
	}
}
