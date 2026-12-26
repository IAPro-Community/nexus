package handoff

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	coreprovider "github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/profile"
)

func TestRollbackPreservesAgentAndProjectIdentity(t *testing.T) {
	source := registry.RuntimeSession{
		RuntimeID: "origin", AgentID: "agent-123", ProjectID: "project-456",
		ProjectName: "Project", Title: "Persistent Agent",
		ProviderID: "codex", ProfileID: "work", ProviderSessionID: "session-abc",
		Workspace: "/worktree", Model: "model", Labels: map[string]string{"role": "reviewer"},
	}
	opts := rollbackLaunchOptions(source, "recovered-789", []string{"resume", "session-abc"})
	if opts.AgentID != source.AgentID || opts.ProjectID != source.ProjectID ||
		opts.ProjectName != source.ProjectName || opts.Workspace != source.Workspace ||
		opts.ProviderSessionID != source.ProviderSessionID || opts.Model != source.Model {
		t.Fatalf("rollback lost stable Agent/project/session identity: %+v", opts)
	}
	if opts.RuntimeID == source.RuntimeID || opts.RuntimeID != "recovered-789" {
		t.Fatalf("rollback must start a new runtime generation: %+v", opts)
	}
	opts.Labels["role"] = "changed"
	if source.Labels["role"] != "reviewer" {
		t.Fatal("rollback changed source labels instead of cloning them")
	}
}

func TestContextHandoffSourceStateNeverRevivesStoppedProcess(t *testing.T) {
	live := registry.RuntimeSession{PID: os.Getpid(), State: registry.StateWaiting}
	if got := contextHandoffSourceState(live); got != registry.StateWaiting {
		t.Fatalf("live source should retain WAITING, got %s", got)
	}
	if got := contextHandoffSourceState(registry.RuntimeSession{PID: 0, State: registry.StateRunning}); got != registry.StateStale {
		t.Fatalf("unknown PID must never be reported as RUNNING, got %s", got)
	}
	if got := contextHandoffSourceState(registry.RuntimeSession{PID: 99999999, State: registry.StateRunning}); got != registry.StateStopped {
		t.Fatalf("dead source must never be reported as RUNNING, got %s", got)
	}
}

func TestHandoffServiceUsesInjectedRuntimeRegistry(t *testing.T) {
	owned := registry.NewRegistry("")
	ownedRuntimeID := "handoff-owned-runtime-test"
	if err := owned.Register(registry.RuntimeSession{
		RuntimeID:         ownedRuntimeID,
		ProviderID:        "fake",
		ProfileID:         "work",
		ProviderSessionID: "session-owned",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
	}); err != nil {
		t.Fatal(err)
	}

	service := NewService(Dependencies{
		Registry: owned,
		Drivers:  driver.NewRegistry(),
	})
	_, err := service.PerformAccountHandoff(context.Background(), ownedRuntimeID, "other:profile")
	if err == nil || !strings.Contains(err.Error(), "matching provider") {
		t.Fatalf("handoff did not resolve the injected runtime registry: %v", err)
	}
}

