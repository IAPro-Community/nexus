package fallback

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func admissionFallbackFixture(t *testing.T, provider, name string) {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	root := filepath.Join(data, "profiles", provider, name)
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"direct"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-direct","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
}

// recordExecutionChild runs one short-lived child and returns its PID after it
// was reaped. Direct executions in production register the provider through
// profilepolicy.RecordActiveProcess; the fixture models that identity bridge so
// release is decided by a proven-dead identity instead of the bare return of an
// opaque callback.
func recordExecutionChild(t *testing.T, provider, profile string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(exe, "-test.run=^$")
	// No inherited descriptors and no untracked grandchildren: this helper runs
	// no test, exits at once and is reaped here.
	if err := child.Start(); err != nil {
		t.Fatalf("start execution child: %v", err)
	}
	pid := child.Process.Pid
	if err := child.Wait(); err != nil {
		t.Fatalf("wait execution child: %v", err)
	}
	if pid <= 0 {
		t.Fatal("execution child never reported a pid")
	}
	profilepolicy.RecordActiveProcess(provider, profile, pid)
}

// TestMonitoringAdmissionDirectExecutionReservation proves that a synchronous
// callback holds its reservation for the whole runFn window: activation is
// refused while it runs, then the recorded and reaped child allows the profile
// to recover after the callback returns.
func TestMonitoringAdmissionDirectExecutionReservation(t *testing.T) {
	admissionFallbackFixture(t, "codex", "direct")
	tracker := cooldown.NewTracker()
	exec := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
	candidates := []model.Profile{{Provider: "codex", Name: "direct"}}

	var insideErr error
	err := exec.RunWithFallbackStrategy(context.Background(), "codex", t.TempDir(), "direct", candidates, nil, false, false, func(model.Profile) (model.Failure, error) {
		insideErr = profilepolicy.SetMonitoringOnly("codex", "direct", true)
		recordExecutionChild(t, "codex", "direct")
		return model.Failure{}, nil
	})
	if err != nil {
		t.Fatalf("direct execution: %v", err)
	}
	if !errors.Is(insideErr, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must be refused while a direct execution runs, got %v", insideErr)
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("a completed direct callback with proven-dead process identities must be recoverable, got %v", err)
	}
}

// TestMonitoringAdmissionDirectExecutionFailureReleasesProvenWork proves a
// failed synchronous callback does not leave the profile permanently reserved
// after every recorded process identity is proven dead.
func TestMonitoringAdmissionDirectExecutionFailureReleasesProvenWork(t *testing.T) {
	admissionFallbackFixture(t, "codex", "direct")
	tracker := cooldown.NewTracker()
	exec := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
	candidates := []model.Profile{{Provider: "codex", Name: "direct"}}

	runErr := errors.New("provider failed")
	err := exec.RunWithFallbackStrategy(context.Background(), "codex", t.TempDir(), "direct", candidates, nil, false, false, func(model.Profile) (model.Failure, error) {
		recordExecutionChild(t, "codex", "direct")
		return model.Failure{Kind: model.FailureCommand, Message: runErr.Error()}, runErr
	})
	if err == nil {
		t.Fatal("failing direct execution must surface its error")
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("activation should recover after the recorded process ended, got %v", err)
	}
}
