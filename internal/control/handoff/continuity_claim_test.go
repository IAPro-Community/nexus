package handoff

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// The manual path (terminal/CLI/web request) and the monitor/automatic path
// must converge on one persistent continuity reservation per runtime, owned by
// a token that only its holder may release. The in-process subtests below use
// independent Registry instances over one shared registry file (the same
// cross-process lock path production uses); they exercise concurrent actors
// inside one test process. TestManualAndAutomaticHandoffCrossProcess then
// proves the same contract with real child OS processes (manual, terminal and
// monitor actors racing on the same registry file). No provider process is
// ever started: the driver gates preflight and the launcher refuses any Launch.

// continuityGate wraps a real provider driver with a deterministic preflight
// gate so tests can park a handoff in flight and interleave a competing actor.
// Optional file fields let a child OS process park in preflight and release
// from a parent-driven file barrier.
type continuityGate struct {
	base        driver.ControlDriver
	entered     chan struct{}
	hold        chan struct{}
	enteredFile string
	releaseFile string
	allow       bool
	reason      string
	once        sync.Once
}

func newContinuityGate(allow bool, reason string) *continuityGate {
	return &continuityGate{base: driver.NewCodexDriver(), allow: allow, reason: reason}
}

func waitForFile(path string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func (g *continuityGate) CanResume(ctx context.Context, p model.Profile, sessionID string) (bool, string) {
	if g.entered != nil {
		g.once.Do(func() { close(g.entered) })
	}
	if g.enteredFile != "" {
		if err := os.WriteFile(g.enteredFile, []byte("entered"), 0o600); err != nil {
			return false, fmt.Sprintf("gate marker write failed: %v", err)
		}
	}
	if g.releaseFile != "" && !waitForFile(g.releaseFile, 30*time.Second) {
		return false, "continuity gate never released"
	}
	if g.hold != nil {
		select {
		case <-g.hold:
		case <-ctx.Done():
			return false, "canceled while the continuity gate was held"
		}
	}
	if !g.allow {
		return false, g.reason
	}
	return true, ""
}

func (g *continuityGate) ProviderID() string {
	return g.base.ProviderID()
}

func (g *continuityGate) Detect(ctx context.Context) (model.DetectionResult, error) {
	return g.base.Detect(ctx)
}

func (g *continuityGate) Capabilities(ctx context.Context, p model.Profile) driver.ControlCapabilities {
	return g.base.Capabilities(ctx, p)
}

func (g *continuityGate) EffectiveCaps(ctx context.Context, p model.Profile) driver.EffectiveCapabilities {
	return g.base.EffectiveCaps(ctx, p)
}

func (g *continuityGate) BuildCommand(ctx context.Context, p model.Profile, extraArgs []string) (string, []string, []string, error) {
	return g.base.BuildCommand(ctx, p, extraArgs)
}

func (g *continuityGate) BuildKickoffArgs(ctx context.Context, p model.Profile, kickoffPrompt string) ([]string, error) {
	return g.base.BuildKickoffArgs(ctx, p, kickoffPrompt)
}

func (g *continuityGate) BuildResumeArgs(_ context.Context, _ model.Profile, sessionID string) ([]string, error) {
	return []string{"resume", sessionID}, nil
}

// refusingLauncher guarantees the reservation tests never spawn a provider
// process: any handoff that reaches the launcher is a test bug.
type refusingLauncher struct{}

func (refusingLauncher) Launch(context.Context, launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	return nil, fmt.Errorf("continuity reservation tests must never spawn a provider process")
}

// prepareContinuityRoot points every profile/config/data directory at a
// temporary root and synthesizes an authenticated codex target profile, the
// same fixture pattern used by the monitoring policy tests. Callers apply the
// returned root to the process env (applyContinuityEnv) or pass it to child
// processes (NEXUS_CONTINUITY_HELPER_ROOT).
func prepareContinuityRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "profiles", "codex", "target", "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	claims := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"synthetic@example.test"}`))
	auth := fmt.Sprintf(`{"tokens":{"id_token":"header.%s.signature","account_id":"synthetic"}}`, claims)
	if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func applyContinuityEnv(t *testing.T, root string) {
	t.Helper()
	for _, key := range []string{"HOME", "USERPROFILE", "NEXUS_REAL_HOME", "AI_REAL_HOME", "NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
}

func isolateContinuityFixture(t *testing.T) {
	t.Helper()
	applyContinuityEnv(t, prepareContinuityRoot(t))
}

func registerContinuitySource(t *testing.T, reg *registry.Registry, runtimeID string) {
	t.Helper()
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         runtimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-x",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		Labels: map[string]string{
			"role":                  "reviewer",
			"nexus.continuity_hops": "1",
		},
	}); err != nil {
		t.Fatal(err)
	}
}

