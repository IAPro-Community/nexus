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

	"github.com/IAPro-Community/nexus/internal/core/security"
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

func TestRemoteConnectInstallationRetriesBusyLock(t *testing.T) {
	var attempts atomic.Int32
	acquire := func() (func(), error) {
		if attempts.Add(1) < 3 {
			return nil, security.ErrRemotePresenceLockBusy
		}
		return func() {}, nil
	}
	host := &remoteOwnershipHost{started: make(chan struct{})}
	locked := &lockedRemoteConnectHost{RemoteConnectHost: host, lock: acquire}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- locked.Run(ctx, "https://fixture.trycloudflare.com", nil) }()
	select {
	case <-host.started:
	case <-ctx.Done():
		t.Fatal("busy lock was not retried before starting the presence")
	}
	if attempts.Load() < 3 {
		t.Fatalf("expected retries before acquiring, got %d attempts", attempts.Load())
	}
	cancel()
	<-done
}

func TestRemoteConnectInstallationFailsFastOnUnavailableLock(t *testing.T) {
	acquire := func() (func(), error) { return nil, errors.New("unsafe installation directory") }
	locked := &lockedRemoteConnectHost{
		RemoteConnectHost: &remoteOwnershipHost{started: make(chan struct{})},
		lock:              acquire,
	}
	start := time.Now()
	if err := locked.Run(context.Background(), "https://fixture.trycloudflare.com", nil); err == nil {
		t.Fatal("unavailable lock started the presence")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("non-retryable lock failure waited %s", elapsed)
	}
}

func TestRemoteConnectInstallationStopsRetryingOnCancel(t *testing.T) {
	acquire := func() (func(), error) { return nil, security.ErrRemotePresenceLockBusy }
	locked := &lockedRemoteConnectHost{
		RemoteConnectHost: &remoteOwnershipHost{started: make(chan struct{})},
		lock:              acquire,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := locked.Run(ctx, "https://fixture.trycloudflare.com", nil); err == nil {
		t.Fatal("canceled context acquired ownership")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("retry ignored the context deadline: %s", elapsed)
	}
}

func TestRemoteConnectSDKEnabledKillSwitch(t *testing.T) {
	t.Setenv("NEXUS_REMOTE_CONNECT_SDK", "0")
	if remoteConnectSDKEnabled() {
		t.Fatal("kill switch did not disable the SDK path")
	}
	t.Setenv("NEXUS_REMOTE_CONNECT_SDK", "")
	if !remoteConnectSDKEnabled() {
		t.Fatal("unset kill switch must keep the SDK path enabled")
	}
}
