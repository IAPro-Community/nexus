package scheduler

import (
	"context"
	"slices"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func addCodex(t *testing.T, f *orderFixture, name, plan string, remaining float64) {
	t.Helper()
	if err := f.qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "codex", ProfileID: name, Status: model.UsageLive,
		Windows: []model.UsageWindow{{Kind: "weekly", RemainingPercent: &remaining}},
	}); err != nil {
		t.Fatal(err)
	}
	f.candidates = append(f.candidates, model.Profile{Provider: "codex", Name: name})
	f.accounts[name] = model.AccountInfo{Authenticated: true, Health: model.HealthHealthy, Plan: plan}
}

// A ChatGPT Pro plan carries several times the Codex usage of Plus, so its open
// sessions weigh less. Counted one for one, a Pro account with a few idle
// terminals was never chosen again, however much quota it had left.
func TestCodexProPlanSessionsWeighByCapacity(t *testing.T) {
	cases := []struct {
		name     string
		plan     string
		pro      int // sessions open on the large plan
		plus     int // sessions open on the Plus account
		selected string
	}{
		{"pro lite with 4 beats plus with 2", "ChatGPT Prolite", 4, 2, "large"},
		{"a free plus still enters first", "ChatGPT Prolite", 1, 0, "plus"},
		{"pro lite counts 6 as two, more than one", "ChatGPT Prolite", 6, 1, "plus"},
		{"pro carries more than pro lite", "ChatGPT Pro", 6, 1, "large"},
		{"plus against plus stays one for one", "ChatGPT Plus", 4, 2, "plus"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newOrderFixture(t, nil)
			addCodex(t, f, "large", c.plan, 91)
			addCodex(t, f, "plus", "ChatGPT Plus", 36)
			f.selector.SetSessionLoad(map[string]int{"codex:large": c.pro, "codex:plus": c.plus})
			res, err := f.selector.SelectBestProfile(context.Background(), "codex", "/tmp/plan-ws", f.candidates, f.accounts, nil)
			if err != nil {
				t.Fatal(err)
			}
			if res.SelectedProfile.Name != c.selected || res.Order[0] != c.selected {
				t.Fatalf("selected=%s order=%v, want %s first", res.SelectedProfile.Name, res.Order, c.selected)
			}
			for _, ev := range res.Evaluations {
				if ev.Profile.Name != "large" {
					continue
				}
				// The count shown to the person stays the real one.
				if ev.OpenSessions != c.pro {
					t.Fatalf("open sessions=%d, want %d", ev.OpenSessions, c.pro)
				}
				explained := slices.ContainsFunc(ev.Factors, func(factor ScoreFactor) bool { return factor.Code == "plan_capacity" })
				if want := c.plan != "ChatGPT Plus" && c.pro > 1; explained != want {
					t.Fatalf("plan explained=%v, want %v: %+v", explained, want, ev.Factors)
				}
			}
		})
	}
}
