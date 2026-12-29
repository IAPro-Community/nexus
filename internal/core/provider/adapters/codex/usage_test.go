package codex

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdkparser "github.com/IAPro-Community/IAPro-SDK/providers/parsers/codex"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/testutil"
)

func writeAuth(t *testing.T, path, accountID, email string) {
	t.Helper()
	claims := fmt.Sprintf(`{"email":%q,"https://api.openai.com/auth":{"chatgpt_account_id":%q,"chatgpt_plan_type":"plus"}}`, email, accountID)
	payload := base64.RawURLEncoding.EncodeToString([]byte(claims))
	content := fmt.Sprintf(`{"tokens":{"id_token":"hdr.%s.sig","account_id":%q}}`, payload, accountID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

// pct marks an explicitly measured percentage. The module's go directive is
// 1.25, so new(expr) pointer literals are not available yet.
func pct(value float64) *float64 {
	return &value
}

func TestOfficialSDKWindowKinds(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "canonical durations",
			raw:  `{"rateLimits":{"primary":{"usedPercent":10,"windowDurationMins":300},"secondary":{"usedPercent":20,"windowDurationMins":10080}}}`,
			want: []string{"5h", "weekly"},
		},
		{
			name: "non canonical durations",
			raw:  `{"rateLimits":{"primary":{"usedPercent":10,"windowDurationMins":90},"secondary":{"usedPercent":20,"windowDurationMins":1440}}}`,
			want: []string{"window_90m", "daily"},
		},
		{
			name: "missing and nonpositive durations",
			raw:  `{"rateLimits":{"primary":{"usedPercent":10},"secondary":{"usedPercent":20,"windowDurationMins":0}}}`,
			want: []string{"unknown", "unknown"},
		},
	}
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "p", AccountID: "acct", IdentityVersion: "email"}
	if _, err := sdkparser.ParseUsage(nil, scope, "acct", time.Now()); err == nil {
		t.Fatal("untrusted payload accepted")
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := `{"accountId":"acct",` + tt.raw[1:]
			snap, err := sdkparser.ParseUsage([]byte(raw), scope, "acct", time.Now())
			if err != nil || len(snap.Windows) != len(tt.want) {
				t.Fatalf("unexpected snapshot %v, err=%v", snap.Windows, err)
			}
			windows := snap.Windows
			for i, want := range tt.want {
				if windows[i].Kind != want {
					t.Fatalf("window %d kind=%s want %s", i, windows[i].Kind, want)
				}
			}
		})
	}
}

func writeRollout(t *testing.T, path string, used5h, usedWeekly float64, resetsAt int64, timestamp time.Time, bodyExtra string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	ts := timestamp.UTC().Format(time.RFC3339Nano)
	content := fmt.Sprintf(`{"timestamp":%q,"type":"session_meta","payload":{"session_id":"sess-1"}}
%s{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":%v,"window_minutes":300,"resets_at":%d},"secondary":{"used_percent":%v,"window_minutes":10080,"resets_at":%d}}}}
`, ts, bodyExtra, ts, used5h, resetsAt, usedWeekly, resetsAt+86400)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, timestamp, timestamp)
}

func seedHostAuthObservation(t *testing.T, dataDir, accountID string, at time.Time) {
	t.Helper()
	path := filepath.Join(dataDir, "codex-host-auth-history.jsonl")
	rec := hostAuthObservation{ObservedAt: at.UTC(), AccountID: accountID}
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCodexAdapterGetUsageFromIsolatedRollout(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)

	adapter := New()
	p := model.Profile{Provider: "codex", Name: "testprof"}
	homeDir := filepath.Join(dataDir, "profiles", "codex", "testprof", "home")
	sessDir := filepath.Join(homeDir, "sessions", "2026", "09", "11")
	writeAuth(t, filepath.Join(homeDir, "auth.json"), "acct-omega", "test@omega.com")
	now := time.Now()
	writeRollout(t, filepath.Join(sessDir, "rollout-2026-09-11T19-50-06-sess1.jsonl"), 15, 42, now.Add(2*time.Hour).Unix(), now, "")

	snap := adapter.GetUsage(context.Background(), p)
	if snap.Status != model.UsageLive {
		t.Fatalf("expected status LIVE, got %s err=%s", snap.Status, snap.Error)
	}
	if len(snap.Windows) != 2 {
		t.Fatalf("expected 2 windows, got %d", len(snap.Windows))
	}
	if snap.Windows[0].Kind != "5h" || snap.Windows[1].Kind != "weekly" {
		t.Fatalf("kinds=%q/%q", snap.Windows[0].Kind, snap.Windows[1].Kind)
	}
	if *snap.Windows[0].RemainingPercent != 85 || *snap.Windows[1].RemainingPercent != 58 {
		t.Fatalf("remaining=%v/%v", *snap.Windows[0].RemainingPercent, *snap.Windows[1].RemainingPercent)
	}
	if snap.FetchedAt.IsZero() || time.Since(snap.FetchedAt) > time.Minute {
		t.Fatalf("FetchedAt should come from event timestamp, got %v", snap.FetchedAt)
	}
}

