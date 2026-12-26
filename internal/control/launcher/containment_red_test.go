//go:build linux

package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// failingExecBuilder points at a provider binary that does not exist, so the
// supervisor starts, publishes its identity, fails the provider exec and must
// still prove its empty subtree before the reservation is released.
type failingExecBuilder struct{ bin string }

func (b failingExecBuilder) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	return b.bin, nil, os.Environ(), nil
}

// Regression: a failed provider exec is not proof by itself, but the
// supervisor still drains its empty subtree and writes an attestation. Once the
// supervisor is reaped and the attestation verifies, the reservation must be
// released instead of staying blocked forever.
func TestContainedSandboxProviderExecFailureReleasesAfterProof(t *testing.T) {
	data := setupContainedTestProfile(t, "exec-failure")
	missing := filepath.Join(t.TempDir(), "no-such-provider-binary")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	started := time.Now()
	result, cleanup, err := RunSandboxedProvider(ctx, failingExecBuilder{bin: missing}, model.Profile{Provider: "fake", Name: "exec-failure"}, nil, t.TempDir(), SandboxNone, nil)
	if cleanup != nil {
		cleanup()
	}
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("a missing provider binary must surface an error")
	}
	if result == nil {
		t.Fatal("a failed contained run must still return a result")
	}
	if elapsed > 4*time.Second {
		t.Fatalf("a failed provider exec waited %s for a provider identity that will never exist", elapsed)
	}
	// Release removes the evidence of the run it freed, so a verified release
	// is observed here by the absent files and the dropped reservation.
	assertNoContainmentEvidence(t, data)
	pending, pendingErr := profilepolicy.PendingAdmission("fake", "exec-failure")
	if pendingErr != nil {
		t.Fatalf("pending: %v", pendingErr)
	}
	if pending {
		t.Fatal("a failed provider exec whose supervisor attested ECHILD must release the reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "exec-failure", true); err != nil {
		t.Fatalf("activation must succeed after the verified proof released the reservation: %v", err)
	}
}

const containedRecordWorkerEnv = "NEXUS_CONTAINED_RECORD_WORKER"

// TestContainedRecordWorkerHelper is a provider that waits for a gate and
// writes a completion marker before exiting. It never needs a signal.
func TestContainedRecordWorkerHelper(t *testing.T) {
	if os.Getenv(containedRecordWorkerEnv) != "1" {
		return
	}
	gate := os.Getenv("NEXUS_CONTAINED_RECORD_GATE")
	done := os.Getenv("NEXUS_CONTAINED_RECORD_DONE")
	ready := os.Getenv("NEXUS_CONTAINED_RECORD_READY")
	if err := os.WriteFile(ready, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600); err != nil {
		os.Exit(5)
	}
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			_ = os.WriteFile(done, []byte("done\n"), 0600)
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(6)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type containedRecordWorkerBuilder struct{ gate, done, ready string }

func (b containedRecordWorkerBuilder) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", nil, nil, err
	}
	return exe, []string{"-test.run=^TestContainedRecordWorkerHelper$"}, append(os.Environ(),
		containedRecordWorkerEnv+"=1",
		"NEXUS_CONTAINED_RECORD_GATE="+b.gate,
		"NEXUS_CONTAINED_RECORD_DONE="+b.done,
		"NEXUS_CONTAINED_RECORD_READY="+b.ready,
	), nil
}

