package scheduler

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func TestSmartAccountSelector(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	cfg := config.NewDefaultConfig()
	qEng := quota.NewEngine(5 * time.Minute)
	cdTracker := cooldown.NewTracker()
	selector := NewSelector(cfg, qEng, cdTracker)

	ctx := context.Background()

	// Scenario 1: Profile A has 20%, Profile B has 85% -> B must be selected
	pctA := 20.0
	pctB := 85.0
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  "acc-a",
		Status:     model.UsageLive,
		Windows:    []model.UsageWindow{{Kind: "5h", RemainingPercent: &pctA}},
	})
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  "acc-b",
		Status:     model.UsageLive,
		Windows:    []model.UsageWindow{{Kind: "5h", RemainingPercent: &pctB}},
	})

	candidates := []model.Profile{
		{Provider: "codex", Name: "acc-a"},
		{Provider: "codex", Name: "acc-b"},
	}
	accounts := map[string]model.AccountInfo{
		"acc-a": {Authenticated: true, Health: model.HealthHealthy},
		"acc-b": {Authenticated: true, Health: model.HealthHealthy},
	}

	res1, err := selector.SelectBestProfile(ctx, "codex", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res1.SelectedProfile.Name != "acc-b" {
		t.Fatalf("expected acc-b (85%%) to be selected, got %s", res1.SelectedProfile.Name)
	}

	// Scenario 2: Profile B becomes RATE_LIMITED -> acc-a (20%) must be selected
	cdTracker.RecordRateLimit("codex", "acc-b", 30*time.Minute, nil, "HTTP 429")
	res2, err := selector.SelectBestProfile(ctx, "codex", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res2.SelectedProfile.Name != "acc-a" {
		t.Fatalf("expected acc-a to be selected when acc-b is rate limited, got %s", res2.SelectedProfile.Name)
	}

	// Scenario 3: UNKNOWN quota is not healthy capacity and cannot be selected.
	cdTracker.Clear("codex", "acc-b")
	cdTracker.RecordRateLimit("codex", "acc-a", 15*time.Minute, nil, "HTTP 429")
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  "acc-b",
		Status:     model.UsageUnknown, // UNKNOWN
		Windows:    nil,
	})

	res3, err := selector.SelectBestProfile(ctx, "codex", "/tmp", candidates, accounts, nil)
	if err == nil {
		t.Fatalf("expected UNKNOWN-only capacity to be rejected, got %#v", res3.SelectedProfile)
	}
	if res3.SelectedProfile != nil {
		t.Fatalf("UNKNOWN quota must not be selected, got %s", res3.SelectedProfile.Name)
	}

	// Scenario 4: All accounts rate limited -> returns error with reasons
	cdTracker.RecordRateLimit("codex", "acc-b", 15*time.Minute, nil, "HTTP 429")
	res4, err := selector.SelectBestProfile(ctx, "codex", "/tmp", candidates, accounts, nil)
	if err == nil {
		t.Fatalf("expected error when all accounts are rate limited, got selected=%+v", res4)
	}
	if !strings.Contains(err.Error(), "no usable codex profiles") {
		t.Fatalf("expected descriptive error message, got %v", err)
	}

	// Scenario 5: Explain Selection
	explain := selector.ExplainSelection(ctx, "codex", "/tmp", candidates, accounts)
	if !strings.Contains(explain, "Evaluation of all candidate profiles") {
		t.Fatalf("unexpected explain output: %s", explain)
	}
}

func TestBalancedSelectionRotatesEligibleProfilesAndPersistsCursor(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	want := []string{"account-a", "account-b", "account-c", "account-a"}
	for i, expected := range want {
		result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
		if err != nil {
			t.Fatalf("selection %d: %v", i, err)
		}
		if got := result.SelectedProfile.Name; got != expected {
			t.Fatalf("selection %d = %q, want %q", i, got, expected)
		}
	}

	// A new selector instance must continue from the persisted cursor.
	second := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	result, err := second.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.SelectedProfile.Name != "account-b" {
		t.Fatalf("persisted next account = %q, want account-b", result.SelectedProfile.Name)
	}
}

func TestMonitoringOnlyProfileIsNotSelected(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(fmt.Sprintf("balanced=%t", balanced), func(t *testing.T) {
			selector, ctx, candidates, accounts := balancedTestInputs(t)
			candidates[0].MonitoringOnly = true
			for i := 0; i < 5; i++ {
				var result *SelectionResult
				var err error
				if balanced {
					result, err = selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
				} else {
					result, err = selector.SelectBestProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
				}
				if err != nil {
					t.Fatal(err)
				}
				if result.SelectedProfile.Name == candidates[0].Name {
					t.Fatal("selected a profile reserved for monitoring")
				}
			}
		})
	}
}

func TestCodexIncompleteWindowIsNotAutomaticallySelected(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(fmt.Sprintf("balanced=%t", balanced), func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			profiles := []model.Profile{{Provider: "codex", Name: "incomplete"}, {Provider: "codex", Name: "complete"}}
			accounts := map[string]model.AccountInfo{
				"incomplete": codexLiveAccount("incomplete", model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(99)}, model.UsageWindow{Kind: "unknown", RemainingPercent: floatPtr(0)}),
				"complete":   codexLiveAccount("complete", model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(60)}),
			}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "codex", "/tmp", profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "codex", "/tmp", profiles, accounts, nil)
			}
			if err != nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "complete" {
				t.Fatalf("expected complete account, got %+v, err=%v", result, err)
			}
		})
	}
}

