//go:build linux

package fallback

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

const containedRunGateEnv = "NEXUS_FALLBACK_CONTAINED_GATE"

// TestContainedDirectProviderHelper is the provider child of a contained direct
// run. It exits at once, or holds the subtree open until the gate file appears,
// so the fixture can prove both consecutive and concurrent runs without ever
// signaling a PID it did not start.
func TestContainedDirectProviderHelper(t *testing.T) {
	if os.Getenv(containedRunGateEnv) == "" {
		return
	}
	gate := os.Getenv(containedRunGateEnv)
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			return
		}
		if time.Now().After(deadline) {
			os.Exit(3)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// testBinaryPath resolves this test binary for provider children.
func testBinaryPath(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test binary: %v", err)
	}
	return exe
}

// containedRunCallback reproduces the context-aware runtime contract on top of
// the admission the fallback bound to the callback context: the durable token
// is prepared before anything is spawned, BeginContainment upgrades the
// reservation atomically before the supervisor starts, and the callback only
// returns after the supervisor drained its subtree and attested it.
func containedRunCallback(t *testing.T, env []string, started chan<- struct{}) func(context.Context, model.Profile) (model.Failure, error) {
	t.Helper()
	return func(ctx context.Context, p model.Profile) (model.Failure, error) {
		admission := profilepolicy.AdmissionFromContext(ctx)
		if admission == nil {
			return model.Failure{}, errors.New("admission was not bound to the direct execution context")
		}
		token, err := profilepolicy.PrepareContainmentRun()
		if err != nil {
			return model.Failure{}, err
		}
		cmd, commandToken, err := containment.NewCommand(testBinaryPath(t), []string{"-test.run=^TestContainedDirectProviderHelper$"}, env, containment.StartOptions{
			StartedPath: token.StartedPath,
			ProofPath:   token.ProofPath,
			Nonce:       token.Nonce,
		})
		if err != nil {
			containment.CleanRun(token.StartedPath, token.ProofPath)
			return model.Failure{}, err
		}
		if err := admission.BeginContainment(commandToken); err != nil {
			containment.CleanRun(token.StartedPath, token.ProofPath)
			return model.Failure{}, err
		}
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			if abortErr := admission.AbortContainmentBeforeStart(); abortErr != nil {
				return model.Failure{}, errors.Join(err, abortErr)
			}
			return model.Failure{}, err
		}
		if started != nil {
			started <- struct{}{}
		}
		if err := cmd.Wait(); err != nil {
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		return model.Failure{}, nil
	}
}

// Two consecutive direct executions of the same profile must both run: the
// containment proof releases the first reservation, so no fence survives
// between the runs, and the profile is eligible for monitoring again.
func TestDirectExecutionRunsConsecutivelyUnderContainment(t *testing.T) {
	admissionFallbackFixture(t, "codex", "direct")
	tracker := cooldown.NewTracker()
	executor := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
	candidates := []model.Profile{{Provider: "codex", Name: "direct"}}
	callback := containedRunCallback(t, os.Environ(), nil)

	for run := 1; run <= 2; run++ {
		err := executor.RunWithFallbackStrategyContext(context.Background(), "codex", t.TempDir(), "direct", candidates, nil, false, false, callback)
		if err != nil {
			t.Fatalf("contained direct run %d: %v", run, err)
		}
		pending, err := profilepolicy.PendingAdmission("codex", "direct")
		if err != nil {
			t.Fatalf("pending admission after run %d: %v", run, err)
		}
		if pending {
			t.Fatalf("run %d must not leave a pending fence behind", run)
		}
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("activation must recover after two contained direct runs, got %v", err)
	}
}

// Same-generation direct executions can overlap. Each run gets its own durable
// admission and containment token, and both provider children remain alive
// until the shared gate opens.
func TestDirectExecutionAllowsConcurrentRun(t *testing.T) {
	admissionFallbackFixture(t, "codex", "direct")
	gate := filepath.Join(t.TempDir(), "gate")
	t.Setenv(containedRunGateEnv, gate)
	tracker := cooldown.NewTracker()
	executor := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
	candidates := []model.Profile{{Provider: "codex", Name: "direct"}}
	started := make(chan struct{}, 2)
	callback := containedRunCallback(t, os.Environ(), started)

	done := make(chan error, 2)
	go func() {
		done <- executor.RunWithFallbackStrategyContext(context.Background(), "codex", t.TempDir(), "direct", candidates, nil, false, false, callback)
	}()
	select {
	case <-started:
	case <-time.After(20 * time.Second):
		t.Fatal("first provider child did not start")
	}
	go func() {
		done <- executor.RunWithFallbackStrategyContext(context.Background(), "codex", t.TempDir(), "direct", candidates, nil, false, false, callback)
	}()
	select {
	case <-started:
	case <-time.After(20 * time.Second):
		t.Fatal("second same-generation provider child did not start concurrently")
	}
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatalf("open gate: %v", err)
	}
	for i := 0; i < 2; i++ {
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("contained direct run %d: %v", i+1, err)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("contained direct run %d did not finish after the gate opened", i+1)
		}
	}
	pending, err := profilepolicy.PendingAdmission("codex", "direct")
	if err != nil {
		t.Fatalf("pending admission after the run: %v", err)
	}
	if pending {
		t.Fatal("the completed run must not leave a pending fence")
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("activation must recover after the contained run ends, got %v", err)
	}
}

// The provider helper runs as a plain test binary child; keep exec referenced
// so a future crash-window fixture here reuses the same import set.
var _ = exec.Command