// Regression: a failure to persist the provider identity must not kill the
// supervisor or abandon the reservation. The provider keeps running until its
// own gate, the supervisor drains and attests, and only that verified proof
// releases the reservation; the record failure is surfaced to the caller.
func TestContainedSandboxRecordFailureStillDrainsAndReleases(t *testing.T) {
	data := setupContainedTestProfile(t, "record-failure")
	dir := t.TempDir()
	gate := filepath.Join(dir, "gate")
	done := filepath.Join(dir, "done")
	ready := filepath.Join(dir, "ready")
	original := recordContainedProcess
	recordContainedProcess = func(*profilepolicy.Admission, int) error {
		return errors.New("injected record failure")
	}
	t.Cleanup(func() { recordContainedProcess = original })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	outcome := make(chan error, 1)
	go func() {
		_, cleanup, err := RunSandboxedProvider(ctx, containedRecordWorkerBuilder{gate: gate, done: done, ready: ready}, model.Profile{Provider: "fake", Name: "record-failure"}, nil, t.TempDir(), SandboxNone, nil)
		if cleanup != nil {
			cleanup()
		}
		outcome <- err
	}()
	if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
		t.Fatalf("record worker never became ready: %v", err)
	}
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-outcome:
		if err == nil {
			t.Fatal("a failed provider identity record must be surfaced")
		}
		if !strings.Contains(err.Error(), "injected record failure") {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("record failure left the contained run blocked instead of draining the supervisor")
	}
	if _, err := os.Stat(done); err != nil {
		t.Fatalf("the provider was killed before its own gate: %v", err)
	}
	assertNoContainmentEvidence(t, data)
	pending, err := profilepolicy.PendingAdmission("fake", "record-failure")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if pending {
		t.Fatal("a record failure must not leave the reservation blocked once the supervisor attested an empty subtree")
	}
}

