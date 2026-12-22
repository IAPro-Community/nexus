package scheduler

import (
	"context"
	"os"
	"path/filepath"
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

func TestBalancedWithOpenSessionRotatesTiedProfilesByCursor(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "a", 80, nil)
	f.add(t, "b", 80, nil)
	f.add(t, "c", 80, nil)
	load := map[string]int{"agy:c": 1}
	want := []string{"a", "b", "a"}
	for i, expected := range want {
		// A fresh selector per call models separate launches/processes reading
		// only the persisted cursor, while one account stays busy.
		selector := NewSelector(config.NewDefaultConfig(), f.qEng, nil)
		selector.SetSessionLoad(load)
		res, err := selector.SelectNextBalancedProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
		if err != nil || res.SelectedProfile == nil {
			t.Fatalf("selection %d: err=%v res=%+v", i, err, res)
		}
		if res.SelectedProfile.Name != expected {
			t.Fatalf("selection %d = %q, want %q", i, res.SelectedProfile.Name, expected)
		}
	}
}

func TestBalancedWithOpenSessionSurvivesUnusableRotationState(t *testing.T) {
	for name, damage := range map[string]func(t *testing.T, path string){
		"truncated": func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte(`{"last_`), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"unreadable": func(t *testing.T, path string) {
			if err := os.Mkdir(path, 0o700); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newOrderFixture(t, nil)
			f.add(t, "a", 80, nil)
			f.add(t, "b", 60, nil)
			f.selector.SetSessionLoad(map[string]int{"agy:b": 1})
			dir, err := config.StateDir()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			damage(t, filepath.Join(dir, rotationStateFile))
			res, err := f.selector.SelectNextBalancedProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
			if err != nil || res == nil || res.SelectedProfile == nil || res.SelectedProfile.Name != "a" {
				t.Fatalf("selection=%+v err=%v, want the eligible account a", res, err)
			}
		})
	}
}
