package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// monitoringSelectionDriver pretends the codex CLI is installed for the
// isolated environment so discovery reports a real, authenticated, measured
// account instead of an uninstalled provider.
type monitoringSelectionDriver struct{ *driver.FakeDriver }

func (d monitoringSelectionDriver) ProviderID() string { return "codex" }

func (d monitoringSelectionDriver) Detect(ctx context.Context) (model.DetectionResult, error) {
	return model.DetectionResult{Installed: true, BinaryPath: "/bin/sh", Version: "test-1.0.0"}, nil
}

// seedMonitoringSelectionIdentity writes a real on-disk profile with a valid
// auth record and no quota evidence. Everything lives under NEXUS_DATA_DIR, so
// the host profiles and credentials are never touched.
func seedMonitoringSelectionIdentity(t *testing.T, provider, name string) {
	t.Helper()
	root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatalf("create profile root %s: %v", root, err)
	}
	if err := writeMonitoringSelectionJSON(filepath.Join(root, "profile.json"), model.Profile{
		Provider:  provider,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeMonitoringSelectionJSON(filepath.Join(home, "auth.json"), map[string]any{
		"tokens": map[string]any{"account_id": "acc-" + name},
	}); err != nil {
		t.Fatal(err)
	}
}

// seedMonitoringSelectionProfile adds a fresh measured quota snapshot. The
// durable identity scope is what makes the cached observation attributable:
// without it the profile layer only sees an unattributed last-known snapshot
// and downgrades it to ESTIMATED, which the shared eligibility gate correctly
// rejects as unmeasured evidence.
func seedMonitoringSelectionProfile(t *testing.T, provider, name string, remainingPercent float64) {
	t.Helper()
	seedMonitoringSelectionIdentity(t, provider, name)
	root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
	identity := "acc-" + name
	scope, err := profile.AccountScope(provider, name, identity)
	if err != nil {
		t.Fatalf("resolve account scope for %s:%s: %v", provider, name, err)
	}
	now := time.Now().UTC()
	if err := writeMonitoringSelectionJSON(filepath.Join(root, "usage.json"), model.UsageSnapshot{
		ProviderID:   provider,
		ProfileID:    name,
		Status:       model.UsageLive,
		Source:       model.SourceCLIOutput,
		FetchedAt:    now,
		Account:      identity,
		AccountScope: scope,
		Windows: []model.UsageWindow{
			{Kind: "5h", Group: "claude_gpt", RemainingPercent: &remainingPercent},
		},
	}); err != nil {
		t.Fatal(err)
	}
}

func writeMonitoringSelectionJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func markMonitoringSelectionProfile(t *testing.T, provider, name string) {
	t.Helper()
	root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatalf("create profile root %s: %v", root, err)
	}
	if err := profilepolicy.SetMonitoringOnly(provider, name, true); err != nil {
		t.Fatalf("mark %s:%s: %v", provider, name, err)
	}
}

func monitoringSelectionEnv(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", root)
	t.Setenv("AI_CLI_DATA_DIR", root)
	t.Setenv("NEXUS_REAL_HOME", root)
	t.Setenv("AI_REAL_HOME", root)
	t.Setenv("HOME", root)
	return root
}

func findMonitoringSelectionAccount(accounts []ProviderAccount, provider, profile string) ProviderAccount {
	for _, acc := range accounts {
		if acc.Provider == provider && acc.Profile == profile {
			return acc
		}
	}
	return ProviderAccount{}
}

