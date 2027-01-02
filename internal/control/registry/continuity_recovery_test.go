package registry

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func recoveryTestRegistry(t *testing.T) (*Registry, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "runtimes.json")
	reg := NewRegistry(path)
	source := RuntimeSession{
		RuntimeID:         "source",
		ProviderID:        "codex",
		ProfileID:         "primary",
		ProviderSessionID: "session-synthetic",
		Workspace:         t.TempDir(),
		PID:               os.Getpid(),
		HostPID:           os.Getpid(),
		Transport:         "mock",
		State:             StateRunning,
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity(source.RuntimeID, "claim-1", "TEST"); err != nil {
		t.Fatal(err)
	}
	operation := ContinuityOperation{
		ID:                 "operation-1",
		Token:              "claim-1",
		Reason:             "TEST",
		Stage:              ContinuityPrepared,
		Kind:               "account",
		LineageID:          "lineage-1",
		SourceRuntimeID:    source.RuntimeID,
		SourceProvider:     source.ProviderID,
		SourceProfile:      source.ProfileID,
		SourcePID:          source.PID,
		SourceHostPID:      source.HostPID,
		TargetProvider:     "codex",
		TargetProfile:      "secondary",
		PlannedSuccessorID: "successor",
		CheckpointID:       "checkpoint-1",
		OwnerPID:           1 << 30,
		OwnerGeneration:    time.Now().UnixNano(),
		CreatedAt:          time.Now().UTC(),
	}
	if err := reg.BeginContinuity(operation); err != nil {
		t.Fatal(err)
	}
	return reg, path
}

func TestContinuityOperationPersistsBeforeEffectsAndAcrossRestart(t *testing.T) {
	reg, path := recoveryTestRegistry(t)
	operation, found, err := reg.ContinuityOperation("source")
	if err != nil || !found {
		t.Fatalf("operation missing after begin: found=%v err=%v", found, err)
	}
	if operation.Stage != ContinuityPrepared || operation.CheckpointID != "checkpoint-1" || operation.PlannedSuccessorID != "successor" {
		t.Fatalf("incomplete prepared operation: %+v", operation)
	}
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuitySourceStopping}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuitySourceQuiesced}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuityTargetStarting}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuitySourceQuiesced}); err == nil {
		t.Fatal("journal allowed the durable stage to move backward")
	}

	restarted := NewRegistry(path)
	operation, found, err = restarted.ContinuityOperation("source")
	if err != nil || !found {
		t.Fatalf("operation missing after registry restart: found=%v err=%v", found, err)
	}
	if operation.Stage != ContinuityTargetStarting || operation.Token != "claim-1" || operation.SourcePID != os.Getpid() {
		t.Fatalf("restarted journal lost recovery identity: %+v", operation)
	}
}

func TestContinuityRecoveryAdoptsLiveSuccessorAndIsIdempotent(t *testing.T) {
	reg, _ := recoveryTestRegistry(t)
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{
		Stage: ContinuityTargetStarting,
	}); err != nil {
		t.Fatal(err)
	}
	successor := RuntimeSession{
		RuntimeID:         "successor",
		ProviderID:        "codex",
		ProfileID:         "secondary",
		State:             StateStarting,
		Transport:         "mock",
		Workspace:         t.TempDir(),
		ProviderSessionID: "",
	}
	if err := reg.Register(successor); err != nil {
		t.Fatal(err)
	}
	recovered, err := reg.ReconcileContinuity("source")
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Status != ContinuityRecoverySuccessor || recovered.Successor == nil {
		t.Fatalf("live successor not adopted: %+v", recovered)
	}
	if recovered.Successor.ParentRuntimeID != "source" || recovered.Successor.HandoffType != "account" ||
		recovered.Successor.LineageID != "lineage-1" || recovered.Successor.ProviderSessionID != "session-synthetic" ||
		recovered.Successor.State != StateRunning {
		t.Fatalf("successor metadata was not completed: %+v", recovered.Successor)
	}
	if got, _ := reg.Get("source"); got.State != StateHandoff {
		t.Fatalf("source state = %s, want HANDOFF", got.State)
	}

	repeated, err := reg.ReconcileContinuity("source")
	if err != nil || repeated.Status != ContinuityRecoverySuccessor || repeated.Successor == nil || repeated.Successor.RuntimeID != "successor" {
		t.Fatalf("second reconcile changed result or failed: result=%+v err=%v", repeated, err)
	}
	if len(reg.List()) != 2 {
		t.Fatalf("reconcile launched or registered another runtime: %+v", reg.List())
	}
}

