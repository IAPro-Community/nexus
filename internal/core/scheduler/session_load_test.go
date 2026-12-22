package scheduler

import (
	"context"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

func TestOpenSessionsSpreadLaunchesAcrossAccounts(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "alpha", 80, nil)
	f.add(t, "beta", 60, nil)
	if got := f.pick(t); got != "alpha" {
		t.Fatalf("idle accounts: picked %q, want the one with more quota", got)
	}
	f.selector.SetSessionLoad(map[string]int{"agy:alpha": 1})
	if got := f.pick(t); got != "beta" {
		t.Fatalf("alpha has an open session: picked %q, want beta", got)
	}
	f.selector.SetSessionLoad(map[string]int{"agy:alpha": 1, "agy:beta": 1})
	if got := f.pick(t); got != "alpha" {
		t.Fatalf("equal load: picked %q, want the one with more quota", got)
	}
}

func TestOpenSessionsDoNotOutrankUserPriority(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) {
		cfg.Priorities = map[string]map[string]int{"agy": {"alpha": 1}}
	})
	f.add(t, "alpha", 40, nil)
	f.add(t, "beta", 90, nil)
	f.selector.SetSessionLoad(map[string]int{"agy:alpha": 3})
	if got := f.pick(t); got != "alpha" {
		t.Fatalf("picked %q, want the account the user prioritized", got)
	}
}

func TestBalancedSelectionAvoidsBusyAccounts(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "alpha", 80, nil)
	f.add(t, "beta", 60, nil)
	f.selector.SetSessionLoad(map[string]int{"agy:alpha": 2})
	res, err := f.selector.SelectNextBalancedProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil || res.SelectedProfile == nil || res.SelectedProfile.Name != "beta" {
		t.Fatalf("balanced selection=%+v err=%v, want beta", res, err)
	}
}
