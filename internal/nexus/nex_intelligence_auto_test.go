package nexus

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/nexus/intelligence"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/IAPro-Community/nexus/internal/testutil"
)

// installFakeCodexCLI puts the portable `codex` stand-in at the front of PATH.
// It is a real executable on every platform, so the readiness contract is
// verified identically on Linux, macOS and Windows.
func installFakeCodexCLI(t *testing.T, argsCapturePath, replyText string) string {
	t.Helper()
	binDir := t.TempDir()
	testutil.WriteSpecBinary(t, binDir, "codex")
	t.Setenv("FIXTURE_CLI_SPEC", fmt.Sprintf(
		`{"version":"codex-cli 0.99.0","args_file":%q,"stdout":[%q]}`,
		argsCapturePath, replyText))
	return binDir
}

func setupIsolatedNexIntelligenceEnv(t *testing.T, withBinDir string) string {
	t.Helper()
	cfgDir := t.TempDir()
	dataDir := t.TempDir()
	homeDir := t.TempDir()
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("HOME", homeDir)
	t.Setenv("NEXUS_REAL_HOME", "")
	if withBinDir != "" {
		t.Setenv("PATH", withBinDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	} else {
		t.Setenv("PATH", t.TempDir())
	}
	return dataDir
}

func seedAuthenticatedCodexProfile(t *testing.T, profileName string) {
	t.Helper()
	if _, err := profile.Create("codex", profileName); err != nil {
		t.Fatalf("create codex profile: %v", err)
	}
	home, err := coreconfig.ProfileHome("codex", profileName)
	if err != nil {
		t.Fatalf("profile home: %v", err)
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatalf("mkdir profile home: %v", err)
	}
	payload, err := json.Marshal(map[string]any{
		"email": "nex-test@example.com",
		"https://api.openai.com/auth": map[string]any{
			"chatgpt_account_id": "acc-nex-test",
			"chatgpt_plan_type":  "plus",
		},
	})
	if err != nil {
		t.Fatalf("marshal auth payload: %v", err)
	}
	jwt := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." +
		base64.RawURLEncoding.EncodeToString(payload) + ".sig"
	authFile, err := json.Marshal(map[string]any{
		"tokens": map[string]any{
			"id_token":      jwt,
			"access_token":  "acc",
			"refresh_token": "ref",
		},
	})
	if err != nil {
		t.Fatalf("marshal auth.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(home, "auth.json"), authFile, 0o600); err != nil {
		t.Fatalf("write auth.json: %v", err)
	}
}

func TestResolveNexChatProviderRequiresOptInForReadyReadOnlyCodexAndEnforcesSandboxArgs(t *testing.T) {
	argsFile := filepath.Join(t.TempDir(), "codex-args.txt")
	binDir := installFakeCodexCLI(t, argsFile, "Cotas normais em codex:work.")
	setupIsolatedNexIntelligenceEnv(t, binDir)
	seedAuthenticatedCodexProfile(t, "work")

	n := NewWithStoreAndExecutor(nil, nil)
	if prov, _, _, err := n.ResolveNexChatProvider(context.Background(), ""); prov != nil || !errors.Is(err, intelligence.ErrIntelligenceUnavailable) {
		t.Fatal("OFF must deny even a ready CLI")
	}
	if _, err := os.Stat(argsFile); !os.IsNotExist(err) {
		t.Fatal("OFF ran CLI")
	}
	if err := n.SetIntelligenceConfig(coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceCLI, Provider: "codex", Profile: "missing"}); err != nil {
		t.Fatal(err)
	}
	if prov, _, _, _ := n.ResolveNexChatProvider(context.Background(), ""); prov != nil {
		t.Fatal("unauthorized fallback")
	}
	if err := n.SetIntelligenceConfig(coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceCLI, Provider: "codex", Profile: "work"}); err != nil {
		t.Fatal(err)
	}
	prov, source, assistance, err := n.ResolveNexChatProvider(context.Background(), "")
	if err != nil {
		t.Fatalf("expected auto resolution to succeed, got err=%v assistance=%+v", err, assistance)
	}
	if source != "configured_model" {
		t.Fatalf("expected configured_model source, got %q", source)
	}
	if assistance != nil {
		t.Fatalf("expected nil assistance when resolved, got %+v", assistance)
	}
	cliProv, ok := prov.(*intelligence.CLIProvider)
	if !ok || !cliProv.SupportsNexReadOnly() {
		t.Fatalf("expected CLIProvider with Nex read-only support, got %T", prov)
	}
	reply, err := cliProv.NexReply(context.Background(), "persona", "como estao minhas cotas?")
	if err != nil {
		t.Fatalf("NexReply error: %v", err)
	}
	if reply != "Cotas normais em codex:work." {
		t.Fatalf("unexpected reply: %q", reply)
	}
	rawArgs, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read captured args: %v", err)
	}
	invoked := strings.Join(strings.Split(strings.TrimSuffix(string(rawArgs), "\x00"), "\x00"), " ")
	if !strings.Contains(invoked, "--sandbox read-only --ask-for-approval never exec") {
		t.Fatalf("expected read-only sandbox flags before exec, got %q", invoked)
	}
}