func TestContinuityRecoveryAbandonsOnlyBeforeTargetStart(t *testing.T) {
	reg, _ := recoveryTestRegistry(t)
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuitySourceStopping}); err != nil {
		t.Fatal(err)
	}
	// Model a source process that has exited before recovery. The default
	// fixture uses this test process as the provider PID, which must now keep
	// SOURCE_STOPPING reserved because it could still write.
	source, ok := reg.Get("source")
	if !ok {
		t.Fatal("source runtime missing before dead-PID fixture")
	}
	operation, found, err := reg.ContinuityOperation("source")
	if err != nil || !found {
		t.Fatalf("continuity operation missing before dead-PID fixture: found=%t err=%v", found, err)
	}
	source.PID = 1 << 30
	source.ProviderGeneration = 0
	operation.SourcePID = source.PID
	operation.SourceGeneration = 0
	encoded, err := encodeContinuityOperation(operation)
	if err != nil {
		t.Fatal(err)
	}
	source.Labels[continuityOperationLabel] = encoded
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if IsProcessAlive(source.PID) {
		t.Fatal("dead-PID fixture unexpectedly resolves to a live process")
	}
	recovered, err := reg.ReconcileContinuity("source")
	if err != nil || recovered.Status != ContinuityRecoveryAbandoned {
		t.Fatalf("prelaunch operation was not abandoned safely: result=%+v err=%v", recovered, err)
	}
	source, _ = reg.Get("source")
	if source.State != StateRunning || source.Labels[continuityPendingLabel] != "false" || source.Labels[continuityClaimLabel] != "" {
		t.Fatalf("source reservation was not restored: %+v", source)
	}
	again, err := reg.ReconcileContinuity("source")
	if err != nil || again.Status != ContinuityRecoveryAbandoned {
		t.Fatalf("repeated reconcile was not idempotent: result=%+v err=%v", again, err)
	}
}

func TestContinuityRecoveryKeepsAmbiguousSuccessorLaunchReserved(t *testing.T) {
	reg, _ := recoveryTestRegistry(t)
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuityTargetStarting}); err != nil {
		t.Fatal(err)
	}
	// The PID still exists, but both recorded process generations are
	// deliberately wrong. PID reuse must not prove the old writer is live.
	source, _ := reg.Get("source")
	wrongGeneration := time.Now().Add(-24 * time.Hour).UnixNano()
	source.ProviderGeneration = wrongGeneration
	source.HostGeneration = wrongGeneration
	source.Transport = "ipc"
	operation, found, err := reg.ContinuityOperation("source")
	if err != nil || !found {
		t.Fatalf("read operation before PID-reuse fixture: found=%v err=%v", found, err)
	}
	operation.SourceGeneration = wrongGeneration
	operation.SourceHostGeneration = wrongGeneration
	encoded, err := encodeContinuityOperation(operation)
	if err != nil {
		t.Fatal(err)
	}
	source.Labels[continuityOperationLabel] = encoded
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	recovered, err := reg.ReconcileContinuity("source")
	if !errors.Is(err, ErrContinuityRecoveryRequired) || recovered.Status != ContinuityRecoveryAmbiguous {
		t.Fatalf("ambiguous launch must remain blocked: result=%+v err=%v", recovered, err)
	}
	source, _ = reg.Get("source")
	if source.Labels[continuityPendingLabel] != "true" || source.Labels[continuityClaimLabel] != "claim-1" {
		t.Fatalf("ambiguous operation lost its protective claim: %+v", source.Labels)
	}
	if _, err := reg.ClaimContinuity("source", "claim-2", "RETRY"); err == nil {
		t.Fatal("new handoff acquired an ambiguous source")
	}
}

func TestContinuityRecoveryRejectsCorruptJournalWithoutReleasingClaim(t *testing.T) {
	reg, _ := recoveryTestRegistry(t)
	source, ok := reg.Get("source")
	if !ok {
		t.Fatal("source runtime is missing")
	}
	source.Labels[continuityOperationLabel] = "{corrupt"
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}

	recovered, err := reg.ReconcileContinuity(source.RuntimeID)
	if err == nil || recovered.Status != ContinuityRecoveryAmbiguous {
		t.Fatalf("corrupt journal must be surfaced as ambiguous: result=%+v err=%v", recovered, err)
	}
	if err := reg.AbortContinuity(source.RuntimeID, "claim-1"); err == nil {
		t.Fatal("corrupt journal must not be cleared by best-effort abort")
	}
	source, _ = reg.Get(source.RuntimeID)
	if source.Labels[continuityPendingLabel] != "true" || source.Labels[continuityClaimLabel] != "claim-1" {
		t.Fatalf("corrupt journal lost the protective claim: %+v", source.Labels)
	}
}

