package profile

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// TestCodexLegacyAmbiguousCacheInvalidForRoutingUntilRefresh seeds a cached
// Codex snapshot written by the legacy decoder (no evidence marker) claiming a
// fabricated full window. Such a cache may keep the history file intact but
// must not serve routing capacity until a refresh rewrites it with measured
// evidence decoded by the current rules.
func TestCodexLegacyAmbiguousCacheInvalidForRoutingUntilRefresh(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("NEXUS_CODEX_APP_SERVER", "0")

	if _, err := Create("codex", "legacy"); err != nil {
		t.Fatal(err)
	}
	home, err := Home("codex", "legacy")
	if err != nil {
		t.Fatal(err)
	}
	auth := `{"tokens":{"id_token":"eyJhbGciOiJIUzI1NiJ9.eyJlbWFpbCI6ImxlZ2FjeUBleGFtcGxlLmNvbSIsImh0dHBzOi8vYXBpLm9wZW5haS5jb20vYXV0aCI6eyJjaGF0Z3B0X3BsYW5fdHlwZSI6InBsdXMifX0.sig"}}`
	if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	sessDir := filepath.Join(home, "sessions")
	if err := os.MkdirAll(sessDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Fresh rollout measuring weekly 20% used — the truth a refresh must find.
	rollout := fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"secondary":{"used_percent":20,"window_minutes":10080,"resets_at":%d}}}}