func TestCodexEmailInRolloutTextDoesNotStealAttribution(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	hostHome := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	omegaID, gmailID := "acct-omega", "acct-gmail"
	omegaHome := filepath.Join(dataDir, "profiles", "codex", "omega", "home")
	gmailHome := filepath.Join(dataDir, "profiles", "codex", "gmail", "home")
	writeAuth(t, filepath.Join(omegaHome, "auth.json"), omegaID, "kiver@omegasistemas.net.br")
	writeAuth(t, filepath.Join(gmailHome, "auth.json"), gmailID, "kiver.omegaedu@gmail.com")
	// Host auth is omega — gmail must NOT get host rollouts even if text cites gmail email.
	writeAuth(t, filepath.Join(hostHome, ".codex", "auth.json"), omegaID, "kiver@omegasistemas.net.br")
	// Establish host ownership before any rollout so attribution is prospective.
	seedHostAuthObservation(t, dataDir, omegaID, time.Now().Add(-time.Minute))

	hostSessions := filepath.Join(hostHome, ".codex", "sessions", "2026", "09", "11")
	now := time.Now()
	extra := `{"timestamp":"` + now.UTC().Format(time.RFC3339Nano) + `","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"talk about kiver.omegaedu@gmail.com and kivervinicius@gmail.com"}]}}` + "\n"
	writeRollout(t, filepath.Join(hostSessions, "rollout-shared.jsonl"), 1, 41, now.Add(time.Hour).Unix(), now, extra)

	adapter := New()
	omega := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "omega"})
	if omega.Status != model.UsageLive {
		t.Fatalf("omega should own host rollouts, got %s", omega.Status)
	}
	gmail := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "gmail"})
	if gmail.Source == model.SourceObservation || gmail.Status == model.UsageLive {
		t.Fatalf("gmail must not inherit host rollout via incidental email text, got status=%s", gmail.Status)
	}
}

func TestCodexAttributionInvariantAtMostOneProfilePerRollout(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	hostHome := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	ids := []string{"a1", "a2", "a3"}
	names := []string{"p1", "p2", "p3"}
	for i, name := range names {
		home := filepath.Join(dataDir, "profiles", "codex", name, "home")
		writeAuth(t, filepath.Join(home, "auth.json"), ids[i], name+"@example.com")
	}
	writeAuth(t, filepath.Join(hostHome, ".codex", "auth.json"), ids[0], "p1@example.com")
	seedHostAuthObservation(t, dataDir, ids[0], time.Now().Add(-time.Minute))
	now := time.Now()
	writeRollout(t, filepath.Join(hostHome, ".codex", "sessions", "2026", "09", "11", "rollout-x.jsonl"), 10, 20, now.Add(time.Hour).Unix(), now, "")

	adapter := New()
	claimed := 0
	for _, name := range names {
		snap := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: name})
		if snap.Status == model.UsageLive {
			claimed++
		}
	}
	if claimed != 1 {
		t.Fatalf("exactly one profile may claim a shared host rollout, got %d", claimed)
	}
}

func TestCodexIsolatedProfileDoesNotSeeOtherProfileSessions(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	hostHome := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	omegaHome := filepath.Join(dataDir, "profiles", "codex", "omega", "home")
	gmailHome := filepath.Join(dataDir, "profiles", "codex", "gmail", "home")
	writeAuth(t, filepath.Join(omegaHome, "auth.json"), "acct-omega", "omega@example.com")
	writeAuth(t, filepath.Join(gmailHome, "auth.json"), "acct-gmail", "gmail@example.com")
	writeAuth(t, filepath.Join(hostHome, ".codex", "auth.json"), "acct-omega", "omega@example.com")

	now := time.Now()
	writeRollout(t, filepath.Join(omegaHome, "sessions", "2026", "09", "11", "rollout-omega.jsonl"), 4, 57, now.Add(time.Hour).Unix(), now, "")
	writeRollout(t, filepath.Join(gmailHome, "sessions", "2026", "09", "11", "rollout-gmail.jsonl"), 80, 28, now.Add(time.Hour).Unix(), now, "")

	adapter := New()
	omega := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "omega"})
	gmail := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "gmail"})
	if *omega.Windows[0].RemainingPercent != 96 {
		t.Fatalf("omega 5h remaining=%v want 96", *omega.Windows[0].RemainingPercent)
	}
	if *gmail.Windows[0].RemainingPercent != 20 {
		t.Fatalf("gmail 5h remaining=%v want 20", *gmail.Windows[0].RemainingPercent)
	}
}

