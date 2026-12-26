package profile

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

func TestMonitoringProfileRuntimeHelper(t *testing.T) {
	if os.Getenv("NEXUS_MONITORING_PROFILE_TEST_CHILD") != "1" {
		return
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
}

func monitoringProfileRuntime(t *testing.T) (int, int64, func()) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringProfileRuntimeHelper$")
	cmd.Env = []string{"NEXUS_MONITORING_PROFILE_TEST_CHILD=1"}
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		_ = input.Close()
		if err := cmd.Wait(); err != nil {
			t.Errorf("wait for synthetic runtime: %v", err)
		}
	}
	t.Cleanup(stop)
	generation, err := profilepolicy.ProcessStartGeneration(cmd.Process.Pid)
	if err != nil {
		t.Fatalf("identify synthetic runtime: %v", err)
	}
	return cmd.Process.Pid, generation, stop
}

// Finding 3: renaming a profile that already has an active delivered runtime
// must be refused instead of silently detaching the runtime from its name.
func TestMonitoringRenameRefusedWhileRuntimeActive(t *testing.T) {
	const provider, oldName, newName = "admission-rename-active-test", "work", "renamed"
	admissionProfileFixture(t, provider, oldName)
	data := os.Getenv("NEXUS_DATA_DIR")
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	pid, generation, stop := monitoringProfileRuntime(t)
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:      "rt-rename-active",
		ProviderID:     provider,
		ProfileID:      oldName,
		State:          registry.StateRunning,
		HostPID:        pid,
		HostGeneration: generation,
		Transport:      "ipc",
	}); err != nil {
		t.Fatal(err)
	}
	err := Rename(provider, oldName, newName)
	if !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("rename with an active runtime must be refused, got %v", err)
	}
	if !Exists(provider, oldName) {
		t.Fatal("refused rename must keep the old profile")
	}
	if Exists(provider, newName) {
		t.Fatal("refused rename must not create the new profile")
	}
	if err := reg.UpdateState("rt-rename-active", registry.StateStopped); err != nil {
		t.Fatal(err)
	}
	stop()
	if err := Rename(provider, oldName, newName); err != nil {
		t.Fatalf("rename after the runtime stopped must succeed: %v", err)
	}
}

// Finding 4 behavioral contract through the public Rename entrypoint: while
// execution is reserved, Rename must be refused so neither name can be left
// unprotected; source, destination and policy markers must stay intact.
func TestMonitoringRenameReservedProfileKeepsBothNamesProtected(t *testing.T) {
	const provider, oldName, newName = "admission-rename-reserved-test", "work", "renamed"
	oldRoot := admissionProfileFixture(t, provider, oldName)
	// Reserve first: admission is refused once the marker exists, so the marker
	// is written afterwards to model policy already persisted on disk.
	admission, err := profilepolicy.AdmitExecution(provider, oldName)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if err := os.WriteFile(filepath.Join(oldRoot, "monitoring-only"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	err = Rename(provider, oldName, newName)
	if !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("rename while execution is reserved must be refused, got %v", err)
	}
	if !Exists(provider, oldName) || Exists(provider, newName) {
		t.Fatal("refused rename must keep source and destination intact")
	}
	if _, statErr := os.Stat(filepath.Join(oldRoot, "monitoring-only")); statErr != nil {
		t.Fatalf("refused rename must keep the source marker: %v", statErr)
	}
	if err := profilepolicy.SetMonitoringOnly(provider, oldName, true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation of the reserved source must stay refused, got %v", err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := Rename(provider, oldName, newName); err != nil {
		t.Fatalf("rename after the reservation ended must succeed: %v", err)
	}
	if !Exists(provider, newName) || Exists(provider, oldName) {
		t.Fatal("rename after release must move the profile to the new name")
	}
}

// Finding 5: after HandOffToRuntime removes the reservation, deleting and
// recreating the profile must not admit a second writer while the handed-off
// runtime of the previous account generation is still active.
func TestMonitoringRecreatedGenerationBlockedByHandedOffRuntime(t *testing.T) {
	const provider, name = "admission-recreate-handoff-test", "work"
	admissionProfileFixture(t, provider, name)
	scope, err := AccountScope(provider, name, "admission@example.test")
	if err != nil {
		t.Fatal(err)
	}
	admission, err := profilepolicy.AdmitExecution(provider, name)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	data := os.Getenv("NEXUS_DATA_DIR")
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:      "rt-handoff",
		ProviderID:     provider,
		ProfileID:      name,
		AccountScope:   scope,
		State:          registry.StateRunning,
		HostPID:        os.Getpid(),
		HostGeneration: 1,
		Transport:      "ipc",
	}); err != nil {
		t.Fatal(err)
	}
	if err := admission.HandOffToRuntime("rt-handoff"); err != nil {
		t.Fatalf("handoff: %v", err)
	}
	if err := Delete(provider, name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := createProfileRecord(context.Background(), sdkproviders.ProfileRegistration{OwnerID: "local", ProviderID: provider, Label: name}); err != nil {
		t.Fatalf("recreate: %v", err)
	}
	if _, err := profilepolicy.AdmitExecution(provider, name); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("a recreated generation must stay blocked while the old runtime is active, got %v", err)
	}
}
