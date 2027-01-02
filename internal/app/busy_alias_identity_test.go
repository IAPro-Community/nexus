package app

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func TestBusyFailoverSkipsVerifiedIdentityAliases(t *testing.T) {
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	selector := scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	profiles := []model.Profile{}
	accounts := map[string]model.AccountInfo{}
	now := time.Now()
	for _, item := range []struct {
		name, identity string
		remaining      float64
	}{{"a", "same", 80}, {"alias", "same", 80}, {"b", "other", 60}} {
		scope := model.AccountScope{ProviderID: "agy", ProfileID: item.name, AccountID: item.identity, IdentityVersion: "1"}
		profiles = append(profiles, model.Profile{Provider: "agy", Name: item.name, AccountScope: scope})
		remaining := item.remaining
		accounts[item.name] = model.AccountInfo{AccountScope: scope, Authenticated: true, Health: model.HealthHealthy, Usage: model.UsageSnapshot{ProviderID: "agy", ProfileID: item.name, AccountScope: scope, Status: model.UsageLive, Source: model.SourceCLIOutput, FetchedAt: now, Windows: []model.UsageWindow{{Kind: "5h", Group: "gemini", RemainingPercent: &remaining}}}}
	}
	l := &stubLauncher{busy: map[string]bool{"a": true}}
	_, selected, err := launchWithBusyFailover(context.Background(), l, selector, "agy", "", t.TempDir(), "", profiles, accounts, launcher.LaunchOptions{}, &bytes.Buffer{}, true)
	if err != nil || selected != "b" {
		t.Fatalf("busy identity must not retry via alias: selected=%q launched=%v err=%v", selected, l.launched, err)
	}
	if len(l.launched) != 2 || l.launched[0] != "a" || l.launched[1] != "b" {
		t.Fatalf("unexpected launch attempts: %v", l.launched)
	}
}
