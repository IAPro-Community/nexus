package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/lease"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// expiredHolder leaves behind what a launcher killed mid-handshake leaves: a
// held record, already past its TTL, that nobody will ever release.
func expiredHolder(t *testing.T, name, holder string) {
	t.Helper()
	store, _, err := launchStore()
	if err != nil {
		t.Fatal(err)
	}
	past, err := lease.New(store, func() time.Time { return time.Now().Add(-time.Hour) })
	if err != nil {
		t.Fatal(err)
	}
	key := lease.Key{OwnerID: "nexus-profile", Provider: "codex", AccountID: name}
	if _, err := past.Acquire(context.Background(), key, holder, 30*time.Second, 0); err != nil {
		t.Fatal(err)
	}
}

func TestReserveLaunchReclaimsOnlyProvenDeadOwner(t *testing.T) {
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	t.Setenv("IAPRO_SHARED_LEASE_DIR", "")

	dead := exec.Command(os.Args[0], "-test.run=^$")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	self, err := profilepolicy.ProcessStartGeneration(os.Getpid())
	if err != nil {
		self = 0
	}

	for _, tc := range []struct {
		name, holder string
		reclaimed    bool
	}{
		{"dead-owner", fmt.Sprintf("nexus-%d.1.aa", dead.Process.Pid), true},
		{"live-owner", fmt.Sprintf("nexus-%d.%d.aa", os.Getpid(), self), false},
		{"other-product", "calango-1.1.aa", false},
		{"no-identity", "nexus-fa616d9f6ea345f6e1b06b62c2e74a38", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expiredHolder(t, tc.name, tc.holder)
			guard, err := ReserveLaunch(context.Background(), "codex", tc.name, nil, nil)
			if !tc.reclaimed {
				if !errors.Is(err, lease.ErrReconcile) {
					t.Fatalf("err=%v, want ErrReconcile", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := guard.Finish(true); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOrphanedLeaseIsNotCountedAsLoad(t *testing.T) {
	t.Setenv("IAPRO_SHARED_LEASE_DIR", "")
	f := newOrderFixture(t, nil)
	f.add(t, "alpha", 80, nil)
	f.add(t, "beta", 70, nil)
	dead := exec.Command(os.Args[0], "-test.run=^$")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	store, _, err := launchStore()
	if err != nil {
		t.Fatal(err)
	}
	past, err := lease.New(store, func() time.Time { return time.Now().Add(-time.Hour) })
	if err != nil {
		t.Fatal(err)
	}
	key, err := launchKey("agy", f.candidates[0], f.accounts, false)
	if err != nil {
		t.Fatal(err)
	}
	holder := fmt.Sprintf("nexus-%d.1.aa", dead.Process.Pid)
	if _, err := past.Acquire(context.Background(), key, holder, 30*time.Second, 0); err != nil {
		t.Fatal(err)
	}
	res, err := f.selector.SelectReserved(context.Background(), "agy", f.candidates, f.accounts, func() (*SelectionResult, error) {
		return f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/orphan-ws", f.candidates, f.accounts, nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.SelectedProfile.Name; got != "alpha" {
		t.Fatalf("selected=%q, want alpha: a dead launcher's lease is not an open session", got)
	}
}
