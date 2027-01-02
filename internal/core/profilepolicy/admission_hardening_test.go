package profilepolicy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// These regressions pin the evidence-lifetime findings of the admission
// review. A terminal runtime state is a claim, not proof: FAILED is written by
// the attention detector while the provider still runs, and STOPPED/STALE are
// written by cleanup paths that only prove the SessionHost is gone. Monitoring
// activation must therefore stay refused while any relevant process is alive or
// its absence is ambiguous.

const (
	admissionOpaqueChildEnv = "NEXUS_ADMISSION_OPAQUE_CHILD"
	admissionOpaqueModeEnv  = "NEXUS_ADMISSION_OPAQUE_MODE"
)

func registerSession(t *testing.T, data string, session registry.RuntimeSession) {
	t.Helper()
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
}

func TestMonitoringTerminalStateWithLiveProcessBlocks(t *testing.T) {
	cases := []struct {
		name  string
		state registry.RuntimeState
	}{
		{"failed", registry.StateFailed},
		{"stopped", registry.StateStopped},
		{"stale", registry.StateStale},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := admissionFixture(t)
			registerSession(t, data, registry.RuntimeSession{
				RuntimeID:  "rt-terminal-" + tc.name,
				ProviderID: "codex",
				ProfileID:  "work",
				State:      tc.state,
				HostPID:    os.Getpid(),
				Transport:  "ipc",
			})
			if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
				t.Fatalf("a %s row with a live process must keep blocking activation, got %v", tc.state, err)
			}
		})
	}
}

func TestMonitoringStaleRowWithLiveProviderBlocks(t *testing.T) {
	// The SessionHost is gone (cleanup marks STALE) but the provider child
	// survived. While that identity is alive the profile is still being
	// written, so monitoring must not be activated.
	data := admissionFixture(t)
	deadHost := deadTestPID(t)
	registerSession(t, data, registry.RuntimeSession{
		RuntimeID:  "rt-stale-live-provider",
		ProviderID: "codex",
		ProfileID:  "work",
		State:      registry.StateStale,
		PID:        os.Getpid(),
		HostPID:    deadHost,
		Transport:  "ipc",
	})
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("a surviving provider must keep the profile blocked even when the host is gone, got %v", err)
	}
}

func TestMonitoringPurgedHandoffRuntimeKeepsProviderProtection(t *testing.T) {
	// Handoff hands responsibility to the runtime row. If that row is later
	// purged because only the SessionHost is provably dead, a surviving
	// provider would lose its protection entirely; the durable reservation must
	// therefore keep the profile blocked until the recorded provider identity is
	// proven gone.
	data := admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	registerSession(t, data, registry.RuntimeSession{
		RuntimeID:          "rt-handoff-purged",
		ProviderID:         "codex",
		ProfileID:          "work",
		State:              registry.StateRunning,
		PID:                os.Getpid(),
		ProviderGeneration: realProcessGeneration(os.Getpid()),
		HostPID:            999999999,
		HostGeneration:     1,
		Transport:          "ipc",
	})
	if err := admission.RecordProcess("rt-handoff-purged", os.Getpid(), 0, os.Getpid(), 0); err != nil {
		t.Fatalf("record process: %v", err)
	}
	if err := admission.HandOffToRuntime("rt-handoff-purged"); err != nil {
		t.Fatalf("handoff: %v", err)
	}
	// Model PurgeInactive: the row disappears because the host is dead.
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Delete("rt-handoff-purged"); err != nil {
		t.Fatalf("delete row: %v", err)
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("a live provider whose runtime row was purged must still block activation, got %v", err)
	}
}