// TestMonitoringOnlyProfileStaysVisibleButNeverSelected is the regression for
// the continuity target that kept winning on score after ListResourcesContext
// dropped the monitoring marker: the reserved profile must remain a quota
// query result, but the shared eligibility gate has to reject it so the
// selection reaches the next eligible candidate.
func TestMonitoringOnlyProfileStaysVisibleButNeverSelected(t *testing.T) {
	monitoringSelectionEnv(t)
	// The reserved account carries the best measured quota: before the fix it
	// outscored the allowed alternative and won the continuity selection.
	seedMonitoringSelectionProfile(t, "codex", "monitor-marked", 95)
	seedMonitoringSelectionProfile(t, "codex", "monitor-free", 40)
	markMonitoringSelectionProfile(t, "codex", "monitor-marked")

	n := openTestNexus(t)
	drivers := driver.NewRegistry()
	drivers.Register(monitoringSelectionDriver{driver.NewFakeDriver()})
	n.drivers = drivers

	accounts, err := n.ListResourcesContext(context.Background())
	if err != nil {
		t.Fatalf("ListResourcesContext: %v", err)
	}
	marked := findMonitoringSelectionAccount(accounts, "codex", "monitor-marked")
	free := findMonitoringSelectionAccount(accounts, "codex", "monitor-free")
	if marked.ID == "" || free.ID == "" {
		t.Fatalf("discovery lost accounts: marked=%+v free=%+v", marked, free)
	}

	// The reserved profile stays visible for quota consultation.
	if marked.QuotaView == nil || len(marked.QuotaView.ModelGroups) == 0 {
		t.Fatalf("reserved profile must keep its measured quota view, got %+v", marked.QuotaView)
	}
	if marked.Authenticated != true {
		t.Fatalf("reserved profile auth must still be reported, got %+v", marked)
	}
	// ...but it can never become an execution target, for automatic or
	// explicit selection alike.
	if marked.Available {
		t.Fatal("reserved profile must not be available as an execution target")
	}
	if marked.Eligibility == nil || marked.Eligibility.Eligible {
		t.Fatalf("reserved profile eligibility must be rejected, got %+v", marked.Eligibility)
	}
	if !marked.MonitoringOnly {
		t.Fatal("discovery must project the monitoring marker on the account")
	}
	if marked.MonitoringRevision != 1 {
		t.Fatalf("discovery policy revision = %d, want 1", marked.MonitoringRevision)
	}
	if free.MonitoringOnly {
		t.Fatal("unmarked profile must not carry the monitoring marker")
	}
	if !free.Available || free.Eligibility == nil || !free.Eligibility.Eligible {
		t.Fatalf("allowed alternative must stay eligible: available=%t eligibility=%+v", free.Available, free.Eligibility)
	}

	// Continuity selection must skip the reserved account and reach the next
	// eligible candidate instead of giving up on the marked highest score.
	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "monitor-source"}
	target, ok := selectContinuityTarget(source, accounts, true)
	if !ok {
		t.Fatal("continuity must reach the eligible alternative target")
	}
	if target.Provider != "codex" || target.Profile != "monitor-free" {
		t.Fatalf("continuity selected %s:%s, want codex:monitor-free", target.Provider, target.Profile)
	}

	// Explicit selection of the reserved profile is rejected, while the
	// allowed alternative remains selectable.
	if _, err := n.ValidateResource("codex", "monitor-marked"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
		t.Fatalf("explicit validation must refuse the reserved profile, got %v", err)
	}
	if _, err := n.ValidateResource("codex", "monitor-free"); err != nil {
		t.Fatalf("allowed alternative must remain validatable: %v", err)
	}
}