func TestBalancedSelectionPrefersMostAvailableAccount(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	// codex single-pool accounts: full is the most available, drained is
	// nearly empty. The rotation must pick full every time instead of
	// walking alphabetically through the drained account.
	codexProfiles := []model.Profile{
		{Provider: "codex", Name: "account-drained"},
		{Provider: "codex", Name: "account-full"},
	}
	codexAccounts := map[string]model.AccountInfo{
		"account-drained": codexLiveAccount("account-drained",
			model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(10)},
			model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(10)}),
		"account-full": codexLiveAccount("account-full",
			model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(85)},
			model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(85)}),
	}
	for i := 0; i < 3; i++ {
		result, err := selector.SelectNextBalancedProfile(ctx, "codex", "/tmp", codexProfiles, codexAccounts, nil)
		if err != nil {
			t.Fatalf("selection %d: %v", i, err)
		}
		if result.SelectedProfile.Name != "account-full" {
			t.Fatalf("selection %d = %q; the account with most remaining quota must win", i, result.SelectedProfile.Name)
		}
		if !strings.Contains(result.Reason, "balanced selected highest remaining") {
			t.Fatalf("selection %d reason = %q", i, result.Reason)
		}
	}
}

func TestBalancedSelectionOpaqueNeverOutranksMeasuredQuota(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	codexProfiles := []model.Profile{
		{Provider: "codex", Name: "account-low"},
		{Provider: "codex", Name: "account-opaque"},
	}
	accounts := map[string]model.AccountInfo{
		"account-low": codexLiveAccount("account-low",
			model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(5)},
			model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(5)}),
		"account-opaque": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex",
				ProfileID:  "account-opaque",
				Status:     model.UsageUnsupported,
				Source:     model.SourceCLIOutput,
				FetchedAt:  time.Now(),
				Windows:    nil,
			},
		},
	}
	for i := 0; i < 2; i++ {
		result, err := selector.SelectNextBalancedProfile(ctx, "codex", "/tmp", codexProfiles, accounts, nil)
		if err != nil {
			t.Fatalf("selection %d: %v", i, err)
		}
		if result.SelectedProfile.Name != "account-low" {
			t.Fatalf("selection %d = %q; measured positive quota must outrank opaque evidence", i, result.SelectedProfile.Name)
		}
	}
}

func TestBalancedSelectionRotatesAmongTiedAvailability(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	// Same 80% everywhere: the cursor keeps fair rotation among equals.
	want := []string{"account-a", "account-b", "account-c"}
	for i, expected := range want {
		result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
		if err != nil {
			t.Fatalf("selection %d: %v", i, err)
		}
		if result.SelectedProfile.Name != expected {
			t.Fatalf("tied selection %d = %q, want %q", i, result.SelectedProfile.Name, expected)
		}
		if !strings.Contains(result.Reason, "balanced rotation") {
			t.Fatalf("tied selection %d reason = %q", i, result.Reason)
		}
	}
}

func codexLiveAccount(profile string, windows ...model.UsageWindow) model.AccountInfo {
	return model.AccountInfo{
		Authenticated: true,
		Health:        model.HealthHealthy,
		Usage: model.UsageSnapshot{
			ProviderID: "codex",
			ProfileID:  profile,
			Status:     model.UsageLive,
			Source:     model.SourceCLIOutput,
			FetchedAt:  time.Now(),
			Windows:    windows,
		},
	}
}

func TestBalancedSelectionSkipsQuotaIneligibleAndExcludedProfiles(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	selector.cooldown.RecordRateLimit("agy", "account-a", time.Hour, nil, "429")
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, []string{"account-b"})
	if err != nil {
		t.Fatalf("remaining eligible account should be selected: %v", err)
	}
	if result.SelectedProfile == nil || result.SelectedProfile.Name != "account-c" {
		t.Fatalf("selected=%+v, want only eligible account-c", result.SelectedProfile)
	}
}

func TestBalancedSelectionNeverChoosesAnExhaustedQuotaAccount(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	zero := 0.0
	accounts["account-a"] = model.AccountInfo{
		Authenticated: true,
		Health:        model.HealthHealthy,
		Usage: model.UsageSnapshot{
			ProviderID: "agy", ProfileID: "account-a", Status: model.UsageLive,
			Windows: []model.UsageWindow{{Kind: "5h", RemainingPercent: &zero}},
		},
	}
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.SelectedProfile.Name == "account-a" {
		t.Fatal("balanced rotation selected the account with exhausted 5h quota")
	}
}

func TestBalancedAGYSelectionRejectsWeeklyOnlyQuota(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	accounts["account-a"] = agyLiveAccount("account-a",
		model.UsageWindow{Kind: "weekly", Group: "gemini", RemainingPercent: floatPtr(90)},
	)
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.Name == "account-a" {
			if evaluation.Eligible || !strings.Contains(evaluation.RejectReason, "5h quota evidence is missing") {
				t.Fatalf("weekly-only account evaluation = eligible:%v reason:%q", evaluation.Eligible, evaluation.RejectReason)
			}
		}
	}
	if result.SelectedProfile.Name == "account-a" {
		t.Fatal("balanced AGY selection chose a weekly-only account")
	}
}