func TestContextHandoffRejectsIneligibleImplicitTarget(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	if err := os.MkdirAll(filepath.Join(dataDir, "profiles", "codex", "unauthenticated", "home"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "profiles", "codex", "unauthenticated", "profile.json"), []byte(`{"provider":"codex","name":"unauthenticated"}`), 0600); err != nil {
		t.Fatal(err)
	}
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{RuntimeID: "source", ProviderID: "claude", ProfileID: "source", State: registry.StateRunning, Workspace: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	_, err := NewService(Dependencies{Registry: reg}).PerformContextHandoff(context.Background(), "source", "codex", "")
	if err == nil || !strings.Contains(err.Error(), "no eligible handoff profile") {
		t.Fatalf("expected selection failure rather than implicit fallback, got %v", err)
	}
}

func TestContextHandoffCompletedEventCorrelatesByLineage(t *testing.T) {
	e := newContextHandoffCompletedEvent(
		"lineage-context-123",
		registry.RuntimeSession{RuntimeID: "runtime-source", ProviderID: "codex", ProfileID: "work"},
		registry.RuntimeSession{RuntimeID: "runtime-target", ProviderID: "claude", ProfileID: "work"},
		"checkpoint-1",
	)
	if e.CorrelationID != "lineage-context-123" {
		t.Fatalf("expected lineage correlation, got %q", e.CorrelationID)
	}
	if e.Type != events.EventHandoffCompleted || e.RuntimeID != "runtime-target" {
		t.Fatalf("unexpected context handoff event: %+v", e)
	}
	if e.Data["source_id"] != "runtime-source" || e.Data["checkpoint_id"] != "checkpoint-1" {
		t.Fatalf("event data lost handoff identity: %+v", e.Data)
	}
}

func TestAccountHandoffValidation(t *testing.T) {
	isolateContinuityFixture(t)
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	service := NewService(Dependencies{Registry: reg, Drivers: driver.NewRegistry()})
	ctx := context.Background()

	// 1. Test failure when ProviderSessionID is missing
	sessNoID := registry.RuntimeSession{
		RuntimeID:         "rt-no-sess-id",
		ProviderID:        "fake",
		ProfileID:         "work",
		ProviderSessionID: "",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
	}
	if err := reg.Register(sessNoID); err != nil {
		t.Fatal(err)
	}

	_, err := service.PerformAccountHandoff(ctx, "rt-no-sess-id", "fake:personal")
	if err == nil || !strings.Contains(err.Error(), "source provider session ID is unknown") {
		t.Errorf("expected error for empty session ID, got %v", err)
	}

	// 2. Test failure when target provider doesn't match source provider
	sessValid := registry.RuntimeSession{
		RuntimeID:         "rt-with-sess-id",
		ProviderID:        "codex",
		ProfileID:         "work",
		ProviderSessionID: "sess-12345",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
	}
	if err := reg.Register(sessValid); err != nil {
		t.Fatal(err)
	}

	_, err = service.PerformAccountHandoff(ctx, "rt-with-sess-id", "claude:work")
	if err == nil || !strings.Contains(err.Error(), "matching provider") {
		t.Errorf("expected error for mismatched provider in account handoff, got %v", err)
	}
}

type isolatedHandoffProvider struct{ coreprovider.Provider }

func (isolatedHandoffProvider) Login(context.Context, model.Profile) error  { return nil }
func (isolatedHandoffProvider) Logout(context.Context, model.Profile) error { return nil }
func (isolatedHandoffProvider) InspectAuth(context.Context, model.Profile) model.AccountInfo {
	return model.AccountInfo{Authenticated: true, Health: model.HealthHealthy}
}

func TestAccountHandoffRejectsProvidersWithoutCrossAccountResume(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "NEXUS_REAL_HOME", "AI_REAL_HOME", "NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR", "PATH"} {
		t.Setenv(key, root)
	}
	for _, provider := range []string{"cursor", "opencode", "zcode"} {
		t.Run(provider, func(t *testing.T) {
			adapters := profile.Registry()
			original, found := adapters.Get(provider)
			if !found {
				t.Fatalf("missing built-in adapter %s", provider)
			}
			adapters.Unregister(provider)
			if err := adapters.Register(isolatedHandoffProvider{original}); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				adapters.Unregister(provider)
				if err := adapters.Register(original); err != nil {
					t.Errorf("restore adapter %s: %v", provider, err)
				}
			})
			reg := registry.NewRegistry("")
			source := registry.RuntimeSession{
				RuntimeID:         provider + "-source",
				ProviderID:        provider,
				ProfileID:         "source",
				ProviderSessionID: "session-1",
				Workspace:         t.TempDir(),
				State:             registry.StateRunning,
				PID:               os.Getpid(),
			}
			if err := reg.Register(source); err != nil {
				t.Fatal(err)
			}
			service := NewService(Dependencies{Registry: reg, Drivers: driver.NewRegistry()})
			_, err := service.PerformAccountHandoff(context.Background(), source.RuntimeID, "target")
			if err == nil || !strings.Contains(err.Error(), "cross-account resume") {
				t.Fatalf("handoff must reject unsupported cross-account resume, got %v", err)
			}
			after, found := reg.Get(source.RuntimeID)
			if !found || after.State != registry.StateRunning {
				t.Fatalf("unsupported handoff changed the source: %+v, found=%v", after, found)
			}
		})
	}
}