func TestCodexFetchedAtFromEventNotNow(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)

	home := filepath.Join(dataDir, "profiles", "codex", "old", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-old", "old@example.com")
	eventTime := time.Now().Add(-2 * time.Hour)
	writeRollout(t, filepath.Join(home, "sessions", "rollout-old.jsonl"), 50, 50, time.Now().Add(time.Hour).Unix(), eventTime, "")

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "old"})
	if snap.Status != model.UsageEstimated {
		t.Fatalf("status=%s want ESTIMATED for event older than live TTL", snap.Status)
	}
	delta := snap.FetchedAt.Sub(eventTime).Abs()
	if delta > time.Minute {
		t.Fatalf("FetchedAt=%v want near %v", snap.FetchedAt, eventTime)
	}
}

func TestCodexPastResetsAtNotExhausted(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)

	home := filepath.Join(dataDir, "profiles", "codex", "past", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-past", "past@example.com")
	now := time.Now()
	writeRollout(t, filepath.Join(home, "sessions", "rollout-past.jsonl"), 100, 50, now.Add(-time.Hour).Unix(), now, "")

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "past"})
	if len(snap.Windows) < 1 {
		t.Fatal("expected windows")
	}
	if snap.Windows[0].ResetDescription != "window rolled over" {
		t.Fatalf("reset desc=%q", snap.Windows[0].ResetDescription)
	}
	if snap.Windows[0].ResetTime == nil || !snap.Windows[0].ResetTime.Before(now) {
		t.Fatal("expected past ResetTime")
	}
}

func TestCodexWindowMinutesMapsKind(t *testing.T) {
	limits := rolloutRateLimits{
		Primary:   &rateLimitWindow{UsedPercent: pct(10), WindowMinutes: 10080, ResetsAt: time.Now().Add(time.Hour).Unix()},
		Secondary: &rateLimitWindow{UsedPercent: pct(20), WindowMinutes: 300, ResetsAt: time.Now().Add(time.Hour).Unix()},
	}
	windows := buildWindowsFromRateLimits(limits)
	if len(windows) != 2 {
		t.Fatalf("windows=%d", len(windows))
	}
	if windows[0].Kind != "weekly" || windows[1].Kind != "5h" {
		t.Fatalf("kinds=%s/%s (window_minutes must win over primary/secondary order)", windows[0].Kind, windows[1].Kind)
	}
}

func TestCodexMissingWindowDurationCannotEstablishCapacity(t *testing.T) {
	windows := buildWindowsFromRateLimits(rolloutRateLimits{
		Primary: &rateLimitWindow{UsedPercent: pct(10)},
	})
	view := quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID: "codex", Status: model.UsageLive, FetchedAt: time.Now(), Windows: windows,
	}, "", "")
	if _, ok := view.BestGroupRemaining(); ok {
		t.Fatal("unknown duration must not establish usable capacity")
	}
}

