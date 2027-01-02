//go:build linux

package containment

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

const (
	providerHelperEnv    = "NEXUS_CONTAINMENT_PROVIDER_HELPER"
	providerGateEnv      = "NEXUS_CONTAINMENT_PROVIDER_GATE"
	orphanMarkerEnv      = "NEXUS_CONTAINMENT_ORPHAN_MARKER"
	orphanStopEnv        = "NEXUS_CONTAINMENT_ORPHAN_STOP"
	providerExitedMark   = ".provider-exited"
	supervisorHoldEnv    = "NEXUS_CONTAINMENT_TEST_SUPERVISOR_HOLD"
	providerStartGateEnv = "NEXUS_CONTAINMENT_TEST_BEFORE_PROVIDER_GATE"
	ownerCrashHelperEnv  = "NEXUS_CONTAINMENT_TEST_OWNER_CRASH_HELPER"
)

// TestMain lets this test binary act as the supervisor helper. Production
// reaches the same function through the Nexus binary's own arg dispatch, so the
// test exercises the real supervisor body instead of a stand-in.
func TestMain(m *testing.M) {
	if ok, args := IsSupervisorInvocation(os.Args[1:]); ok {
		if gate := os.Getenv(providerStartGateEnv); gate != "" {
			supervisorBeforeProviderStart = func() {
				deadline := time.Now().Add(10 * time.Second)
				for {
					if _, err := os.Stat(gate); err == nil {
						return
					}
					if time.Now().After(deadline) {
						return
					}
					time.Sleep(5 * time.Millisecond)
				}
			}
		}
		if gate := os.Getenv(supervisorHoldEnv); gate != "" {
			for {
				if _, err := os.Stat(gate); err == nil {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
		}
		os.Exit(RunSupervisor(args))
	}
	os.Exit(m.Run())
}

const preStartProviderMarkerEnv = "NEXUS_CONTAINMENT_PRESTART_PROVIDER_MARKER"

func TestContainmentPreStartProviderHelper(t *testing.T) {
	marker := os.Getenv(preStartProviderMarkerEnv)
	if marker == "" {
		return
	}
	if err := os.WriteFile(marker, []byte("provider ran\n"), 0600); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

// TestContainmentOwnerCrashHelper is the intermediate owner process that
// exits after the supervisor publishes its identity but before provider start.
func TestContainmentOwnerCrashHelper(t *testing.T) {
	if os.Getenv(ownerCrashHelperEnv) != "1" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	startedPath := os.Getenv("NEXUS_CONTAINMENT_TEST_STARTED_PATH")
	proofPath := os.Getenv("NEXUS_CONTAINMENT_TEST_PROOF_PATH")
	nonce := os.Getenv("NEXUS_CONTAINMENT_TEST_NONCE")
	gate := os.Getenv(providerStartGateEnv)
	providerMarker := os.Getenv(preStartProviderMarkerEnv)
	_, err = Start(exe, []string{"-test.run=^TestContainmentPreStartProviderHelper$"}, append(os.Environ(),
		providerStartGateEnv+"="+gate,
		preStartProviderMarkerEnv+"="+providerMarker,
	), StartOptions{StartedPath: startedPath, ProofPath: proofPath, Nonce: nonce})
	if err != nil {
		os.Exit(3)
	}
	if err := waitForPath(startedPath, 5*time.Second); err != nil {
		os.Exit(4)
	}
	os.Exit(0)
}

func TestOwnerDeathBetweenStartedMarkerAndProviderStartSkipsProvider(t *testing.T) {
	dir := t.TempDir()
	startedPath := filepath.Join(dir, "started.json")
	proofPath := filepath.Join(dir, "proof.json")
	providerMarker := filepath.Join(dir, "provider-ran")
	gate := filepath.Join(dir, "allow-pre-provider-check")
	nonce := "owner-death-before-provider"
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	owner := exec.Command(exe, "-test.run=^TestContainmentOwnerCrashHelper$")
	owner.Env = append(os.Environ(),
		ownerCrashHelperEnv+"=1",
		"NEXUS_CONTAINMENT_TEST_STARTED_PATH="+startedPath,
		"NEXUS_CONTAINMENT_TEST_PROOF_PATH="+proofPath,
		"NEXUS_CONTAINMENT_TEST_NONCE="+nonce,
		providerStartGateEnv+"="+gate,
		preStartProviderMarkerEnv+"="+providerMarker,
	)
	if err := owner.Start(); err != nil {
		t.Fatalf("start owner helper: %v", err)
	}
	if err := waitForPath(startedPath, 5*time.Second); err != nil {
		_ = owner.Process.Kill()
		_ = owner.Wait()
		t.Fatalf("supervisor did not reach the started-marker boundary: %v", err)
	}
	if err := owner.Wait(); err != nil {
		t.Fatalf("owner helper should exit successfully after publishing the marker: %v", err)
	}
	// Pdeathsig queues SIGTERM while the test hook holds the supervisor before
	// cmd.Start. Releasing the gate must skip provider launch and attest ECHILD.
	if err := os.WriteFile(gate, []byte("continue\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := waitForPath(proofPath, 5*time.Second); err != nil {
		t.Fatalf("owner-death signal did not produce the pre-start emptiness proof: %v", err)
	}
	if _, err := os.Stat(providerMarker); !os.IsNotExist(err) {
		t.Fatalf("provider must not start after owner death in the marker-to-provider window, stat err=%v", err)
	}
	proof, err := readProof(proofPath)
	if err != nil || proof.Nonce != nonce || proof.EmptyAt.IsZero() {
		t.Fatalf("pre-start proof must bind the exact run token, proof=%#v err=%v", proof, err)
	}
}

func TestSupervisorQueuedStopBeforeProviderSkipsLaunchAndAttests(t *testing.T) {
	dir := t.TempDir()
	startedPath := filepath.Join(dir, "started.json")
	proofPath := filepath.Join(dir, "proof.json")
	providerMarker := filepath.Join(dir, "provider-ran")
	gate := filepath.Join(dir, "allow-pre-provider-check")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sup, err := Start(exe, []string{"-test.run=^TestContainmentPreStartProviderHelper$"}, append(os.Environ(),
		providerStartGateEnv+"="+gate,
		preStartProviderMarkerEnv+"="+providerMarker,
	), StartOptions{
		StartedPath: startedPath,
		ProofPath:   proofPath,
		Nonce:       "queued-stop-before-provider",
	})
	if err != nil {
		t.Fatalf("start held supervisor: %v", err)
	}
	started := waitForPath(startedPath, 5*time.Second)
	if started != nil {
		t.Fatalf("supervisor did not publish its marker before the test boundary: %v", started)
	}
	if err := sup.Stop(); err != nil {
		t.Fatalf("queue stop while supervisor is held before provider start: %v", err)
	}
	if err := os.WriteFile(gate, []byte("continue\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sup.Wait(); err == nil {
		t.Fatal("a pre-start stop should return an interrupted supervisor status")
	}
	if _, err := os.Stat(providerMarker); !os.IsNotExist(err) {
		t.Fatalf("provider must not start after a queued parent-death signal, stat err=%v", err)
	}
	token := sup.Token()
	if verdict := Verify(&token); !verdict.Empty {
		t.Fatalf("skipped provider still needs an attested empty subtree, got %q", verdict.Reason)
	}
}

func TestProveNeverStartedRequiresNoLiveMatchingSupervisor(t *testing.T) {
	dir := t.TempDir()
	token := Token{
		Kind:        Subreaper,
		StartedPath: filepath.Join(dir, "started.json"),
		ProofPath:   filepath.Join(dir, "proof.json"),
		Nonce:       "prestart-live-token",
	}
	if verdict := ProveNeverStarted(&token); !verdict.Empty {
		t.Fatalf("no marker or matching helper proves pre-start failure: %#v", verdict)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(dir, "allow-supervisor")
	sup, err := Start(exe, []string{"-test.run=^TestContainmentProviderHelper$"}, append(os.Environ(), supervisorHoldEnv+"="+gate), StartOptions{
		ProofPath:   token.ProofPath,
		StartedPath: token.StartedPath,
		Nonce:       token.Nonce,
	})
	if err != nil {
		t.Fatalf("start held supervisor: %v", err)
	}
	t.Cleanup(func() {
		_ = sup.Kill()
		_ = sup.Wait()
	})
	deadline := time.Now().Add(5 * time.Second)
	for {
		if verdict := ProveNeverStarted(&token); !verdict.Empty {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("matching live supervisor was not detected before it could publish started")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := sup.Kill(); err != nil {
		t.Fatalf("kill held supervisor: %v", err)
	}
	_ = sup.Wait()
	if verdict := ProveNeverStarted(&token); !verdict.Empty {
		t.Fatalf("after the exact helper is reaped and no marker exists, never-started proof should recover: %#v", verdict)
	}
}

func TestNewCommandArmsParentDeathSignal(t *testing.T) {
	cmd, _, err := NewCommand("/bin/true", nil, os.Environ(), StartOptions{
		StartedPath: filepath.Join(t.TempDir(), "started.json"),
		ProofPath:   filepath.Join(t.TempDir(), "proof.json"),
		Nonce:       "pdeath-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.Pdeathsig != syscall.SIGTERM {
		t.Fatalf("supervisor must be terminated if the owner dies before its start boundary: %#v", cmd.SysProcAttr)
	}
}

// TestContainmentProviderHelper models a provider that loses control of its own
// children: it starts a detached grandchild (own session) that outlives it and
// then exits. Detachment must not move the grandchild outside the supervisor's
// subtree, and the fixture never signals that grandchild.
//
// The provider stays alive until the fixture opens its gate. That makes the
// descendant observable (and its identity readable) before the provider exits,
// so the test never races the supervisor's drain. Every helper here writes its
// own stdio to the null device before starting children, so nothing can hold a
// descriptor of the go test harness open after the test binary exits.
func TestContainmentProviderHelper(t *testing.T) {
	if os.Getenv(providerHelperEnv) != "1" {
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
	dropOwnStdio(devNull)
	orphan := exec.Command(exe, "-test.run=^TestContainmentOrphanHelper$")
	orphan.Env = append(os.Environ(),
		orphanMarkerEnv+"="+os.Getenv(orphanMarkerEnv),
		orphanStopEnv+"="+os.Getenv(orphanStopEnv),
	)
	orphan.Stdin = devNull
	orphan.Stdout = devNull
	orphan.Stderr = devNull
	orphan.SysProcAttr = detachedSysProcAttr()
	if err := orphan.Start(); err != nil {
		os.Exit(4)
	}
	gate := os.Getenv(providerGateEnv)
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			_ = os.WriteFile(gate+providerExitedMark, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600)
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(7)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestContainmentOrphanHelper is the detached descendant: it publishes its own
// PID and exits on its own stop file, bounded by its own deadline. It never
// needs a signal, so no stale PID can be targeted.
func TestContainmentOrphanHelper(t *testing.T) {
	marker := os.Getenv(orphanMarkerEnv)
	if marker == "" {
		return
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		os.Exit(5)
	}
	defer devNull.Close()
	dropOwnStdio(devNull)
	// Published complete: whoever waits for the file reads it as soon as it exists.
	if err := os.WriteFile(marker+".writing", []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600); err != nil {
		os.Exit(5)
	}
	if err := os.Rename(marker+".writing", marker+".ready"); err != nil {
		os.Exit(5)
	}
	stop := os.Getenv(orphanStopEnv)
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

// dropOwnStdio redirects the helper's own standard streams to the null device,
// so no inherited descriptor of the go test harness can stay open after the
// test binary exits.
func dropOwnStdio(devNull *os.File) {
	_ = unix.Dup2(int(devNull.Fd()), 0)
	_ = unix.Dup2(int(devNull.Fd()), 1)
	_ = unix.Dup2(int(devNull.Fd()), 2)
}

// readOrphanPID returns the PID the detached descendant published while it was
// still alive under the supervisor.
func readOrphanPID(t *testing.T, marker string) int {
	t.Helper()
	raw, err := os.ReadFile(marker + ".ready")
	if err != nil {
		t.Fatalf("read orphan pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		t.Fatalf("orphan published an invalid pid %q", raw)
	}
	return pid
}

// The core regression: a provider that leaves a detached grandchild behind must
// still be proven empty, and the produced token must be accepted by the
// verifier. This is the property that lets an opaque reservation become
// available again without ever trusting the admitting path's claim.
func TestSupervisorProvesEmptySubtree(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "orphan")
	stop := filepath.Join(dir, "orphan.stop")
	gate := filepath.Join(dir, "provider.gate")
	proofPath := filepath.Join(dir, "proof.json")
	startedPath := filepath.Join(dir, "started.json")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sup, err := Start(exe, []string{"-test.run=^TestContainmentProviderHelper$"}, append(os.Environ(),
		providerHelperEnv+"=1",
		providerGateEnv+"="+gate,
		orphanMarkerEnv+"="+marker,
		orphanStopEnv+"="+stop,
	), StartOptions{
		Dir:         dir,
		ProofPath:   proofPath,
		StartedPath: startedPath,
		Nonce:       "nonce-subtree",
		Stdout:      devNullFile(t),
		Stderr:      devNullFile(t),
	})
	if err != nil {
		t.Fatalf("start supervisor: %v", err)
	}
	t.Cleanup(func() {
		// The provider leaves through its own gate and the orphan through its
		// own stop file, so a crashed assertion never leaves a process behind
		// and no PID is signaled.
		_ = os.WriteFile(gate, []byte("go\n"), 0600)
		_ = os.WriteFile(stop, []byte("stop\n"), 0600)
		waitForFile(gate+providerExitedMark, 20*time.Second)
		waitForFile(marker+".stopped", 20*time.Second)
		if sup.cmd.Process != nil {
			_ = sup.cmd.Process.Kill()
		}
	})
	if err := waitForPath(marker+".ready", 20*time.Second); err != nil {
		t.Fatalf("provider never started its detached grandchild: %v", err)
	}
	orphanPID := readOrphanPID(t, marker)
	orphanGeneration, err := processStartGeneration(orphanPID)
	if err != nil {
		t.Fatalf("capture orphan identity while it is still supervised: %v", err)
	}
	// Releasing the provider leaves the detached descendant behind. The
	// supervisor must drain it to ECHILD before it is allowed to write the
	// attestation, after which the verifier accepts the evidence.
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sup.Wait(); err != nil {
		t.Fatalf("supervisor did not prove the subtree empty: %v", err)
	}
	token := sup.Token()
	if token.Kind != Subreaper {
		t.Fatalf("supervisor token kind = %q, want %q", token.Kind, Subreaper)
	}
	if verdict := Verify(&token); !verdict.Empty {
		t.Fatalf("supervisor evidence must be accepted, got %q", verdict.Reason)
	}
	deadline := time.Now().Add(20 * time.Second)
	for !processGone(orphanPID, orphanGeneration) {
		if time.Now().After(deadline) {
			t.Fatalf("drained descendant %d is still observable", orphanPID)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The supervisor must publish its own identity before the provider exists, and
// the token must resolve that identity without trusting anything the admitting
// process wrote.
func TestSupervisorPublishesStartedIdentity(t *testing.T) {
	dir := t.TempDir()
	gate := filepath.Join(dir, "provider.gate")
	proofPath := filepath.Join(dir, "proof.json")
	startedPath := filepath.Join(dir, "started.json")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sup, err := Start(exe, []string{"-test.run=^TestContainmentProviderHelper$"}, append(os.Environ(),
		providerHelperEnv+"=1",
		providerGateEnv+"="+gate,
		orphanMarkerEnv+"="+filepath.Join(dir, "orphan-unused"),
		orphanStopEnv+"="+filepath.Join(dir, "orphan.stop"),
	), StartOptions{
		Dir:         dir,
		ProofPath:   proofPath,
		StartedPath: startedPath,
		Nonce:       "nonce-started",
		Stdout:      devNullFile(t),
		Stderr:      devNullFile(t),
	})
	if err != nil {
		t.Fatalf("start supervisor: %v", err)
	}
	t.Cleanup(func() {
		_ = os.WriteFile(gate, []byte("go\n"), 0600)
		waitForFile(gate+providerExitedMark, 20*time.Second)
		if sup.cmd.Process != nil {
			_ = sup.cmd.Process.Kill()
		}
	})
	if err := waitForPath(startedPath, 20*time.Second); err != nil {
		t.Fatalf("supervisor never published its started identity: %v", err)
	}
	started, err := readStarted(startedPath)
	if err != nil {
		t.Fatalf("read started identity: %v", err)
	}
	if started.Kind != Subreaper || started.Nonce != "nonce-started" {
		t.Fatalf("started identity = %+v, want kind %q nonce %q", started, Subreaper, "nonce-started")
	}
	if started.SupervisorPID != sup.PID() {
		t.Fatalf("started identity names pid %d, want the supervisor pid %d", started.SupervisorPID, sup.PID())
	}
	if started.SupervisorGeneration <= 0 {
		t.Fatal("started identity must carry a start generation")
	}
	if started.StartedAt.IsZero() {
		t.Fatal("started identity must carry a start timestamp")
	}
	// While the supervisor is alive the token must stay blocked: it may still
	// own descendants even without a drain attestation.
	token := sup.Token()
	if verdict := Verify(&token); verdict.Empty {
		t.Fatal("a live supervisor must keep its reservation blocked")
	}
	if verdict := Verify(&token); verdict.Reason == "" {
		t.Fatal("a blocked verdict must explain the refusal")
	}
}

// Regression: no supervisor descendant may keep a descriptor of its caller open
// after the supervisor exits. A leaked descriptor would wedge the admitting
// process's output capture for as long as the orphan runs.
func TestSupervisorReleasesOutputStream(t *testing.T) {
	dir := t.TempDir()
	gate := filepath.Join(dir, "provider.gate")
	proofPath := filepath.Join(dir, "proof.json")
	startedPath := filepath.Join(dir, "started.json")
	marker := filepath.Join(dir, "orphan")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	readEnd, writeEnd, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	sup, err := Start(exe, []string{"-test.run=^TestContainmentProviderHelper$"}, append(os.Environ(),
		providerHelperEnv+"=1",
		providerGateEnv+"="+gate,
		orphanMarkerEnv+"="+marker,
		orphanStopEnv+"="+filepath.Join(dir, "orphan.stop"),
	), StartOptions{
		Dir:         dir,
		ProofPath:   proofPath,
		StartedPath: startedPath,
		Nonce:       "nonce-pipe",
		Stdout:      writeEnd,
		Stderr:      writeEnd,
		Stdin:       nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.WriteFile(gate, []byte("go\n"), 0600)
		_ = os.WriteFile(filepath.Join(dir, "orphan.stop"), []byte("stop\n"), 0600)
		waitForFile(gate+providerExitedMark, 20*time.Second)
		waitForFile(marker+".stopped", 20*time.Second)
		if sup.cmd.Process != nil {
			_ = sup.cmd.Process.Kill()
		}
		_ = writeEnd.Close()
		_ = readEnd.Close()
	})
	if err := waitForPath(marker+".ready", 20*time.Second); err != nil {
		t.Fatalf("provider never started its detached grandchild: %v", err)
	}
	if err := os.WriteFile(gate, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sup.Wait(); err != nil {
		t.Fatalf("supervisor did not prove the subtree empty: %v", err)
	}
	// Drop our own handle: only a leaked descriptor could now keep the pipe
	// open, and the reader must observe EOF without waiting for any process.
	if err := writeEnd.Close(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 16)
		for {
			_, err := readEnd.Read(buf)
			if err == io.EOF {
				done <- nil
				return
			}
			if err != nil {
				done <- err
				return
			}
		}
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("read pipe end: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("a supervisor descendant is still holding the caller's output descriptor")
	}
}

// A missing attestation is not emptiness: a dead supervisor that never proved
// its subtree empty leaves the reservation blocked.
func TestSupervisorWithoutProofStaysBlocked(t *testing.T) {
	pid, generation := reapedChild(t)
	if verdict := Verify(&Token{
		Kind:                 Subreaper,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		ProofPath:            filepath.Join(t.TempDir(), "missing-proof.json"),
		Nonce:                "nonce",
	}); verdict.Empty {
		t.Fatal("a missing attestation must never be treated as an empty subtree")
	}
}

// A supervisor killed before it drained its subtree leaves no attestation, so
// the reservation stays blocked even though the supervisor identity is gone.
func TestSupervisorKilledBeforeDrainStaysBlocked(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "orphan")
	stop := filepath.Join(dir, "orphan.stop")
	gate := filepath.Join(dir, "provider.gate")
	proofPath := filepath.Join(dir, "proof.json")
	startedPath := filepath.Join(dir, "started.json")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sup, err := Start(exe, []string{"-test.run=^TestContainmentProviderHelper$"}, append(os.Environ(),
		providerHelperEnv+"=1",
		providerGateEnv+"="+gate,
		orphanMarkerEnv+"="+marker,
		orphanStopEnv+"="+stop,
	), StartOptions{
		Dir:         dir,
		ProofPath:   proofPath,
		StartedPath: startedPath,
		Nonce:       "nonce-crash",
		Stdout:      devNullFile(t),
		Stderr:      devNullFile(t),
	})
	if err != nil {
		t.Fatalf("start supervisor: %v", err)
	}
	t.Cleanup(func() {
		// Both the provider and its detached descendant end on their own files:
		// the supervisor is gone, so nothing else could drain them.
		_ = os.WriteFile(gate, []byte("go\n"), 0600)
		_ = os.WriteFile(stop, []byte("stop\n"), 0600)
		waitForFile(gate+providerExitedMark, 20*time.Second)
		waitForFile(marker+".stopped", 20*time.Second)
		if sup.cmd.Process != nil {
			_ = sup.cmd.Process.Kill()
		}
	})
	if err := waitForPath(marker+".ready", 20*time.Second); err != nil {
		t.Fatalf("provider never started its detached grandchild: %v", err)
	}
	if err := sup.cmd.Process.Kill(); err != nil {
		t.Fatalf("kill supervisor: %v", err)
	}
	_ = sup.Wait()
	token := sup.Token()
	if _, err := os.Stat(token.ProofPath); err == nil {
		t.Fatal("a killed supervisor must not leave an emptiness attestation")
	}
	if verdict := Verify(&token); verdict.Empty {
		t.Fatal("a supervisor killed before draining its subtree must stay blocked")
	}
}

// devNullFile opens the null device once per call site.
func devNullFile(t *testing.T) *os.File {
	t.Helper()
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = devNull.Close() })
	return devNull
}

func reapedChild(t *testing.T) (int, int64) {
	t.Helper()
	cmd := exec.Command("/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	generation, err := processStartGeneration(pid)
	if err != nil {
		t.Fatalf("capture generation: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("reap child: %v", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !processGone(pid, generation) {
		if time.Now().After(deadline) {
			t.Fatalf("child %d still observable after reaping", pid)
		}
		time.Sleep(2 * time.Millisecond)
	}
	return pid, generation
}

func waitForPath(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return os.ErrDeadlineExceeded
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func waitForFile(path string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(deadline) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Regression: Stop must never signal by bare PID. When the started record no
// longer matches the live process identity (the shape a recycled PID would
// present), Stop must refuse and leave the process untouched.
func TestSupervisorStopRefusesIdentityMismatch(t *testing.T) {
	cmd := exec.Command("/bin/sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	pid := cmd.Process.Pid
	generation, err := processStartGeneration(pid)
	if err != nil {
		t.Fatalf("capture fixture generation: %v", err)
	}
	dir := t.TempDir()
	startedPath := filepath.Join(dir, "started.json")
	if err := writeStarted(startedPath, Started{
		Kind:                 Subreaper,
		Nonce:                "nonce-mismatch",
		SupervisorPID:        pid,
		SupervisorGeneration: generation + 1,
		StartedAt:            time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write started record: %v", err)
	}
	sup := &Supervisor{
		cmd: cmd,
		token: Token{
			Kind:        Subreaper,
			StartedPath: startedPath,
			Nonce:       "nonce-mismatch",
		},
	}
	if err := sup.Stop(); err == nil {
		t.Fatal("Stop must refuse when the started record names another process generation")
	}
	alive, probeErr := processAlive(pid)
	if probeErr != nil || !alive {
		t.Fatal("Stop must not signal a process whose identity does not match the started record")
	}
}

// Regression: Stop after Wait reaped the supervisor must fail closed instead of
// reaching a stale PID.
func TestSupervisorStopAfterReapRefusesStaleIdentity(t *testing.T) {
	cmd := exec.Command("/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	generation, err := processStartGeneration(pid)
	if err != nil {
		t.Fatalf("capture fixture generation: %v", err)
	}
	dir := t.TempDir()
	startedPath := filepath.Join(dir, "started.json")
	if err := writeStarted(startedPath, Started{
		Kind:                 Subreaper,
		Nonce:                "nonce-reaped",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		StartedAt:            time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write started record: %v", err)
	}
	sup := &Supervisor{
		cmd: cmd,
		token: Token{
			Kind:        Subreaper,
			StartedPath: startedPath,
			Nonce:       "nonce-reaped",
		},
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("reap fixture: %v", err)
	}
	if err := sup.Stop(); err == nil {
		t.Fatal("Stop after Wait must fail instead of signaling a possibly recycled PID")
	}
	deadline := time.Now().Add(10 * time.Second)
	for !processGone(pid, generation) {
		if time.Now().After(deadline) {
			t.Fatalf("fixture pid %d is still observable after reaping", pid)
		}
		time.Sleep(2 * time.Millisecond)
	}
}
