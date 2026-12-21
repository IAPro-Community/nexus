package containment

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Kind names the platform primitive that owns a reservation's whole process
// subtree. Each kind must leave durable evidence that can be re-checked after a
// crash. A kind this build cannot re-check is never treated as proof.
type Kind string

const (
	// Subreaper is a supervisor process that made itself a child subreaper
	// before starting the provider. The kernel reparents every orphan to it, so
	// draining waitpid to ECHILD proves the subtree holds no process. It is the
	// only containment this build implements end to end.
	Subreaper Kind = "subreaper"
	// JobObject is the intended Windows primitive (kill-on-close plus kernel
	// accounting). No Windows build implements or tests it yet, so a token of
	// this kind is recorded but never accepted as proof.
	JobObject Kind = "job-object"
)

// StartOptions configures one supervisor run. The three paths are durable
// files: the reservation names them before anything is spawned, so a crash of
// the admitting process never loses the ability to re-check the subtree.
type StartOptions struct {
	// Dir is the working directory of the provider.
	Dir string
	// ProofPath is where the supervisor writes its emptiness attestation.
	ProofPath string
	// StartedPath is where the supervisor publishes its own identity before it
	// starts the provider. Its absence alone is ambiguous; ProveNeverStarted also
	// verifies that no matching helper is alive and relies on the helper's
	// parent-death signal to close the pre-exec crash window.
	StartedPath string
	// Nonce binds the started file and the attestation to one run, so a stale
	// file can never release a live subtree.
	Nonce string
	// Stdin, Stdout and Stderr default to the caller's streams.
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// ProveNeverStarted checks the pre-provider boundary of one run. It returns
// true only when the unique started marker is absent and no live helper with
// the exact token is still executing. Linux also arms a parent-death signal on
// the helper, so an owner crash before the marker cannot leave a helper that
// later launches the provider. Unsupported platforms never return proof.
func ProveNeverStarted(token *Token) Verdict {
	if token == nil {
		return Verdict{Reason: "no containment token recorded"}
	}
	return proveNeverStarted(token)
}

// Token is the durable evidence that a reservation's descendants are
// contained. The admitting path records it before the provider starts, so a
// crash never loses it.
//
// It deliberately carries only identities this build can re-verify. A field
// that no verifier reads would look like evidence while proving nothing, so a
// future primitive must add its verifier together with its fields.
type Token struct {
	Kind Kind `json:"kind"`
	// StartedPath is the file the supervisor publishes before it starts the
	// provider. A token that was recorded before the supervisor identity was
	// known resolves that identity from here.
	StartedPath string `json:"started_path,omitempty"`
	// Subreaper evidence: the supervisor identity plus the attestation it
	// writes once its own subtree drained to ECHILD.
	SupervisorPID        int    `json:"supervisor_pid,omitempty"`
	SupervisorGeneration int64  `json:"supervisor_generation,omitempty"`
	ProofPath            string `json:"proof_path,omitempty"`
	Nonce                string `json:"nonce,omitempty"`
}

// Started is the identity a supervisor publishes atomically before it starts
// the provider. It is the only thing that distinguishes "the supervisor never
// ran" from "the supervisor is still working", so it is written before the
// provider exists.
type Started struct {
	Kind                 Kind      `json:"kind"`
	Nonce                string    `json:"nonce"`
	SupervisorPID        int       `json:"supervisor_pid"`
	SupervisorGeneration int64     `json:"supervisor_generation"`
	StartedAt            time.Time `json:"started_at"`
	// ProviderPID and ProviderGeneration are filled by the supervisor after the
	// provider exists. They are additional traceability, not the release proof:
	// the supervisor's drain attestation is. A record without them still proves
	// nothing until the attestation verifies.
	ProviderPID        int   `json:"provider_pid,omitempty"`
	ProviderGeneration int64 `json:"provider_generation,omitempty"`
}

// Proof is the attestation a subreaper supervisor writes after it drained its
// own subtree. Nonce and the supervisor identity bind it to one reservation, so
// a stale file can never release a live subtree.
type Proof struct {
	Kind                 Kind      `json:"kind"`
	Nonce                string    `json:"nonce"`
	SupervisorPID        int       `json:"supervisor_pid"`
	SupervisorGeneration int64     `json:"supervisor_generation"`
	EmptyAt              time.Time `json:"empty_at"`
}

// Verdict reports whether containment proves that no process of the reserved
// subtree can still be writing. Reason explains every refusal, so a blocked
// profile stays diagnosable instead of looking like a silent failure.
type Verdict struct {
	Empty  bool
	Reason string
}

// Verify re-checks the containment evidence of a reservation against the live
// system. It never trusts the admitting path's claim and fails closed on every
// ambiguity: a missing, unreadable, mismatched or not-yet-validated token is
// not emptiness.
func Verify(token *Token) Verdict {
	if token == nil {
		return Verdict{Reason: "no containment token recorded"}
	}
	switch token.Kind {
	case Subreaper:
		return verifySubreaper(token)
	case JobObject:
		return verifyJobObject()
	default:
		return Verdict{Reason: "containment kind " + string(token.Kind) + " cannot be re-checked by this build"}
	}
}

// verifyJobObject refuses every Job Object token: Windows accounting must be
// implemented and exercised on Windows before it may release a reservation, and
// claiming it here would be a proof this build cannot produce.
func verifyJobObject() Verdict {
	return Verdict{Reason: "a Job Object token is not verifiable by this build; implement and test it on Windows"}
}

// ReadStarted parses a published supervisor identity. Callers use it to observe
// the provider identity the supervisor publishes after the provider exists.
func ReadStarted(path string) (Started, error) {
	return readStarted(path)
}

// readStarted parses a published supervisor identity. Any read or parse failure
// is reported to the caller, which fails closed.
func readStarted(path string) (Started, error) {
	var started Started
	raw, err := os.ReadFile(path)
	if err != nil {
		return started, err
	}
	if err := json.Unmarshal(raw, &started); err != nil {
		return Started{}, err
	}
	if started.Kind == "" {
		return Started{}, errors.New("started record has no containment kind")
	}
	return started, nil
}

// readProof parses a supervisor attestation. Any read or parse failure is an
// unproven subtree, never an empty one.
func readProof(path string) (Proof, error) {
	var proof Proof
	raw, err := os.ReadFile(path)
	if err != nil {
		return proof, err
	}
	if err := json.Unmarshal(raw, &proof); err != nil {
		return proof, err
	}
	if proof.Kind == "" {
		return Proof{}, errors.New("attestation has no containment kind")
	}
	return proof, nil
}

// writeStarted publishes a supervisor identity atomically: a partially written
// or torn file would be worse than no file, because a reader must never treat a
// truncated identity as proof.
func writeStarted(path string, started Started) error {
	return writeAtomicJSON(path, started)
}

// CleanRun removes the durable evidence files of a containment run. It is only
// called after the run's reservation was released with verified proof, so no
// later check can rely on those files anymore.
func CleanRun(startedPath, proofPath string) {
	if startedPath != "" {
		_ = os.Remove(startedPath)
	}
	if proofPath != "" {
		_ = os.Remove(proofPath)
	}
}

// writeProof persists the emptiness attestation of a supervisor.
func writeProof(path string, proof Proof) error {
	return writeAtomicJSON(path, proof)
}

// writeAtomicJSON writes the value through a temporary file in the destination
// directory and renames it, so every reader sees either no file or a complete
// document.
func writeAtomicJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp.*")
	if err != nil {
		return err
	}
	tempPath := tmp.Name()
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("publish %s: %w", filepath.Base(path), err)
	}
	return nil
}