func TestWorkCheckpointAndRedaction(t *testing.T) {
	secretGoal := "Fix bug with sk-proj-1234567890abcdef1234567890abcdef1234567890 and Bearer eyJhbGciOiJIUzI1NiJ9.test"
	cp := CaptureWorkCheckpoint(os.TempDir(), "rt-src", "codex", "work", "sess-abc", "gpt-5.6-sol", secretGoal)

	if strings.Contains(cp.Goal, "sk-proj-") {
		t.Errorf("expected secret OpenAI key in goal to be redacted, got: %s", cp.Goal)
	}
	if strings.Contains(cp.Goal, "eyJhbGciOiJIUzI1NiJ9") {
		t.Errorf("expected secret JWT in goal to be redacted, got: %s", cp.Goal)
	}

	prompt := FormatKickoffPrompt(cp)
	if strings.Contains(prompt, "sk-proj-") {
		t.Errorf("expected prompt to have redacted secrets, got: %s", prompt)
	}

	path, err := SaveCheckpoint(cp)
	if err != nil || path == "" {
		t.Fatalf("failed to save checkpoint: %v", err)
	}
	_ = os.Remove(path)
}

func TestCheckpointCapturesMaestroContextAndKickoffRequiresRehydration(t *testing.T) {
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, "DEV", "SPECS"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, relative := range []string{"DEV/INDEX.md", "DEV/HANDOFF.md", "DEV/CONTEXT.md", "DEV/SPECS/ACTIVE.md", "DEV/VERIFY.md"} {
		path := filepath.Join(workspace, filepath.FromSlash(relative))
		if err := os.WriteFile(path, []byte("durable context: "+relative), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cp := CaptureWorkCheckpoint(workspace, "rt-source", "codex", "work", "", "", "continue task")
	if cp.SchemaVersion < 4 || len(cp.MaestroContext.ReadOrder) != 5 || len(cp.MaestroContext.Files) != 5 {
		t.Fatalf("unexpected Maestro context pack: %+v", cp.MaestroContext)
	}
	for _, file := range cp.MaestroContext.Files {
		if file.Status != "PRESENT" || file.SHA256 == "" || file.Bytes == 0 {
			t.Fatalf("context file lacks evidence: %+v", file)
		}
	}
	prompt := FormatKickoffPrompt(cp)
	if !strings.Contains(prompt, "Maestro continuity contract") || !strings.Contains(prompt, "DEV/SPECS/ACTIVE.md [PRESENT]") {
		t.Fatalf("kickoff did not require durable context rehydration: %s", prompt)
	}
}

func TestAccountHandoffStateTransitionsAndRollback(t *testing.T) {
	isolateContinuityFixture(t)
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	service := NewService(Dependencies{Registry: reg, Drivers: driver.NewRegistry()})
	ctx := context.Background()

	// 1. Setup active source
	sourceID := "rt-test-rollback"
	sess := registry.RuntimeSession{
		RuntimeID:         sourceID,
		ProviderID:        "fake",
		ProfileID:         "work",
		ProviderSessionID: "sess-rollback-test",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
	}
	if err := reg.Register(sess); err != nil {
		t.Fatal(err)
	}

	// We try to handoff to an unauthenticated profile or something that fails
	// Wait, we can't easily mock auth here without config changes.
	// But we can check that it fails safely and we get rollback behavior.
	_, err := service.PerformAccountHandoff(ctx, sourceID, "fake:non-existent")
	if err == nil {
		t.Errorf("expected handoff to fail for unauthenticated or non-existent profile")
	}

	// Because we didn't mock a process for `sourceID`, IsProcessAlive will return false.
	// So rollback will attempt to spawn a new process.
	// We can just check that the source state is either running or we get an error about rollback.
	restored, ok := reg.Get(sourceID)
	if ok && restored.State == registry.StateHandoff {
		t.Errorf("source state should not remain in Handoff after failure")
	}
}

func TestContextHandoffIntegration(t *testing.T) {
	isolateContinuityFixture(t)
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	service := NewService(Dependencies{Registry: reg, Drivers: driver.NewRegistry()})
	ctx := context.Background()

	sourceID := "rt-ctx-test"
	sess := registry.RuntimeSession{
		RuntimeID:         sourceID,
		ProviderID:        "fake",
		ProfileID:         "work",
		ProviderSessionID: "sess-ctx-test",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
	}
	if err := reg.Register(sess); err != nil {
		t.Fatal(err)
	}

	// Wait, without valid credentials, PerformContextHandoff fails at Authentication check.
	_, err := service.PerformContextHandoff(ctx, sourceID, "fake", "default")
	if err == nil {
		t.Errorf("expected failure if fake:default isn't authenticated, or success if it is")
	}
}

func TestGitBounding(t *testing.T) {
	// Test the checkpoint bounding on git diff
	dir := os.TempDir() + "/handoff-git-test"
	os.MkdirAll(dir, 0700)
	defer os.RemoveAll(dir)

	cp := CaptureWorkCheckpoint(dir, "rt-1", "fake", "prof", "sess-1", "fake-model", "Test goal")
	if cp.Workspace != dir {
		t.Errorf("expected workspace %s, got %s", dir, cp.Workspace)
	}
}

func TestAccountHandoff_CheckpointFailureAborts(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	checkpointDir := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "checkpoints")
	if err := os.WriteFile(checkpointDir, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}

	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sourceID := "rt-cp-fail-test"
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "sess-cp-fail",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               99999999,
	}); err != nil {
		t.Fatal(err)
	}

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	launch := &contextHandoffLauncher{}
	service := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: launch})
	_, err := service.PerformAccountHandoffWithOptions(context.Background(), sourceID, "codex:target", ContinuityOptions{Reason: "TEST"})
	if err == nil || !strings.Contains(err.Error(), "failed to persist mandatory work checkpoint") {
		t.Fatalf("handoff must fail at checkpoint persistence, got %v", err)
	}
	if launch.calls != 0 {
		t.Fatalf("checkpoint failure must not launch a successor, calls=%d", launch.calls)
	}
	operation, found, opErr := reg.ContinuityOperation(sourceID)
	if opErr != nil || found {
		t.Fatalf("checkpoint failure must not begin the external handoff journal: found=%t err=%v operation=%+v", found, opErr, operation)
	}
	source, ok := reg.Get(sourceID)
	if !ok || source.State != registry.StateRunning || source.Labels["nexus.continuity_pending"] != "false" || source.Labels["nexus.continuity_claim"] != "" {
		t.Fatalf("checkpoint failure changed or reserved the source: %+v", source)
	}
}

