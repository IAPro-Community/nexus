package nexus

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/profile"
)

func eligibleTestAccount(provider, profileName string, remaining float64) ProviderAccount {
	acc := continuityTestAccount(provider, profileName, remaining)
	elig := accountEligibility(acc, false)
	acc.Eligibility = &elig
	return acc
}

func ineligibleTestAccount(acc ProviderAccount, reason quota.EligibilityReason) ProviderAccount {
	elig := accountEligibility(acc, false)
	elig.Eligible = false
	if reason != "" {
		elig.Reason = reason
	}
	acc.Eligibility = &elig
	return acc
}

// TestContinuityValidateTargetRevalidatesDestination: the guard must refuse a
// destination that stopped being eligible before the origin runtime stops.
func TestContinuityValidateTargetRevalidatesDestination(t *testing.T) {
	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "a", ProviderSessionID: "sess"}
	ok := eligibleTestAccount("codex", "b", 0.55)
	if err := continuityValidateTarget(source, ok, []ProviderAccount{ok}, false); err != nil {
		t.Fatalf("eligible target must pass: %v", err)
	}

	exhausted := ineligibleTestAccount(eligibleTestAccount("codex", "b", 0), quota.ReasonExhausted)
	if err := continuityValidateTarget(source, exhausted, []ProviderAccount{exhausted}, false); err == nil || !strings.Contains(err.Error(), "not eligible") {
		t.Fatalf("exhausted target must be refused, got %v", err)
	}

	reserved := eligibleTestAccount("codex", "b", 0.55)
	reserved.MonitoringOnly = true
	if err := continuityValidateTarget(source, reserved, []ProviderAccount{reserved}, false); err == nil || !strings.Contains(err.Error(), "reserved for monitoring") {
		t.Fatalf("monitoring-only target must be refused, got %v", err)
	}

	unauthenticated := eligibleTestAccount("codex", "b", 0.55)
	unauthenticated.Authenticated = false
	if err := continuityValidateTarget(source, unauthenticated, []ProviderAccount{unauthenticated}, false); err == nil || !strings.Contains(err.Error(), "not authenticated") {
		t.Fatalf("unauthenticated target must be refused, got %v", err)
	}

	alreadyAttempted := eligibleTestAccount("codex", "a", 0.55)
	if err := continuityValidateTarget(source, alreadyAttempted, []ProviderAccount{alreadyAttempted}, false); err == nil || !strings.Contains(err.Error(), "already attempted") {
		t.Fatalf("re-entrant target must be refused, got %v", err)
	}

	interactiveSource := registry.RuntimeSession{ProviderID: "codex", ProfileID: "a", ControlLevel: registry.ControlLevelTerminal}
	crossProvider := eligibleTestAccount("claude", "b", 0.55)
	if err := continuityValidateTarget(interactiveSource, crossProvider, []ProviderAccount{crossProvider}, true); err == nil || !strings.Contains(err.Error(), "must not switch providers") {
		t.Fatalf("interactive runtime must not switch providers, got %v", err)
	}
}

func TestContinuityFindAccountMatchesIdentity(t *testing.T) {
	accounts := []ProviderAccount{
		eligibleTestAccount("codex", "a", 0.0),
		eligibleTestAccount("claude", "work", 0.8),
	}
	if acc, ok := continuityFindAccount(accounts, "CODEX", "a"); !ok || acc.Profile != "a" {
		t.Fatalf("identity match failed: %+v ok=%t", acc, ok)
	}
	if _, ok := continuityFindAccount(accounts, "codex", "missing"); ok {
		t.Fatal("unknown profile must not match")
	}
}