func TestBalancedAGYSelectionRequiresFreshAttributableEvidenceForEveryKnownGroup(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	accounts["account-a"] = agyLiveAccount("account-a",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)},
		model.UsageWindow{Kind: "weekly", Group: "gemini", RemainingPercent: floatPtr(80)},
		model.UsageWindow{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: floatPtr(80)},
	)
	accounts["account-b"] = agyLiveAccount("account-b",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)},
	)
	stale := agyLiveAccount("account-c", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)})
	stale.Usage.FetchedAt = time.Now().Add(-2 * quota.DefaultTTL)
	accounts["account-c"] = stale

	result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.SelectedProfile.Name != "account-b" {
		t.Fatalf("selected %q, want only account-b with current required evidence", result.SelectedProfile.Name)
	}
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.Name == "account-a" &&
			(!strings.Contains(evaluation.RejectReason, "5h quota evidence is missing") || evaluation.Eligible) {
			t.Fatalf("missing Claude/GPT 5h evidence evaluation = eligible:%v reason:%q", evaluation.Eligible, evaluation.RejectReason)
		}
		if evaluation.Profile.Name == "account-c" &&
			(!strings.Contains(strings.ToLower(evaluation.RejectReason), "stale") || evaluation.Eligible) {
			t.Fatalf("stale evidence evaluation = eligible:%v reason:%q", evaluation.Eligible, evaluation.RejectReason)
		}
	}
}

func TestBalancedAGYSelectionFailsClosedWhenNoProfileHasCurrentFiveHourEvidence(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	for _, profile := range candidates {
		accounts[profile.Name] = agyLiveAccount(profile.Name,
			model.UsageWindow{Kind: "weekly", Group: "gemini", RemainingPercent: floatPtr(75)},
		)
	}
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err == nil || !strings.Contains(err.Error(), "5h quota evidence is missing") {
		t.Fatalf("expected fail-closed quota evidence error, got result=%+v err=%v", result, err)
	}
	if result.SelectedProfile != nil {
		t.Fatalf("selected profile without current 5h evidence: %s", result.SelectedProfile.Name)
	}
}

func TestAGYBalancedQuotaEvidenceRequiresAttributionSourceAndMeasuredRemaining(t *testing.T) {
	selector, ctx, _, accounts := balancedTestInputs(t)
	valid := agyLiveAccount("account-a",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)},
	)
	tests := []struct {
		name   string
		mutate func(*model.UsageSnapshot)
	}{
		{name: "mismatched profile", mutate: func(s *model.UsageSnapshot) { s.ProfileID = "another-profile" }},
		{name: "unknown source", mutate: func(s *model.UsageSnapshot) { s.Source = model.SourceNone }},
		{name: "estimated status", mutate: func(s *model.UsageSnapshot) { s.Status = model.UsageEstimated }},
		{name: "missing measured remaining", mutate: func(s *model.UsageSnapshot) { s.Windows[0].RemainingPercent = nil }},
		{name: "weekly only without 5h", mutate: func(s *model.UsageSnapshot) {
			pct := 80.0
			s.Windows = []model.UsageWindow{{Group: "gemini", Kind: "weekly", RemainingPercent: &pct}}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := valid.Usage
			snapshot.Windows = append([]model.UsageWindow(nil), valid.Usage.Windows...)
			tc.mutate(&snapshot)
			acc := valid
			acc.Usage = snapshot
			accounts["account-a"] = acc
			res, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", []model.Profile{{Provider: "agy", Name: "account-a"}}, accounts, nil)
			if err == nil || (res != nil && res.SelectedProfile != nil) {
				t.Fatalf("expected balanced selection to reject %s, got selected=%+v err=%v", tc.name, res.SelectedProfile, err)
			}
		})
	}
}

func TestBalancedAGYTieringPrimaryFirstAuxiliaryFallbackAndNeedsRefresh(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	candidates := []model.Profile{
		{Provider: "agy", Name: "acc-primary-low-aux-full"},
		{Provider: "agy", Name: "acc-primary-high-aux-zero"},
		{Provider: "agy", Name: "acc-stale"},
	}
	accounts := map[string]model.AccountInfo{
		"acc-primary-low-aux-full": agyLiveAccount("acc-primary-low-aux-full",
			model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(5)},
			model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(100)},
		),
		"acc-primary-high-aux-zero": agyLiveAccount("acc-primary-high-aux-zero",
			model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(85)},
			model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(0)},
		),
		"acc-stale": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "agy",
				ProfileID:  "acc-stale",
				Status:     model.UsageEstimated,
				Source:     model.SourceLocalFiles,
				FetchedAt:  time.Now().Add(-30 * time.Minute),
			},
		},
	}

	res, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatalf("SelectNextBalancedProfile failed: %v", err)
	}
	if res.SelectedProfile == nil || res.SelectedProfile.Name != "acc-primary-high-aux-zero" {
		t.Fatalf("expected acc-primary-high-aux-zero (primary 85%%), got %+v", res.SelectedProfile)
	}
	if res.UsedAuxiliaryFallback {
		t.Fatal("UsedAuxiliaryFallback must be false when primary quota is available")
	}
	if len(res.NeedsRefresh) != 1 || res.NeedsRefresh[0].ProfileID != "acc-stale" {
		t.Fatalf("expected NeedsRefresh=[acc-stale] even with fresh candidates, got %+v", res.NeedsRefresh)
	}

	// Now exhaust primary on both measured accounts -> auxiliary fallback must activate.
	accounts["acc-primary-low-aux-full"] = agyLiveAccount("acc-primary-low-aux-full",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)},
		model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(100)},
	)
	accounts["acc-primary-high-aux-zero"] = agyLiveAccount("acc-primary-high-aux-zero",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)},
		model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(0)},
	)
	resAux, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates[:2], accounts, nil)
	if err != nil {
		t.Fatalf("SelectNextBalancedProfile auxiliary fallback failed: %v", err)
	}
	if resAux.SelectedProfile == nil || resAux.SelectedProfile.Name != "acc-primary-low-aux-full" {
		t.Fatalf("expected auxiliary fallback acc-primary-low-aux-full, got %+v", resAux.SelectedProfile)
	}
	if !resAux.UsedAuxiliaryFallback {
		t.Fatal("expected UsedAuxiliaryFallback=true when all primary quotas are 0%%")
	}
}

