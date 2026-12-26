package registry

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestPurgeInactiveRechecksFreshClaimAndInactiveState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtimes.json")
	purger := NewRegistry(path)
	if err := purger.Register(RuntimeSession{
		RuntimeID: "stale-cache", ProviderID: "codex", ProfileID: "account",
		HostPID: 1 << 30, State: StateStopped,
	}); err != nil {
		t.Fatal(err)
	}
	claimant := NewRegistry(path)
	if err := claimant.UpdateState("stale-cache", StateRunning); err != nil {
		t.Fatal(err)
	}
	if _, err := claimant.ClaimContinuity("stale-cache", "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := claimant.UpdateState("stale-cache", StateStopped); err != nil {
		t.Fatal(err)
	}
	if purger.sessions["stale-cache"].State != StateStopped {
		t.Fatal("reproducer requires a stale inactive cache in the purger")
	}
	purged, err := purger.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	claimed, remains := claimant.Get("stale-cache")
	if purged != 0 || !remains || claimed.Labels[continuityClaimLabel] != "claim" {
		t.Fatalf("purge removed or changed a fresh inactive claim: purged=%d remains=%t labels=%v", purged, remains, claimed.Labels)
	}
}

func TestPurgeInactiveRechecksFreshActiveState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtimes.json")
	purger := NewRegistry(path)
	if err := purger.Register(RuntimeSession{
		RuntimeID: "reactivated", ProviderID: "codex", ProfileID: "account",
		HostPID: 1 << 30, State: StateStopped,
	}); err != nil {
		t.Fatal(err)
	}
	reactivator := NewRegistry(path)
	if err := reactivator.UpdateState("reactivated", StateRunning); err != nil {
		t.Fatal(err)
	}
	purged, err := purger.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	current, found := reactivator.Get("reactivated")
	if purged != 0 || !found || !current.IsActive() {
		t.Fatalf("purge removed or altered a reactivated runtime: purged=%d found=%t state=%s", purged, found, current.State)
	}
}

func inactiveContinuityFixture(t *testing.T) *Registry {
	t.Helper()
	return inactiveContinuityFixtureState(t, StateStopped)
}

