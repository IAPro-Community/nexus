package profile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// admissionProfileFixture creates a registered profile with a durable identity
// generation so admission records can carry a real generation token.
func admissionProfileFixture(t *testing.T, provider, name string) string {
	t.Helper()
	setupIsolatedProfileEnv(t)
	root, err := Root(provider, name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"`+name+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	scope, err := AccountScope(provider, name, "admission@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if !scope.Verifiable() {
		t.Fatalf("fixture scope must be verifiable: %+v", scope)
	}
	return root
}

// TestMonitoringAdmissionSurvivesRename proves that renaming a profile with a
// live reservation is refused: neither name can be left unprotected, and the
// source (and any policy marker) stays exactly where the writing process
// expects it. Once the reservation ends, the rename proceeds and the marker
// follows the moved root.
func TestMonitoringAdmissionSurvivesRename(t *testing.T) {
	const provider, oldName, newName = "admission-rename-test", "work", "renamed"
	root := admissionProfileFixture(t, provider, oldName)

	admission, err := profilepolicy.AdmitExecution(provider, oldName)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if err := Rename(provider, oldName, newName); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("rename with a live reservation must be refused, got %v", err)
	}
	if !Exists(provider, oldName) || Exists(provider, newName) {
		t.Fatal("refused rename must keep the source and destination names")
	}
	pending, err := profilepolicy.PendingAdmission(provider, oldName)
	if err != nil {
		t.Fatalf("pending admission for the old name: %v", err)
	}
	if !pending {
		t.Fatal("the refused rename must keep the reservation on the source name")
	}
	pending, err = profilepolicy.PendingAdmission(provider, newName)
	if err != nil {
		t.Fatalf("pending admission for the new name: %v", err)
	}
	if pending {
		t.Fatal("a refused rename must not create a reservation on the destination name")
	}
	if err := profilepolicy.SetMonitoringOnly(provider, oldName, true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation of the reserved source must stay refused, got %v", err)
	}
	if _, statErr := os.Stat(root); statErr != nil {
		t.Fatalf("refused rename must keep the source root: %v", statErr)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := Rename(provider, oldName, newName); err != nil {
		t.Fatalf("rename after the reservation ended must succeed: %v", err)
	}
	if err := profilepolicy.SetMonitoringOnly(provider, newName, true); err != nil {
		t.Fatalf("activation must succeed after the reservation is released: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(root, "monitoring-only")); statErr != nil {
		// The marker moved with the root; the new root must own it.
		newRoot, err := Root(provider, newName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(newRoot, "monitoring-only")); err != nil {
			t.Fatalf("marker must be written on the renamed root: %v", err)
		}
	}
}

// TestMonitoringAdmissionBlocksRecreatedGeneration proves that a reservation of
// a previous generation is not silently dropped by deletion and recreation: the
// old writer may still be running, so the new incarnation stays blocked until
// its absence is proven.
func TestMonitoringAdmissionBlocksRecreatedGeneration(t *testing.T) {
	const provider, name = "admission-recreate-test", "work"
	admissionProfileFixture(t, provider, name)

	admission, err := profilepolicy.AdmitExecution(provider, name)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	_ = admission
	if err := Delete(provider, name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := createProfileRecord(context.Background(), sdkproviders.ProfileRegistration{OwnerID: "local", ProviderID: provider, Label: name}); err != nil {
		t.Fatalf("recreate: %v", err)
	}
	if err := profilepolicy.SetMonitoringOnly(provider, name, true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation of a recreated generation must stay refused, got %v", err)
	}
	if _, err := profilepolicy.AdmitExecution(provider, name); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("a second writer must not be admitted while the previous generation may still write, got %v", err)
	}
}

// TestMonitoringAdmissionUnreadableStateBlocksExecution proves the fail-closed
// path through the profile package: an unreadable admission state must be
// reported instead of hidden by the profile listing, and the marker path must
// keep working independently.
func TestMonitoringAdmissionUnreadableStateBlocksExecution(t *testing.T) {
	const provider, name = "admission-unreadable-test", "work"
	root := admissionProfileFixture(t, provider, name)
	data := os.Getenv("NEXUS_DATA_DIR")
	statePath := filepath.Join(data, "monitoring-admission.json")
	if err := os.WriteFile(statePath, []byte("{not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.CheckExecution(provider, name); !errors.Is(err, profilepolicy.ErrAdmissionUnavailable) {
		t.Fatalf("execution must fail closed on an unreadable admission state, got %v", err)
	}
	if _, err := profilepolicy.AdmitExecution(provider, name); !errors.Is(err, profilepolicy.ErrAdmissionUnavailable) {
		t.Fatalf("admission must fail closed on an unreadable state, got %v", err)
	}
	if err := os.Remove(statePath); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.CheckExecution(provider, name); err != nil {
		t.Fatalf("execution must recover once the state is readable again: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "monitoring-only"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.CheckExecution(provider, name); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
		t.Fatalf("marked profile must be rejected, got %v", err)
	}
	if err := profilepolicy.SetMonitoringOnly(provider, name, false); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.CheckExecution(provider, name); err != nil {
		t.Fatalf("cleared marker must restore execution: %v", err)
	}
}