func TestBalancedSelectionRejectsUnsupportedQuotaForCodex(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "codex", Name: "codex-a"}}
	accounts := map[string]model.AccountInfo{
		"codex-a": {Authenticated: true, Health: model.HealthHealthy, Usage: model.UsageSnapshot{
			ProviderID: "codex", ProfileID: "codex-a", Status: model.UsageUnsupported,
		}},
	}
	result, err := selector.SelectNextBalancedProfile(ctx, "codex", "/tmp", profiles, accounts, nil)
	if err == nil || result.SelectedProfile != nil {
		t.Fatalf("unsupported quota must not authorize automatic Codex rotation: selected=%+v err=%v", result.SelectedProfile, err)
	}
}

func TestBalancedSelectionSerializesConcurrentInvocations(t *testing.T) {
	selector, ctx, candidates, accounts := balancedTestInputs(t)
	const launches = 24
	counts := make(map[string]int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	errCh := make(chan error, launches)
	for i := 0; i < launches; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			counts[result.SelectedProfile.Name]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	for _, candidate := range candidates {
		if counts[candidate.Name] != launches/len(candidates) {
			t.Fatalf("round-robin count %s=%d (all: %s), want %d", candidate.Name, counts[candidate.Name], fmt.Sprint(counts), launches/len(candidates))
		}
	}
}

func balancedTestInputs(t *testing.T) (*Selector, context.Context, []model.Profile, map[string]model.AccountInfo) {
	t.Helper()
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	profiles := []model.Profile{
		{Provider: "agy", Name: "account-c"},
		{Provider: "agy", Name: "account-a"},
		{Provider: "agy", Name: "account-b"},
	}
	accounts := make(map[string]model.AccountInfo, len(profiles))
	for _, p := range profiles {
		accounts[p.Name] = agyLiveAccount(p.Name,
			model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)},
			model.UsageWindow{Kind: "weekly", Group: "gemini", RemainingPercent: floatPtr(80)},
		)
	}
	return selector, context.Background(), profiles, accounts
}

func agyLiveAccount(profile string, windows ...model.UsageWindow) model.AccountInfo {
	return model.AccountInfo{
		Authenticated: true,
		Health:        model.HealthHealthy,
		Usage: model.UsageSnapshot{
			ProviderID: "agy",
			ProfileID:  profile,
			Status:     model.UsageLive,
			Source:     model.SourceCLIOutput,
			FetchedAt:  time.Now(),
			Windows:    windows,
		},
	}
}

func floatPtr(value float64) *float64 { return &value }

func TestMultiQuotaBottleneckSelection(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	cfg := config.NewDefaultConfig()
	// omega is default — must still lose to the account with both families usable
	cfg.Defaults = map[string]string{
		"agy": "omega",
	}

	qEng := quota.NewEngine(5 * time.Minute)
	cdTracker := cooldown.NewTracker()
	selector := NewSelector(cfg, qEng, cdTracker)
	ctx := context.Background()

	// omega: Gemini 5h exhausted, Claude full (1 usable family)
	g0, g66, c100 := 0.0, 66.0, 100.0
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "omega",
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "5h", Group: "gemini", RemainingPercent: &g0},
			{Kind: "weekly", Group: "gemini", RemainingPercent: &g66},
			{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &c100},
			{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: &c100},
		},
	})

	// gmail: both families available
	g90, g94, c40, c80 := 90.0, 94.0, 40.0, 80.0
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "gmail",
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "5h", Group: "gemini", RemainingPercent: &g90},
			{Kind: "weekly", Group: "gemini", RemainingPercent: &g94},
			{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &c40},
			{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: &c80},
		},
	})

	candidates := []model.Profile{
		{Provider: "agy", Name: "omega"},
		{Provider: "agy", Name: "gmail"},
	}
	accounts := map[string]model.AccountInfo{
		"omega": {Authenticated: true, Health: model.HealthHealthy, Email: "omega@example.com"},
		"gmail": {Authenticated: true, Health: model.HealthHealthy, Email: "gmail@example.com"},
	}

	res, err := selector.SelectBestProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.SelectedProfile.Name != "gmail" {
		t.Fatalf("expected gmail (2 usable families) over omega (1 usable family), got %s", res.SelectedProfile.Name)
	}
}