// Regression: a provider that finishes before the live wait sees its identity
// must still have that identity recorded, and a record failure surfaced.
func TestContainedSandboxRecordsIdentityOfFastProvider(t *testing.T) {
	setupContainedTestProfile(t, "fast-provider")
	dir := t.TempDir()
	gate := filepath.Join(dir, "gate")
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	returned := make(chan struct{})
	originalAwait := awaitProviderIdentity
	awaitProviderIdentity = func(string, string, time.Duration) int {
		defer close(returned)
		<-release
		return 0
	}
	originalRecord := recordContainedProcess
	recorded := 0
	recordContainedProcess = func(_ *profilepolicy.Admission, pid int) error {
		recorded = pid
		return errors.New("injected record failure")
	}
	t.Cleanup(func() {
		close(release)
		<-returned
		awaitProviderIdentity = originalAwait
		recordContainedProcess = originalRecord
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	builder := containedRecordWorkerBuilder{gate: gate, done: filepath.Join(dir, "done"), ready: filepath.Join(dir, "ready")}
	_, cleanup, err := RunSandboxedProvider(ctx, builder, model.Profile{Provider: "fake", Name: "fast-provider"}, nil, t.TempDir(), SandboxNone, nil)
	if cleanup != nil {
		cleanup()
	}
	if err == nil || !strings.Contains(err.Error(), "injected record failure") {
		t.Fatalf("record failure of a fast provider was dropped: %v", err)
	}
	if recorded <= 0 {
		t.Fatalf("provider identity was not recorded: %d", recorded)
	}
}

// Regression: canceling the caller context must ask the supervisor to drain
// and attest its own subtree instead of killing it and orphaning descendants.
// The proof is the proof: when the drained attestation verifies empty, the
// reservation is released even though the caller timed out.
func TestContainedSandboxContextCancelReleasesWithAttestation(t *testing.T) {
	data := setupContainedTestProfile(t, "ctx-cancel")
	ready := filepath.Join(t.TempDir(), "ready")
	gate := filepath.Join(t.TempDir(), "gate")
	pidFile := filepath.Join(t.TempDir(), "pid")
	t.Setenv("NEXUS_SANDBOX_ADMISSION_READY", ready)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_GATE", gate)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_PID", pidFile)
	// Exercise the Stop-error branch: the graceful stop runs, then reports an
	// error the launcher must not mistake for a successful release.
	originalStop := stopContainedSupervisor
	stopContainedSupervisor = func(sup *containment.Supervisor) error {
		_ = sup.Stop()
		return errors.New("injected stop failure")
	}
	t.Cleanup(func() { stopContainedSupervisor = originalStop })
	ctx, cancel := context.WithCancel(context.Background())
	outcome := make(chan error, 1)
	go func() {
		_, cleanup, err := RunSandboxedProvider(ctx, sandboxAdmissionBuilder{}, model.Profile{Provider: "fake", Name: "ctx-cancel"}, nil, t.TempDir(), SandboxNone, nil)
		if cleanup != nil {
			cleanup()
		}
		outcome <- err
	}()
	if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
		t.Fatalf("cancel worker never became ready: %v", err)
	}
	cancel()
	var cancelErr error
	select {
	case cancelErr = <-outcome:
		if cancelErr == nil {
			t.Fatal("a canceled contained run must return an error")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("cancellation left the contained run blocked instead of stopping the supervisor")
	}
	// The supervisor drained and attested an empty subtree, and Release removed
	// the reservation together with the run's evidence.
	assertNoContainmentEvidence(t, data)
	pending, err := profilepolicy.PendingAdmission("fake", "ctx-cancel")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if pending {
		t.Fatal("a timed-out run whose supervisor attested an empty subtree must release the reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "ctx-cancel", true); err != nil {
		t.Fatalf("activation must succeed once the verified proof released the timed-out reservation: %v", err)
	}
	if strings.Contains(cancelErr.Error(), "--clear") {
		t.Fatalf("a released timeout must not tell the operator to clear a reservation that is gone: %q", cancelErr.Error())
	}
}

// Regression: when the graceful stop does not end the supervisor inside the
// grace period, the launcher force-kills it. A killed supervisor writes no
// attestation, so the reservation must stay blocked.
func TestContainedSandboxStopGraceExpiryKillsWithoutProofAndKeepsBlock(t *testing.T) {
	data := setupContainedTestProfile(t, "grace-expiry")
	ready := filepath.Join(t.TempDir(), "ready")
	gate := filepath.Join(t.TempDir(), "gate")
	pidFile := filepath.Join(t.TempDir(), "pid")
	t.Setenv("NEXUS_SANDBOX_ADMISSION_READY", ready)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_GATE", gate)
	t.Setenv("NEXUS_SANDBOX_ADMISSION_PID", pidFile)
	originalStop := stopContainedSupervisor
	originalGrace := stopGracePeriod
	// Never signal: the supervisor keeps waiting for its provider, forcing the
	// launcher to fall back to Kill at the (shortened) grace deadline.
	stopContainedSupervisor = func(*containment.Supervisor) error { return nil }
	stopGracePeriod = 50 * time.Millisecond
	t.Cleanup(func() {
		stopContainedSupervisor = originalStop
		stopGracePeriod = originalGrace
		_ = os.WriteFile(gate, []byte("go\n"), 0600)
	})
	ctx, cancel := context.WithCancel(context.Background())
	outcome := make(chan error, 1)
	go func() {
		_, cleanup, err := RunSandboxedProvider(ctx, sandboxAdmissionBuilder{}, model.Profile{Provider: "fake", Name: "grace-expiry"}, nil, t.TempDir(), SandboxNone, nil)
		if cleanup != nil {
			cleanup()
		}
		outcome <- err
	}()
	if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
		t.Fatalf("grace worker never became ready: %v", err)
	}
	cancel()
	var cancelErr error
	select {
	case cancelErr = <-outcome:
		if cancelErr == nil {
			t.Fatal("a forced kill after grace expiry must surface a timeout error")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("grace expiry did not end the contained run")
	}
	if !strings.Contains(cancelErr.Error(), "--clear") {
		t.Fatalf("timeout error must name the --clear recovery path, got %q", cancelErr.Error())
	}
	// The supervisor was killed, never drained: no attestation exists, so the
	// reservation stays blocked instead of being freed by a missing proof.
	matches, err := filepath.Glob(filepath.Join(data, "containment", "*.empty.json"))
	if err != nil {
		t.Fatalf("glob containment proof: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("a killed supervisor must not leave an emptiness attestation: %v", matches)
	}
	pending, err := profilepolicy.PendingAdmission("fake", "grace-expiry")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a killed supervisor without attestation must keep the reservation blocked")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "grace-expiry", true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must stay refused without an attestation, got %v", err)
	}
}

const (
	stopProviderEnv = "NEXUS_CONTAINED_STOP_PROVIDER"
	stopGateEnv     = "NEXUS_CONTAINED_STOP_GATE"
	stopMarkerEnv   = "NEXUS_CONTAINED_STOP_MARKER"
	stopOrphanEnv   = "NEXUS_CONTAINED_STOP_ORPHAN"
	stopOrphanStop  = "NEXUS_CONTAINED_STOP_ORPHAN_STOP"
)

// TestContainedStopProviderHelper starts a detached grandchild and waits for a
// gate. It models a provider that would outlive an interrupted supervisor.
func TestContainedStopProviderHelper(t *testing.T) {
	if os.Getenv(stopProviderEnv) != "1" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		os.Exit(3)
	}
	defer devNull.Close()
	orphan := exec.Command(exe, "-test.run=^TestContainedStopOrphanHelper$")
	orphan.Env = append(os.Environ(),
		stopOrphanEnv+"=1",
		stopMarkerEnv+"="+os.Getenv(stopMarkerEnv),
		stopOrphanStop+"="+os.Getenv(stopOrphanStop),
	)
	orphan.Stdin = devNull
	orphan.Stdout = devNull
	orphan.Stderr = devNull
	orphan.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := orphan.Start(); err != nil {
		os.Exit(4)
	}
	gate := os.Getenv(stopGateEnv)
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(7)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestContainedStopOrphanHelper(t *testing.T) {
	if os.Getenv(stopOrphanEnv) != "1" {
		return
	}
	marker := os.Getenv(stopMarkerEnv)
	if err := os.WriteFile(marker+".ready", []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600); err != nil {
		os.Exit(5)
	}
	stop := os.Getenv(stopOrphanStop)
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(stop); err == nil {
			_ = os.WriteFile(marker+".stopped", []byte("stopped\n"), 0600)
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(6)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestContainedSupervisorSignalDrainsAndAttests exercises the supervisor
// signal path directly: an interrupted supervisor must kill its provider
// subtree, drain to ECHILD and write the attestation so the token verifies.
func TestContainedSupervisorSignalDrainsAndAttests(t *testing.T) {
	dir := t.TempDir()
	gate := filepath.Join(dir, "gate")
	marker := filepath.Join(dir, "orphan")
	stop := filepath.Join(dir, "orphan.stop")
	proofPath := filepath.Join(dir, "proof.json")
	startedPath := filepath.Join(dir, "started.json")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sup, err := containment.Start(exe, []string{"-test.run=^TestContainedStopProviderHelper$"}, append(os.Environ(),
		stopProviderEnv+"=1",
		stopGateEnv+"="+gate,
		stopMarkerEnv+"="+marker,
		stopOrphanStop+"="+stop,
	), containment.StartOptions{
		Dir:         dir,
		ProofPath:   proofPath,
		StartedPath: startedPath,
		Nonce:       "nonce-stop",
		Stdout:      os.Stderr,
		Stderr:      os.Stderr,
	})
	if err != nil {
		t.Fatalf("start supervisor: %v", err)
	}
	t.Cleanup(func() {
		_ = os.WriteFile(gate, []byte("go\n"), 0600)
		_ = os.WriteFile(stop, []byte("stop\n"), 0600)
		_ = sup.Kill()
	})
	if err := waitForAdmissionPath(marker+".ready", 20*time.Second); err != nil {
		t.Fatalf("provider never started its detached grandchild: %v", err)
	}
	if err := sup.Stop(); err != nil {
		t.Fatalf("request supervisor stop: %v", err)
	}
	if err := sup.Wait(); err == nil {
		t.Fatal("an interrupted supervisor must report a non-nil exit")
	}
	token := sup.Token()
	if verdict := containment.Verify(&token); !verdict.Empty {
		t.Fatalf("a stopped supervisor that drained its subtree must attest emptiness, got %q", verdict.Reason)
	}
}

func setupContainedTestProfile(t *testing.T, profile string) string {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "fake", profile)
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(fmt.Sprintf(`{"provider":"fake","name":%q}`, profile)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-contained","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	return data
}