func TestContinuityAbortCannotReleaseAfterTargetLaunchBoundary(t *testing.T) {
	reg, _ := recoveryTestRegistry(t)
	if err := reg.UpdateContinuity("source", "claim-1", ContinuityOperation{Stage: ContinuityTargetStarting}); err != nil {
		t.Fatal(err)
	}
	if err := reg.AbortContinuity("source", "claim-1"); !errors.Is(err, ErrContinuityRecoveryRequired) {
		t.Fatalf("abort after target launch boundary must require recovery, got %v", err)
	}
	source, _ := reg.Get("source")
	if source.Labels[continuityPendingLabel] != "true" || source.Labels[continuityClaimLabel] != "claim-1" {
		t.Fatalf("abort cleared the claim after launch boundary: %+v", source.Labels)
	}
}

func TestContinuityRecoveryDoesNotReconcileWhileOwnerLives(t *testing.T) {
	reg, _ := recoveryTestRegistry(t)
	source, ok := reg.Get("source")
	if !ok {
		t.Fatal("source missing")
	}
	operation, found, err := reg.ContinuityOperation("source")
	if err != nil || !found {
		t.Fatalf("operation missing: found=%v err=%v", found, err)
	}
	operation.OwnerPID = os.Getpid()
	operation.OwnerGeneration = time.Now().UnixNano()
	encoded, err := encodeContinuityOperation(operation)
	if err != nil {
		t.Fatal(err)
	}
	source.Labels[continuityOperationLabel] = encoded
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}

	recovered, err := reg.ReconcileContinuity("source")
	if err != nil || recovered.Status != ContinuityRecoveryInProgress {
		t.Fatalf("live operation owner was not preserved: result=%+v err=%v", recovered, err)
	}
	source, _ = reg.Get("source")
	if source.Labels[continuityClaimLabel] != "claim-1" || source.Labels[continuityPendingLabel] != "true" {
		t.Fatalf("startup reconcile cleared a live operation: %+v", source.Labels)
	}
}

func TestContinuityRecoveryAbandonsAfterSourceExitBeforeTargetLaunch(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	source := RuntimeSession{
		RuntimeID: "source-dead", ProviderID: "codex", ProfileID: "primary",
		PID: 1 << 30, State: StateRunning,
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity(source.RuntimeID, "dead-claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	operation := ContinuityOperation{
		ID: "dead-operation", Token: "dead-claim", Stage: ContinuitySourceQuiesced, Kind: "context",
		SourceRuntimeID: source.RuntimeID, SourceProvider: source.ProviderID, SourceProfile: source.ProfileID,
		SourcePID: source.PID, SourceState: StateRunning, TargetProvider: "claude", TargetProfile: "target",
		PlannedSuccessorID: "not-started", OwnerPID: 1 << 30,
		OwnerGeneration: time.Now().UnixNano(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := reg.BeginContinuity(ContinuityOperation{
		ID: operation.ID, Token: operation.Token, Stage: ContinuityPrepared, Kind: operation.Kind,
		SourceRuntimeID: operation.SourceRuntimeID, SourceProvider: operation.SourceProvider,
		SourceProfile: operation.SourceProfile, SourcePID: operation.SourcePID,
		TargetProvider: operation.TargetProvider, TargetProfile: operation.TargetProfile,
		PlannedSuccessorID: operation.PlannedSuccessorID, OwnerPID: operation.OwnerPID,
		OwnerGeneration: operation.OwnerGeneration, CreatedAt: operation.CreatedAt,
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, operation.Token, ContinuityOperation{Stage: ContinuitySourceStopping}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, operation.Token, ContinuityOperation{Stage: ContinuitySourceQuiesced}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(source.RuntimeID, StateHandoff); err != nil {
		t.Fatal(err)
	}

	recovered, err := reg.ReconcileContinuity(source.RuntimeID)
	if err != nil || recovered.Status != ContinuityRecoveryAbandoned {
		t.Fatalf("dead prelaunch source was not safely abandoned: result=%+v err=%v", recovered, err)
	}
	stored, _ := reg.Get(source.RuntimeID)
	if stored.State != StateStopped || stored.Labels[continuityClaimLabel] != "" || stored.Labels[continuityPendingLabel] != "false" {
		t.Fatalf("dead source remained claimable or was revived: %+v", stored)
	}
}

func TestContinuityRecoveryRejectsClaimWithoutJournal(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	if err := reg.Register(RuntimeSession{RuntimeID: "source", ProviderID: "codex", ProfileID: "primary", State: StateRunning, Transport: "mock"}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity("source", "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	recovered, err := reg.ReconcileContinuity("source")
	if !errors.Is(err, ErrContinuityRecoveryRequired) || recovered.Status != ContinuityRecoveryAmbiguous {
		t.Fatalf("orphan claim must not be guessed away: result=%+v err=%v", recovered, err)
	}
}