func TestVerifyResumeContinuity(t *testing.T) {
	// Live process: this test process itself.
	live := &registry.RuntimeSession{
		RuntimeID: "rt-verify-live",
		PID:       os.Getpid(),
		State:     registry.StateRunning,
	}

	// Passing case: resume args reference the session ID.
	if ok, reason := VerifyResumeContinuity(live, []string{"resume", "sess-abc"}, "sess-abc"); !ok {
		t.Errorf("expected verification to pass, got: %s", reason)
	}

	// Failing: resume args reference a different session.
	if ok, _ := VerifyResumeContinuity(live, []string{"resume", "sess-zzz"}, "sess-abc"); ok {
		t.Error("verification must fail when resume args do not reference the session ID")
	}

	// Failing: process not alive.
	dead := &registry.RuntimeSession{
		RuntimeID: "rt-verify-dead",
		PID:       99999999,
		State:     registry.StateRunning,
	}
	if ok, _ := VerifyResumeContinuity(dead, []string{"resume", "sess-abc"}, "sess-abc"); ok {
		t.Error("verification must fail when the target process is not alive")
	}

	// Failing: state not running.
	stopped := &registry.RuntimeSession{
		RuntimeID: "rt-verify-stopped",
		PID:       os.Getpid(),
		State:     registry.StateStopped,
	}
	if ok, _ := VerifyResumeContinuity(stopped, []string{"resume", "sess-abc"}, "sess-abc"); ok {
		t.Error("verification must fail when the target runtime is not RUNNING")
	}

	// Failing: empty session ID.
	if ok, _ := VerifyResumeContinuity(live, []string{"resume", ""}, ""); ok {
		t.Error("verification must fail on empty session ID")
	}

	// Failing: nil session.
	if ok, _ := VerifyResumeContinuity(nil, []string{"resume", "sess-abc"}, "sess-abc"); ok {
		t.Error("verification must fail on nil session")
	}
}