func TestCodexSharedSymlinkMigratedAway(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	hostHome := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	hostSessions := filepath.Join(hostHome, ".codex", "sessions")
	if err := os.MkdirAll(hostSessions, 0700); err != nil {
		t.Fatal(err)
	}
	writeAuth(t, filepath.Join(hostHome, ".codex", "auth.json"), "acct-host", "host@example.com")

	home := filepath.Join(dataDir, "profiles", "codex", "mig", "home")
	if err := os.MkdirAll(home, 0700); err != nil {
		t.Fatal(err)
	}
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-host", "host@example.com")
	testutil.SymlinkOrSkip(t, hostSessions, filepath.Join(home, "sessions"))

	if err := New().Prepare(context.Background(), model.Profile{Provider: "codex", Name: "mig"}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(filepath.Join(home, "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("sessions symlink to host must be replaced with a real directory")
	}
	if !fi.IsDir() {
		t.Fatal("sessions must be a directory")
	}
}

func TestCodexReverseReadStopsEarly(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)

	home := filepath.Join(dataDir, "profiles", "codex", "perf", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-perf", "perf@example.com")
	sess := filepath.Join(home, "sessions")
	now := time.Now()
	// One large-ish rollout with padding lines before the final token_count.
	var b strings.Builder
	ts := now.UTC().Format(time.RFC3339Nano)
	b.WriteString(`{"timestamp":"` + ts + `","type":"session_meta","payload":{"session_id":"big"}}` + "\n")
	pad := strings.Repeat("x", 200)
	for i := 0; i < 2000; i++ {
		b.WriteString(`{"timestamp":"` + ts + `","type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"` + pad + `"}]}}` + "\n")
	}
	fmt.Fprintf(&b, `{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":3,"window_minutes":300,"resets_at":%d}}}}`+"\n", ts, now.Add(time.Hour).Unix())
	path := filepath.Join(sess, "rollout-big.jsonl")
	if err := os.MkdirAll(sess, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, now, now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "perf"})
	if snap.Status != model.UsageLive || len(snap.Windows) < 1 {
		t.Fatalf("expected LIVE from reverse read, got %s windows=%d", snap.Status, len(snap.Windows))
	}
	if *snap.Windows[0].RemainingPercent != 97 {
		t.Fatalf("remaining=%v", *snap.Windows[0].RemainingPercent)
	}
}

func TestFormatCodexResetTime(t *testing.T) {
	if got := formatCodexResetTime(0); got != "Quota available" {
		t.Fatalf("expected 'Quota available', got %s", got)
	}
	now := time.Now()
	sameDay := time.Date(now.Year(), now.Month(), now.Day(), now.Hour()+1, 0, 0, 0, now.Location())
	if sameDay.Before(now) {
		sameDay = sameDay.Add(24 * time.Hour)
	}
	gotSameDay := formatCodexResetTime(sameDay.Unix())
	if !strings.HasPrefix(gotSameDay, "resets ") {
		t.Fatalf("unexpected same day format: %s", gotSameDay)
	}
	past := now.Add(-time.Hour)
	if got := formatCodexResetTime(past.Unix()); got != "window rolled over" {
		t.Fatalf("past reset=%q", got)
	}
}

func TestCodexHostSameAccountAdoptsWhenNoIsolatedRollout(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	hostHome := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	gmailID, omegaID := "acct-gmail", "acct-omega"
	gmailHome := filepath.Join(dataDir, "profiles", "codex", "kivergmail", "home")
	omegaHome := filepath.Join(dataDir, "profiles", "codex", "omega", "home")
	writeAuth(t, filepath.Join(gmailHome, "auth.json"), gmailID, "kiver.omegaedu@gmail.com")
	writeAuth(t, filepath.Join(omegaHome, "auth.json"), omegaID, "kiver@omegasistemas.net.br")
	writeAuth(t, filepath.Join(hostHome, ".codex", "auth.json"), gmailID, "kiver.omegaedu@gmail.com")

	now := time.Now()
	// Simulate ledger switch omega → gmail, then a fresh host rollout for gmail.
	ledger := filepath.Join(dataDir, "codex-host-auth-history.jsonl")
	_ = os.MkdirAll(filepath.Dir(ledger), 0700)
	omegaObs := now.Add(-2 * time.Hour).UTC().Format(time.RFC3339Nano)
	gmailObs := now.Add(-5 * time.Minute).UTC().Format(time.RFC3339Nano)
	content := fmt.Sprintf(`{"observed_at":%q,"account_id":%q}
{"observed_at":%q,"account_id":%q}
`, omegaObs, omegaID, gmailObs, gmailID)
	if err := os.WriteFile(ledger, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	resetWeekly := now.Add(72 * time.Hour).Unix()
	writeRollout(t, filepath.Join(hostHome, ".codex", "sessions", "2026", "09", "11",
		"rollout-2026-09-11T19-00-00-01a092b4-a0fd-7d40-84e2-8823d02ca804.jsonl"),
		100, 44, resetWeekly, now, "")

	adapter := New()
	gmail := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "kivergmail"})
	if gmail.Status != model.UsageLive && gmail.Status != model.UsageEstimated {
		t.Fatalf("gmail should ingest host same-account rollout, got %s err=%s", gmail.Status, gmail.Error)
	}
	if len(gmail.Windows) < 2 {
		t.Fatalf("expected 5h+weekly, got %#v", gmail.Windows)
	}
	if *gmail.Windows[0].RemainingPercent != 0 {
		t.Fatalf("5h remaining=%v want 0", *gmail.Windows[0].RemainingPercent)
	}
	if *gmail.Windows[1].RemainingPercent != 56 {
		t.Fatalf("weekly remaining=%v want 56", *gmail.Windows[1].RemainingPercent)
	}

	omega := adapter.GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "omega"})
	if omega.Status == model.UsageLive || omega.Status == model.UsageEstimated {
		if len(omega.Windows) > 0 && omega.Windows[0].RemainingPercent != nil && *omega.Windows[0].RemainingPercent == 0 {
			t.Fatal("omega must not inherit gmail 0% 5h from host")
		}
	}
}