func continuityService(t *testing.T, reg *registry.Registry, g *continuityGate) *Service {
	t.Helper()
	drivers := driver.NewRegistry()
	drivers.Register(g)
	return NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: refusingLauncher{}})
}

func continuityOriginIntact(t *testing.T, reg *registry.Registry, runtimeID string) {
	t.Helper()
	session, ok := reg.Get(runtimeID)
	if !ok {
		t.Fatalf("origin runtime %s disappeared from the registry", runtimeID)
	}
	if session.State != registry.StateRunning {
		t.Fatalf("origin state changed: %s", session.State)
	}
	if session.ProviderID != "codex" || session.ProfileID != "source" || session.ProviderSessionID != "session-x" {
		t.Fatalf("origin identity was modified: %+v", session)
	}
	if session.Labels["role"] != "reviewer" || session.Labels["nexus.continuity_hops"] != "1" {
		t.Fatalf("origin labels were clobbered: %+v", session.Labels)
	}
}

func continuityClaimCleared(t *testing.T, reg *registry.Registry, runtimeID string) {
	t.Helper()
	session, ok := reg.Get(runtimeID)
	if !ok {
		t.Fatalf("origin runtime %s disappeared from the registry", runtimeID)
	}
	if session.Labels["nexus.continuity_pending"] == "true" {
		t.Fatalf("pending continuity flag left behind: %+v", session.Labels)
	}
	if session.Labels["nexus.continuity_claim"] != "" {
		t.Fatalf("reservation token left behind: %+v", session.Labels)
	}
}

