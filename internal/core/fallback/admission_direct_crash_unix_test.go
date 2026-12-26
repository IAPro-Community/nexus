//go:build !windows

package fallback

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

// TestMonitoringDirectExecutionCrashHelper runs one direct fallback execution
// whose callback blocks after recording readiness, so the parent can SIGKILL
// this process while the execution reservation is still live.
func TestMonitoringDirectExecutionCrashHelper(t *testing.T) {
	if os.Getenv("NEXUS_FALLBACK_CRASH_HELPER") != "1" {
		return
	}
	tracker := cooldown.NewTracker()
	executor := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
	candidates := []model.Profile{{Provider: "codex", Name: "direct"}}
	_ = executor.RunWithFallbackStrategy(context.Background(), "codex", os.Getenv("NEXUS_FALLBACK_CRASH_WORKSPACE"), "direct", candidates, nil, false, false, func(model.Profile) (model.Failure, error) {
		if err := os.WriteFile(os.Getenv("NEXUS_FALLBACK_CRASH_READY"), []byte("ready\n"), 0600); err != nil {
			os.Exit(6)
		}
		select {}
	})
	os.Exit(7)
}

func waitForFallbackCrashPath(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("timed out waiting for " + path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A synchronous callback that never starts a provider process must not leave
// an opaque reservation after its owner crashes. Real provider launches use
// the context-aware runtime path, which starts the subreaper before the child.
func TestMonitoringDirectExecutionCrashBeforeProviderDoesNotLeaveReservation(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	root := filepath.Join(data, "profiles", "codex", "direct")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"direct"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-direct","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	helper := exec.Command(os.Args[0], "-test.run=^TestMonitoringDirectExecutionCrashHelper$")
	helper.Env = append(os.Environ(),
		"NEXUS_FALLBACK_CRASH_HELPER=1",
		"NEXUS_FALLBACK_CRASH_READY="+ready,
		"NEXUS_FALLBACK_CRASH_WORKSPACE="+t.TempDir(),
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
	)
	if err := helper.Start(); err != nil {
		t.Fatalf("start crash helper: %v", err)
	}
	var helperWaitOnce sync.Once
	waitHelper := func() { helperWaitOnce.Do(func() { _ = helper.Wait() }) }
	t.Cleanup(func() {
		_ = helper.Process.Kill()
		waitHelper()
	})
	if err := waitForFallbackCrashPath(ready, 15*time.Second); err != nil {
		t.Fatalf("crash helper never reached its execution window: %v", err)
	}
	if err := helper.Process.Kill(); err != nil {
		t.Fatalf("kill helper: %v", err)
	}
	waitHelper()
	if err := profilepolicy.ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err := profilepolicy.PendingAdmission("codex", "direct")
	if err != nil {
		t.Fatalf("pending admission after crash: %v", err)
	}
	if pending {
		t.Fatal("a callback that never started a provider must not leave a reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("activation should recover after a callback crash with no provider child, got %v", err)
	}
}