func TestCodexRolloutRankedByEventTimestampNotModTime(t *testing.T) {
	dataDir := codexTestEnv(t)
	home := filepath.Join(dataDir, "profiles", "codex", "ranked", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-ranked", "ranked@example.com")
	sess := filepath.Join(home, "sessions")
	now := time.Now()

	// Newest mtime but an old rate_limits event.
	stale := filepath.Join(sess, "rollout-stale.jsonl")
	writeRollout(t, stale, 90, 90, now.Add(time.Hour).Unix(), now.Add(-40*time.Minute), "")
	_ = os.Chtimes(stale, now, now)

	// Older mtime but the most recent rate_limits event.
	fresh := filepath.Join(sess, "rollout-fresh.jsonl")
	writeRollout(t, fresh, 20, 30, now.Add(time.Hour).Unix(), now.Add(-1*time.Minute), "")
	_ = os.Chtimes(fresh, now.Add(-30*time.Minute), now.Add(-30*time.Minute))

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "ranked"})
	if *snap.Windows[0].RemainingPercent != 80 {
		t.Fatalf("5h remaining=%v want 80 from the newest event, not the newest file", *snap.Windows[0].RemainingPercent)
	}
	if snap.Status != model.UsageLive {
		t.Fatalf("status=%s want LIVE for a 1 minute old event", snap.Status)
	}
}

