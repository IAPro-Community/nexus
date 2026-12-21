package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

type sandboxAdmissionBuilder struct{}

func (sandboxAdmissionBuilder) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", nil, nil, err
	}
	return exe, []string{"-test.run=^TestSandboxAdmissionWorkerHelper$"}, append(os.Environ(), "NEXUS_SANDBOX_ADMISSION_WORKER=1"), nil
}

func TestSandboxAdmissionWorkerHelper(t *testing.T) {
	if os.Getenv("NEXUS_SANDBOX_ADMISSION_WORKER") != "1" {
		return
	}
	if pidFile := os.Getenv("NEXUS_SANDBOX_ADMISSION_PID"); pidFile != "" {
		if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(3)
		}
	}
	if ready := os.Getenv("NEXUS_SANDBOX_ADMISSION_READY"); ready != "" {
		if err := os.WriteFile(ready, []byte("ready\n"), 0600); err != nil {
			os.Exit(4)
		}
	}
	gate := os.Getenv("NEXUS_SANDBOX_ADMISSION_GATE")
	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			break
		}
		if time.Now().After(deadline) {
			os.Exit(5)
		}
		time.Sleep(10 * time.Millisecond)
	}
	os.Exit(0)
}

// readStartedForTest reads the started record of the single containment run
// under the data directory. The fixture owns that directory.
func readStartedForTest(data string) (struct {
	ProviderPID int `json:"provider_pid"`
}, error) {
	var started struct {
		ProviderPID int `json:"provider_pid"`
	}
	entries, err := filepath.Glob(filepath.Join(data, "containment", "*.started.json"))
	if err != nil {
		return started, err
	}
	if len(entries) == 0 {
		return started, os.ErrNotExist
	}
	raw, err := os.ReadFile(entries[0])
	if err != nil {
		return started, err
	}
	if err := json.Unmarshal(raw, &started); err != nil {
		return started, err
	}
	return started, nil
}

// Finding 6: the direct sandbox path must reserve the profile for the whole
// execution and register the spawned process identity, not just check the
// marker before building the command.
//
// The reservation is declared opaque: a wrapped sandbox command can leave
// descendants this layer cannot enumerate. The recorded identity proves the
// captured child ended, but it never proves the descendant set ended, so the
// reservation stays pending and activation stays refused after the run. This
// is the documented fail-closed contract; recovery is the operator command
// `control admission --list --verify`, followed by `control admission --clear
// <id> --confirm` only when that verdict proves the subtree empty.
func TestMonitoringSandboxExecutionReservation(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "fake", "sandboxed")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"fake","name":"sandboxed"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-sandbox","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	gate := filepath.Join(t.TempDir(), "gate")
	pidFile := filepath.Join(t.TempDir(), "pid")
	t.Setenv("NEXUS_SANDBOX_ADMISSION_READY", ready)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_GATE", gate)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_PID", pidFile)
	workspace := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type runOutcome struct {
		result  *SandboxedRunResult
		cleanup func()
		err     error
	}
	done := make(chan runOutcome, 1)
	go func() {
		result, cleanup, err := RunSandboxedProvider(ctx, sandboxAdmissionBuilder{}, model.Profile{Provider: "fake", Name: "sandboxed"}, nil, workspace, SandboxNone, nil)
		done <- runOutcome{result: result, cleanup: cleanup, err: err}
	}()

	if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
		t.Fatalf("sandbox worker never became ready: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		pending, err := profilepolicy.PendingAdmission("fake", "sandboxed")
		if err == nil && pending {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("sandboxed execution must hold a reservation while running (pending=%v err=%v)", pending, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sandboxed", true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must be refused while the sandboxed execution runs, got %v", err)
	}
	pidRaw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read worker pid: %v", err)
	}
	childPID, err := strconv.Atoi(strings.TrimSpace(string(pidRaw)))
	if err != nil || childPID <= 0 {
		t.Fatalf("invalid worker pid %q: %v", pidRaw, err)
	}
	// The supervisor publishes the provider identity in the durable started
	// record it owns; that identity is traceability evidence for the reserved
	// subtree, not the release proof (which remains the drained attestation).
	recorded := false
	deadline = time.Now().Add(5 * time.Second)
	for {
		started, err := readStartedForTest(data)
		if err == nil && started.ProviderPID == childPID {
			recorded = true
		}
		if recorded || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !recorded {
		t.Fatalf("sandbox child PID %d must be registered in the supervisor's started record", childPID)
	}
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	outcome := <-done
	if outcome.cleanup != nil {
		outcome.cleanup()
	}
	if outcome.err != nil {
		t.Fatalf("sandboxed run failed: %v", outcome.err)
	}
	if outcome.result == nil {
		t.Fatal("sandboxed run must return a result")
	}
	pending, err := profilepolicy.PendingAdmission("fake", "sandboxed")
	if err != nil {
		t.Fatalf("pending after run: %v", err)
	}
	if runtime.GOOS == "linux" {
		// The run returns only after the supervisor drained and the
		// reservation was released; the evidence of that run is removed at
		// the same point, so no later observer can reuse it.
		assertNoContainmentEvidence(t, data)
		if pending {
			t.Fatal("a sandboxed run whose supervisor attested an empty subtree must release the reservation")
		}
		if err := profilepolicy.SetMonitoringOnly("fake", "sandboxed", true); err != nil {
			t.Fatalf("activation must be possible after the verified proof released the sandbox reservation, got %v", err)
		}
		return
	}
	// Without an implemented containment primitive the reservation stays
	// opaque and blocked: the fallback path never claims descendant absence.
	if !pending {
		t.Fatal("a sandbox path without containment must keep the opaque reservation blocked")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sandboxed", true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must stay refused without containment proof, got %v", err)
	}
}
