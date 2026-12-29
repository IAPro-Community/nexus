package scheduler

import (
	"context"
	"errors"
	"github.com/IAPro-Community/IAPro-SDK/lease"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"path/filepath"
	"testing"
	"time"
)

func TestSimultaneousLaunchesTakeDifferentAccounts(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "alpha", 80, nil)
	f.add(t, "beta", 70, nil)
	pick := func() string {

		res, err := f.selector.SelectReserved(context.Background(), "agy", f.candidates, f.accounts, func() (*SelectionResult, error) {
			return f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
		})
		if err != nil {
			t.Fatal(err)
		}
		return res.SelectedProfile.Name
	}
	if got := pick(); got != "alpha" {
		t.Fatalf("first launch=%q, want alpha", got)
	}
	guard, err := ReserveLaunch(context.Background(), "agy", "alpha", f.candidates, f.accounts)
	if err != nil {
		t.Fatal(err)
	}
	if got := pick(); got != "beta" {
		t.Fatalf("second launch=%q, want the account the first did not take", got)
	}
	if _, err := ReserveLaunch(context.Background(), "agy", "alpha", f.candidates, f.accounts); !errors.Is(err, lease.ErrBusy) {
		t.Fatalf("second launch: %v", err)
	}
	if err := guard.Finish(true); err != nil {
		t.Fatal(err)
	}
	if got := pick(); got != "alpha" {
		t.Fatalf("after handshake=%s", got)
	}
}

func TestSharedCalangoNexusDispatch(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "private")
	t.Setenv("IAPRO_SHARED_LEASE_DIR", dir)
	store, err := lease.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	calango, err := lease.New(store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "calango", AccountID: "physical", IdentityVersion: "v1"}
	key := lease.PhysicalKey("owner", scope)
	scope.ProfileID = "nexus"
	scope.IdentityVersion = "v2"
	accounts := map[string]model.AccountInfo{"nexus": {AccountScope: scope}}
	if _, err := ReserveLaunch(ctx, "codex", "nexus", nil, nil); err == nil {
		t.Fatal("shared storage accepted no identity")
	}
	first, err := calango.AcquireManaged(ctx, key, "calango", lease.ManagedOptions{TTL: time.Minute, RenewEvery: time.Second, StoreTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ReserveLaunch(ctx, "codex", "nexus", nil, accounts); !errors.Is(err, lease.ErrBusy) {
		t.Fatalf("alias bypass: %v", err)
	}
	if err = first.Finish(true); err != nil {
		t.Fatal(err)
	}
	second, err := ReserveLaunch(ctx, "codex", "nexus", nil, accounts)
	if err != nil {
		t.Fatal(err)
	}
	if second.Fence() <= first.Fence() {
		t.Fatal("non-monotonic fence")
	}
	if _, err = calango.Acquire(ctx, key, "calango", time.Minute, 0); !errors.Is(err, lease.ErrBusy) {
		t.Fatalf("concurrent admission: %v", err)
	}
	if err = second.Finish(true); err != nil {
		t.Fatal(err)
	}
}