func inactiveContinuityFixtureState(t *testing.T, state RuntimeState) *Registry {
	t.Helper()
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	source := RuntimeSession{
		RuntimeID: "source", ProviderID: "codex", ProfileID: "primary",
		PID: 1 << 30, HostPID: 1 << 30, State: StateRunning,
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity("source", "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	operation := ContinuityOperation{
		ID: "operation", Token: "claim", Stage: ContinuityPrepared, Kind: "account",
		SourceRuntimeID: source.RuntimeID, SourceProvider: source.ProviderID,
		SourceProfile: source.ProfileID, SourcePID: source.PID, SourceHostPID: source.HostPID,
		TargetProvider: "codex", TargetProfile: "secondary",
		OwnerPID: 1 << 30, OwnerGeneration: time.Now().UnixNano(),
	}
	if err := reg.BeginContinuity(operation); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "claim", ContinuityOperation{Stage: ContinuitySourceStopping}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(source.RuntimeID, state); err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestPurgeInactiveKeepsNonterminalContinuityJournal(t *testing.T) {
	reg := inactiveContinuityFixture(t)
	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	if purged != 0 {
		t.Fatalf("purge removed a runtime with an unresolved operation: %d", purged)
	}
	if _, found := reg.Get("source"); !found {
		t.Fatal("purge removed a nonterminal continuity journal")
	}
}

func TestPurgeInactiveRemovesTerminalContinuityJournal(t *testing.T) {
	reg := inactiveContinuityFixture(t)
	if err := reg.UpdateContinuity("source", "claim", ContinuityOperation{Stage: ContinuityCompleted}); err != nil {
		t.Fatal(err)
	}
	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	if purged != 1 {
		t.Fatalf("purge must remain able to remove a terminal journal row, got %d", purged)
	}
}

func TestDeleteRefusesNonterminalContinuityJournal(t *testing.T) {
	reg := inactiveContinuityFixture(t)
	err := reg.Delete("source")
	if !errors.Is(err, ErrContinuityRecoveryRequired) {
		t.Fatalf("delete must report required recovery, got %v", err)
	}
	if _, found := reg.Get("source"); !found {
		t.Fatal("delete removed a nonterminal continuity journal")
	}
}

func TestDeleteRefusesOrphanContinuityClaim(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	if err := reg.Register(RuntimeSession{RuntimeID: "orphan", State: StateRunning}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity("orphan", "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState("orphan", StateStopped); err != nil {
		t.Fatal(err)
	}
	if err := reg.Delete("orphan"); !errors.Is(err, ErrContinuityRecoveryRequired) {
		t.Fatalf("delete must preserve an orphan claim for explicit recovery, got %v", err)
	}
}

func TestDeleteAllowsTerminalContinuityJournal(t *testing.T) {
	reg := inactiveContinuityFixture(t)
	if err := reg.UpdateContinuity("source", "claim", ContinuityOperation{Stage: ContinuityCompleted}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Delete("source"); err != nil {
		t.Fatalf("terminal continuity history must not block explicit deletion: %v", err)
	}
	if _, found := reg.Get("source"); found {
		t.Fatal("terminal journal row was not deleted")
	}
}

func TestDeleteRacingJournalAdvanceNeverRemovesNonterminalOperation(t *testing.T) {
	first := inactiveContinuityFixture(t)
	second := NewRegistry(first.filePath)
	var wg sync.WaitGroup
	deleteErr := make(chan error, 1)
	advanceErr := make(chan error, 1)
	wg.Add(2)
	go func() {
		defer wg.Done()
		deleteErr <- first.Delete("source")
	}()
	go func() {
		defer wg.Done()
		advanceErr <- second.UpdateContinuity("source", "claim", ContinuityOperation{Stage: ContinuitySourceQuiesced})
	}()
	wg.Wait()
	close(deleteErr)
	close(advanceErr)
	if err := <-advanceErr; err != nil {
		t.Fatalf("journal advance failed while racing delete: %v", err)
	}
	if err := <-deleteErr; !errors.Is(err, ErrContinuityRecoveryRequired) {
		t.Fatalf("delete removed or ignored the nonterminal operation during a race: %v", err)
	}
	operation, found, err := second.ContinuityOperation("source")
	if err != nil || !found || operation.Stage != ContinuitySourceQuiesced {
		t.Fatalf("racing delete lost the advanced journal: found=%t operation=%+v err=%v", found, operation, err)
	}
}

func generationMismatchContinuityFixture(t *testing.T, state RuntimeState) *Registry {
	t.Helper()
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	source := RuntimeSession{
		RuntimeID: "generation-source", ProviderID: "codex", ProfileID: "primary",
		PID: os.Getpid(), ProviderGeneration: time.Now().Add(-time.Hour).UnixNano(),
		HostPID: 1 << 30, State: StateRunning,
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if !IsProcessAlive(source.PID) || source.ProviderLive() {
		t.Fatal("fixture must have a raw-live PID rejected by its stale generation")
	}
	if _, err := reg.ClaimContinuity(source.RuntimeID, "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginContinuity(ContinuityOperation{
		ID: "generation-operation", Token: "claim", Stage: ContinuityPrepared,
		Kind: "account", SourceRuntimeID: source.RuntimeID, SourceProvider: source.ProviderID,
		SourceProfile: source.ProfileID, SourcePID: source.PID,
		SourceGeneration: source.ProviderGeneration, SourceHostPID: source.HostPID,
		TargetProvider: "codex", TargetProfile: "secondary",
		OwnerPID: 1 << 30, OwnerGeneration: time.Now().UnixNano(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "claim", ContinuityOperation{Stage: ContinuitySourceStopping}); err != nil {
		t.Fatal(err)
	}
	if state != StateRunning {
		if err := reg.UpdateState(source.RuntimeID, state); err != nil {
			t.Fatal(err)
		}
	}
	return reg
}

func TestAbortContinuityKeepsClaimWhenRawPIDMayStillWrite(t *testing.T) {
	for _, state := range []RuntimeState{StateStale, StateStopped} {
		t.Run(string(state), func(t *testing.T) {
			reg := generationMismatchContinuityFixture(t, state)
			if err := reg.AbortContinuity("generation-source", "claim"); !errors.Is(err, ErrContinuityRecoveryRequired) {
				t.Fatalf("abort must keep the operation pending while the raw PID is alive, got %v", err)
			}
			session, ok := reg.Get("generation-source")
			if !ok || session.State != StateRunning || session.Labels[continuityClaimLabel] != "claim" ||
				session.Labels[continuityPendingLabel] != "true" {
				t.Fatalf("abort failed to restore and protect the raw-live source: %+v found=%t", session, ok)
			}
			operation, found, err := reg.ContinuityOperation("generation-source")
			if err != nil || !found || operation.Stage != ContinuitySourceStopping {
				t.Fatalf("abort abandoned or lost the journal: found=%t operation=%+v err=%v", found, operation, err)
			}
			purged, err := reg.PurgeInactive()
			if err != nil || purged != 0 {
				t.Fatalf("purge removed a source whose raw PID may still write: purged=%d err=%v", purged, err)
			}
		})
	}
}

func TestReconcileKeepsClaimWhenRawPIDMayStillWrite(t *testing.T) {
	for _, state := range []RuntimeState{StateStale, StateStopped} {
		t.Run(string(state), func(t *testing.T) {
			reg := generationMismatchContinuityFixture(t, state)
			recovery, err := reg.ReconcileContinuity("generation-source")
			if !errors.Is(err, ErrContinuityRecoveryRequired) || recovery.Status != ContinuityRecoveryAmbiguous {
				t.Fatalf("reconcile must leave live writer recovery unresolved, result=%+v err=%v", recovery, err)
			}
			session, ok := reg.Get("generation-source")
			if !ok || session.State != StateRunning || session.Labels[continuityClaimLabel] != "claim" ||
				session.Labels[continuityPendingLabel] != "true" {
				t.Fatalf("reconcile failed to restore and protect the raw-live source: %+v found=%t", session, ok)
			}
			operation, found, opErr := reg.ContinuityOperation("generation-source")
			if opErr != nil || !found || operation.Stage != ContinuitySourceStopping {
				t.Fatalf("reconcile abandoned or lost the journal: found=%t operation=%+v err=%v", found, operation, opErr)
			}
			purged, purgeErr := reg.PurgeInactive()
			if purgeErr != nil || purged != 0 {
				t.Fatalf("purge removed a source whose raw PID may still write: purged=%d err=%v", purged, purgeErr)
			}
		})
	}
}

func TestContinuityRestoreFallsBackToRunningForInvalidOriginalState(t *testing.T) {
	for _, state := range []RuntimeState{"", StateStopped, StateStale, StateHandoff, StateStopping} {
		if got := continuityRestoredSourceState(state); got != StateRunning {
			t.Errorf("continuity source state %q restored as %q, want %q", state, got, StateRunning)
		}
	}
}

// A handoff that settles leaves its origin row in HANDOFF: the successful path,
// the rollback path and the successor-adoption reconcile all restore it there.
// HANDOFF counts as an active lifecycle state, so PurgeInactive never looked at
// it and the dead origin lingered until a CleanupStale sweep happened to
// relabel it. The settled origin must be reclaimable by purge itself, since the
// CLI/TUI only run PurgeInactive.
func TestPurgeInactiveReclaimsSettledHandoffOrigin(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	source := RuntimeSession{
		RuntimeID: "handoff-origin", ProviderID: "codex", ProfileID: "primary",
		PID: 1 << 30, HostPID: 1 << 30, State: StateRunning,
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity(source.RuntimeID, "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginContinuity(ContinuityOperation{
		ID: "operation", Token: "claim", Kind: "account",
		SourceRuntimeID: source.RuntimeID, SourceProvider: source.ProviderID,
		SourceProfile: source.ProfileID, SourcePID: source.PID, SourceHostPID: source.HostPID,
		TargetProvider: "codex", TargetProfile: "secondary",
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "claim", ContinuityOperation{
		Stage: ContinuityCompleted, Outcome: "COMPLETED",
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(source.RuntimeID, StateHandoff); err != nil {
		t.Fatal(err)
	}
	origin, ok := reg.Get(source.RuntimeID)
	if !ok || origin.State != StateHandoff || hasUnresolvedContinuity(origin) {
		t.Fatalf("fixture must leave a settled HANDOFF origin: %+v ok=%t unresolved=%t",
			origin, ok, hasUnresolvedContinuity(origin))
	}
	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	if purged != 1 {
		t.Fatalf("purge must reclaim a settled HANDOFF origin, purged=%d", purged)
	}
	if _, found := reg.Get(source.RuntimeID); found {
		t.Fatal("purge kept a HANDOFF origin whose SessionHost and journal are both settled")
	}
	again, err := reg.PurgeInactive()
	if err != nil || again != 0 {
		t.Fatalf("second purge pass must be idempotent: purged=%d err=%v", again, err)
	}
}

// The widened purge eligibility must not weaken the two continuity barriers: a
// HANDOFF origin with a live SessionHost, or one whose journal is still
// nonterminal, stays until recovery settles it.
func TestPurgeInactiveKeepsHandoffOriginThatStillBlocks(t *testing.T) {
	t.Run("live session host", func(t *testing.T) {
		reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
		if err := reg.Register(RuntimeSession{
			RuntimeID: "live-host", ProviderID: "codex", ProfileID: "primary",
			PID: 1 << 30, HostPID: os.Getpid(), State: StateHandoff,
		}); err != nil {
			t.Fatal(err)
		}
		purged, err := reg.PurgeInactive()
		if err != nil || purged != 0 {
			t.Fatalf("purge removed a HANDOFF origin with a live SessionHost: purged=%d err=%v", purged, err)
		}
	})
	t.Run("nonterminal journal", func(t *testing.T) {
		reg := inactiveContinuityFixtureState(t, StateHandoff)
		purged, err := reg.PurgeInactive()
		if err != nil || purged != 0 {
			t.Fatalf("purge removed a HANDOFF origin with an unresolved journal: purged=%d err=%v", purged, err)
		}
	})
}

// settledHandoffWithLiveWriter builds a HANDOFF origin whose journal is
// terminal and whose SessionHost is dead, but whose provider child is the
// disposable process pid. That is exactly the row left behind when a refused
// handoff's host dies before its provider does: the journal no longer blocks,
// yet the provider is still a writer.
func settledHandoffWithLiveWriter(t *testing.T, pid int, generation int64) *Registry {
	t.Helper()
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	source := RuntimeSession{
		RuntimeID: "handoff-writer", ProviderID: "codex", ProfileID: "primary",
		PID: pid, ProviderGeneration: generation, HostPID: 1 << 30, State: StateRunning,
	}
	if err := reg.Register(source); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity(source.RuntimeID, "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginContinuity(ContinuityOperation{
		ID: "operation", Token: "claim", Kind: "account",
		SourceRuntimeID: source.RuntimeID, SourceProvider: source.ProviderID,
		SourceProfile: source.ProfileID, SourcePID: source.PID,
		SourceGeneration: source.ProviderGeneration, SourceHostPID: source.HostPID,
		TargetProvider: "codex", TargetProfile: "secondary",
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateContinuity(source.RuntimeID, "claim", ContinuityOperation{
		Stage: ContinuityCompleted, Outcome: "COMPLETED",
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(source.RuntimeID, StateHandoff); err != nil {
		t.Fatal(err)
	}
	origin, ok := reg.Get(source.RuntimeID)
	if !ok || origin.State != StateHandoff || hasUnresolvedContinuity(origin) || origin.HostLive() {
		t.Fatalf("fixture must leave a settled HANDOFF origin with a dead host: %+v ok=%t", origin, ok)
	}
	return reg
}

func startDisposableWriter(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("/bin/sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Skipf("cannot start a disposable helper process: %v", err)
	}
	// Reap as soon as the child exits: an unreaped zombie still answers
	// signal 0 and would read as a live provider writer.
	go func() { _ = cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return cmd
}

func waitForDisposableDeath(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !IsProcessAlive(pid) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("disposable process %d did not exit", pid)
}

// A settled HANDOFF origin can still have a provider child that never stopped:
// the origin of a refused handoff whose SessionHost died afterwards, a
// ReconcileContinuity that restored HANDOFF while the provider was still a
// possible writer, or a stop that timed out. Purge must keep the row, the
// claim and the endpoint while that writer lives, and reclaim them once it is
// verifiably gone.
func TestPurgeInactiveKeepsHandoffOriginWithLiveProvider(t *testing.T) {
	for _, tc := range []struct {
		name       string
		generation int64
	}{
		{"recorded generation matches live provider", time.Now().UnixNano()},
		{"legacy row without generation stays conservative", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writer := startDisposableWriter(t)
			reg := settledHandoffWithLiveWriter(t, writer.Process.Pid, tc.generation)
			if !providerMayStillWriteForFixture(t, reg, "handoff-writer") {
				t.Fatal("fixture must keep the provider writer live for the purge check")
			}

			purged, err := reg.PurgeInactive()
			if err != nil {
				t.Fatal(err)
			}
			if purged != 0 {
				t.Fatalf("purge removed a HANDOFF origin whose provider is still alive: purged=%d", purged)
			}
			kept, ok := reg.Get("handoff-writer")
			if !ok || kept.State != StateHandoff {
				t.Fatalf("purge dropped a row with a live provider writer: %+v ok=%t", kept, ok)
			}
			if kept.Labels[continuityClaimLabel] != "claim" {
				t.Fatalf("purge disturbed the reservation of a live-provider origin: %+v", kept.Labels)
			}

			_ = writer.Process.Kill()
			waitForDisposableDeath(t, writer.Process.Pid)
			purged, err = reg.PurgeInactive()
			if err != nil {
				t.Fatal(err)
			}
			if purged != 1 {
				t.Fatalf("purge must reclaim the origin once its provider is gone, purged=%d", purged)
			}
			if _, found := reg.Get("handoff-writer"); found {
				t.Fatal("purge kept the origin after the provider died")
			}
			again, err := reg.PurgeInactive()
			if err != nil || again != 0 {
				t.Fatalf("second purge pass must be idempotent: purged=%d err=%v", again, err)
			}
		})
	}
}

// A dead or recycled PID is not a writer: a recorded generation that predates
// the live process proves PID reuse, so purge must not be blocked forever by
// an unrelated process that happens to hold the number.
func TestPurgeInactiveIgnoresRecycledProviderPID(t *testing.T) {
	recycler := startDisposableWriter(t)
	reg := settledHandoffWithLiveWriter(t, recycler.Process.Pid, time.Now().Add(-time.Hour).UnixNano())
	if !IsProcessAlive(recycler.Process.Pid) {
		t.Fatal("fixture helper must be alive")
	}
	session, _ := reg.Get("handoff-writer")
	if session.ProviderLive() {
		t.Fatal("fixture generation must reject the recycled PID")
	}
	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	if purged != 1 {
		t.Fatalf("purge must ignore a recycled provider PID, purged=%d", purged)
	}
	if _, found := reg.Get("handoff-writer"); found {
		t.Fatal("purge kept an origin whose provider PID was recycled")
	}
}

// providerMayStillWriteForFixture mirrors the conservative provider-writer
// rule purge applies: recorded generations are authoritative, legacy rows fall
// back to the bare PID.
func providerMayStillWriteForFixture(t *testing.T, reg *Registry, runtimeID string) bool {
	t.Helper()
	session, ok := reg.Get(runtimeID)
	if !ok {
		t.Fatalf("runtime %s missing from fixture", runtimeID)
	}
	if session.ProviderGeneration != 0 {
		return IsProcessAliveWithGeneration(session.PID, session.ProviderGeneration)
	}
	return session.ProviderLive() || IsProcessAlive(session.PID)
}