// TestMonitoringOnlyAllocationKeepsAllowedAlternative covers the allocation
// pair: the reserved profile persists nothing, the allowed alternative does.
func TestMonitoringOnlyAllocationKeepsAllowedAlternative(t *testing.T) {
	monitoringSelectionEnv(t)
	markMonitoringSelectionProfile(t, "codex", "monitor-marked")

	n := openTestNexus(t)
	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev"})
	if err != nil {
		t.Fatal(err)
	}

	markedAccounts := []ProviderAccount{{
		ID: "codex:monitor-marked", Provider: "codex", Profile: "monitor-marked",
		Authenticated: true, Available: true, Health: "healthy",
	}}
	if _, err := n.allocateResourceFromAccounts(context.Background(), agent.ID, "codex", "monitor-marked", markedAccounts, PolicyManual); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
		t.Fatalf("allocation must refuse the reserved profile, got %v", err)
	}
	persisted, err := st.GetAgent(agent.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.CurrentRevisionID != "" {
		t.Fatalf("refused allocation must not persist a revision, got %q", persisted.CurrentRevisionID)
	}

	freeAccounts := []ProviderAccount{{
		ID: "codex:monitor-free", Provider: "codex", Profile: "monitor-free",
		Authenticated: true, Available: true, Health: "healthy",
	}}
	if _, err := n.allocateResourceFromAccounts(context.Background(), agent.ID, "codex", "monitor-free", freeAccounts, PolicyManual); err != nil {
		t.Fatalf("allocation of the allowed alternative must succeed: %v", err)
	}
	persisted, err = st.GetAgent(agent.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.CurrentRevisionID == "" {
		t.Fatal("allocation of the allowed alternative must persist the resource")
	}
}

// TestSafeApplyRefusesMonitoringOnlyProfileAndPreservesOrigin is the
// regression for config/apply persisting the reserved profile and stopping the
// origin runtime before any marker check: the apply must fail before the
// revision is written or the previous runtime is stopped.
func TestSafeApplyRefusesMonitoringOnlyProfileAndPreservesOrigin(t *testing.T) {
	monitoringSelectionEnv(t)
	markMonitoringSelectionProfile(t, "codex", "monitor-marked")

	n := openTestNexus(t)
	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.SafeApply(context.Background(), agent.ID, AgentConfig{Provider: "fake", Profile: "default"}); err != nil {
		t.Fatalf("seed config apply: %v", err)
	}
	session, err := n.StartAgent(context.Background(), agent.ID, "fake", "default")
	if err != nil {
		t.Fatalf("StartAgent: %v", err)
	}
	revisionsBefore, err := st.ListRevisions(agent.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = n.SafeApply(context.Background(), agent.ID, AgentConfig{Provider: "codex", Profile: "monitor-marked", Model: "gpt-test"})
	if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
		t.Fatalf("SafeApply must refuse the reserved profile, got %v", err)
	}

	gen, err := st.CurrentGeneration(agent.ID)
	if err != nil {
		t.Fatalf("origin generation must survive the refused apply: %v", err)
	}
	if gen.RuntimeID != session.RuntimeID {
		t.Fatalf("origin runtime changed: got %s, want %s", gen.RuntimeID, session.RuntimeID)
	}
	if !n.runtimeAlive(gen.RuntimeID) {
		t.Fatal("origin runtime must stay alive after the refused apply")
	}
	revisionsAfter, err := st.ListRevisions(agent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(revisionsAfter) != len(revisionsBefore) {
		t.Fatalf("refused apply must not persist a revision: before=%d after=%d", len(revisionsBefore), len(revisionsAfter))
	}
	current, err := st.GetAgent(agent.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if current.Status == store.AgentReconfig || current.Status == store.AgentStopped {
		t.Fatalf("origin agent status must be preserved, got %q", current.Status)
	}
}

// TestMonitoringReservedFailsClosedOnUnreadablePolicy pins the fail-closed
// reading through public behavior: a marker whose persisted policy cannot be
// resolved (dangling symlink, the documented reserved case) must keep the
// discovered profile out of every selection instead of granting execution.
func TestMonitoringReservedFailsClosedOnUnreadablePolicy(t *testing.T) {
	monitoringSelectionEnv(t)
	seedMonitoringSelectionProfile(t, "codex", "monitor-dangling", 80)
	marker := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "monitor-dangling", "monitoring-only")
	if err := os.Symlink(filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "missing-marker"), marker); err != nil {
		t.Fatalf("create dangling marker symlink: %v", err)
	}

	n := openTestNexus(t)
	accounts, err := n.ListResourcesContext(context.Background())
	if err != nil {
		t.Fatalf("ListResourcesContext: %v", err)
	}
	account := findMonitoringSelectionAccount(accounts, "codex", "monitor-dangling")
	if account.ID == "" {
		t.Fatal("reserved profile must stay visible in discovery")
	}
	if account.Available {
		t.Fatal("unresolvable monitoring policy must fail closed: profile must not be an execution target")
	}
	if _, err := n.ValidateResource("codex", "monitor-dangling"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
		t.Fatalf("explicit selection must refuse the unresolvable policy, got %v", err)
	}
}

// TestExplicitSelectionNeverRecommendsReservedProfile is the regression for
// the explicit-selection bypass: accountEligibilityInput's explicit branch
// flips availability back on for opaque quota (UNKNOWN/UNSUPPORTED), so the
// recommendation could select a profile reserved for quota monitoring even
// though discovery had already reported it unavailable. No recommendation —
// explicit or automatic — may select a reserved profile; the executable
// alternative wins instead. Runs on real discovery in an isolated env.
func TestExplicitSelectionNeverRecommendsReservedProfile(t *testing.T) {
	monitoringSelectionEnv(t)
	// Reserved profile with no measured quota evidence (opaque): the exact
	// state whose explicit-selection relaxation resurrected the account.
	seedMonitoringSelectionIdentity(t, "codex", "monitor-opaque")
	seedMonitoringSelectionProfile(t, "codex", "monitor-free", 40)
	markMonitoringSelectionProfile(t, "codex", "monitor-opaque")

	n := openTestNexus(t)
	drivers := driver.NewRegistry()
	drivers.Register(monitoringSelectionDriver{driver.NewFakeDriver()})
	n.drivers = drivers

	accounts, err := n.ListResourcesContext(context.Background())
	if err != nil {
		t.Fatalf("ListResourcesContext: %v", err)
	}
	reserved := findMonitoringSelectionAccount(accounts, "codex", "monitor-opaque")
	free := findMonitoringSelectionAccount(accounts, "codex", "monitor-free")
	if reserved.ID == "" || free.ID == "" {
		t.Fatalf("discovery lost accounts: reserved=%+v free=%+v", reserved, free)
	}
	if !free.Available || free.Eligibility == nil || !free.Eligibility.Eligible {
		t.Fatalf("executable alternative must stay eligible: available=%t eligibility=%+v", free.Available, free.Eligibility)
	}

	rec := RecommendResources(accounts, TaskRequirements{TaskKind: "coding", ExplicitSelection: true}, PolicyBalanced)
	for _, candidate := range rec.Candidates {
		if candidate.Account.Profile == "monitor-opaque" && candidate.Eligible {
			t.Fatalf("explicit selection must never mark the reserved profile eligible: %+v", candidate)
		}
	}
	if rec.Recommended == nil {
		t.Fatalf("the executable alternative must be recommended: %s", rec.Explanation)
	}
	if rec.Recommended.Account.Profile != "monitor-free" {
		t.Fatalf("recommended %s:%s, want codex:monitor-free", rec.Recommended.Account.Provider, rec.Recommended.Account.Profile)
	}
}

// TestExplicitSelectionGateIsIndependentOfAvailability isolates the shared
// gate contract: an account whose profile is reserved for quota monitoring
// must never become an eligible candidate, no matter what the
// explicit-selection relaxation does with availability or how opaque the
// quota evidence is. The reservation is projected by discovery, so the
// synthetic accounts carry the marker exactly like a discovered one.
//
// The accounts are synthetic on purpose: real discovery adds a Codex "unknown
// window" gate that happens to mask the bypass, so the shared gate must be
// proven on a provider without it. The isolated environment keeps the config
// read (provider priorities) away from the host installation.
func TestExplicitSelectionGateIsIndependentOfAvailability(t *testing.T) {
	monitoringSelectionEnv(t)

	for _, status := range []string{string(model.UsageUnknown), string(model.UsageUnsupported)} {
		t.Run("reserved "+status, func(t *testing.T) {
			reserved := ProviderAccount{
				ID:            "claude:monitor-opaque",
				Provider:      "claude",
				Profile:       "monitor-opaque",
				DisplayName:   "claude (monitor-opaque)",
				Authenticated: true,
				// Discovery reports a reserved profile as unavailable; the
				// explicit-selection relaxation used to flip this back on.
				Available:      false,
				Health:         "healthy",
				MonitoringOnly: true,
				QuotaView:      &quota.QuotaView{Provider: "claude", Profile: "monitor-opaque", Status: status, Source: string(model.SourceNone)},
				Capabilities:   map[string]string{"process": "SUPPORTED", "terminal": "SUPPORTED"},
			}
			executable := ProviderAccount{
				ID:             "claude:monitor-free",
				Provider:       "claude",
				Profile:        "monitor-free",
				DisplayName:    "claude (monitor-free)",
				Authenticated:  true,
				Available:      true,
				Health:         "healthy",
				QuotaView:      &quota.QuotaView{Provider: "claude", Profile: "monitor-free", Status: string(model.UsageLive), Source: string(model.SourceCLIOutput), FetchedAt: time.Now()},
				QuotaRemaining: 0.4,
				QuotaTotal:     1,
				Capabilities:   map[string]string{"process": "SUPPORTED", "terminal": "SUPPORTED"},
			}

			rec := RecommendResources([]ProviderAccount{reserved, executable}, TaskRequirements{TaskKind: "coding", ExplicitSelection: true}, PolicyBalanced)
			for _, candidate := range rec.Candidates {
				if candidate.Account.Profile != "monitor-opaque" {
					continue
				}
				if candidate.Eligible {
					t.Fatalf("reserved profile must never be eligible for explicit selection (quota status %s): confidence=%s reason=%q", status, candidate.Confidence, candidate.RejectionReason)
				}
				// The refusal must name the reservation, not a quota problem:
				// the quota itself is readable and may be perfectly healthy.
				if !strings.Contains(candidate.RejectionReason, "reservado para monitoramento") {
					t.Fatalf("refusal must name the monitoring reservation, got %q", candidate.RejectionReason)
				}
			}
			if rec.Recommended == nil || rec.Recommended.Account.Profile != "monitor-free" {
				t.Fatalf("executable alternative must win with quota status %s: recommended=%+v explanation=%s", status, rec.Recommended, rec.Explanation)
			}
		})
	}

	t.Run("reserved measured quota stays ineligible", func(t *testing.T) {
		// Measured capacity does not buy back an execution slot: the gate is
		// independent of the evidence, not a fallback for missing evidence.
		reserved := ProviderAccount{
			ID:             "claude:monitor-measured",
			Provider:       "claude",
			Profile:        "monitor-measured",
			DisplayName:    "claude (monitor-measured)",
			Authenticated:  true,
			Available:      true,
			Health:         "healthy",
			MonitoringOnly: true,
			QuotaView:      &quota.QuotaView{Provider: "claude", Profile: "monitor-measured", Status: string(model.UsageLive), Source: string(model.SourceCLIOutput), FetchedAt: time.Now()},
			QuotaRemaining: 1,
			QuotaTotal:     1,
			Capabilities:   map[string]string{"process": "SUPPORTED", "terminal": "SUPPORTED"},
		}
		rec := RecommendResources([]ProviderAccount{reserved}, TaskRequirements{TaskKind: "coding", ExplicitSelection: true}, PolicyBalanced)
		if len(rec.Candidates) != 1 || rec.Candidates[0].Eligible {
			t.Fatalf("reserved profile with measured quota must stay ineligible: %+v", rec.Candidates)
		}
		if rec.Recommended != nil {
			t.Fatalf("no recommendation may select a reserved profile: %+v", rec.Recommended)
		}
	})

	t.Run("unreserved opaque quota keeps explicit selection", func(t *testing.T) {
		// Legitimate behavior to preserve: a profile that is NOT reserved and
		// exposes no quota (OpenCode-like) remains explicitly selectable.
		opaque := ProviderAccount{
			ID:            "claude:opaque",
			Provider:      "claude",
			Profile:       "opaque",
			DisplayName:   "claude (opaque)",
			Authenticated: true,
			Available:     false,
			Health:        "healthy",
			QuotaView:     &quota.QuotaView{Provider: "claude", Profile: "opaque", Status: string(model.UsageUnknown), Source: string(model.SourceNone)},
			Capabilities:  map[string]string{"process": "SUPPORTED", "terminal": "SUPPORTED"},
		}
		rec := RecommendResources([]ProviderAccount{opaque}, TaskRequirements{TaskKind: "coding", ExplicitSelection: true}, PolicyBalanced)
		if len(rec.Candidates) != 1 || !rec.Candidates[0].Eligible {
			t.Fatalf("unreserved opaque quota must stay explicitly selectable: %+v", rec.Candidates)
		}
		if rec.Recommended == nil || rec.Recommended.Account.Profile != "opaque" {
			t.Fatalf("unreserved opaque quota must remain recommendable: %+v", rec.Recommended)
		}
	})

	t.Run("unreserved opaque quota still rejected automatically", func(t *testing.T) {
		// The reservation gate must not weaken the automatic gate: without an
		// explicit choice, opaque quota stays ineligible.
		opaque := ProviderAccount{
			ID:            "claude:opaque-auto",
			Provider:      "claude",
			Profile:       "opaque-auto",
			DisplayName:   "claude (opaque-auto)",
			Authenticated: true,
			Available:     false,
			Health:        "healthy",
			QuotaView:     &quota.QuotaView{Provider: "claude", Profile: "opaque-auto", Status: string(model.UsageUnknown), Source: string(model.SourceNone)},
			Capabilities:  map[string]string{"process": "SUPPORTED", "terminal": "SUPPORTED"},
		}
		rec := RecommendResources([]ProviderAccount{opaque}, TaskRequirements{TaskKind: "coding"}, PolicyBalanced)
		if len(rec.Candidates) != 1 || rec.Candidates[0].Eligible {
			t.Fatalf("unreserved opaque quota must stay ineligible automatically: %+v", rec.Candidates)
		}
	})
}
