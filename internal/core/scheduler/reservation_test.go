package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestSimultaneousLaunchesTakeDifferentAccounts(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "alpha", 80, nil)
	f.add(t, "beta", 70, nil)
	pick := func(launcher int) string {
		f.selector.launcherID = launcher
		res, err := f.selector.SelectReserved("agy", func() (*SelectionResult, error) {
			return f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
		})
		if err != nil {
			t.Fatal(err)
		}
		return res.SelectedProfile.Name
	}
	if got := pick(1); got != "alpha" {
		t.Fatalf("first launch=%q, want alpha", got)
	}
	if got := pick(2); got != "beta" {
		t.Fatalf("second launch=%q, want the account the first did not take", got)
	}
	// A launcher selecting again must not be pushed away by its own claim.
	if got := pick(2); got != "beta" {
		t.Fatalf("reselection=%q, want beta", got)
	}
	reservationNow = func() time.Time { return time.Now().Add(time.Hour) }
	t.Cleanup(func() { reservationNow = time.Now })
	if got := pick(3); got != "alpha" {
		t.Fatalf("after expiry=%q, want alpha", got)
	}
}
