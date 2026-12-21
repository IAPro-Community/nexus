package fallback

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

// TestMonitoringExecutionMatrix covers the fallback executor entrypoint. The
// explicit profile, each candidate and an alias of a marked profile are all
// resolved before dispatch, and none of them may reach runFn.
func TestMonitoringExecutionMatrix(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())

	mark := func(t *testing.T, provider, name string) {
		t.Helper()
		root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
		if err := os.MkdirAll(root, 0o700); err != nil {
			t.Fatalf("create profile root %s: %v", root, err)
		}
		if err := profilepolicy.SetMonitoringOnly(provider, name, true); err != nil {
			t.Fatalf("mark %s:%s: %v", provider, name, err)
		}
	}

	cfg := config.NewDefaultConfig()
	qEng := quota.NewEngine(5 * time.Minute)
	cd := cooldown.NewTracker()
	exec := NewExecutor(scheduler.NewSelector(cfg, qEng, cd), cd)

	candidates := []model.Profile{
		{Provider: "codex", Name: "work"},
		{Provider: "codex", Name: "work-alias"},
		{Provider: "codex", Name: "other"},
	}
	accounts := map[string]model.AccountInfo{
		"work":       {Authenticated: true, Health: model.HealthHealthy},
		"work-alias": {Authenticated: true, Health: model.HealthHealthy},
		"other":      {Authenticated: true, Health: model.HealthHealthy},
	}

	t.Run("explicit monitoring profile never dispatches", func(t *testing.T) {
		mark(t, "codex", "work")
		dispatched := 0
		err := exec.RunWithFallback(context.Background(), "codex", t.TempDir(), "work", candidates, accounts, false,
			func(model.Profile) (model.Failure, error) {
				dispatched++
				return model.Failure{Kind: model.FailureNone}, nil
			})
		if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("expected monitoring rejection, got %v", err)
		}
		if dispatched != 0 {
			t.Fatalf("monitoring profile must not dispatch work, got %d dispatches", dispatched)
		}
	})

	t.Run("alias profile keeps its own policy", func(t *testing.T) {
		dispatched := 0
		err := exec.RunWithFallback(context.Background(), "codex", t.TempDir(), "work-alias", candidates, accounts, false,
			func(p model.Profile) (model.Failure, error) {
				dispatched++
				if p.Name != "work-alias" {
					t.Errorf("dispatched profile = %q, want work-alias", p.Name)
				}
				return model.Failure{Kind: model.FailureNone}, nil
			})
		if err != nil {
			t.Fatalf("alias profile must stay executable: %v", err)
		}
		if dispatched != 1 {
			t.Fatalf("alias profile dispatch count = %d, want 1", dispatched)
		}
	})

	t.Run("other profile remains executable with marker active elsewhere", func(t *testing.T) {
		dispatched := 0
		err := exec.RunWithFallback(context.Background(), "codex", t.TempDir(), "other", candidates, accounts, false,
			func(model.Profile) (model.Failure, error) {
				dispatched++
				return model.Failure{Kind: model.FailureNone}, nil
			})
		if err != nil {
			t.Fatalf("unmarked profile must run: %v", err)
		}
		if dispatched != 1 {
			t.Fatalf("unmarked profile dispatch count = %d, want 1", dispatched)
		}
	})
}