func TestCodexTolerantToPartiallyWrittenLastLine(t *testing.T) {
	dataDir := codexTestEnv(t)
	home := filepath.Join(dataDir, "profiles", "codex", "partial", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-partial", "partial@example.com")
	path := filepath.Join(home, "sessions", "rollout-partial.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ts := now.UTC().Format(time.RFC3339Nano)
	// A complete event followed by a half-flushed line, as seen right after a
	// session ends while Codex is still appending.
	body := fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":12,"window_minutes":300,"resets_at":%d}}}}
{"timestamp":%q,"type":"event_msg","payload":{"type":"token_c`, ts, now.Add(time.Hour).Unix(), ts)
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, now, now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "partial"})
	if snap.Status != model.UsageLive {
		t.Fatalf("status=%s want LIVE; a truncated trailing line must be skipped", snap.Status)
	}
	if *snap.Windows[0].RemainingPercent != 88 {
		t.Fatalf("remaining=%v want 88", *snap.Windows[0].RemainingPercent)
	}
}

func TestHostOwnedAtFailsClosedBeforeFirstObservation(t *testing.T) {
	dataDir := codexTestEnv(t)
	path := filepath.Join(dataDir, "codex-host-auth-history.jsonl")
	now := time.Now().UTC()
	entry := hostAuthObservation{ObservedAt: now, AccountID: "acct-current"}
	raw, _ := json.Marshal(entry)
	if err := os.WriteFile(path, append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	if hostOwnedAt("acct-current", now.Add(-time.Hour), "acct-current") {
		t.Fatal("rollouts before the first ledger observation must not be attributed")
	}
	if !hostOwnedAt("acct-current", now.Add(time.Minute), "acct-current") {
		t.Fatal("rollouts after the observation should belong to the recorded owner")
	}
}

func TestHostCurrentOwnerAllowsFailsClosedWithoutLedgerEvidence(t *testing.T) {
	dataDir := codexTestEnv(t)
	// No ledger file at all: being the current host login is not evidence.
	if _, err := os.Stat(filepath.Join(dataDir, "codex-host-auth-history.jsonl")); err == nil {
		t.Fatal("expected no ledger for this test")
	}
	if hostCurrentOwnerAllows("acct-x", time.Now().Add(-time.Hour), "acct-x") {
		t.Fatal("ownership must fail closed when the ledger has no observation")
	}
}

func TestCodexRateLimitsWithoutTokenCountType(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)

	home := filepath.Join(dataDir, "profiles", "codex", "splash", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-splash", "splash@example.com")
	now := time.Now()
	ts := now.UTC().Format(time.RFC3339Nano)
	path := filepath.Join(home, "sessions", "rollout-splash.jsonl")
	_ = os.MkdirAll(filepath.Dir(path), 0700)
	// Splash-style event: rate_limits present without type=token_count.
	body := fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"status_dump","rate_limits":{"primary":{"used_percent":100,"window_minutes":300,"resets_at":%d},"secondary":{"used_percent":44,"window_minutes":10080,"resets_at":%d}}}}
`, ts, now.Add(time.Hour).Unix(), now.Add(72*time.Hour).Unix())
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, now, now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "splash"})
	if snap.Status != model.UsageLive {
		t.Fatalf("status=%s want LIVE from non-token_count rate_limits", snap.Status)
	}
	if *snap.Windows[0].RemainingPercent != 0 || *snap.Windows[1].RemainingPercent != 56 {
		t.Fatalf("remaining=%v/%v", *snap.Windows[0].RemainingPercent, *snap.Windows[1].RemainingPercent)
	}
}

func TestCodexZeroUsedMeansHundredPercentRemaining(t *testing.T) {
	limits := rolloutRateLimits{
		Primary: &rateLimitWindow{UsedPercent: pct(0), WindowMinutes: 300, ResetsAt: time.Now().Add(time.Hour).Unix()},
	}
	windows := buildWindowsFromRateLimits(limits)
	if len(windows) != 1 || windows[0].RemainingPercent == nil || windows[0].UsedPercent == nil {
		t.Fatalf("expected one fully measured Codex window, got %#v", windows)
	}
	if *windows[0].RemainingPercent != 100 || *windows[0].UsedPercent != 0 {
		t.Fatalf("Codex used=0 must normalize to remaining=100 used=0, got remaining=%v used=%v", *windows[0].RemainingPercent, *windows[0].UsedPercent)
	}
}

func TestCodexUsedPercentDecodeDistinguishesAbsentNullAndZero(t *testing.T) {
	var absent, nul, zero rateLimitWindow
	if err := json.Unmarshal([]byte(`{"window_minutes":300}`), &absent); err != nil {
		t.Fatal(err)
	}
	if absent.UsedPercent != nil {
		t.Fatal("absent used_percent must decode as nil, never as a measured zero")
	}
	if err := json.Unmarshal([]byte(`{"used_percent":null}`), &nul); err != nil {
		t.Fatal(err)
	}
	if nul.UsedPercent != nil {
		t.Fatal("null used_percent must decode as nil, never as a measured zero")
	}
	if err := json.Unmarshal([]byte(`{"used_percent":0}`), &zero); err != nil {
		t.Fatal(err)
	}
	if zero.UsedPercent == nil || *zero.UsedPercent != 0 {
		t.Fatal("explicit zero used_percent is measured evidence and must stay a pointer to zero")
	}
}

func writeSecondaryOnlyRollout(t *testing.T, path string, usedWeekly float64, resetsAt int64, timestamp time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	ts := timestamp.UTC().Format(time.RFC3339Nano)
	content := fmt.Sprintf(`{"timestamp":%q,"type":"session_meta","payload":{"session_id":"sess-sec"}}
{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"secondary":{"used_percent":%v,"window_minutes":10080,"resets_at":%d}}}}
`, ts, ts, usedWeekly, resetsAt)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, timestamp, timestamp)
}

func TestCodexSecondaryOnlyAndMissingPercent(t *testing.T) {
	dataDir := codexTestEnv(t)
	home := filepath.Join(dataDir, "profiles", "codex", "seconly", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-seconly", "seconly@example.com")
	now := time.Now()
	path := filepath.Join(home, "sessions", "rollout-seconly.jsonl")
	writeSecondaryOnlyRollout(t, path, 20, now.Add(72*time.Hour).Unix(), now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "seconly"})
	if snap.Status != model.UsageLive {
		t.Fatalf("status=%s want LIVE for a fresh secondary-only rollout", snap.Status)
	}
	if snap.Source != model.SourceObservation {
		t.Fatalf("source=%s want OBSERVATION", snap.Source)
	}
	if len(snap.Windows) != 1 {
		t.Fatalf("secondary-only rollout must not synthesize a 5h window: %#v", snap.Windows)
	}
	w := snap.Windows[0]
	if w.Kind != "weekly" || w.Group != "claude_gpt" {
		t.Fatalf("window=%s/%s want weekly/claude_gpt", w.Kind, w.Group)
	}
	if w.RemainingPercent == nil || *w.RemainingPercent != 80 || w.UsedPercent == nil || *w.UsedPercent != 20 {
		t.Fatalf("weekly 20%% used must project 80%% remaining, got %#v", w)
	}
	if w.ResetTime == nil || w.ResetDescription == "" {
		t.Fatal("secondary-only evidence must keep reset metadata")
	}
	if snap.FetchedAt.IsZero() || time.Since(snap.FetchedAt) > time.Minute {
		t.Fatalf("FetchedAt=%v must come from the event instant", snap.FetchedAt)
	}
}

func TestCodexMissingUsedPercentIsNotFabricatedCapacity(t *testing.T) {
	dataDir := codexTestEnv(t)
	home := filepath.Join(dataDir, "profiles", "codex", "nopct", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-nopct", "nopct@example.com")
	now := time.Now()
	ts := now.UTC().Format(time.RFC3339Nano)
	path := filepath.Join(home, "sessions", "rollout-nopct.jsonl")
	// Primary omits used_percent entirely; secondary sends explicit null.
	body := fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"window_minutes":300,"resets_at":%d},"secondary":{"used_percent":null,"window_minutes":10080,"resets_at":%d}}}}
`, ts, now.Add(time.Hour).Unix(), now.Add(72*time.Hour).Unix())
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, now, now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "nopct"})
	if snap.Status != model.UsageLive {
		t.Fatalf("status=%s want LIVE; missing percents are still fresh evidence", snap.Status)
	}
	if snap.Confidence != model.UsageConfidenceLow {
		t.Fatalf("confidence=%s want LOW when no observed window carries a percentage", snap.Confidence)
	}
	if len(snap.Windows) != 2 {
		t.Fatalf("windows=%d want both observed slots preserved", len(snap.Windows))
	}
	for i, w := range snap.Windows {
		if w.RemainingPercent != nil || w.UsedPercent != nil {
			t.Fatalf("window %d fabricated capacity from a missing used_percent: %#v", i, w)
		}
		if w.Kind == "" || w.ResetTime == nil {
			t.Fatalf("window %d lost kind/reset metadata: %#v", i, w)
		}
	}
	if snap.Windows[0].Kind != "5h" || snap.Windows[1].Kind != "weekly" {
		t.Fatalf("kinds=%s/%s", snap.Windows[0].Kind, snap.Windows[1].Kind)
	}
	view := quota.BuildQuotaView(snap, "nopct@example.com", "Plus")
	if _, ok := view.BestGroupRemaining(); ok {
		t.Fatal("missing used_percent must not project 100%% usable capacity")
	}
}

