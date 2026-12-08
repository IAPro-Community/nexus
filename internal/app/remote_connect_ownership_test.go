package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type remoteOwnershipHost struct {
	started chan struct{}
}

func (h *remoteOwnershipHost) Run(ctx context.Context, _ string, _ func(error)) error {
	close(h.started)
	<-ctx.Done()
	return ctx.Err()
}

func (*remoteOwnershipHost) ServeHTTP(http.ResponseWriter, *http.Request) {}
func (*remoteOwnershipHost) Deactivate()                                  {}

func TestRemoteConnectInstallationOwnership(t *testing.T) {
	var processLock sync.Mutex
	acquire := func() (func(), error) {
		if !processLock.TryLock() {
			return nil, errors.New("another installation owner")
		}
		return processLock.Unlock, nil
	}
	firstHost := &remoteOwnershipHost{started: make(chan struct{})}
	first := &lockedRemoteConnectHost{RemoteConnectHost: firstHost, lock: acquire}
	second := &lockedRemoteConnectHost{
		RemoteConnectHost: &remoteOwnershipHost{started: make(chan struct{})},
		lock:              acquire,
	}
	var ownerCalls atomic.Int32
	owner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ownerCalls.Add(1)
		w.WriteHeader(http.StatusNoContent)
	})
	request := func(h *lockedRemoteConnectHost) int {
		w := httptest.NewRecorder()
		h.ownerHandler(owner).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/remote-connect/owner/revoke", nil))
		return w.Code
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- first.Run(ctx, "https://fixture.trycloudflare.com", nil) }()
	select {
	case <-firstHost.started:
	case <-ctx.Done():
		t.Fatal("first installation did not acquire ownership")
	}
	if err := second.Run(ctx, "https://fixture.trycloudflare.com", nil); err == nil {
		t.Fatal("second runtime obtained active ownership")
	}
	if request(second) != http.StatusServiceUnavailable || ownerCalls.Load() != 0 {
		t.Fatal("offline owner in another process reached the ledger")
	}
	if request(first) != http.StatusNoContent || ownerCalls.Load() != 1 {
		t.Fatal("active owner could not reach its own ledger")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("ownership was not released")
	}
	if request(second) != http.StatusNoContent || ownerCalls.Load() != 2 {
		t.Fatal("offline owner could not acquire released ownership")
	}
}