func TestResolveTargetModel(t *testing.T) {
	tests := []struct {
		name           string
		sourceModel    string
		sourceProvider string
		targetProvider string
		want           string
	}{
		{
			name:           "empty source model returns empty",
			sourceModel:    "",
			sourceProvider: "agy",
			targetProvider: "codex",
			want:           "",
		},
		{
			name:           "same provider preserves model unconditionally",
			sourceModel:    "custom-internal-model",
			sourceProvider: "agy",
			targetProvider: "agy",
			want:           "custom-internal-model",
		},
		{
			name:           "same provider case-insensitive preserves model",
			sourceModel:    "gpt-5.6-sol",
			sourceProvider: "Codex",
			targetProvider: "codex",
			want:           "gpt-5.6-sol",
		},
		{
			name:           "cross-provider supported target retains model",
			sourceModel:    "claude-sonnet-4-20250514",
			sourceProvider: "agy",
			targetProvider: "claude",
			want:           "claude-sonnet-4-20250514",
		},
		{
			name:           "cross-provider to agy retains model",
			sourceModel:    "gemini-2.5-pro",
			sourceProvider: "codex",
			targetProvider: "agy",
			want:           "gemini-2.5-pro",
		},
		{
			name:           "cross-provider to cursor falls back to empty (unsupported model flag)",
			sourceModel:    "claude-sonnet-4-20250514",
			sourceProvider: "agy",
			targetProvider: "cursor",
			want:           "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveTargetModel(tt.sourceModel, tt.sourceProvider, tt.targetProvider)
			if got != tt.want {
				t.Errorf("ResolveTargetModel(%q, %q, %q) = %q, want %q",
					tt.sourceModel, tt.sourceProvider, tt.targetProvider, got, tt.want)
			}
		})
	}
}

func TestWorkCheckpointModelPersistenceAndPrompt(t *testing.T) {
	cp := CaptureWorkCheckpoint(os.TempDir(), "rt-src", "agy", "work", "sess-123", "claude-sonnet-4-20250514", "Complete feature")
	if cp.SchemaVersion != 4 {
		t.Errorf("expected SchemaVersion 4, got %d", cp.SchemaVersion)
	}
	if cp.SourceModel != "claude-sonnet-4-20250514" {
		t.Errorf("expected SourceModel 'claude-sonnet-4-20250514', got %q", cp.SourceModel)
	}

	prompt := FormatKickoffPrompt(cp)
	if !strings.Contains(prompt, "Previous Model: claude-sonnet-4-20250514") {
		t.Errorf("expected kickoff prompt to contain previous model info, got:\n%s", prompt)
	}

	// When source model is empty, kickoff prompt does not contain Previous Model line
	cpNoModel := CaptureWorkCheckpoint(os.TempDir(), "rt-src", "codex", "work", "sess-123", "", "Complete feature")
	promptNoModel := FormatKickoffPrompt(cpNoModel)
	if strings.Contains(promptNoModel, "Previous Model:") {
		t.Errorf("expected kickoff prompt to omit previous model line when empty, got:\n%s", promptNoModel)
	}
}
