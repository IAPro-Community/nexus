//go:build linux

package containment

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A nil token carries no evidence, so the verifier must refuse it with a
// diagnosable reason instead of reading it as an empty subtree.
func TestVerifyRejectsMissingToken(t *testing.T) {
	verdict := Verify(nil)
	if verdict.Empty {
		t.Fatal("a nil containment token proves nothing")
	}
	if verdict.Reason == "" {
		t.Fatal("a refused verdict must explain why emptiness is unproven")
	}
}

// This build can only re-check kinds it implements; anything else, including a
// kind written by a newer Nexus, must stay blocked.
func TestVerifyRejectsUnknownKind(t *testing.T) {
	verdict := Verify(&Token{Kind: Kind("thread-count")})
	if verdict.Empty {
		t.Fatal("an unverifiable containment kind must stay blocked")
	}
	if verdict.Reason == "" {
		t.Fatal("an unverifiable kind must explain the refusal")
	}
}

// Verification must be pure: a caller that re-reads durable state later has to
// see the same evidence.
func TestVerifyDoesNotMutateToken(t *testing.T) {
	pid, generation := reapedChild(t)
	token := &Token{
		Kind:                 Subreaper,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		ProofPath:            filepath.Join(t.TempDir(), "missing.json"),
		Nonce:                "nonce",
	}
	before := *token
	_ = Verify(token)
	if *token != before {
		t.Fatal("verification must not mutate the durable containment token")
	}
}

// A subreaper token that is still alive may still hold reparented descendants,
// even when an attestation exists from an earlier drain.
func TestVerifyRejectsLiveSubreaper(t *testing.T) {
	dir := t.TempDir()
	proofPath := filepath.Join(dir, "proof.json")
	generation, err := processStartGeneration(os.Getpid())
	if err != nil {
		t.Fatalf("capture own identity: %v", err)
	}
	if err := writeProof(proofPath, Proof{
		Kind:                 Subreaper,
		Nonce:                "nonce",
		SupervisorPID:        os.Getpid(),
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write attestation: %v", err)
	}
	verdict := Verify(&Token{
		Kind:                 Subreaper,
		SupervisorPID:        os.Getpid(),
		SupervisorGeneration: generation,
		ProofPath:            proofPath,
		Nonce:                "nonce",
	})
	if verdict.Empty {
		t.Fatal("a live subreaper supervisor must keep the reservation blocked")
	}
}

// An attestation for another run, or for another supervisor identity, cannot
// speak for this reservation.
func TestVerifyRejectsForeignAttestation(t *testing.T) {
	dir := t.TempDir()
	proofPath := filepath.Join(dir, "proof.json")
	pid, generation := reapedChild(t)
	otherPID, otherGeneration := reapedChild(t)
	if err := writeProof(proofPath, Proof{
		Kind:                 Subreaper,
		Nonce:                "proof-nonce",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write attestation: %v", err)
	}
	cases := map[string]*Token{
		"nonce mismatch": {
			Kind:                 Subreaper,
			SupervisorPID:        pid,
			SupervisorGeneration: generation,
			ProofPath:            proofPath,
			Nonce:                "expected-nonce",
		},
		"supervisor identity mismatch": {
			Kind:                 Subreaper,
			SupervisorPID:        otherPID,
			SupervisorGeneration: otherGeneration,
			ProofPath:            proofPath,
			Nonce:                "proof-nonce",
		},
		"missing generation": {
			Kind:          Subreaper,
			SupervisorPID: pid,
			ProofPath:     proofPath,
			Nonce:         "proof-nonce",
		},
		"missing nonce": {
			Kind:                 Subreaper,
			SupervisorPID:        pid,
			SupervisorGeneration: generation,
			ProofPath:            proofPath,
		},
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			if verdict := Verify(token); verdict.Empty {
				t.Fatal("attestation that does not bind to this reservation must stay blocked")
			}
		})
	}
}

// A matching attestation for a supervisor that is provably gone is real proof;
// without this the verifier would be a permanent block in disguise.
func TestVerifyAcceptsMatchingProof(t *testing.T) {
	proofPath := filepath.Join(t.TempDir(), "proof.json")
	pid, generation := reapedChild(t)
	if err := writeProof(proofPath, Proof{
		Kind:                 Subreaper,
		Nonce:                "nonce-accepted",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	}); err != nil {
		t.Fatalf("write attestation: %v", err)
	}
	verdict := Verify(&Token{
		Kind:                 Subreaper,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		ProofPath:            proofPath,
		Nonce:                "nonce-accepted",
	})
	if !verdict.Empty {
		t.Fatalf("a reaped supervisor with a matching attestation is proof, got %q", verdict.Reason)
	}
}

// An unreadable or truncated attestation is unproven, never empty.
func TestVerifyRejectsMalformedProof(t *testing.T) {
	proofPath := filepath.Join(t.TempDir(), "proof.json")
	if err := os.WriteFile(proofPath, []byte("{not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	pid, generation := reapedChild(t)
	if verdict := Verify(&Token{
		Kind:                 Subreaper,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		ProofPath:            proofPath,
		Nonce:                "any",
	}); verdict.Empty {
		t.Fatal("an unreadable attestation must stay blocked")
	}
}

// A Job Object token carries Windows accounting this build cannot read, so it is
// not proof on Linux.
func TestVerifyRejectsJobObjectOnLinux(t *testing.T) {
	if verdict := Verify(&Token{Kind: JobObject}); verdict.Empty {
		t.Fatal("a Job Object token is not verifiable on Linux")
	}
}