func TestMonitoringMalformedRuntimeRegistryFailsClosed(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"null envelope", "null"},
		{"not an array", "{}"},
		{"missing state", `[{"runtime_id":"rt-1","provider_id":"codex","profile_id":"work","host_pid":1}]`},
		{"unknown state", `[{"runtime_id":"rt-2","provider_id":"codex","profile_id":"work","state":"WAT","host_pid":1}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := admissionFixture(t)
			path := filepath.Join(data, "runtimes.json")
			if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
			if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrAdmissionUnavailable) {
				t.Fatalf("activation must fail closed on malformed runtime state %q, got %v", tc.body, err)
			}
			if _, err := AdmitExecution("codex", "work"); !errors.Is(err, ErrAdmissionUnavailable) {
				t.Fatalf("admission must fail closed on malformed runtime state %q, got %v", tc.body, err)
			}
		})
	}
}

// TestMonitoringOpaqueChildHelper declares an opaque reservation, records a
// real process identity and exits without releasing. It reproduces the crash
// shape of a caller that cannot observe every descendant it spawns.
func TestMonitoringOpaqueChildHelper(t *testing.T) {
	if os.Getenv(admissionOpaqueChildEnv) != "1" {
		return
	}
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		fmt.Fprintf(os.Stderr, "opaque child admit: %v\n", err)
		os.Exit(2)
	}
	switch os.Getenv(admissionOpaqueModeEnv) {
	case "execution":
		if err := admission.RecordExecutionProcess(os.Getpid()); err != nil {
			fmt.Fprintf(os.Stderr, "record execution process: %v\n", err)
			os.Exit(3)
		}
	case "process":
		if err := admission.RecordProcess("", os.Getpid(), 0, os.Getpid(), 0); err != nil {
			fmt.Fprintf(os.Stderr, "record process: %v\n", err)
			os.Exit(4)
		}
	}
	os.Exit(0)
}

func runOpaqueChild(t *testing.T, data, mode string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringOpaqueChildHelper$")
	cmd.Env = append(os.Environ(),
		admissionOpaqueChildEnv+"=1",
		admissionOpaqueModeEnv+"="+mode,
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
	)
	if err := cmd.Run(); err != nil {
		t.Fatalf("opaque child (%s): %v", mode, err)
	}
}

func TestMonitoringOpaqueAdmissionKeepsAmbiguityAfterRecordedProcessDies(t *testing.T) {
	for _, mode := range []string{"execution", "process"} {
		t.Run(mode, func(t *testing.T) {
			data := admissionFixture(t)
			runOpaqueChild(t, data, mode)
			if err := ReconcileAdmissions(); err != nil {
				t.Fatalf("reconcile: %v", err)
			}
			pending, err := PendingAdmission("codex", "work")
			if err != nil {
				t.Fatalf("pending: %v", err)
			}
			if !pending {
				t.Fatalf("opaque reservation recorded via %s must not be released while descendant absence is unproven", mode)
			}
			if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
				t.Fatalf("activation must stay refused for an ambiguous opaque reservation, got %v", err)
			}
		})
	}
}

func TestMonitoringHandoffCarriesCapturedGeneration(t *testing.T) {
	// Handoff records the runtime with the caller's AccountScope, and real
	// callers (mission execution, config) leave it empty. The reservation
	// already captured the profile generation under the lock, so handing that
	// generation to the runtime is the only way a second launch of the same
	// generation stays allowed instead of looking like a foreign writer.
	data := admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	registerSession(t, data, registry.RuntimeSession{
		RuntimeID:          "rt-handoff-empty-scope",
		ProviderID:         "codex",
		ProfileID:          "work",
		State:              registry.StateRunning,
		PID:                os.Getpid(),
		ProviderGeneration: realProcessGeneration(os.Getpid()),
		HostPID:            os.Getpid(),
		HostGeneration:     1,
		Transport:          "ipc",
	})
	if err := admission.RecordProcess("rt-handoff-empty-scope", os.Getpid(), 0, os.Getpid(), 0); err != nil {
		t.Fatalf("record process: %v", err)
	}
	if err := admission.HandOffToRuntime("rt-handoff-empty-scope"); err != nil {
		t.Fatalf("handoff: %v", err)
	}
	second, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("a second launch of the handoff generation must stay allowed: %v", err)
	}
	if err := second.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
}
