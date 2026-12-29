package scheduler

import (
	"context"
	"fmt"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// The independent golden policy for two healthy, idle accounts is to spend
// the largest remaining pool first, breaking an exact tie by profile name.
func TestRoutingGoldenCapacityGrid(t *testing.T) {
	for left := 10; left <= 100; left += 10 {
		for right := 10; right <= 100; right += 10 {
			t.Run(fmt.Sprintf("%03d-%03d", left, right), func(t *testing.T) {
				f := newOrderFixture(t, nil)
				f.add(t, "alpha", float64(left), nil)
				f.add(t, "beta", float64(right), nil)
				want := "alpha"
				if right > left {
					want = "beta"
				}
				got, err := f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
				if err != nil || got.SelectedProfile.Name != want || !got.routingParity {
					t.Fatalf("want %s, decision=%+v, err=%v", want, got, err)
				}
			})
		}
	}
}
func TestRankingKeepsExplicitHostPolicyOnDivergence(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) { cfg.Priorities = map[string]map[string]int{"agy": {"preferred": 1}} })
	f.add(t, "roomy", 90, nil)
	f.add(t, "preferred", 30, nil)
	got, err := f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil || got.SelectedProfile.Name != "preferred" || got.routingParity {
		t.Fatal("host priority must be preserved and divergence observed")
	}
}