func TestAGYSelectsPartiallyAvailableAccountOverExhaustedDefault(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	cfg := config.NewDefaultConfig()
	cfg.Defaults = map[string]string{"agy": "kiveromegasistemas"}
	qEng := quota.NewEngine(5 * time.Minute)
	selector := NewSelector(cfg, qEng, cooldown.NewTracker())

	zero, weekly49, claude66, claude100 := 0.0, 49.0, 66.0, 100.0
	exhausted := model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "kiveromegasistemas",
		Status:     model.UsageCached,
		Source:     model.SourceCLIOutput,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "weekly", Group: "gemini", RemainingPercent: &zero},
			{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: &zero},
		},
	}
	partial := model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "kivervinicius-gmail",
		Status:     model.UsageCached,
		Source:     model.SourceCLIOutput,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "weekly", Group: "gemini", RemainingPercent: &weekly49},
			{Kind: "5h", Group: "gemini", RemainingPercent: &zero},
			{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: &claude66},
			{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &claude100},
		},
	}

	candidates := []model.Profile{
		{Provider: "agy", Name: "kiveromegasistemas"},
		{Provider: "agy", Name: "kivervinicius-gmail"},
	}
	accounts := map[string]model.AccountInfo{
		"kiveromegasistemas": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage:         exhausted,
		},
		"kivervinicius-gmail": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage:         partial,
		},
	}

	result, err := selector.SelectBestProfile(context.Background(), "agy", t.TempDir(), candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.SelectedProfile == nil || result.SelectedProfile.Name != "kivervinicius-gmail" {
		t.Fatalf("selected=%#v want kivervinicius-gmail", result.SelectedProfile)
	}
	if result.Evaluations[0].Eligible {
		t.Fatalf("exhausted default must be rejected: %#v", result.Evaluations[0])
	}
	if !result.Evaluations[1].Eligible {
		t.Fatalf("partially available account must remain eligible: %#v", result.Evaluations[1])
	}
}

func TestKnownQuotaOutranksUnknownQuota(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	remaining := 28.0
	if err := selector.quotaEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "known",
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "5h", Group: "gemini", RemainingPercent: &remaining},
			{Kind: "weekly", Group: "gemini", RemainingPercent: &remaining},
		},
	}); err != nil {
		t.Fatal(err)
	}

	candidates := []model.Profile{
		{Provider: "agy", Name: "unknown"},
		{Provider: "agy", Name: "known"},
	}
	accounts := map[string]model.AccountInfo{
		"unknown": {Authenticated: true, Health: model.HealthHealthy},
		"known":   {Authenticated: true, Health: model.HealthHealthy},
	}

	result, err := selector.SelectBestProfile(context.Background(), "agy", t.TempDir(), candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.SelectedProfile == nil || result.SelectedProfile.Name != "known" {
		t.Fatalf("expected known quota profile, got %#v", result.SelectedProfile)
	}
}

func TestDefaultProfileTieBreaker(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	cfg := config.NewDefaultConfig()
	cfg.Defaults = map[string]string{
		"agy": "acc-default",
	}

	qEng := quota.NewEngine(5 * time.Minute)
	cdTracker := cooldown.NewTracker()
	selector := NewSelector(cfg, qEng, cdTracker)
	ctx := context.Background()

	// Both have 100% capacity
	p100 := 100.0
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "acc-default",
		Status:     model.UsageLive,
		Windows:    []model.UsageWindow{{Kind: "5h", RemainingPercent: &p100}},
	})
	_ = qEng.SaveUsage(model.UsageSnapshot{
		ProviderID: "agy",
		ProfileID:  "acc-other",
		Status:     model.UsageLive,
		Windows:    []model.UsageWindow{{Kind: "5h", RemainingPercent: &p100}},
	})

	candidates := []model.Profile{
		{Provider: "agy", Name: "acc-other"},
		{Provider: "agy", Name: "acc-default"},
	}
	accounts := map[string]model.AccountInfo{
		"acc-other":   {Authenticated: true, Health: model.HealthHealthy},
		"acc-default": {Authenticated: true, Health: model.HealthHealthy},
	}

	res, err := selector.SelectBestProfile(ctx, "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.SelectedProfile.Name != "acc-default" {
		t.Fatalf("expected acc-default to win tie-break on equal 100%% capacity, got %s", res.SelectedProfile.Name)
	}
}

// TestSelectBestProfileEmptyCandidatesNeverNilResult is a regression test for a
// nil-pointer crash: controlStartCmd dereferenced res.SelectedProfile after
// ignoring the error, and SelectBestProfile returned a nil result for providers
// with no configured profiles.
func TestSelectBestProfileEmptyCandidatesNeverNilResult(t *testing.T) {
	cfg := config.NewDefaultConfig()
	qEng := quota.NewEngine(5 * time.Minute)
	cdTracker := cooldown.NewTracker()
	selector := NewSelector(cfg, qEng, cdTracker)

	ctx := context.Background()
	res, err := selector.SelectBestProfile(ctx, "provider-with-no-profiles", "/tmp", nil, nil, nil)
	if res == nil {
		t.Fatal("SelectBestProfile must never return a nil result for empty candidates")
	}
	if err == nil {
		t.Fatal("expected an error describing the missing profiles")
	}
	if res.SelectedProfile != nil {
		t.Error("expected no selected profile for empty candidates")
	}
}

