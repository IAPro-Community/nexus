package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type remoteHostFixture struct {
	started     chan struct{}
	deactivated atomic.Int32
	requests    atomic.Int32
}

func (h *remoteHostFixture) Run(ctx context.Context, _ string, _ func(error)) error {
	close(h.started)
	<-ctx.Done()
	return ctx.Err()
}

func (h *remoteHostFixture) Deactivate() { h.deactivated.Add(1) }

func (h *remoteHostFixture) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	h.requests.Add(1)
	w.WriteHeader(http.StatusNoContent)
}

func TestRemoteConnectHostFollowsTunnelLifecycle(t *testing.T) {
	const address = "https://fixture.trycloudflare.com"
	host := &remoteHostFixture{started: make(chan struct{})}
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	server := &Server{auth: auth, tunnelHost: extractTunnelHost(address), remotePresence: host, remoteConnect: host}
	request := func(url string) int {
		res := httptest.NewRecorder()
		server.handleRemoteConnectStream(res, httptest.NewRequest(http.MethodGet, url+remoteConnectStreamPath, nil))
		return res.Code
	}
	if request(address) != http.StatusServiceUnavailable {
		t.Fatal("inactive stream accepted")
	}
	tunnel := &Tunnel{URL: address}
	if err := server.AttachExternalTunnel(tunnel); err != nil {
		t.Fatal(err)
	}
	select {
	case <-host.started:
	case <-time.After(2 * time.Second):
		t.Fatal("SDK host was not started")
	}
	if request("https://other.trycloudflare.com") != http.StatusServiceUnavailable {
		t.Fatal("foreign host reached SDK stream")
	}
	if request(address) != http.StatusNoContent || host.requests.Load() != 1 {
		t.Fatal("owned host did not reach SDK stream")
	}
	tunnel.OnExit()
	if host.deactivated.Load() != 1 || request(address) != http.StatusServiceUnavailable {
		t.Fatal("tunnel exit left admission active")
	}
	tm := server.tunnelManager()
	tm.mu.Lock()
	done := tm.presenceDone
	tm.mu.Unlock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SDK host did not stop")
	}
}

func TestRemoteConnectRejectsDuplicatePresenceOwner(t *testing.T) {
	host := &remoteHostFixture{}
	if server, err := NewServer(ServerOptions{RemotePresence: host, RemoteConnect: host}); err == nil || server != nil {
		t.Fatal("two presence owners accepted")
	}
}
