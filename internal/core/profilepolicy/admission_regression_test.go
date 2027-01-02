package profilepolicy

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// runDeadAdmissionHolder spawns the existing dead-holder helper child, which
// reserves a profile and exits without releasing.
func runDeadAdmissionHolder(t *testing.T, data string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringAdmissionDeadHolderHelper$")
	cmd.Env = append(os.Environ(),
		"NEXUS_ADMISSION_DEAD_HOLDER=1",
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start dead holder child: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("dead holder child: %v", err)
	}
}

func deadTestPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringAdmissionDeadHolderHelper$")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	if err := cmd.Wait(); err != nil {
		t.Fatalf("short-lived helper child: %v", err)
	}
	return pid
}

// A dead PID reaped by its parent must be proven gone, not reported as an
// ambiguous probe failure: Go's Linux os.FindProcess resolves the PID through
// pidfd_open and rewrites the kernel ESRCH into os.ErrProcessDone. Treating
// only the raw ESRCH as absence kept every crashed reservation blocked forever
// and made STOPPING rows of dead hosts look alive. Every admission decision
// funnels through processAlive, so this is the canonical regression.
func TestMonitoringLivenessTreatsReapedProcessAsGone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("pidfd/ESRCH liveness mapping is Unix-specific")
	}
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringAdmissionDeadHolderHelper$")
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		t.Fatalf("start short-lived child: %v", err)
	}
	pid := cmd.Process.Pid
	if err := cmd.Wait(); err != nil {
		t.Fatalf("short-lived child: %v", err)
	}
	alive, err := processAlive(pid)
	if err != nil {
		t.Fatalf("a reaped process must not be an ambiguous liveness probe failure: %v", err)
	}
	if alive {
		t.Fatalf("reaped pid %d must be proven gone", pid)
	}
	if !processGone(pid, 0) {
		t.Fatalf("reaped pid %d must be treated as gone by reconciliation", pid)
	}
	if processGone(os.Getpid(), 0) {
		t.Fatal("the current process must stay alive")
	}
}

// findPermissionDeniedPID lives in admission_identity_linux_test.go: the
// signal-0 EPERM probe has different semantics on other platforms.

// Finding 1: reconciliation must happen on production paths so a crashed
// reservation recovers without an explicit ReconcileAdmissions call.
func TestMonitoringAutoReconcilesCrashedReservation(t *testing.T) {
	t.Run("activation recovers a proven dead reservation", func(t *testing.T) {
		data := admissionFixture(t)
		runDeadAdmissionHolder(t, data)
		if err := SetMonitoringOnly("codex", "dead-holder", true); err != nil {
			t.Fatalf("activation must reconcile a proven dead reservation automatically: %v", err)
		}
	})

	t.Run("admission recovers a proven dead previous generation", func(t *testing.T) {
		data := admissionFixture(t)
		runDeadAdmissionHolder(t, data)
		root := filepath.Join(data, "profiles", "codex", "dead-holder")
		if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-recreated","identity_version":"1"}`), 0600); err != nil {
			t.Fatal(err)
		}
		admission, err := AdmitExecution("codex", "dead-holder")
		if err != nil {
			t.Fatalf("admission must reconcile a proven dead previous-generation reservation automatically: %v", err)
		}
		if err := admission.Release(); err != nil {
			t.Fatalf("release: %v", err)
		}
	})
}

// Finding 2: STOPPING is excluded from IsActive while the host may still run.
// Activation must stay blocked until termination is proven.
func TestMonitoringStoppingSessionBlocksUntilTerminationProven(t *testing.T) {
	t.Run("live host in STOPPING blocks", func(t *testing.T) {
		data := admissionFixture(t)
		writeActiveSession(t, data, "rt-stopping-live", registry.StateStopping)
		if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
			t.Fatalf("activation must be refused while a STOPPING host is still alive, got %v", err)
		}
	})

	t.Run("proven dead host in STOPPING allows", func(t *testing.T) {
		data := admissionFixture(t)
		pid := deadTestPID(t)
		reg := registry.NewRegistry(filepath.Join(filepath.Dir(admissionFileFor(data)), "runtimes.json"))
		if err := reg.Register(registry.RuntimeSession{
			RuntimeID:  "rt-stopping-dead",
			ProviderID: "codex",
			ProfileID:  "work",
			State:      registry.StateStopping,
			HostPID:    pid,
			Transport:  "ipc",
		}); err != nil {
			t.Fatal(err)
		}
		if err := SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatalf("activation must proceed once the STOPPING host is proven dead: %v", err)
		}
	})
}

// Finding 7: the admission state envelope and entries must be validated
// strictly, and an absent file must be distinguished from a corrupt empty one.
func TestAdmissionStateStrictValidation(t *testing.T) {
	invalid := []struct {
		name string
		body string
	}{
		{"null", "null"},
		{"empty object", "{}"},
		{"missing admissions", `{"version":1}`},
		{"null admissions", `{"version":1,"admissions":null}`},
		{"empty entry", `{"version":1,"admissions":[{}]}`},
		{"incomplete entry", `{"version":1,"admissions":[{"id":"x"}]}`},
		{"unsupported version", `{"version":3,"admissions":[]}`},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			data := admissionFixture(t)
			if err := os.WriteFile(admissionFileFor(data), []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := AdmitExecution("codex", "work"); !errors.Is(err, ErrAdmissionUnavailable) {
				t.Fatalf("admission must reject invalid state %q as unavailable, got %v", tc.body, err)
			}
			if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrAdmissionUnavailable) {
				t.Fatalf("activation must reject invalid state %q as unavailable, got %v", tc.body, err)
			}
		})
	}

	t.Run("absent state remains valid", func(t *testing.T) {
		admissionFixture(t)
		admission, err := AdmitExecution("codex", "work")
		if err != nil {
			t.Fatalf("absent state must allow admission: %v", err)
		}
		if err := admission.Release(); err != nil {
			t.Fatal(err)
		}
	})
}
