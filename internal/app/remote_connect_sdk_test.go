package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

var refuseConnectSession = web.RemoteConnectServices{Open: func(string, string, string) (web.RemoteConnectSession, error) {
	return web.RemoteConnectSession{}, errors.New("unexpected remote session")
}, Push: &web.Server{}}

// The SDK host must never mint an identity during startup: enrollment is an
// explicit local owner action (`nexus tunnel provision`). This keeps the
// legacy remote access flow as the default and fails closed on a host without
// a durable identity.
func TestComposeRemoteConnectHostRequiresExplicitEnrollment(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	host, owner, err := composeRemoteConnectHostWithVault(ctx, &enrollmentTestVault{}, st, refuseConnectSession)
	if err == nil {
		t.Fatal("composition accepted a host without an enrolled identity")
	}
	if host != nil || owner != nil {
		t.Fatal("failed composition returned a partial host")
	}
	if !strings.Contains(err.Error(), "tunnel provision") {
		t.Fatalf("error does not name the explicit owner action: %v", err)
	}

	if _, err := localEnrollment(ctx, &enrollmentTestVault{}, st, false); err == nil {
		t.Fatal("read-only inspection provisioned an identity")
	}
}

// After the explicit owner enrollment, composition binds the durable
// identity, the sequence high-water mark and the owner API. The owner
// handler is transport-only and must fail closed for an unauthenticated
// local request instead of exposing pairing state.
func TestComposeRemoteConnectHostAfterEnrollment(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	vault := &enrollmentTestVault{}
	if _, err := localEnrollment(ctx, vault, st, true); err != nil {
		t.Fatalf("explicit enrollment: %v", err)
	}

	host, owner, err := composeRemoteConnectHostWithVault(ctx, vault, st, refuseConnectSession)
	if err != nil {
		t.Fatalf("composition after enrollment: %v", err)
	}
	if host == nil || owner == nil {
		t.Fatal("composition returned an incomplete host")
	}
	defer host.Deactivate()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/remote-connect/owner/state", nil)
	owner.ServeHTTP(rec, req)
	// The SDK owner handler is transport-only by design: Nexus enforces the
	// local owner session, origin and CSRF in front of it (see
	// remoteconnect_owner.go). This test only proves the transport is wired.
	if rec.Code != http.StatusOK {
		t.Fatalf("owner transport state status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "pairable") {
		t.Fatalf("owner transport state did not expose the pairing projection: %s", rec.Body.String())
	}
}

// The production composition boundary must install the ownership wrapper and
// the offline-owner fence. Tests that call composeRemoteConnectHostWithVault
// directly bypass both, so a regression removing the wrapper would otherwise
// stay green.
func TestComposeRemoteConnectHostInstallsOwnershipFence(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	vault := &enrollmentTestVault{}
	if _, err := localEnrollment(ctx, vault, st, true); err != nil {
		t.Fatalf("explicit enrollment: %v", err)
	}

	var held sync.Mutex
	lockCalls := 0
	lock := func() (func(), error) {
		lockCalls++
		if !held.TryLock() {
			return nil, errors.New("another installation owner")
		}
		return held.Unlock, nil
	}

	host, owner, err := composeRemoteConnectHostWithLock(ctx, st, vault, refuseConnectSession, lock)
	if err != nil {
		t.Fatalf("composition with lock: %v", err)
	}
	defer host.Deactivate()

	if _, ok := host.(*lockedRemoteConnectHost); !ok {
		t.Fatalf("composition did not install the ownership wrapper: %T", host)
	}
	if lockCalls != 0 {
		t.Fatal("composition acquired the installation lock before any session")
	}

	// An offline owner mutation must fail closed while another process owns
	// the installation.
	held.Lock()
	rec := httptest.NewRecorder()
	owner.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/remote-connect/owner/state", nil))
	held.Unlock()
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("offline owner reached the ledger while locked: status=%d", rec.Code)
	}

	// Once released, the same handler reaches the transport.
	rec = httptest.NewRecorder()
	owner.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/remote-connect/owner/state", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("offline owner could not acquire the released lock: status=%d", rec.Code)
	}
	if lockCalls < 2 {
		t.Fatalf("expected the owner path to consult the installation lock, got %d calls", lockCalls)
	}
}

func TestComposeRemoteConnectHostWithLockFailsClosedWithoutEnrollment(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	lockCalled := false
	host, owner, err := composeRemoteConnectHostWithLock(ctx, st, &enrollmentTestVault{}, refuseConnectSession, func() (func(), error) {
		lockCalled = true
		return func() {}, nil
	})
	if err == nil {
		t.Fatal("composition accepted a host without an enrolled identity")
	}
	if host != nil || owner != nil {
		t.Fatal("failed composition returned a partial host")
	}
	if lockCalled {
		t.Fatal("failed composition installed the ownership lock")
	}
}
