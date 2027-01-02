//go:build linux

package launcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// Regression: a contained run must return the profile to availability after its
// supervisor proved the subtree empty, instead of keeping the opaque
// reservation blocked forever.
func TestContainedSandboxRunReleasesAfterVerifiedProof(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "fake", "contained-release")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"fake","name":"contained-release"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-contained","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	gate := filepath.Join(t.TempDir(), "gate")
	t.Setenv("NEXUS_SANDBOX_ADMISSION_READY", ready)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_GATE", gate)
	workspace := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, cleanup, err := RunSandboxedProvider(ctx, sandboxAdmissionBuilder{}, model.Profile{Provider: "fake", Name: "contained-release"}, nil, workspace, SandboxNone, nil)
		if cleanup != nil {
			cleanup()
		}
		done <- err
	}()
	if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
		t.Fatalf("contained worker never became ready: %v", err)
	}
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("contained run failed: %v", err)
	}
	// A verified release removes the run evidence; the reservation is gone.
	assertNoContainmentEvidence(t, data)
	pending, err := profilepolicy.PendingAdmission("fake", "contained-release")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if pending {
		t.Fatal("a contained run whose supervisor attested an empty subtree must release the reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "contained-release", true); errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatal("activation must be possible after the verified proof released the reservation")
	}
}