func TestCodexExhaustedFiveHourLosesToHealthyAccount(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	zero, healthy5h, healthyWk := 0.0, 99.0, 63.0
	denied5h, deniedWk := 0.0, 56.0

	accounts := map[string]model.AccountInfo{
		"denied": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex", ProfileID: "denied", Status: model.UsageLive,
				Source: model.SourceObservation, FetchedAt: time.Now(),
				Windows: []model.UsageWindow{
					{Kind: "5h", Group: "claude_gpt", RemainingPercent: &denied5h},
					{Kind: "weekly", Group: "claude_gpt", RemainingPercent: &deniedWk},
				},
			},
		},
		"healthy": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex", ProfileID: "healthy", Status: model.UsageLive,
				Source: model.SourceObservation, FetchedAt: time.Now(),
				Windows: []model.UsageWindow{
					{Kind: "5h", Group: "claude_gpt", RemainingPercent: &healthy5h},
					{Kind: "weekly", Group: "claude_gpt", RemainingPercent: &healthyWk},
				},
			},
		},
	}
	_ = zero
	candidates := []model.Profile{
		{Provider: "codex", Name: "denied"},
		{Provider: "codex", Name: "healthy"},
	}
	res, err := selector.SelectBestProfile(context.Background(), "codex", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.SelectedProfile == nil || res.SelectedProfile.Name != "healthy" {
		t.Fatalf("yolo/auto-select must prefer healthy capacity over exhausted 5h, got %#v", res.SelectedProfile)
	}
}

func TestFreshEstimatedQuotaCannotAuthorizeAutomaticSelection(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	ctx := context.Background()

	low, high := 40.0, 100.0
	candidates := []model.Profile{
		{Provider: "codex", Name: "a-low"},
		{Provider: "codex", Name: "z-high"},
	}
	accounts := map[string]model.AccountInfo{
		"a-low": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex",
				ProfileID:  "a-low",
				Status:     model.UsageEstimated,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now().Add(-time.Minute),
				Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &low}},
			},
		},
		"z-high": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex",
				ProfileID:  "z-high",
				Status:     model.UsageEstimated,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now().Add(-time.Minute),
				Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &high}},
			},
		},
	}

	res, err := selector.SelectBestProfile(ctx, "codex", "/tmp", candidates, accounts, nil)
	if err == nil || res.SelectedProfile != nil {
		t.Fatalf("estimated quota must not authorize automatic selection: selected=%+v err=%v", res.SelectedProfile, err)
	}
}

func TestCurrentQuotaEvidenceBeatsHigherEstimatedQuota(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	ctx := context.Background()

	liveRemaining, estimatedRemaining := 40.0, 100.0
	candidates := []model.Profile{
		{Provider: "codex", Name: "live"},
		{Provider: "codex", Name: "estimated"},
	}
	accounts := map[string]model.AccountInfo{
		"live": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex",
				ProfileID:  "live",
				Status:     model.UsageLive,
				Source:     model.SourceOfficialAPI,
				FetchedAt:  time.Now(),
				Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &liveRemaining}},
			},
		},
		"estimated": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "codex",
				ProfileID:  "estimated",
				Status:     model.UsageEstimated,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now().Add(-30 * time.Minute),
				Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &estimatedRemaining}},
			},
		},
	}

	res, err := selector.SelectBestProfile(ctx, "codex", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.SelectedProfile == nil || res.SelectedProfile.Name != "live" {
		t.Fatalf("current LIVE evidence must outrank a higher stale estimate, got %+v", res.SelectedProfile)
	}
}

func TestSelectorRemainsProviderNeutralForKnownProviders(t *testing.T) {
	providers := []string{"codex", "agy", "claude", "opencode", "cursor", "gemini"}
	for _, providerID := range providers {
		t.Run(providerID, func(t *testing.T) {
			dataDir := t.TempDir()
			cfgDir := t.TempDir()
			stateDir := t.TempDir()
			t.Setenv("AI_CLI_DATA_DIR", dataDir)
			t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
			t.Setenv("AI_CLI_STATE_DIR", stateDir)

			selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
			low, high := 25.0, 75.0
			candidates := []model.Profile{
				{Provider: providerID, Name: "low"},
				{Provider: providerID, Name: "high"},
			}
			accounts := map[string]model.AccountInfo{
				"low": {
					Authenticated: true,
					Health:        model.HealthHealthy,
					Usage: model.UsageSnapshot{
						ProviderID: providerID,
						ProfileID:  "low",
						Status:     model.UsageLive,
						Source:     model.SourceObservation,
						FetchedAt:  time.Now(),
						Windows:    []model.UsageWindow{{Kind: "5h", RemainingPercent: &low}},
					},
				},
				"high": {
					Authenticated: true,
					Health:        model.HealthHealthy,
					Usage: model.UsageSnapshot{
						ProviderID: providerID,
						ProfileID:  "high",
						Status:     model.UsageLive,
						Source:     model.SourceObservation,
						FetchedAt:  time.Now(),
						Windows:    []model.UsageWindow{{Kind: "5h", RemainingPercent: &high}},
					},
				},
			}

			res, err := selector.SelectBestProfile(context.Background(), providerID, "/tmp", candidates, accounts, nil)
			if err != nil {
				t.Fatal(err)
			}
			if res.SelectedProfile == nil || res.SelectedProfile.Name != "high" {
				t.Fatalf("generic selector changed provider %s semantics: got %+v", providerID, res.SelectedProfile)
			}
		})
	}
}