// TestQuotaContinuityEvidenceConfirmedRejectsCollectionError: a missing quota
// reading is never a zero balance, so the guard must refuse to stop the origin.
func TestQuotaContinuityEvidenceConfirmedRejectsCollectionError(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"HOME", "NEXUS_DATA_DIR", "AI_CLI_DATA_DIR", "NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, dir)
	}
	now := time.Now()
	if quotaEvidenceGap(model.AccountScope{ProviderID: "codex", ProfileID: "never-collected", AccountID: "x", IdentityVersion: "1"}, "codex", "never-collected", quotaEvidenceZeroTolerance, now) == "" {
		t.Fatal("unknown quota evidence must not confirm exhaustion")
	}
}

// TestQuotaContinuityEvidenceConfirmedReadsPersistedSnapshot: a fresh
// persisted exhaustion is confirmed; the same snapshot aged past the TTL or
// marked ERROR is refused. The origin is only stopped on confirmed evidence.
func TestQuotaContinuityEvidenceConfirmedReadsPersistedSnapshot(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"HOME", "NEXUS_DATA_DIR", "AI_CLI_DATA_DIR", "NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, dir)
	}
	root := filepath.Join(dir, "profiles", "codex", "exhausted")
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	claims := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"exhausted@example.test"}`))
	auth := fmt.Sprintf(`{"tokens":{"id_token":"header.%s.signature","account_id":"synthetic"}}`, claims)
	if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"exhausted"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	scope, err := profile.AccountScope("codex", "exhausted", "synthetic")
	if err != nil {
		t.Fatalf("resolve fixture scope: %v", err)
	}
	if !scope.Verifiable() {
		t.Fatalf("fixture scope is not verifiable: %+v", scope)
	}
	now := time.Now()
	zero := 0.0
	snap := model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  "exhausted",
		Status:     model.UsageLive,
		Source:     model.SourceOfficialAPI,
		FetchedAt:  now,
		Account:    "synthetic",
		Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &zero}},
	}
	eng := quota.NewEngine(quota.DefaultTTL)
	if err := eng.SaveUsageForScope(scope, snap); err != nil {
		t.Fatalf("persist fixture snapshot: %v", err)
	}
	if quotaEvidenceGap(scope, "codex", "exhausted", quotaEvidenceZeroTolerance, now) != "" {
		t.Fatal("fresh persisted exhaustion must confirm continuity")
	}
	if quotaEvidenceGap(scope, "codex", "exhausted", quotaEvidenceZeroTolerance, now.Add(2*quota.DefaultTTL)) == "" {
		t.Fatal("stale persisted evidence must not confirm continuity")
	}
	snap.Status = model.UsageError
	snap.Error = "network timeout"
	if err := eng.SaveUsageForScope(scope, snap); err != nil {
		t.Fatalf("persist error snapshot: %v", err)
	}
	if quotaEvidenceGap(scope, "codex", "exhausted", quotaEvidenceZeroTolerance, now) == "" {
		t.Fatal("collection error must never confirm exhaustion")
	}
}

// TestContinuityValidateTargetRejectsAliasBlockInInventory: revalidation before
// stopping the origin must use the complete inventory, not only the chosen
// target. A newer exhaustion of an alias of the target's pool must abort the
// switch even when the target's own view is still positive.
func TestContinuityValidateTargetRejectsAliasBlockInInventory(t *testing.T) {
	now := time.Now()
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "alias", AccountID: "pool", IdentityVersion: "1"}
	target := eligibleTestAccount("codex", "alias", 0.8)
	target.Scope = scope
	target.QuotaView.FetchedAt = now.Add(-time.Minute)

	exhaustedAlias := continuityTestAccount("codex", "a", 0)
	exhaustedAlias.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "a", AccountID: "pool", IdentityVersion: "1"}
	exhaustedAlias.QuotaView.FetchedAt = now
	exhaustedAlias.Available = exhaustedAlias.QuotaView.Available
	exhaustedAlias.AvailReasons = &exhaustedAlias.QuotaView.AvailReasons
	exhaustedAlias = ineligibleTestAccount(exhaustedAlias, quota.ReasonExhausted)

	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin", ProviderSessionID: "sess"}
	if err := continuityValidateTarget(source, target, []ProviderAccount{exhaustedAlias, target}, false); err == nil {
		t.Fatal("newer alias exhaustion in the full inventory must refuse the target")
	}

	// A newer positive observation of the target supersedes the alias block.
	target.QuotaView.FetchedAt = now.Add(time.Second)
	target.Available = target.QuotaView.Available
	target.AvailReasons = &target.QuotaView.AvailReasons
	if err := continuityValidateTarget(source, target, []ProviderAccount{exhaustedAlias, target}, false); err != nil {
		t.Fatalf("newer positive target observation must be accepted: %v", err)
	}

	// A cooldown discovered on an alias during the checkpoint also blocks.
	until := now.Add(time.Hour)
	coolingAlias := eligibleTestAccount("codex", "a", 0.9)
	coolingAlias.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "a", AccountID: "pool", IdentityVersion: "1"}
	coolingAlias.CooldownUntil = &until
	freshTarget := eligibleTestAccount("codex", "alias", 0.8)
	freshTarget.Scope = scope
	freshTarget.QuotaView.FetchedAt = now
	if err := continuityValidateTarget(source, freshTarget, []ProviderAccount{coolingAlias, freshTarget}, false); err == nil {
		t.Fatal("alias cooldown discovered in the full inventory must refuse the target")
	}
}

// TestQuotaContinuityEvidenceRejectsReloginIdentityMismatch: after a re-login
// A->B on the same profile, exhaustion measured for B must never stop a session
// bound to A. The current guard resolves the profile's current identity only,
// so it accepts the B reading for the A session (RED until scope is explicit).
func TestQuotaContinuityEvidenceRejectsReloginIdentityMismatch(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"HOME", "NEXUS_DATA_DIR", "AI_CLI_DATA_DIR", "NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, dir)
	}
	root := filepath.Join(dir, "profiles", "codex", "relogin")
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	writeAuth := func(accountID string) {
		t.Helper()
		auth := fmt.Sprintf(`{"tokens":{"account_id":%q}}`, accountID)
		if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"relogin"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	writeAuth("acct-A")
	scopeA, err := profile.AccountScope("codex", "relogin", "acct-A")
	if err != nil {
		t.Fatalf("scope A: %v", err)
	}
	writeAuth("acct-B")
	scopeB, err := profile.AccountScope("codex", "relogin", "acct-B")
	if err != nil {
		t.Fatalf("scope B: %v", err)
	}
	if !scopeA.Verifiable() || !scopeB.Verifiable() || scopeA.Key() == scopeB.Key() {
		t.Fatalf("relogin fixture must produce distinct verifiable scopes: A=%+v B=%+v", scopeA, scopeB)
	}
	// The active session is still bound to the A generation.
	session := registry.RuntimeSession{ProviderID: "codex", ProfileID: "relogin", AccountScope: scopeA, ProviderSessionID: "sess"}
	now := time.Now()
	zero := 0.0
	eng := quota.NewEngine(quota.DefaultTTL)
	if err := eng.SaveUsageForScope(scopeB, model.UsageSnapshot{
		ProviderID: "codex", ProfileID: "relogin", Status: model.UsageLive,
		Source: model.SourceOfficialAPI, FetchedAt: now, Account: "acct-B",
		Windows: []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &zero}},
	}); err != nil {
		t.Fatalf("persist scope B exhaustion: %v", err)
	}
	// The session is still bound to the A generation: evidence measured for B
	// must never confirm exhaustion for it.
	if quotaEvidenceGap(session.AccountScope, "codex", "relogin", quotaEvidenceZeroTolerance, now) == "" {
		t.Fatal("exhaustion measured for account B must not stop a session bound to account A")
	}
	if quotaEvidenceGap(scopeB, "codex", "relogin", quotaEvidenceZeroTolerance, now) != "" {
		t.Fatal("exact session scope with fresh exhaustion must confirm continuity")
	}
	if quotaEvidenceGap(model.AccountScope{}, "codex", "relogin", quotaEvidenceZeroTolerance, now) == "" {
		t.Fatal("an unverifiable session scope must fail closed")
	}
}

// TestContinuityBlockingEvidenceSurvivesHopWithoutReporter is deferred until
// the persisted blocking-evidence label exists (not an initial RED: the label
// format does not exist yet).

// TestContinuityBlockingEvidenceSurvivesHopWithoutReporter: a blocking
// observation recorded for an alias persists across hops even after the
// profile that reported it disappears. Elapsed validity never unblocks by
// itself; only an attributable observation provably newer than the blocking
// evidence does. Malformed persisted history fails closed.
func TestContinuityBlockingEvidenceSurvivesHopWithoutReporter(t *testing.T) {
	now := time.Now()
	exhausted := continuityTestAccount("codex", "a", 0)
	exhausted.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "a", AccountID: "pool", IdentityVersion: "1"}
	exhausted.QuotaView.FetchedAt = now
	exhausted.Available = exhausted.QuotaView.Available
	exhausted.AvailReasons = &exhausted.QuotaView.AvailReasons
	exhausted = ineligibleTestAccount(exhausted, quota.ReasonExhausted)
	other := continuityTestAccount("codex", "b", 0.6)
	other.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "b", AccountID: "other", IdentityVersion: "1"}

	origin := registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin"}
	label := continuityBlockedEvidenceLabel(origin, []ProviderAccount{exhausted, other})
	if label == "" {
		t.Fatal("blocking evidence label must record the exhausted scope")
	}
	if strings.Contains(label, "pool") {
		t.Fatalf("blocking evidence label must pseudonymize the scope: %q", label)
	}

	hop2 := registry.RuntimeSession{ProviderID: "codex", ProfileID: "b", AccountScope: other.Scope,
		Labels: map[string]string{"nexus.continuity_blocked": label}}
	alias := eligibleTestAccount("codex", "alias-a", 0.95)
	alias.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "alias-a", AccountID: "pool", IdentityVersion: "1"}
	alias.QuotaView.FetchedAt = now.Add(-time.Minute)
	later := now.Add(24 * time.Hour)

	// The reporting profile disappeared; the alias of the blocked pool with an
	// older positive observation must still be refused, even much later.
	if selected, ok := selectContinuityTargetAt(hop2, []ProviderAccount{alias}, false, later); ok {
		t.Fatalf("blocked alias must stay excluded after its reporter disappeared: %+v", selected)
	}
	if blocked, err := continuityBlockedEvidence(hop2, []ProviderAccount{alias}, later); err != nil {
		t.Fatalf("blocking evidence read failed: %v", err)
	} else if len(blocked) == 0 {
		t.Fatal("elapsed validity must not clear persisted blocking evidence")
	}

	// A provably newer attributable observation supersedes the block.
	alias.QuotaView.FetchedAt = now.Add(time.Minute)
	alias.Available = alias.QuotaView.Available
	alias.AvailReasons = &alias.QuotaView.AvailReasons
	if selected, ok := selectContinuityTargetAt(hop2, []ProviderAccount{alias}, false, later); !ok || selected.Profile != "alias-a" {
		t.Fatalf("newer attributable observation must supersede blocking evidence: %+v ok=%t", selected, ok)
	}

	// Malformed persisted history must fail closed.
	broken := registry.RuntimeSession{ProviderID: "codex", ProfileID: "b", AccountScope: other.Scope,
		Labels: map[string]string{"nexus.continuity_blocked": "not-a-record"}}
	if _, err := continuityBlockedEvidence(broken, []ProviderAccount{alias}, later); err == nil {
		t.Fatal("malformed blocking history must fail closed")
	}
	if selected, ok := selectContinuityTargetAt(broken, []ProviderAccount{alias}, false, later); ok {
		t.Fatalf("malformed blocking history must not authorize a target: %+v", selected)
	}
}
