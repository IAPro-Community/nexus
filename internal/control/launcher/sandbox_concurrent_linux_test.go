//go:build linux

package launcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// sandboxFixture prepares one same-generation profile for concurrent launcher
// tests.
func sandboxFixture(t *testing.T, profile string) string {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "fake", profile)
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"fake","name":"`+profile+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-sandbox","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	return data
}

func waitForStartedContainmentCount(t *testing.T, data string, want int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		paths, err := filepath.Glob(filepath.Join(data, "containment", "*.started.json"))
		if err == nil && len(paths) >= want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("started containment count=%d, want at least %d (glob error %v)", len(paths), want, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestSandboxCapturesAllowConcurrentSameProfileRuns(t *testing.T) {
	data := sandboxFixture(t, "parallel")
	ready := filepath.Join(t.TempDir(), "ready")
	gate := filepath.Join(t.TempDir(), "gate")
	t.Setenv("NEXUS_SANDBOX_ADMISSION_READY", ready)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_GATE", gate)
	defer func() { _ = os.WriteFile(gate, []byte("go\n"), 0600) }()

	type outcome struct {
		cleanup func()
		err     error
	}
	done := make(chan outcome, 2)
	start := func() {
		go func() {
			_, cleanup, err := RunSandboxedProvider(context.Background(), sandboxAdmissionBuilder{}, model.Profile{Provider: "fake", Name: "parallel"}, nil, t.TempDir(), SandboxNone, nil)
			done <- outcome{cleanup: cleanup, err: err}
		}()
	}
	start()
	if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
		t.Fatalf("first sandbox worker never became ready: %v", err)
	}
	start()
	waitForStartedContainmentCount(t, data, 2)

	if pending, err := profilepolicy.PendingAdmission("fake", "parallel"); err != nil || !pending {
		t.Fatalf("concurrent runs must retain their reservations, pending=%v err=%v", pending, err)
	}
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		select {
		case result := <-done:
			if result.cleanup != nil {
				result.cleanup()
			}
			if result.err != nil {
				t.Fatalf("sandbox run %d failed: %v", i+1, result.err)
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("sandbox run %d did not finish after opening the shared gate", i+1)
		}
	}
	if pending, err := profilepolicy.PendingAdmission("fake", "parallel"); err != nil || pending {
		t.Fatalf("completed concurrent runs must release both reservations, pending=%v err=%v", pending, err)
	}
	assertNoContainmentEvidence(t, data)
}