`, time.Now().UTC().Format(time.RFC3339Nano), time.Now().Add(72*time.Hour).Unix())
	if err := os.WriteFile(filepath.Join(sessDir, "rollout-legacy.jsonl"), []byte(rollout), 0o600); err != nil {
		t.Fatal(err)
	}

	scope, err := AccountScope("codex", "legacy", "legacy@example.com")
	if err != nil {
		t.Fatal(err)
	}
	full := 100.0
	zero := 0.0
	// Legacy decoder shape: marker-less snapshot claiming a full window.
	if err := quota.NewEngine(time.Minute).SaveUsageForScope(scope, model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  "legacy",
		Status:     model.UsageLive,
		Source:     model.SourceObservation,
		FetchedAt:  time.Now().Add(-time.Minute),
		Windows: []model.UsageWindow{{
			Kind:             "5h",
			Group:            "claude_gpt",
			RemainingPercent: &full,
			UsedPercent:      &zero,
		}},
	}); err != nil {
		t.Fatal(err)
	}

	view := GetQuotaView("codex", "legacy", "Plus", "legacy@example.com")
	if rem, ok := view.BestGroupRemaining(); ok {
		t.Fatalf("legacy ambiguous cache must not serve routing capacity: status=%s remaining=%v", view.Status, rem)
	}
	if view.Status == string(model.UsageLive) {
		t.Fatalf("legacy ambiguous cache must not report LIVE capacity: %s", view.Status)
	}
	// Old rollouts also inferred durations from the primary/secondary slot.
	// A nonzero measurement does not make that inferred duration reliable.
	used := 58.0
	remaining := 42.0
	if err := quota.NewEngine(time.Minute).SaveUsageForScope(scope, model.UsageSnapshot{
		ProviderID: "codex", ProfileID: "legacy", Status: model.UsageLive,
		Source: model.SourceObservation, FetchedAt: time.Now(),
		Windows: []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &remaining, UsedPercent: &used}},
	}); err != nil {
		t.Fatal(err)
	}
	if view := GetQuotaView("codex", "legacy", "Plus", "legacy@example.com"); view.Status == string(model.UsageLive) || view.Status == string(model.UsageCached) {
		t.Fatalf("legacy inferred duration must not authorize routing: status=%s", view.Status)
	}

	// A refresh rewrites the cache from the rollout with measured evidence.
	refreshed := RefreshUsageSnapshot("codex", "legacy")
	if refreshed.Status != model.UsageLive {
		t.Fatalf("refreshed status=%s err=%s want LIVE from the isolated rollout", refreshed.Status, refreshed.Error)
	}
	if len(refreshed.Windows) != 1 || refreshed.Windows[0].Kind != "weekly" ||
		refreshed.Windows[0].RemainingPercent == nil || *refreshed.Windows[0].RemainingPercent != 80 {
		t.Fatalf("refreshed windows=%#v want measured weekly 80%% remaining", refreshed.Windows)
	}

	view = GetQuotaView("codex", "legacy", "Plus", "legacy@example.com")
	rem, ok := view.BestGroupRemaining()
	if !ok || rem != 80 {
		t.Fatalf("measured evidence after refresh must be routable again: status=%s remaining=%v ok=%v", view.Status, rem, ok)
	}
}

// codexUsageStub lets the profile read path exercise Codex attribution and a
// live answer without spawning the real app-server or reading host credentials.
type codexUsageStub struct {
	email   string
	refresh func(model.Profile) model.UsageSnapshot
}

func (p *codexUsageStub) ID() model.ProviderID { return "codex" }
func (p *codexUsageStub) Name() string         { return "codex" }

func (p *codexUsageStub) Detect(context.Context) model.DetectionResult {
	return model.DetectionResult{Installed: true}
}

func (p *codexUsageStub) Capabilities() model.Capabilities {
	return model.Capabilities{Usage: true, Login: true}
}

func (p *codexUsageStub) Prepare(context.Context, model.Profile) error { return nil }

func (p *codexUsageStub) Run(context.Context, model.Profile, []string) (model.Failure, error) {
	return model.Failure{}, nil
}

func (p *codexUsageStub) Login(context.Context, model.Profile) error  { return nil }
func (p *codexUsageStub) Logout(context.Context, model.Profile) error { return nil }

func (p *codexUsageStub) InspectAuth(context.Context, model.Profile) model.AccountInfo {
	return model.AccountInfo{
		Authenticated: true,
		Health:        model.HealthHealthy,
		Email:         p.email,
		Status:        "authenticated",
	}
}

func (p *codexUsageStub) RefreshUsage(_ context.Context, profile model.Profile) model.UsageSnapshot {
	if p.refresh != nil {
		return p.refresh(profile)
	}
	return model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  profile.Name,
		Status:     model.UsageUnknown,
		Source:     model.SourceNone,
		FetchedAt:  time.Now(),
	}
}

func registerCodexUsageStub(t *testing.T, stub *codexUsageStub) {
	t.Helper()
	reg := Registry()
	previous, hadPrevious := reg.Get("codex")
	reg.Unregister("codex")
	if err := reg.Register(stub); err != nil {
		t.Fatalf("register codex stub: %v", err)
	}
	t.Cleanup(func() {
		reg.Unregister("codex")
		if hadPrevious {
			if err := reg.Register(previous); err != nil {
				t.Fatalf("restore codex adapter: %v", err)
			}
		}
	})
}

// TestCodexPartialMeasuredCacheStaysLiveAndRoutable covers a current rollout
// with a measured weekly window and an unscored 5h slot. The partial snapshot
// is not legacy: it must persist with its own confidence marker and keep
// routing on the measured 80%.
func TestCodexPartialMeasuredCacheStaysLiveAndRoutable(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "partial"
	email := "partial@example.test"
	if _, err := Create("codex", name); err != nil {
		t.Fatal(err)
	}
	scope, err := AccountScope("codex", name, email)
	if err != nil {
		t.Fatal(err)
	}

	remaining := 80.0
	used := 20.0
	snap := model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  name,
		Account:    email,
		Status:     model.UsageLive,
		Source:     model.SourceObservation,
		Confidence: model.UsageConfidenceMedium,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "5h", Group: "claude_gpt"},
			{Kind: "weekly", Group: "claude_gpt", RemainingPercent: &remaining, UsedPercent: &used},
		},
	}
	if err := quota.NewEngine(quota.DefaultTTL).SaveUsageForScope(scope, snap); err != nil {
		t.Fatal(err)
	}
	registerCodexUsageStub(t, &codexUsageStub{email: email})

	assertRoutable := func(stage string) {
		t.Helper()
		view := GetQuotaView("codex", name, "Plus", email)
		if view.Status != string(model.UsageCached) && view.Status != string(model.UsageLive) {
			t.Fatalf("%s: status=%s want LIVE/CACHED for a current partial observation", stage, view.Status)
		}
		if got, ok := view.BestGroupRemaining(); !ok || got != remaining {
			t.Fatalf("%s: remaining=%v ok=%v want measured %v", stage, got, ok, remaining)
		}
		eligibility := quota.EvaluateEligibility(quota.EligibilityInput{
			View:          view,
			Authenticated: true,
			Health:        string(model.HealthHealthy),
		})
		if !eligibility.Eligible {
			t.Fatalf("%s: partial observation is not routable: %+v", stage, eligibility)
		}
	}

	assertRoutable("before read")
	_ = GetUsageSnapshot("codex", name)
	assertRoutable("after read")

	persisted, found := readPersistedUsage(t, "codex", name)
	if !found {
		t.Fatal("partial observation was not persisted")
	}
	if persisted.Status != model.UsageLive || persisted.Confidence != model.UsageConfidenceMedium {
		t.Fatalf("partial observation was rewritten as legacy: status=%s confidence=%s", persisted.Status, persisted.Confidence)
	}
}

// TestCodexRefreshQuarantinesLegacyAmbiguousObservation makes the quarantine
// independent of the cache path: an adapter answer without a measured-evidence
// marker must not be returned as LIVE or persisted.
func TestCodexRefreshQuarantinesLegacyAmbiguousObservation(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "refresh-ambiguous"
	email := "ambiguous@example.test"
	if _, err := Create("codex", name); err != nil {
		t.Fatal(err)
	}
	if _, err := AccountScope("codex", name, email); err != nil {
		t.Fatal(err)
	}
	remaining := 60.0
	used := 40.0
	registerCodexUsageStub(t, &codexUsageStub{
		email: email,
		refresh: func(profile model.Profile) model.UsageSnapshot {
			return model.UsageSnapshot{
				ProviderID: "codex",
				ProfileID:  profile.Name,
				Account:    email,
				Status:     model.UsageLive,
				Source:     model.SourceObservation,
				FetchedAt:  time.Now(),
				Windows: []model.UsageWindow{{
					Kind:             "weekly",
					Group:            "claude_gpt",
					RemainingPercent: &remaining,
					UsedPercent:      &used,
				}},
			}
		},
	})

	snap := RefreshUsageSnapshot("codex", name)
	if snap.Status != model.UsageUnknown {
		t.Fatalf("refresh returned status=%s want UNKNOWN for a legacy-ambiguous answer", snap.Status)
	}
	if persisted, found := readPersistedUsage(t, "codex", name); found {
		t.Fatalf("legacy-ambiguous refresh was persisted: %+v", persisted)
	}
}