// TestCodexPartialMeasuredRolloutKeepsCurrentMarker separates a current
// observation with one unscored slot from legacy cache. The measured weekly
// window stays routable; only the missing marker of old decoders is quarantined.
func TestCodexPartialMeasuredRolloutKeepsCurrentMarker(t *testing.T) {
	dataDir := codexTestEnv(t)
	home := filepath.Join(dataDir, "profiles", "codex", "partialpct", "home")
	writeAuth(t, filepath.Join(home, "auth.json"), "acct-partialpct", "partialpct@example.com")
	now := time.Now()
	ts := now.UTC().Format(time.RFC3339Nano)
	path := filepath.Join(home, "sessions", "rollout-partialpct.jsonl")
	body := fmt.Sprintf(`{"timestamp":%q,"type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"window_minutes":300,"resets_at":%d},"secondary":{"used_percent":20,"window_minutes":10080,"resets_at":%d}}}}
`, ts, now.Add(time.Hour).Unix(), now.Add(72*time.Hour).Unix())
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(path, now, now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "partialpct"})
	if snap.Status != model.UsageLive {
		t.Fatalf("status=%s want LIVE for a fresh partial rollout", snap.Status)
	}
	if snap.Confidence != model.UsageConfidenceMedium {
		t.Fatalf("confidence=%s want MEDIUM for a current partially measured observation", snap.Confidence)
	}
	if len(snap.Windows) != 2 {
		t.Fatalf("windows=%#v want both observed slots preserved", snap.Windows)
	}
	if snap.Windows[0].RemainingPercent != nil {
		t.Fatalf("unscored 5h slot fabricated capacity: %#v", snap.Windows[0])
	}
	if snap.Windows[1].Kind != "weekly" || snap.Windows[1].RemainingPercent == nil || *snap.Windows[1].RemainingPercent != 80 {
		t.Fatalf("weekly window=%#v want measured 80%% remaining", snap.Windows[1])
	}
}

func TestCodexHostAdoptsSecondaryOnlyRollout(t *testing.T) {
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	hostHome := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("HOME", hostHome)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)

	gmailID := "acct-gmail"
	gmailHome := filepath.Join(dataDir, "profiles", "codex", "synthetic", "home")
	writeAuth(t, filepath.Join(gmailHome, "auth.json"), gmailID, "synthetic@example.test")
	writeAuth(t, filepath.Join(hostHome, ".codex", "auth.json"), gmailID, "synthetic@example.test")
	seedHostAuthObservation(t, dataDir, gmailID, time.Now().Add(-time.Minute))

	now := time.Now()
	writeSecondaryOnlyRollout(t, filepath.Join(hostHome, ".codex", "sessions", "2026", "09", "11",
		"rollout-2026-09-11T20-00-00-01a092b4-a0fd-7d40-84e2-8823d02ca804.jsonl"),
		20, now.Add(72*time.Hour).Unix(), now)

	snap := New().GetUsage(context.Background(), model.Profile{Provider: "codex", Name: "synthetic"})
	if snap.Status != model.UsageLive && snap.Status != model.UsageEstimated {
		t.Fatalf("host secondary-only rollout must be adoptable, got %s err=%s", snap.Status, snap.Error)
	}
	if len(snap.Windows) != 1 {
		t.Fatalf("windows=%#v want only the weekly slot", snap.Windows)
	}
	if snap.Windows[0].Kind != "weekly" || snap.Windows[0].RemainingPercent == nil || *snap.Windows[0].RemainingPercent != 80 {
		t.Fatalf("weekly window=%#v want 80%% remaining", snap.Windows[0])
	}
}