func TestUnsupportedQuotaCannotAuthorizeAutomaticSelection(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	candidates := []model.Profile{
		{Provider: "opencode", Name: "a-first"},
		{Provider: "opencode", Name: "z-second"},
	}
	accounts := map[string]model.AccountInfo{
		"a-first": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "opencode",
				ProfileID:  "a-first",
				Status:     model.UsageUnsupported,
				Source:     model.SourceNone,
				FetchedAt:  time.Now(),
			},
		},
		"z-second": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "opencode",
				ProfileID:  "z-second",
				Status:     model.UsageUnsupported,
				Source:     model.SourceNone,
				FetchedAt:  time.Now(),
			},
		},
	}

	res, err := selector.SelectBestProfile(context.Background(), "opencode", "/tmp", candidates, accounts, nil)
	if err == nil || res.SelectedProfile != nil {
		t.Fatalf("opaque quota must not authorize automatic selection: selected=%+v err=%v", res.SelectedProfile, err)
	}
	for _, ev := range res.Evaluations {
		if ev.Eligible {
			t.Fatalf("UNSUPPORTED profile %s must be ineligible for automatic selection: %#v", ev.Profile.Name, ev)
		}
	}
}

func TestMeasuredQuotaOutranksOpaqueQuota(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	remaining := 5.0
	candidates := []model.Profile{
		{Provider: "opencode", Name: "opaque"},
		{Provider: "opencode", Name: "measured"},
	}
	accounts := map[string]model.AccountInfo{
		"opaque": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "opencode",
				ProfileID:  "opaque",
				Status:     model.UsageUnsupported,
				Source:     model.SourceNone,
				FetchedAt:  time.Now(),
			},
		},
		"measured": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "opencode",
				ProfileID:  "measured",
				Status:     model.UsageLive,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now(),
				Windows: []model.UsageWindow{{
					Kind:             "window",
					RemainingPercent: &remaining,
				}},
			},
		},
	}

	res, err := selector.SelectBestProfile(context.Background(), "opencode", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.SelectedProfile == nil || res.SelectedProfile.Name != "measured" {
		t.Fatalf("measured capacity must outrank opaque capacity, got %#v", res.SelectedProfile)
	}
}

func TestHierarchyGeminiPrimaryOverClaudeAuxiliary(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_STATE_DIR", stateDir)

	selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
	pGemRem := 20.0
	pAuxRem := 0.0
	cGemRem := 0.0
	cAuxRem := 80.0

	candidates := []model.Profile{
		{Provider: "agy", Name: "gemini-lead"},
		{Provider: "agy", Name: "claude-only"},
	}
	accounts := map[string]model.AccountInfo{
		"gemini-lead": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "agy",
				ProfileID:  "gemini-lead",
				Status:     model.UsageLive,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now(),
				Windows: []model.UsageWindow{
					{Kind: "5h", Group: "gemini", RemainingPercent: &pGemRem},
					{Kind: "5h", Group: "claude_gpt", RemainingPercent: &pAuxRem},
					{Kind: "weekly", Group: "gemini", RemainingPercent: &pGemRem},
					{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: &pAuxRem},
				},
			},
		},
		"claude-only": {
			Authenticated: true,
			Health:        model.HealthHealthy,
			Usage: model.UsageSnapshot{
				ProviderID: "agy",
				ProfileID:  "claude-only",
				Status:     model.UsageLive,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now(),
				Windows: []model.UsageWindow{
					{Kind: "5h", Group: "gemini", RemainingPercent: &cGemRem},
					{Kind: "5h", Group: "claude_gpt", RemainingPercent: &cAuxRem},
					{Kind: "weekly", Group: "gemini", RemainingPercent: &cGemRem},
					{Kind: "claude_weekly", Group: "claude_gpt", RemainingPercent: &cAuxRem},
				},
			},
		},
	}

	res, err := selector.SelectBestProfile(context.Background(), "agy", "/tmp", candidates, accounts, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.SelectedProfile == nil || res.SelectedProfile.Name != "gemini-lead" {
		t.Fatalf("expected gemini-lead due to primary tier hierarchy, got %#v", res.SelectedProfile)
	}
}