// TestManualAndAutomaticHandoffSingleOwner covers the acceptance criteria of
// the unified reservation with concurrent actors inside one test process:
// manual, terminal and monitor attempts produce a single owner; only the owner
// token releases it; an ineligible target and a failed preflight preserve the
// origin runtime.
func TestManualAndAutomaticHandoffSingleOwner(t *testing.T) {
	isolateContinuityFixture(t)

	t.Run("heldMonitorReservationRefusesManualHandoff", func(t *testing.T) {
		regPath := filepath.Join(t.TempDir(), "registry.json")
		monitorReg := registry.NewRegistry(regPath)
		manualReg := registry.NewRegistry(regPath)
		registerContinuitySource(t, monitorReg, "runtime-b")
		gate := newContinuityGate(false, "gate closed by test")
		manual := continuityService(t, manualReg, gate)

		// The monitor reserves the runtime first, exactly as the continuity
		// controller does before it calls the handoff service.
		if _, err := monitorReg.ClaimContinuity("runtime-b", "monitor-token", "QUOTA_EXHAUSTED"); err != nil {
			t.Fatalf("monitor reservation failed: %v", err)
		}

		// A concurrent manual request must refuse instead of running a second
		// handoff for the same runtime.
		_, manualErr := manual.PerformAccountHandoff(context.Background(), "runtime-b", "codex:target")
		if manualErr == nil || !strings.Contains(manualErr.Error(), "already in flight") {
			t.Fatalf("manual handoff must refuse while the monitor holds the single reservation: %v", manualErr)
		}
		session, ok := manualReg.Get("runtime-b")
		if !ok {
			t.Fatal("origin runtime disappeared")
		}
		if session.Labels["nexus.continuity_claim"] != "monitor-token" || session.Labels["nexus.continuity_pending"] != "true" {
			t.Fatalf("manual handoff disturbed the monitor reservation: %+v", session.Labels)
		}
		continuityOriginIntact(t, manualReg, "runtime-b")

		// The manual path cannot free someone else's reservation.
		if err := manualReg.ReleaseContinuity("runtime-b", "manual-guess"); err != nil {
			t.Fatal(err)
		}
		_, manualErr = manual.PerformAccountHandoff(context.Background(), "runtime-b", "codex:target")
		if manualErr == nil || !strings.Contains(manualErr.Error(), "already in flight") {
			t.Fatalf("a foreign release must not free the reservation: %v", manualErr)
		}

		// Releasing with the owner token re-enables the manual path; the
		// handoff then fails for its own (gated) reason, never for contention.
		if err := monitorReg.ReleaseContinuity("runtime-b", "monitor-token"); err != nil {
			t.Fatal(err)
		}
		_, manualErr = manual.PerformAccountHandoff(context.Background(), "runtime-b", "codex:target")
		if manualErr == nil || !strings.Contains(manualErr.Error(), "gate closed by test") || strings.Contains(manualErr.Error(), "already in flight") {
			t.Fatalf("after the owner released, the manual handoff must run and fail on its own gate: %v", manualErr)
		}
		continuityClaimCleared(t, manualReg, "runtime-b")
		continuityOriginIntact(t, manualReg, "runtime-b")
	})

	t.Run("manualHandoffHoldsReservationAgainstMonitor", func(t *testing.T) {
		regPath := filepath.Join(t.TempDir(), "registry.json")
		monitorReg := registry.NewRegistry(regPath)
		manualReg := registry.NewRegistry(regPath)
		registerContinuitySource(t, monitorReg, "runtime-a")
		gate := newContinuityGate(false, "gate closed by test")
		gate.entered = make(chan struct{})
		gate.hold = make(chan struct{})
		var releaseOnce sync.Once
		defer releaseOnce.Do(func() { close(gate.hold) })
		manual := continuityService(t, manualReg, gate)

		done := make(chan error, 1)
		go func() {
			_, err := manual.PerformAccountHandoff(context.Background(), "runtime-a", "codex:target")
			done <- err
		}()
		select {
		case <-gate.entered:
		case <-time.After(5 * time.Second):
			t.Fatal("manual handoff never reached preflight")
		}

		// While a manual handoff is in flight, the monitor must not be able to
		// take the reservation for the same runtime.
		_, claimErr := monitorReg.ClaimContinuity("runtime-a", "monitor-token", "QUOTA_EXHAUSTED")
		if claimErr == nil || !strings.Contains(claimErr.Error(), "already in flight") {
			t.Fatalf("monitor claimed a runtime with a manual handoff in flight: %v", claimErr)
		}

		releaseOnce.Do(func() { close(gate.hold) })
		manualErr := <-done
		if manualErr == nil || !strings.Contains(manualErr.Error(), "gate closed by test") {
			t.Fatalf("unexpected manual handoff outcome: %v", manualErr)
		}
		// The manual failure must release its own reservation and preserve the
		// origin, so a later automatic attempt stays possible.
		continuityClaimCleared(t, manualReg, "runtime-a")
		continuityOriginIntact(t, manualReg, "runtime-a")
		if _, err := monitorReg.ClaimContinuity("runtime-a", "monitor-token", "QUOTA_EXHAUSTED"); err != nil {
			t.Fatalf("released reservation must permit the monitor: %v", err)
		}
		if err := monitorReg.ReleaseContinuity("runtime-a", "monitor-token"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("concurrentManualRequestsElectSingleOwner", func(t *testing.T) {
		regPath := filepath.Join(t.TempDir(), "registry.json")
		regA := registry.NewRegistry(regPath)
		regB := registry.NewRegistry(regPath)
		registerContinuitySource(t, regA, "runtime-c")
		gate := newContinuityGate(false, "gate closed by test")
		gate.entered = make(chan struct{})
		gate.hold = make(chan struct{})
		var releaseOnce sync.Once
		defer releaseOnce.Do(func() { close(gate.hold) })
		manualA := continuityService(t, regA, gate)
		manualB := continuityService(t, regB, gate)

		results := make(chan error, 2)
		for _, svc := range []*Service{manualA, manualB} {
			go func(s *Service) {
				_, err := s.PerformAccountHandoff(context.Background(), "runtime-c", "codex:target")
				results <- err
			}(svc)
		}
		// Exactly one actor acquires the reservation and parks in preflight.
		select {
		case <-gate.entered:
		case <-time.After(5 * time.Second):
			t.Fatal("no actor reached the reservation")
		}
		// While the owner is parked, the competing actor must be refused.
		first := <-results
		if first == nil || !strings.Contains(first.Error(), "already in flight") {
			t.Fatalf("expected the non-owner to be refused, got %v", first)
		}
		releaseOnce.Do(func() { close(gate.hold) })
		second := <-results
		if second == nil || !strings.Contains(second.Error(), "gate closed by test") || strings.Contains(second.Error(), "already in flight") {
			t.Fatalf("expected the owner to reach its own gate, got %v", second)
		}
		continuityClaimCleared(t, regA, "runtime-c")
		continuityOriginIntact(t, regA, "runtime-c")
		// With the reservation free again, the monitor must be able to take it.
		if _, err := regA.ClaimContinuity("runtime-c", "monitor-token", "QUOTA_EXHAUSTED"); err != nil {
			t.Fatalf("released reservation must permit the monitor: %v", err)
		}
		if err := regA.ReleaseContinuity("runtime-c", "monitor-token"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ineligibleTargetPreservesOrigin", func(t *testing.T) {
		reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
		registerContinuitySource(t, reg, "runtime-d")
		gate := newContinuityGate(true, "")
		manual := continuityService(t, reg, gate)

		_, err := manual.PerformAccountHandoff(context.Background(), "runtime-d", "codex:ghost")
		if err == nil || !strings.Contains(err.Error(), "not authenticated") {
			t.Fatalf("expected ineligible target failure, got %v", err)
		}
		continuityOriginIntact(t, reg, "runtime-d")
		continuityClaimCleared(t, reg, "runtime-d")
		// The origin stays reservable after the failed attempt.
		if _, err := reg.ClaimContinuity("runtime-d", "monitor-token", "QUOTA_EXHAUSTED"); err != nil {
			t.Fatalf("origin must remain reservable after the failed attempt: %v", err)
		}
		if err := reg.ReleaseContinuity("runtime-d", "monitor-token"); err != nil {
			t.Fatal(err)
		}
	})
}

// TestContinuityHelperProcess is only executed as a child process of
// TestManualAndAutomaticHandoffCrossProcess (it skips otherwise). The role and
// coordination files come from the environment the parent passes in.
func TestContinuityHelperProcess(t *testing.T) {
	role := os.Getenv("NEXUS_CONTINUITY_HELPER_ROLE")
	if role == "" {
		t.Skip("continuity helper process")
	}
	// A disposable long-lived process used to prove the origin runtime is not
	// stopped when a handoff aborts. It never touches provider state.
	if role == "sleep" {
		time.Sleep(60 * time.Second)
		return
	}
	root := os.Getenv("NEXUS_CONTINUITY_HELPER_ROOT")
	regPath := os.Getenv("NEXUS_CONTINUITY_HELPER_REGISTRY")
	runtimeID := os.Getenv("NEXUS_CONTINUITY_HELPER_RUNTIME")
	release := os.Getenv("NEXUS_CONTINUITY_HELPER_RELEASE")
	entered := os.Getenv("NEXUS_CONTINUITY_HELPER_ENTERED")
	barrier := os.Getenv("NEXUS_CONTINUITY_HELPER_BARRIER")
	outcome := os.Getenv("NEXUS_CONTINUITY_HELPER_OUTCOME")
	applyContinuityEnv(t, root)

	reg := registry.NewRegistry(regPath)
	if !waitForFile(barrier, 30*time.Second) {
		t.Fatal("continuity helper never saw the start barrier")
	}

	switch role {
	case "manual", "terminal":
		gate := newContinuityGate(false, "gate closed by test")
		gate.enteredFile = entered
		gate.releaseFile = release
		manual := continuityService(t, reg, gate)
		_, err := manual.PerformAccountHandoff(context.Background(), runtimeID, "codex:target")
		switch {
		case err == nil:
			writeContinuityOutcome(t, outcome, "ok")
		case strings.Contains(err.Error(), "already in flight"):
			writeContinuityOutcome(t, outcome, "refused")
		case strings.Contains(err.Error(), "gate closed by test"):
			writeContinuityOutcome(t, outcome, "owner-proceeded")
		default:
			writeContinuityOutcome(t, outcome, "error:"+err.Error())
		}
	case "monitor":
		// The automatic monitor actor reserves the runtime directly, the same
		// call the continuity controller makes, and holds it until the parent
		// releases the barrier.
		token := fmt.Sprintf("monitor-%d", os.Getpid())
		_, err := reg.ClaimContinuity(runtimeID, token, "QUOTA_EXHAUSTED")
		if err != nil {
			if strings.Contains(err.Error(), "already in flight") {
				writeContinuityOutcome(t, outcome, "refused")
			} else {
				writeContinuityOutcome(t, outcome, "error:"+err.Error())
			}
			return
		}
		if err := os.WriteFile(entered, []byte("claimed"), 0o600); err != nil {
			t.Fatal(err)
		}
		if !waitForFile(release, 30*time.Second) {
			writeContinuityOutcome(t, outcome, "error:barrier never released")
			return
		}
		if err := reg.ReleaseContinuity(runtimeID, token); err != nil {
			writeContinuityOutcome(t, outcome, "error:"+err.Error())
			return
		}
		writeContinuityOutcome(t, outcome, "owner-monitor")
	default:
		t.Fatalf("unknown continuity helper role %q", role)
	}
}

func writeContinuityOutcome(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestManualAndAutomaticHandoffCrossProcess runs the manual, terminal and
// monitor actors as three real child OS processes racing for one reservation
// over the same registry file. Exactly one actor may become the owner; the
// other two must be refused, and the origin runtime must survive intact.
func TestManualAndAutomaticHandoffCrossProcess(t *testing.T) {
	root := prepareContinuityRoot(t)
	applyContinuityEnv(t, root)
	regPath := filepath.Join(t.TempDir(), "registry.json")
	reg := registry.NewRegistry(regPath)
	registerContinuitySource(t, reg, "runtime-x")

	statusDir := t.TempDir()
	releaseFile := filepath.Join(t.TempDir(), "release")
	barrierFile := filepath.Join(t.TempDir(), "barrier")

	roles := []string{"manual", "terminal", "monitor"}
	cmds := make([]*exec.Cmd, 0, len(roles))
	outcomes := make(map[string]string, len(roles))
	entereds := make(map[string]string, len(roles))
	for _, role := range roles {
		outcomePath := filepath.Join(statusDir, role+".outcome")
		enteredPath := filepath.Join(statusDir, role+".entered")
		cmd := exec.Command(os.Args[0], "-test.run=^TestContinuityHelperProcess$")
		cmd.Env = append(os.Environ(),
			"NEXUS_CONTINUITY_HELPER_ROLE="+role,
			"NEXUS_CONTINUITY_HELPER_ROOT="+root,
			"NEXUS_CONTINUITY_HELPER_REGISTRY="+regPath,
			"NEXUS_CONTINUITY_HELPER_RUNTIME=runtime-x",
			"NEXUS_CONTINUITY_HELPER_RELEASE="+releaseFile,
			"NEXUS_CONTINUITY_HELPER_ENTERED="+enteredPath,
			"NEXUS_CONTINUITY_HELPER_BARRIER="+barrierFile,
			"NEXUS_CONTINUITY_HELPER_OUTCOME="+outcomePath,
		)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		}()
		cmds = append(cmds, cmd)
		outcomes[role] = outcomePath
		entereds[role] = enteredPath
	}
	// All three actors are live child processes; release the start barrier so
	// they race for the single reservation.
	if err := os.WriteFile(barrierFile, []byte("go"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Settle: every actor must either refuse (outcome) or hold the reservation
	// (entered marker) before the parent releases the gate.
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		settled := true
		for _, role := range roles {
			if _, err := os.Stat(outcomes[role]); err == nil {
				continue
			}
			if _, err := os.Stat(entereds[role]); err == nil {
				continue
			}
			settled = false
			break
		}
		if settled {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, role := range roles {
		if _, err := os.Stat(outcomes[role]); err != nil {
			if _, err2 := os.Stat(entereds[role]); err2 != nil {
				t.Fatalf("%s actor never settled (outcome or entered marker)", role)
			}
		}
	}
	if err := os.WriteFile(releaseFile, []byte("release"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range cmds {
		done := make(chan error, 1)
		go func(c *exec.Cmd) { done <- c.Wait() }(cmd)
		select {
		case <-done:
		case <-time.After(35 * time.Second):
			t.Fatal("continuity child process never exited")
		}
	}

	owners := 0
	for _, role := range roles {
		data, err := os.ReadFile(outcomes[role])
		if err != nil {
			t.Fatalf("%s actor produced no outcome: %v", role, err)
		}
		text := strings.TrimSpace(string(data))
		switch text {
		case "owner-proceeded", "owner-monitor":
			owners++
		case "refused":
			// expected for the two losing actors
		default:
			t.Fatalf("%s actor reported unexpected outcome %q", role, text)
		}
	}
	if owners != 1 {
		t.Fatalf("expected exactly one owner across manual/terminal/monitor processes, got %d", owners)
	}
	continuityOriginIntact(t, reg, "runtime-x")
	continuityClaimCleared(t, reg, "runtime-x")
	// After the owner released, a fresh reservation must be possible.
	if _, err := reg.ClaimContinuity("runtime-x", "monitor-token", "QUOTA_EXHAUSTED"); err != nil {
		t.Fatalf("released reservation must permit a new owner: %v", err)
	}
	if err := reg.ReleaseContinuity("runtime-x", "monitor-token"); err != nil {
		t.Fatal(err)
	}
}

// TestContinuityGuardRevocationPreservesOrigin: the caller guard revalidates
// automatic consent and quota evidence immediately before the origin stops.
// A revocation or failed collection must abort with the origin untouched and
// the reservation released.
func TestContinuityGuardRevocationPreservesOrigin(t *testing.T) {
	isolateContinuityFixture(t)
	regPath := filepath.Join(t.TempDir(), "registry.json")
	reg := registry.NewRegistry(regPath)
	registerContinuitySource(t, reg, "runtime-guard")
	gate := newContinuityGate(true, "")
	svc := continuityService(t, reg, gate)

	// The guard fires after preflight; a revoked consent rejects the handoff.
	revoked := false
	_, err := svc.PerformAccountHandoffWithOptions(context.Background(), "runtime-guard", "codex:target", ContinuityOptions{
		Reason: "QUOTA_EXHAUSTED",
		Guard: func(context.Context, registry.RuntimeSession, string, string) error {
			revoked = true
			return fmt.Errorf("automatic account switching consent was revoked")
		},
	})
	if err == nil || !strings.Contains(err.Error(), "consent was revoked") {
		t.Fatalf("revoked guard must abort the handoff, got %v", err)
	}
	if !revoked {
		t.Fatal("guard was never consulted before stopping the origin")
	}
	continuityOriginIntact(t, reg, "runtime-guard")
	continuityClaimCleared(t, reg, "runtime-guard")
}

// TestContinuityAdoptedTokenRequiresOwnership: a caller-supplied token is
// adopted only when the registry still records that exact owner; a stolen or
// stale token cannot drive a handoff.
func TestContinuityAdoptedTokenRequiresOwnership(t *testing.T) {
	isolateContinuityFixture(t)
	regPath := filepath.Join(t.TempDir(), "registry.json")
	reg := registry.NewRegistry(regPath)
	registerContinuitySource(t, reg, "runtime-owner")
	gate := newContinuityGate(false, "gate closed by test")
	svc := continuityService(t, reg, gate)

	_, err := svc.PerformAccountHandoffWithOptions(context.Background(), "runtime-owner", "codex:target", ContinuityOptions{
		Token:  "not-the-owner",
		Reason: "QUOTA_EXHAUSTED",
	})
	if err == nil || !strings.Contains(err.Error(), "not held by the caller") {
		t.Fatalf("foreign token must not drive a handoff, got %v", err)
	}
	continuityOriginIntact(t, reg, "runtime-owner")

	if _, err := reg.ClaimContinuity("runtime-owner", "owner-token", "QUOTA_EXHAUSTED"); err != nil {
		t.Fatal(err)
	}
	_, err = svc.PerformAccountHandoffWithOptions(context.Background(), "runtime-owner", "codex:target", ContinuityOptions{
		Token:  "owner-token",
		Reason: "QUOTA_EXHAUSTED",
	})
	if err == nil || !strings.Contains(err.Error(), "gate closed by test") {
		t.Fatalf("owner token must run the handoff until its own gate: %v", err)
	}
	continuityOriginIntact(t, reg, "runtime-owner")
	continuityClaimCleared(t, reg, "runtime-owner")
}

// TestContinuityHandoffFailsClosedOnAuthoritativeReadError: token adoption and
// pre-stop revalidation must use the authoritative registry read; a corrupt
// registry file during preflight must abort the handoff before any stop, keep
// the real child process alive and preserve the origin session.
func TestContinuityHandoffFailsClosedOnAuthoritativeReadError(t *testing.T) {
	isolateContinuityFixture(t)
	regPath := filepath.Join(t.TempDir(), "registry.json")
	reg := registry.NewRegistry(regPath)
	child := exec.Command(os.Args[0], "-test.run=^TestContinuityHelperProcess$")
	child.Env = append(os.Environ(), "NEXUS_CONTINUITY_HELPER_ROLE=sleep")
	if err := child.Start(); err != nil {
		t.Fatalf("start disposable child process: %v", err)
	}
	t.Cleanup(func() {
		_ = child.Process.Kill()
		_, _ = child.Process.Wait()
	})
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         "runtime-r",
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-x",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               child.Process.Pid,
		Labels: map[string]string{
			"role":                  "reviewer",
			"nexus.continuity_hops": "1",
		},
	}); err != nil {
		t.Fatal(err)
	}
	gate := newContinuityGate(true, "")
	gate.entered = make(chan struct{})
	gate.hold = make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(gate.hold) })
	svc := continuityService(t, reg, gate)

	if _, err := reg.ClaimContinuity("runtime-r", "caller-token", "QUOTA_EXHAUSTED"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := svc.PerformAccountHandoffWithOptions(context.Background(), "runtime-r", "codex:target", ContinuityOptions{Token: "caller-token", Reason: "QUOTA_EXHAUSTED"})
		done <- err
	}()
	select {
	case <-gate.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("handoff never reached preflight")
	}
	// Corrupt the shared registry while the handoff is parked in preflight.
	if err := os.WriteFile(regPath, []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	releaseOnce.Do(func() { close(gate.hold) })
	err := <-done
	if err == nil {
		t.Fatal("handoff must fail closed when the authoritative registry read fails before stopping the origin")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "registry") {
		t.Fatalf("handoff must fail on the authoritative registry read before stopping the origin, got: %v", err)
	}
	if strings.Contains(err.Error(), "did not stop within policy") || strings.Contains(err.Error(), "no verifiable provider PID") {
		t.Fatalf("test must fail before the stop/PID gates, got: %v", err)
	}
	if !registry.IsProcessAlive(child.Process.Pid) {
		t.Fatal("origin child process must stay alive after the aborted handoff")
	}
	data, readErr := os.ReadFile(regPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != "{corrupt" {
		t.Fatalf("corrupt registry was overwritten: %q", string(data))
	}
}
