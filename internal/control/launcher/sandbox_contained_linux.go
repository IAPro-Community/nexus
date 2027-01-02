//go:build linux

package launcher

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// recordContainedProcess is the persistence hook for the provider identity the
// supervisor publishes. Production calls Admission.RecordExecutionProcess;
// tests replace it to exercise a failed record without touching real state.
var recordContainedProcess = func(admission *profilepolicy.Admission, pid int) error {
	return admission.RecordExecutionProcess(pid)
}

// stopContainedSupervisor is the graceful-stop seam. A test can return an
// error or skip the signal to exercise the forced-kill branch deterministically.
var stopContainedSupervisor = func(sup *containment.Supervisor) error {
	return sup.Stop()
}

// waitForProviderIdentity returns the provider PID the supervisor published in
// its started record, or zero when the record never carried it in time.
func waitForProviderIdentity(startedPath, nonce string, timeout time.Duration) int {
	deadline := time.Now().Add(timeout)
	for {
		if started, err := containment.ReadStarted(startedPath); err == nil && started.Nonce == nonce && started.ProviderPID > 0 {
			return started.ProviderPID
		}
		if time.Now().After(deadline) {
			return 0
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// awaitProviderIdentity is the live wait for that identity; tests delay it.
var awaitProviderIdentity = waitForProviderIdentity

// runContainedCapture runs one provider command under a subreaper supervisor
// whose emptiness attestation is the only proof that releases the reservation.
//
// The reservation is admitted before anything is spawned and already carries
// the started and proof paths, so a crash of this process leaves a re-checkable
// record instead of an opaque reservation with no evidence. The supervisor
// publishes its identity before the provider exists, and it writes the
// emptiness attestation only after draining its subtree to ECHILD. When the
// supervisor does not attest (crash, timeout, failed drain) the reservation
// stays blocked.
//
// Provider output goes to a temporary file rather than a pipe: a descendant
// that outlives the supervisor would otherwise keep a pipe write end open and
// block the capture forever. The file is read after the supervisor exits.
func runContainedCapture(ctx context.Context, binary string, args, env []string, cwd string, profile model.Profile) (string, error) {
	token, err := profilepolicy.PrepareContainmentRun()
	if err != nil {
		return "", fmt.Errorf("prepare containment run: %w", err)
	}
	// Each invocation owns a separate reservation and containment token. Same-
	// generation provider executions may overlap; the account-generation check
	// still rejects work after a profile identity change.
	admission, err := profilepolicy.AdmitExecutionWithOptions(profile.Provider, profile.Name, profilepolicy.AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		return "", err
	}
	outFile, err := os.CreateTemp("", "nexus-contained-out-*")
	if err != nil {
		_ = admission.AbortContainmentBeforeStart()
		_ = admission.Release()
		return "", fmt.Errorf("create contained output file: %w", err)
	}
	outPath := outFile.Name()
	defer func() { _ = os.Remove(outPath) }()
	sup, startErr := containment.Start(binary, args, env, containment.StartOptions{
		Dir:         cwd,
		ProofPath:   token.ProofPath,
		StartedPath: token.StartedPath,
		Nonce:       token.Nonce,
		Stdout:      outFile,
		Stderr:      outFile,
	})
	// The parent's handle is closed immediately: the child inherited its own
	// descriptor through exec, and holding the parent copy would let a leaked
	// descendant keep the file alive after this function returns.
	_ = outFile.Close()
	if startErr != nil {
		// exec.Cmd.Start guarantees no child was created on this error path.
		// Abort the durable opaque phase only after the exact token also proves
		// that no matching helper or started marker exists.
		_ = admission.AbortContainmentBeforeStart()
		_ = admission.Release()
		return "", fmt.Errorf("start containment supervisor: %w", startErr)
	}
	waitDone := make(chan error, 1)
	go func() { waitDone <- sup.Wait() }()
	defer watchOutput(ctx, outPath)()
	// Record the provider identity the supervisor publishes after it starts.
	// This is traceability evidence only: the reservation still releases only
	// when the drained attestation verifies. The wait never blocks past the
	// supervisor's own end or the caller's context.
	identityDone := make(chan int, 1)
	// This goroutine can outlive the run, so read the replaceable hook here.
	awaitIdentity := awaitProviderIdentity
	go func() {
		identityDone <- awaitIdentity(token.StartedPath, token.Nonce, 5*time.Second)
	}()
	var waitErr error
	var recordErr error
	var identitySeen bool
	var timedOut bool
	waitForSupervisor := func() {
		select {
		case waitErr = <-waitDone:
		case <-ctx.Done():
			timedOut = true
			// Ask the supervisor to drain and attest; never kill it here, since
			// a killed supervisor loses its proof and orphans descendants.
			// The request is refused until the supervisor publishes its
			// identity, so repeat it: dropping it would leave the agent working.
			grace := time.After(stopGracePeriod)
			retry := time.NewTicker(stopRetryInterval)
			defer retry.Stop()
			delivered := stopContainedSupervisor(sup) == nil
			for {
				select {
				case waitErr = <-waitDone:
					return
				case <-retry.C:
					if !delivered {
						delivered = stopContainedSupervisor(sup) == nil
					}
				case <-grace:
					// Grace expired: force-kill so the caller is not stuck. A killed
					// supervisor writes no attestation, so the reservation stays
					// blocked (fail-closed).
					_ = sup.Kill()
					waitErr = <-waitDone
					return
				}
			}
		}
	}
	select {
	case providerPID := <-identityDone:
		if providerPID > 0 {
			identitySeen = true
			if err := recordContainedProcess(admission, providerPID); err != nil {
				// A failed identity record must not kill the supervisor: keep
				// waiting for it to drain and attest, then surface the record
				// failure. Release below still requires the verified proof.
				recordErr = fmt.Errorf("record contained provider process: %w", err)
			}
		}
		waitForSupervisor()
	case waitErr = <-waitDone:
	case <-ctx.Done():
		waitForSupervisor()
	}
	// A completed supervisor racing with cancellation is still a timeout: the
	// caller's protocol did not complete, so the reservation must not be freed
	// on that race.
	if ctx.Err() != nil {
		timedOut = true
	}
	// A fast provider can finish before the live wait sees its identity. The
	// supervisor published it before exiting, so read the record once more
	// instead of dropping the identity and any failure to persist it.
	if !identitySeen && !timedOut {
		if providerPID := waitForProviderIdentity(token.StartedPath, token.Nonce, 0); providerPID > 0 {
			if err := recordContainedProcess(admission, providerPID); err != nil {
				recordErr = fmt.Errorf("record contained provider process: %w", err)
			}
		}
	}
	output, readErr := os.ReadFile(outPath)
	// The attestation decides, not the timeout: Release re-verifies the token
	// against the live system and frees the reservation only when it proves the
	// subtree empty. A timed-out run without proof stays blocked for explicit
	// operator recovery.
	releaseErr := admission.Release()
	if timedOut {
		pending, pendingErr := admission.Pending()
		blocked := pendingErr != nil || pending
		if releaseErr != nil || blocked {
			reason := releaseErr
			if reason == nil {
				reason = pendingErr
			}
			// A timed-out run keeps its reservation until the supervisor's
			// attestation proves the subtree empty. The operator first lists
			// and verifies the live verdict: while an active runtime owns the
			// profile, --clear is refused even with a proof, so suggesting
			// --clear unconditionally would send the operator to a command
			// that cannot succeed.
			if readErr != nil {
				return string(output), fmt.Errorf("contained provider timed out: %w; read output: %v; reservation stays blocked (%v); inspect with `control admission --list --verify` for %s; clear with `control admission --clear %s --confirm` only when the verdict proves the subtree empty", ctx.Err(), readErr, reason, admission.ID(), admission.ID())
			}
			return string(output), fmt.Errorf("contained provider timed out: %w; reservation stays blocked (%v); inspect with `control admission --list --verify` for %s; clear with `control admission --clear %s --confirm` only when the verdict proves the subtree empty", ctx.Err(), reason, admission.ID(), admission.ID())
		}
		if readErr != nil {
			return string(output), fmt.Errorf("contained provider timed out: %w; read output: %v", ctx.Err(), readErr)
		}
		return string(output), fmt.Errorf("contained provider timed out: %w", ctx.Err())
	}
	if readErr != nil {
		return string(output), fmt.Errorf("read contained output: %w", readErr)
	}
	if recordErr != nil {
		return string(output), recordErr
	}
	if releaseErr != nil {
		return string(output), fmt.Errorf("finish contained admission: %w", releaseErr)
	}
	if waitErr != nil {
		return string(output), fmt.Errorf("contained provider run: %w", waitErr)
	}
	return string(output), nil
}

// stopGracePeriod bounds how long a canceled run waits for the supervisor to
// drain and attest before forcing a kill. A forced kill loses proof, so the
// reservation stays blocked.
var stopGracePeriod = 35 * time.Second

// stopRetryInterval spaces the requests to stop a supervisor that is starting.
const stopRetryInterval = 20 * time.Millisecond