// Automatic fallback must branch on the typed reject reason. Before this, the
// launcher matched Portuguese phrases inside the error text, so translating a
// message would silently disable the quota refresh.
func TestSelectionResultQuotaUnverifiableUsesTheTypedCode(t *testing.T) {
	stale := &SelectionResult{Evaluations: []CandidateEvaluation{{
		Eligible:         false,
		RejectReason:     "various localized text",
		RejectReasonCode: quota.ReasonStaleQuota,
	}}}
	if !stale.QuotaUnverifiable() {
		t.Fatal("STALE_QUOTA evaluation must be reported as unverifiable")
	}

	unknown := &SelectionResult{Evaluations: []CandidateEvaluation{{
		RejectReasonCode: quota.ReasonUnknownQuota,
	}}}
	if !unknown.QuotaUnverifiable() {
		t.Fatal("UNKNOWN_QUOTA evaluation must be reported as unverifiable")
	}

	textOnly := &SelectionResult{Evaluations: []CandidateEvaluation{{
		RejectReason: "Quota desatualizada; atualize antes de selecionar automaticamente",
	}}}
	if textOnly.QuotaUnverifiable() {
		t.Fatal("text alone must not drive the decision anymore")
	}

	authRequired := &SelectionResult{Evaluations: []CandidateEvaluation{{
		RejectReasonCode: quota.ReasonAuthRequired,
	}}}
	if authRequired.QuotaUnverifiable() {
		t.Fatal("AUTH_REQUIRED must not trigger a quota refresh")
	}

	var nilResult *SelectionResult
	if nilResult.QuotaUnverifiable() {
		t.Fatal("nil result must be safe")
	}
}

func TestFallbackIgnoresExcludedPrimaryCapacity(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "agy", Name: "primary"}, {Provider: "agy", Name: "aux"}}
	accounts := map[string]model.AccountInfo{
		"primary": agyLiveAccount("primary", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(90)}),
		"aux":     agyLiveAccount("aux", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)}, model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)}),
	}
	for _, balanced := range []bool{false, true} {
		var result *SelectionResult
		var err error
		if balanced {
			result, err = selector.SelectNextBalancedProfile(ctx, "agy", "/tmp", profiles, accounts, []string{"primary"})
		} else {
			result, err = selector.SelectBestProfile(ctx, "agy", "/tmp", profiles, accounts, []string{"primary"})
		}
		if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "aux" {
			t.Fatalf("balanced=%t result=%+v err=%v", balanced, result, err)
		}
	}
}

// TestHierarchyUsesNewestObservationPerIdentity: the model-group hierarchy is
// an identity decision. A stale alias that still reads a positive primary pool
// must not keep the identity out of the auxiliary fallback when the newest
// observation of the same account shows the primary exhausted, and it must not
// be preferred over that newer reading.
func TestHierarchyUsesNewestObservationPerIdentity(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	now := time.Now()
	stalePrimary, stalePrimaryAcc := aliasProfileAccount("stale-primary", "same", 80, now.Add(-2*time.Minute))
	freshAux, freshAuxAcc := aliasProfileAccount("fresh-aux", "same", 0, now)
	freshAuxAcc.Usage.Windows = append(freshAuxAcc.Usage.Windows,
		model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
	other, otherAcc := aliasProfileAccount("other", "other", 40, now)
	profiles := []model.Profile{stalePrimary, freshAux, other}
	accounts := map[string]model.AccountInfo{
		"stale-primary": stalePrimaryAcc,
		"fresh-aux":     freshAuxAcc,
		"other":         otherAcc,
	}
	result, err := selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if result.SelectedProfile == nil || result.SelectedProfile.Name != "other" {
		t.Fatalf("hierarchy must follow the newest identity reading, got %+v", result.SelectedProfile)
	}
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.Name == "stale-primary" && evaluation.Eligible {
			t.Fatalf("stale primary observation must not stay eligible: %+v", evaluation)
		}
	}

	// With no primary pool left anywhere, the newest reading of the identity
	// (auxiliary only) is the one that can fall back, not the stale primary.
	otherAcc.Usage.Windows = []model.UsageWindow{{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)}}
	accounts["other"] = otherAcc
	result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
	if err != nil {
		t.Fatalf("auxiliary fallback: %v", err)
	}
	if result.SelectedProfile == nil || result.SelectedProfile.Name != "fresh-aux" {
		t.Fatalf("newest auxiliary reading must own the identity: %+v", result.SelectedProfile)
	}
	if !result.UsedAuxiliaryFallback {
		t.Fatal("expected the auxiliary fallback to be reported")
	}
}

// TestRepresentativeKeepsBindingOnSurvivingAlias: binding the workspace to an
// alias whose local observation went stale must not drop the preference when
// another alias of the same verified account is the surviving representative.
func TestRepresentativeKeepsBindingOnSurvivingAlias(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	workspace := t.TempDir()
	if err := config.BindWorkspace(workspace, "agy", "bound"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	bound, boundAcc := aliasProfileAccount("bound", "same", 80, now.Add(-10*time.Minute))
	alias, aliasAcc := aliasProfileAccount("alias", "same", 60, now)
	rival, rivalAcc := aliasProfileAccount("rival", "other", 70, now)
	profiles := []model.Profile{bound, alias, rival}
	accounts := map[string]model.AccountInfo{"bound": boundAcc, "alias": aliasAcc, "rival": rivalAcc}
	result, err := selector.SelectBestProfile(ctx, "agy", workspace, profiles, accounts, nil)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if result.SelectedProfile == nil || identityKeyForProfile(*result.SelectedProfile, accounts[result.SelectedProfile.Name]) != alias.AccountScope.Key() {
		t.Fatalf("a valid binding must follow the identity representative: %+v", result.SelectedProfile)
	}
	foundBound := false
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.AccountScope.Key() != alias.AccountScope.Key() {
			continue
		}
		foundBound = evaluation.Bound
	}
	if !foundBound {
		t.Fatalf("representative lost the workspace binding: %+v", result.Evaluations)
	}
}