// fakeUsageRPC stands in for the app-server stdio transport so the official
// parse boundary can be exercised without spawning a real codex binary.
type fakeUsageRPC struct {
	results map[string]json.RawMessage
	closed  bool
}

func (f *fakeUsageRPC) Call(_ context.Context, method string, _ any) (json.RawMessage, error) {
	if raw, ok := f.results[method]; ok {
		return raw, nil
	}
	return nil, fmt.Errorf("unexpected method %q", method)
}

func (f *fakeUsageRPC) Notify(context.Context, string, any) error { return nil }

func (f *fakeUsageRPC) Close() error {
	f.closed = true
	return nil
}

func TestCodexOfficialProbeSecondaryOnlyAndPlanTypes(t *testing.T) {
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "pro-synthetic", AccountID: "acct-pro", IdentityVersion: "email"}
	probeHome := t.TempDir()
	init, err := json.Marshal(map[string]any{"codexHome": probeHome})
	if err != nil {
		t.Fatal(err)
	}
	sameHome := func(a, b string) bool { return a == b }

	t.Run("secondary-only official read keeps the weekly slot", func(t *testing.T) {
		reset := time.Now().Add(72 * time.Hour).Unix()
		payload := fmt.Sprintf(`{"accountId":"acct-pro","rateLimits":{"secondary":{"usedPercent":20,"windowDurationMins":10080,"resetsAt":%d}}}`, reset)
		rpc := &fakeUsageRPC{results: map[string]json.RawMessage{
			"initialize":              init,
			"account/rateLimits/read": json.RawMessage(payload),
		}}
		snap, err := sdkparser.Probe(context.Background(), rpc, scope, "acct-pro", probeHome, sameHome, time.Now)
		if err != nil {
			t.Fatalf("Probe: %v", err)
		}
		if len(snap.Windows) != 1 {
			t.Fatalf("windows=%#v want only weekly", snap.Windows)
		}
		if snap.Windows[0].Kind != "weekly" || snap.Windows[0].RemainingPercent == nil || *snap.Windows[0].RemainingPercent != 80 {
			t.Fatalf("weekly window=%#v want 80%% remaining", snap.Windows[0])
		}
		if snap.Confidence != model.UsageConfidenceHigh {
			t.Fatalf("confidence=%s want HIGH for official read", snap.Confidence)
		}
	})

	t.Run("null official used_percent is not fabricated capacity", func(t *testing.T) {
		reset := time.Now().Add(time.Hour).Unix()
		payload := fmt.Sprintf(`{"accountId":"acct-pro","rateLimits":{"primary":{"usedPercent":null,"windowDurationMins":300,"resetsAt":%d}}}`, reset)
		rpc := &fakeUsageRPC{results: map[string]json.RawMessage{
			"initialize":              init,
			"account/rateLimits/read": json.RawMessage(payload),
		}}
		snap, err := sdkparser.Probe(context.Background(), rpc, scope, "acct-pro", probeHome, sameHome, time.Now)
		if err != nil {
			t.Fatalf("Probe: %v", err)
		}
		if len(snap.Windows) != 1 {
			t.Fatalf("windows=%#v", snap.Windows)
		}
		if snap.Windows[0].RemainingPercent != nil || snap.Windows[0].UsedPercent != nil {
			t.Fatalf("null used_percent fabricated capacity: %#v", snap.Windows[0])
		}
	})

	t.Run("pro and prolite plan types stay distinct", func(t *testing.T) {
		for plan, want := range map[string]string{"pro": "ChatGPT Pro", "prolite": "ChatGPT Prolite"} {
			claims := fmt.Sprintf(`{"https://api.openai.com/auth":{"chatgpt_plan_type":%q}}`, plan)
			token := "header." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".signature"
			raw := fmt.Sprintf(`{"tokens":{"id_token":%q}}`, token)
			_, _, got, _ := parseCodexAuthBytes([]byte(raw))
			if got != want {
				t.Fatalf("plan=%q got %q want %q", plan, got, want)
			}
		}
	})
}
