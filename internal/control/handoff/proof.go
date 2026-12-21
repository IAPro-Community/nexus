package handoff

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// Continuity proof levels. A handoff may only claim the strongest level its
// recorded evidence supports; the levels are ordered and the zero value is
// "nothing proven", never "verified by default".
//
//	L0 — a process is alive in the expected workspace and reports RUNNING.
//	L1 — the resume command references the expected provider session id.
//	L2 — the provider acknowledged that session id and its history is loaded
//	     (turn count plus prefix hash, append-only).
//	L3 — a non-destructive semantic canary matched the handoff pack
//	     (objective, restriction, file).
//	L4 — a real turn completed on the new account and usage reconciled.
//
// Local evidence in this repository reaches L1. L2–L4 need a provider
// acknowledgement channel; until one exists they stay unclaimed on purpose.
type ProofLevel int

const (
	ProofNone ProofLevel = iota
	ProofL0
	ProofL1
	ProofL2
	ProofL3
	ProofL4
)

func (p ProofLevel) String() string {
	switch p {
	case ProofL0:
		return "L0"
	case ProofL1:
		return "L1"
	case ProofL2:
		return "L2"
	case ProofL3:
		return "L3"
	case ProofL4:
		return "L4"
	default:
		return "NONE"
	}
}

// ParseProofLevel accepts the persisted level names. Unknown input is refused
// rather than coerced, so a corrupted record cannot silently read as verified.
func ParseProofLevel(raw string) (ProofLevel, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "NONE", "":
		return ProofNone, nil
	case "L0":
		return ProofL0, nil
	case "L1":
		return ProofL1, nil
	case "L2":
		return ProofL2, nil
	case "L3":
		return ProofL3, nil
	case "L4":
		return ProofL4, nil
	default:
		return ProofNone, fmt.Errorf("unknown continuity proof level %q", raw)
	}
}

// BindingConfidence distinguishes what the provider itself told us from what a
// filesystem scan guessed.
type BindingConfidence string

const (
	BindingConfirmed BindingConfidence = "confirmed"
	BindingInferred  BindingConfidence = "inferred"
)

// SessionBinding is the record of how a runtime's provider session id was
// learned. Discovery sources that scan a provider's files are inferred; only a
// protocol acknowledgement is confirmed.
type SessionBinding struct {
	Provider          string            `json:"provider"`
	ProviderSessionID string            `json:"provider_session_id,omitempty"`
	DiscoveredVia     string            `json:"discovered_via,omitempty"`
	Confidence        BindingConfidence `json:"confidence"`
	Workspace         string            `json:"workspace,omitempty"`
	TurnCount         int               `json:"turn_count,omitempty"`
	PrefixHash        string            `json:"prefix_hash,omitempty"`
}

// AllowsAutomaticSwitch reports whether this binding may drive an unattended
// account change. An inferred binding never does: the session id came from a
// scan, so the operator has not proved which conversation is being resumed.
func (b SessionBinding) AllowsAutomaticSwitch() bool {
	return b.Confidence == BindingConfirmed && strings.TrimSpace(b.ProviderSessionID) != ""
}

// ContinuityProof is the evidence a resume actually produced.
type ContinuityProof struct {
	Level      ProofLevel     `json:"level"`
	Binding    SessionBinding `json:"binding"`
	Reasons    []string       `json:"reasons,omitempty"`
	Checkpoint string         `json:"checkpoint_id,omitempty"`
}

// AllowsAutomaticSwitch requires proof >= L2 and a confirmed binding. L1 is
// enough for a manual handoff, where the operator watches the resumed session.
func (p ContinuityProof) AllowsAutomaticSwitch() bool {
	return p.Level >= ProofL2 && p.Binding.AllowsAutomaticSwitch()
}

