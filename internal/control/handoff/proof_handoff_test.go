package handoff

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/core/config"
)

// A completed account handoff must publish what it actually proved: the local
// level (L1 here), the SDK phase the successor really occupies (STARTING, not
// COMPLETED), and the lineage record that agrees with both. This is the
// end-to-end counterpart of the unit tests on AssessResumeProof.
func TestAccountHandoffRecordsProofLevelAndSDKPhase(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	writer := disposableWriter(t, "/bin/sleep", "0.2")
	reg := handoffRegistryWithSource(t, "proof-origin", writer.Process.Pid, time.Now().UnixNano())

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: &contextHandoffLauncher{}})

	successor, err := svc.PerformAccountHandoffWithOptions(context.Background(), "proof-origin", "codex:target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
	if err != nil {
		t.Fatalf("handoff must complete: %v", err)
	}
	if got := successor.Labels["nexus.continuity_proof"]; got != "L1" {
		t.Fatalf("proof label = %q, want L1 (no provider acknowledgement in this path)", got)
	}
	if got := successor.Labels["nexus.sdk_handoff_phase"]; got != "TARGET_STARTING" {
		t.Fatalf("SDK phase label = %q, want TARGET_STARTING", got)
	}
	// The local state stays honest too: the resume is verified locally, not by
	// the provider.
	if got := successor.Labels["continuity"]; got != "NATIVE_RESUME_UNVERIFIED" {
		t.Fatalf("continuity label = %q, want NATIVE_RESUME_UNVERIFIED", got)
	}
	persisted, ok := reg.Get(successor.RuntimeID)
	if !ok {
		t.Fatalf("successor %s was not persisted", successor.RuntimeID)
	}
	if persisted.Labels["nexus.continuity_proof"] != "L1" || persisted.Labels["nexus.sdk_handoff_phase"] != "TARGET_STARTING" {
		t.Fatalf("persisted successor lost the proof evidence: %+v", persisted.Labels)
	}

	lineage := readLineageRecord(t, successor.LineageID)
	if lineage.ProofLevel != "L1" {
		t.Fatalf("lineage proof level = %q, want L1", lineage.ProofLevel)
	}
	if lineage.BindingConfidence != "confirmed" {
		t.Fatalf("lineage binding confidence = %q, want confirmed", lineage.BindingConfidence)
	}
	if lineage.CheckpointID == "" {
		t.Fatal("lineage must reference the checkpoint it resumed from")
	}
}

// The local account-handoff path must never claim the SDK's VERIFIED phase:
// that requires provider confirmation this path does not collect.
func TestAccountHandoffNeverClaimsSDKVerified(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	writer := disposableWriter(t, "/bin/sleep", "0.2")
	reg := handoffRegistryWithSource(t, "verified-origin", writer.Process.Pid, time.Now().UnixNano())

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: &contextHandoffLauncher{}})

	successor, err := svc.PerformAccountHandoffWithOptions(context.Background(), "verified-origin", "codex:target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
	if err != nil {
		t.Fatalf("handoff must complete: %v", err)
	}
	if successor.Labels["nexus.sdk_handoff_phase"] == "VERIFIED" {
		t.Fatal("the local path has no provider confirmation and must not claim SDK VERIFIED")
	}
	if successor.Labels["nexus.sdk_handoff_phase"] == "COMPLETED" {
		t.Fatal("the local path must not claim SDK COMPLETED without provider confirmation")
	}
}

func readLineageRecord(t *testing.T, lineageID string) LineageRecord {
	t.Helper()
	dataDir, err := config.DataDir()
	if err != nil {
		t.Fatalf("resolve data dir: %v", err)
	}
	path := filepath.Join(dataDir, "lineage", lineageID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read lineage %s: %v", path, err)
	}
	var record LineageRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("decode lineage %s: %v", path, err)
	}
	return record
}
