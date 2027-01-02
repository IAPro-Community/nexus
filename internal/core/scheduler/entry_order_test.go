package scheduler

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func wantEntryOrder(t *testing.T, f *orderFixture, want ...string) {
	t.Helper()
	res, err := f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Order, want) || res.SelectedProfile.Name != want[0] {
		t.Fatalf("order=%v selected=%s, want %v", res.Order, res.SelectedProfile.Name, want)
	}
}

func TestFreeAccountBeatsBusyOneWithMoreQuota(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "alpha", 98, nil)
	f.add(t, "beta", 71, nil)
	f.selector.SetSessionLoad(map[string]int{"agy:alpha": 1})
	wantEntryOrder(t, f, "beta", "alpha")

	res, err := f.selector.SelectNextBalancedProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil || res.SelectedProfile.Name != "beta" {
		t.Fatalf("balanced=%+v err=%v, want beta", res, err)
	}
	for _, ev := range res.Evaluations {
		if ev.Profile.Name == "alpha" && (ev.OpenSessions != 1 || ev.RemainingPercent == nil || *ev.RemainingPercent != 98) {
			t.Fatalf("alpha evidence: sessions=%d remaining=%v", ev.OpenSessions, ev.RemainingPercent)
		}
	}
}

func TestResetSoonDoesNotReorder(t *testing.T) {
	f := newOrderFixture(t, nil)
	soon, far := 2*time.Hour, 4*24*time.Hour
	f.add(t, "alpha", 98, &far)
	f.add(t, "beta", 82, &soon)
	wantEntryOrder(t, f, "alpha", "beta")

	res, err := f.selector.SelectNextBalancedProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil || res.SelectedProfile.Name != "alpha" {
		t.Fatalf("balanced=%+v err=%v, want alpha", res, err)
	}
}

func TestManySessionsNeverBeatPriority(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) {
		cfg.Priorities = map[string]map[string]int{"agy": {"alpha": 1}}
	})
	f.add(t, "alpha", 10, nil)
	f.add(t, "beta", 99, nil)
	f.selector.SetSessionLoad(map[string]int{"agy:alpha": 60})
	wantEntryOrder(t, f, "alpha", "beta")
}

// An account without measured quota stays out of the queue while another one
// has measured capacity, however busy that one is.
func TestUnmeasuredFreeAccountOrder(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "measuredBusy", 99, nil)
	f.add(t, "measuredFree", 10, nil)
	if err := f.qEng.SaveUsage(model.UsageSnapshot{ProviderID: "agy", ProfileID: "opaque", Status: model.UsageUnsupported}); err != nil {
		t.Fatal(err)
	}
	f.candidates = append(f.candidates, model.Profile{Provider: "agy", Name: "opaque"})
	f.accounts["opaque"] = model.AccountInfo{Authenticated: true, Health: model.HealthHealthy}
	f.selector.SetSessionLoad(map[string]int{"agy:measuredBusy": 1})
	wantEntryOrder(t, f, "measuredFree", "measuredBusy")
}

func TestDefaultOnlyBreaksTies(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) {
		cfg.Defaults = map[string]string{"agy": "zeta"}
	})
	f.add(t, "alpha", 87, nil)
	f.add(t, "zeta", 87, nil)
	f.add(t, "mid", 87.5, nil)
	wantEntryOrder(t, f, "mid", "zeta", "alpha")
}

func TestRejectedAccountsCarryWhy(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "ok", 50, nil)
	f.add(t, "loggedout", 90, nil)
	f.add(t, "off", 90, nil)
	f.add(t, "watch", 90, nil)
	f.accounts["loggedout"] = model.AccountInfo{Health: model.HealthHealthy}
	f.candidates[2].Disabled = true
	f.candidates[3].MonitoringOnly = true
	res, err := f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"loggedout": "NOT_AUTHENTICATED", "off": "DISABLED", "watch": "MONITORING_ONLY"}
	for _, ev := range res.Evaluations {
		if code, ok := want[ev.Profile.Name]; ok && string(ev.RejectReasonCode) != code {
			t.Fatalf("%s code=%q, want %s", ev.Profile.Name, ev.RejectReasonCode, code)
		}
	}
}

func TestBalancedRotatesTiedAccountsWithNegativePriority(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) {
		cfg.Priorities = map[string]map[string]int{"agy": {"a": -1, "b": -1}}
	})
	f.add(t, "a", 80, nil)
	f.add(t, "b", 80, nil)
	var got []string
	for range 4 {
		res, err := f.selector.SelectNextBalancedProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, res.SelectedProfile.Name)
	}
	if !slices.Equal(got, []string{"a", "b", "a", "b"}) {
		t.Fatalf("rotation=%v", got)
	}
}
