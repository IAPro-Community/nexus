package scheduler

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

type orderFixture struct {
	selector   *Selector
	qEng       *quota.Engine
	candidates []model.Profile
	accounts   map[string]model.AccountInfo
}

func newOrderFixture(t *testing.T, mutate func(*config.Config)) *orderFixture {
	t.Helper()
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	cfg := config.NewDefaultConfig()
	if mutate != nil {
		mutate(&cfg)
	}
	qEng := quota.NewEngine(5 * time.Minute)
	return &orderFixture{
		selector: NewSelector(cfg, qEng, cooldown.NewTracker()),
		qEng:     qEng,
		accounts: map[string]model.AccountInfo{},
	}
}

// add registers a healthy authenticated agy account with a single 5h window.
func (f *orderFixture) add(t *testing.T, name string, remaining float64, resetIn *time.Duration) {
	t.Helper()
	window := model.UsageWindow{Kind: "5h", RemainingPercent: &remaining}
	if resetIn != nil {
		reset := time.Now().Add(*resetIn)
		window.ResetTime = &reset
	}
	if err := f.qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "agy", ProfileID: name, Status: model.UsageLive,
		Windows: []model.UsageWindow{window},
	}); err != nil {
		t.Fatal(err)
	}
	f.candidates = append(f.candidates, model.Profile{Provider: "agy", Name: name})
	f.accounts[name] = model.AccountInfo{Authenticated: true, Health: model.HealthHealthy}
}

func (f *orderFixture) pick(t *testing.T) string {
	t.Helper()
	res, err := f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	return res.SelectedProfile.Name
}

func TestDecisionOrderSpendsQuotaAboutToResetFirst(t *testing.T) {
	f := newOrderFixture(t, nil)
	soon, far := 20*time.Minute, 6*24*time.Hour
	f.add(t, "fuller-resets-late", 60, &far)
	f.add(t, "expiring-soon", 40, &soon)
	if got := f.pick(t); got != "expiring-soon" {
		t.Fatalf("selected %s, want expiring-soon", got)
	}
}

func TestDecisionOrderPriorityOutranksCapacity(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) {
		cfg.Priorities = map[string]map[string]int{"agy": {"preferred": 1}}
	})
	f.add(t, "roomy", 90, nil)
	f.add(t, "preferred", 30, nil)
	if got := f.pick(t); got != "preferred" {
		t.Fatalf("selected %s, want preferred (priority beats capacity)", got)
	}
}

func TestDecisionOrderBindingOutranksPriorityWhileCapacityRemains(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) {
		cfg.Priorities = map[string]map[string]int{"agy": {"high-priority": 5}}
	})
	f.add(t, "high-priority", 80, nil)
	f.add(t, "bound", 50, nil)
	if err := config.BindWorkspace("/tmp/order-ws", "agy", "bound"); err != nil {
		t.Fatal(err)
	}
	if got := f.pick(t); got != "bound" {
		t.Fatalf("selected %s, want bound (binding beats priority)", got)
	}
}

func TestDecisionOrderBindingIgnoredBelowFloor(t *testing.T) {
	f := newOrderFixture(t, nil)
	f.add(t, "healthy", 70, nil)
	f.add(t, "bound-almost-empty", 5, nil)
	if err := config.BindWorkspace("/tmp/order-ws", "agy", "bound-almost-empty"); err != nil {
		t.Fatal(err)
	}
	res, err := f.selector.SelectBestProfile(context.Background(), "agy", "/tmp/order-ws", f.candidates, f.accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.SelectedProfile.Name != "healthy" {
		t.Fatalf("selected %s, want healthy (binding below %.0f%% floor)", res.SelectedProfile.Name, config.DefaultBindingMinRemaining)
	}
	found := false
	for _, ev := range res.Evaluations {
		if ev.Profile.Name == "bound-almost-empty" && strings.Contains(strings.Join(ev.ScoreBreakdown, "|"), "binding ignored") {
			found = true
		}
	}
	if !found {
		t.Fatalf("breakdown must explain the ignored binding: %+v", res.Evaluations)
	}
}

func TestDecisionOrderBindingFloorIsConfigurable(t *testing.T) {
	f := newOrderFixture(t, func(cfg *config.Config) { cfg.BindingMinRemaining = 3 })
	f.add(t, "healthy", 70, nil)
	f.add(t, "bound-low", 5, nil)
	if err := config.BindWorkspace("/tmp/order-ws", "agy", "bound-low"); err != nil {
		t.Fatal(err)
	}
	if got := f.pick(t); got != "bound-low" {
		t.Fatalf("selected %s, want bound-low with a 3%% floor", got)
	}
}