func TestResolveNexChatProviderReturnsSetupAssistanceWhenNoReadyProvider(t *testing.T) {
	setupIsolatedNexIntelligenceEnv(t, "")
	if _, err := profile.Create("codex", "default"); err != nil {
		t.Fatalf("create profile: %v", err)
	}

	n := NewWithStoreAndExecutor(nil, nil)
	prov, source, assistance, err := n.ResolveNexChatProvider(context.Background(), "")
	if !errors.Is(err, intelligence.ErrIntelligenceUnavailable) {
		t.Fatalf("expected ErrIntelligenceUnavailable, got %v (prov=%v source=%q)", err, prov, source)
	}
	if assistance == nil {
		t.Fatal("expected structured setup assistance when no provider is available")
	}
	if assistance.CanAutoConfigure {
		t.Fatalf("expected CanAutoConfigure=false when binary is absent, got %+v", assistance)
	}
	if assistance.Reason != "intelligence_disabled" {
		t.Fatal(assistance)
	}
	assistance = n.InspectNexSetupAssistance(context.Background(), "diagnostic")
	if len(assistance.Candidates) != 1 || assistance.Candidates[0].Reason != "cli_not_installed" {
		t.Fatalf("unexpected setup candidates: %+v", assistance.Candidates)
	}
}

func TestAutoConfigureNexIntelligenceAutoAndOpenAI(t *testing.T) {
	argsFile := filepath.Join(t.TempDir(), "codex-args.txt")
	binDir := installFakeCodexCLI(t, argsFile, "ok")
	setupIsolatedNexIntelligenceEnv(t, binDir)
	seedAuthenticatedCodexProfile(t, "auto-prof")

	n := NewWithStoreAndExecutor(nil, nil)
	status, err := n.AutoConfigureNexIntelligence(context.Background(), AutoConfigureIntelligenceRequest{
		Mode: "AUTO",
	})
	if err != nil {
		t.Fatalf("AutoConfigure AUTO failed: %v", err)
	}
	if status.Mode != coreconfig.IntelligenceCLI || status.Provider != "codex" || status.Profile != "auto-prof" || !status.Available {
		t.Fatalf("unexpected AUTO status: %+v", status)
	}

	for _, stale := range []AutoConfigureIntelligenceRequest{
		{Mode: "AUTO", Provider: "codex", Profile: "no-longer-available", Model: "must-not-apply"},
		{Mode: "AUTO", Provider: "other", Profile: "auto-prof", Model: "must-not-apply"},
	} {
		if _, err := n.AutoConfigureNexIntelligence(context.Background(), stale); err == nil {
			t.Fatal("a stale card must not fall back to another profile")
		}
		if cfg, err := n.GetIntelligenceConfig(); err != nil || cfg.Profile != "auto-prof" || cfg.Model != "" {
			t.Fatal("stale selection changed the configuration", err)
		}
	}
	// Empty OpenAI base_url must fail validation cleanly.
	if _, err := n.AutoConfigureNexIntelligence(context.Background(), AutoConfigureIntelligenceRequest{
		Mode: coreconfig.IntelligenceOpenAICompatible,
	}); err == nil {
		t.Fatal("expected OpenAI auto-configure without base_url/model to fail validation")
	}

	// Valid local OpenAI-compatible (Ollama-style) configuration succeeds without raw secret in body.
	oaiStatus, err := n.AutoConfigureNexIntelligence(context.Background(), AutoConfigureIntelligenceRequest{
		Mode:    coreconfig.IntelligenceOpenAICompatible,
		BaseURL: "http://127.0.0.1:11434/v1",
		Model:   "qwen2.5-coder:7b",
	})
	if err != nil {
		t.Fatalf("AutoConfigure OpenAI failed: %v", err)
	}
	if oaiStatus.Mode != coreconfig.IntelligenceOpenAICompatible || oaiStatus.BaseURL != "http://127.0.0.1:11434/v1" {
		t.Fatalf("unexpected OpenAI status: %+v", oaiStatus)
	}
}