// AssessResumeProof derives the continuity level from evidence that was
// actually observed. It never upgrades beyond what the caller supplies:
// provider acknowledgement and history checks arrive as explicit arguments.
func AssessResumeProof(sess *registry.RuntimeSession, resumeArgs []string, expectedSessionID string, evidence ResumeEvidence) ContinuityProof {
	proof := ContinuityProof{Binding: SessionBinding{
		Provider:          evidence.Provider,
		ProviderSessionID: strings.TrimSpace(expectedSessionID),
		DiscoveredVia:     evidence.DiscoveredVia,
		Confidence:        BindingConfidence(evidence.BindingConfidence),
		Workspace:         evidence.Workspace,
		TurnCount:         evidence.TurnCount,
		PrefixHash:        evidence.PrefixHash,
	}}

	if !resumeProcessRunning(sess) {
		proof.Reasons = append(proof.Reasons, "target process is not alive and running")
		return proof
	}
	proof.Level = ProofL0

	if strings.TrimSpace(expectedSessionID) == "" {
		proof.Reasons = append(proof.Reasons, "expected provider session id is empty")
		return proof
	}
	if !resumeArgsReferenceSession(resumeArgs, expectedSessionID) {
		proof.Reasons = append(proof.Reasons, "resume arguments do not reference the expected session id")
		return proof
	}
	proof.Level = ProofL1

	if !evidence.ProviderAcknowledged {
		proof.Reasons = append(proof.Reasons, "provider did not acknowledge the resumed session id")
		return proof
	}
	// L2 requires positive history evidence, not just a boolean: a provider that
	// acknowledged the id but reports no turns or no prefix cannot prove the
	// conversation was actually loaded.
	if !evidence.HistoryVerified || evidence.TurnCount <= 0 || strings.TrimSpace(evidence.PrefixHash) == "" {
		proof.Reasons = append(proof.Reasons, "provider history was not verified (turn count and prefix hash are required)")
		return proof
	}
	// The prefix hash is a SHA-256 digest of the transcript prefix: 64 hex
	// characters. Anything else cannot be compared between accounts.
	if !validPrefixHash(evidence.PrefixHash) {
		proof.Reasons = append(proof.Reasons, "provider history prefix hash is malformed")
		return proof
	}
	proof.Level = ProofL2

	if !evidence.CanaryMatched {
		proof.Reasons = append(proof.Reasons, "semantic canary did not match the handoff pack")
		return proof
	}
	proof.Level = ProofL3

	if !evidence.TurnCompleted {
		proof.Reasons = append(proof.Reasons, "no real turn completed on the new account")
		return proof
	}
	proof.Level = ProofL4
	return proof
}

// ResumeEvidence is the raw evidence a caller collected about the resume. The
// zero value proves nothing.
type ResumeEvidence struct {
	Provider             string
	DiscoveredVia        string
	BindingConfidence    string
	Workspace            string
	ProviderAcknowledged bool
	HistoryVerified      bool
	TurnCount            int
	PrefixHash           string
	CanaryMatched        bool
	TurnCompleted        bool
}

func resumeProcessRunning(sess *registry.RuntimeSession) bool {
	if sess == nil || sess.RuntimeID == "" || sess.PID <= 0 {
		return false
	}
	if !registry.IsProcessAlive(sess.PID) {
		return false
	}
	return sess.State == registry.StateRunning
}

// validPrefixHash reports whether raw is a SHA-256 digest in hex. The prefix
// hash is computed from transcript bytes, never taken from a provider string,
// so a non-digest value means the observation is broken.
func validPrefixHash(raw string) bool {
	raw = strings.TrimSpace(raw)
	if len(raw) != 64 {
		return false
	}
	_, err := hex.DecodeString(raw)
	return err == nil
}

// TranscriptPrefixHash hashes the beginning of a transcript so two accounts can
// prove they resumed the same conversation without storing its content. Callers
// pass the digest as ResumeEvidence.PrefixHash; the pack never carries raw
// transcript bytes.
func TranscriptPrefixHash(prefix []byte) string {
	sum := sha256.Sum256(prefix)
	return hex.EncodeToString(sum[:])
}
