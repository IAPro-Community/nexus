//go:build !linux

package runtime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// Platforms without a verified containment primitive do not refuse direct
// execution: the reservation stays attributable to the admitting process, so
// Release frees it at the end of the turn and reconciliation frees it when the
// owner dies. Refusing here would make every direct launch unusable on
// macOS/Windows instead of merely unproven, and a permanent fence would strand
// the profile after a single run.
func TestProfileContextRunsWithoutContainmentAndReleasesReservation(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "codex", "uncontained")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"uncontained"}`), 0600); err != nil {
		t.Fatal(err)
	}
	// Two consecutive turns must both be admitted: the first reservation is
	// released when the turn ends, so no fence survives between runs.
	for turn := 1; turn <= 2; turn++ {
		admission, err := profilepolicy.AdmitExecution("codex", "uncontained")
		if err != nil {
			t.Fatalf("turn %d admit: %v", turn, err)
		}
		ctx := profilepolicy.WithAdmission(context.Background(), admission)
		// The binary does not exist, so the run ends at command resolution.
		// Reaching that point is the point of the test: the platform without
		// containment must not refuse before resolving the provider.
		_, runErr := RunInteractiveWithProfileContext(ctx, filepath.Join(data, "missing-provider"), nil, nil, data, "codex", "uncontained")
		if runErr == nil {
			t.Fatalf("turn %d: a missing provider binary must fail", turn)
		}
		if strings.Contains(runErr.Error(), "containment") {
			t.Fatalf("turn %d: this platform must not refuse execution for missing containment, got %v", turn, runErr)
		}
		if err := admission.Release(); err != nil {
			t.Fatalf("turn %d release: %v", turn, err)
		}
		if pending, err := admission.Pending(); err != nil || pending {
			t.Fatalf("turn %d must release its reservation, pending=%v err=%v", turn, pending, err)
		}
	}
	// The profile is eligible for monitoring once the turns ended: a normal
	// reservation is not a permanent opaque fence.
	if err := profilepolicy.SetMonitoringOnly("codex", "uncontained", true); err != nil {
		t.Fatalf("activation must succeed after the turns released their reservations: %v", err)
	}
}

// The failure kind of a missing provider stays a command failure, so callers
// keep classifying it as such on this platform.
func TestProfileContextMissingProviderIsCommandFailure(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "codex", "uncontained")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"uncontained"}`), 0600); err != nil {
		t.Fatal(err)
	}
	admission, err := profilepolicy.AdmitExecution("codex", "uncontained")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	defer func() { _ = admission.Release() }()
	ctx := profilepolicy.WithAdmission(context.Background(), admission)
	failure, runErr := RunInteractiveWithProfileContext(ctx, filepath.Join(data, "missing-provider"), nil, nil, data, "codex", "uncontained")
	if runErr == nil {
		t.Fatal("a missing provider binary must fail")
	}
	if failure.Kind != model.FailureCommand {
		t.Fatalf("missing provider must be a command failure, got %q", failure.Kind)
	}
}