func TestNexFallbackRouteReportsPaidConsent(t *testing.T) {
	argsFile := filepath.Join(t.TempDir(), "codex-args.txt")
	binDir := installFakeCodexCLI(t, argsFile, "ok")
	setupIsolatedNexIntelligenceEnv(t, binDir)
	seedAuthenticatedCodexProfile(t, "work")
	scope, err := profile.AccountScope("codex", "work", "acc-nex-test")
	if err != nil {
		t.Fatal(err)
	}
	remaining := 75.0
	usagePath := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "work", "usage.json")
	if err := writeMonitoringSelectionJSON(usagePath, model.UsageSnapshot{
		ProviderID: "codex", ProfileID: "work", Status: model.UsageLive, Source: model.SourceCLIOutput,
		FetchedAt: time.Now().UTC(), Account: "acc-nex-test", AccountScope: scope,
		Windows: []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &remaining}},
	}); err != nil {
		t.Fatal(err)
	}
	n := NewWithStoreAndExecutor(nil, nil)
	cfg := coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceCLI, Provider: "codex", Profile: "missing", NexFallbackProfiles: []string{"work"}}
	if err := n.SetIntelligenceConfig(cfg); err != nil {
		t.Fatal(err)
	}
	_, _, assistance, route, err := n.ResolveNexChatProviderWithRoute(context.Background(), "")
	if err != nil {
		t.Fatalf("fallback resolution failed: %v, assistance=%+v", err, assistance)
	}
	if !route.Fallback || route.AllowPaidFallback {
		t.Fatalf("unexpected route: %+v", route)
	}
	if decision := EvaluateNexSpendGuard(&HUDCostSummary{BudgetLevel: CostBudgetOK}, NexSpendPolicy{AllowPaidFallback: route.AllowPaidFallback}, route.Fallback); decision.Allowed {
		t.Fatalf("fallback allowed without paid consent: %+v", decision)
	}
	cfg.NexAllowPaidFallback = true
	if err := n.SetIntelligenceConfig(cfg); err != nil {
		t.Fatal(err)
	}
	_, _, _, route, err = n.ResolveNexChatProviderWithRoute(context.Background(), "")
	if err != nil || !route.Fallback || !route.AllowPaidFallback {
		t.Fatalf("authorized route: %+v, err=%v", route, err)
	}
	if decision := EvaluateNexSpendGuard(&HUDCostSummary{BudgetLevel: CostBudgetOK}, NexSpendPolicy{AllowPaidFallback: route.AllowPaidFallback}, route.Fallback); !decision.Allowed {
		t.Fatalf("fallback should honor paid consent: %+v", decision)
	}
	if decision := EvaluateNexSpendGuard(nil, NexSpendPolicy{AllowPaidFallback: route.AllowPaidFallback}, route.Fallback); decision.Allowed {
		t.Fatalf("unknown budget must remain blocked: %+v", decision)
	}
	if _, err := os.Stat(argsFile); !os.IsNotExist(err) {
		t.Fatal("routing and budget inspection must not dispatch a prompt")
	}
	cfg.Profile = "work"
	cfg.NexAllowPaidFallback = false
	if err := n.SetIntelligenceConfig(cfg); err != nil {
		t.Fatal(err)
	}
	_, _, _, route, err = n.ResolveNexChatProviderWithRoute(context.Background(), "")
	if err != nil || route.Fallback {
		t.Fatalf("primary route: %+v, err=%v", route, err)
	}
}

func TestAutoConfigureDoesNotRevealLocalFiles(t *testing.T) {
	setupIsolatedNexIntelligenceEnv(t, t.TempDir())
	present := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(present, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	answers := map[string]bool{}
	for _, path := range []string{present, present + "-missing", filepath.Dir(present)} {
		_, err := NewWithStoreAndExecutor(nil, nil).AutoConfigureNexIntelligence(context.Background(), AutoConfigureIntelligenceRequest{
			Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: "https://example.invalid", Model: "m", APIKeyFile: path,
		})
		if err == nil {
			t.Fatalf("api_key_file %q was accepted", path)
		}
		answers[err.Error()] = true
	}
	if len(answers) != 1 {
		t.Fatalf("the answer depends on the file: %v", answers)
	}
}
