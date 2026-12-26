package handoff

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// HandoffPackSchemaVersion is bumping-only. A reader that sees a newer schema
// refuses to interpret the pack instead of guessing which fields moved.
const HandoffPackSchemaVersion = 1

// HandoffPack is the typed state a successor needs to continue work without
// re-reading the transcript. It is data, not instructions: values come from
// the workspace and the operator's declaration, carry provenance, and are
// rendered into short text explicitly. A prompt-injected instruction inside
// a transcript never lands here by accident: every field is copied from a
// typed source, and the pack is bounded.
//
// A negative rule ("do not push") is a restriction on the successor, not a
// command executed on the pack's behalf. The pack is advisory for a human
// reviewing the handoff and an input to the successor's own planning.
type HandoffPack struct {
	SchemaVersion int    `json:"schema_version"`
	PackID        string `json:"pack_id"`
	// Provenance: where each part came from, so a reader can judge trust.
	SourceProvider  string `json:"source_provider,omitempty"`
	SourceRuntimeID string `json:"source_runtime_id,omitempty"`
	SourceSessionID string `json:"source_session_id,omitempty"`
	// Objective is the stated goal of the work being continued.
	Objective string `json:"objective,omitempty"`
	// Decisions are choices already made and not to be re-litigated.
	Decisions []string `json:"decisions,omitempty"`
	// Must and MustNot are explicit constraints on the successor.
	Must    []string `json:"must,omitempty"`
	MustNot []string `json:"must_not,omitempty"`
	// Files are paths touched, relative to the workspace when possible.
	Files []string `json:"files,omitempty"`
	// Tests are executable gates declared by the workspace, or noted as
	// unverified; an unverified handoff is labeled, never assumed green.
	Tests []string `json:"tests,omitempty"`
	// Pending are open items not yet done.
	Pending []string `json:"pending,omitempty"`
	// Done are steps already completed, so they are not redone.
	Done []string `json:"done,omitempty"`
	// TermCriteria is what "done" means for this task.
	TermCriteria string `json:"term_criteria,omitempty"`
	// VerifiedTests is false when the pack carries no evidence gates ran.
	VerifiedTests bool `json:"verified_tests"`
	// HandoffBudget is a soft token budget for the successor's context.
	HandoffBudget int       `json:"handoff_budget,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	Hash          string    `json:"hash,omitempty"`
}

// Validate refuses a pack that could not be rendered safely or that claims
// something it does not carry.
func (p HandoffPack) Validate() error {
	if p.SchemaVersion != HandoffPackSchemaVersion {
		return fmt.Errorf("unsupported handoff pack schema version %d", p.SchemaVersion)
	}
	if strings.TrimSpace(p.PackID) == "" {
		return fmt.Errorf("handoff pack id is required")
	}
	if strings.TrimSpace(p.Objective) == "" {
		return fmt.Errorf("handoff pack objective is required")
	}
	for _, field := range []struct {
		name   string
		values []string
	}{
		{"decisions", p.Decisions},
		{"must", p.Must},
		{"must_not", p.MustNot},
		{"files", p.Files},
		{"tests", p.Tests},
		{"pending", p.Pending},
		{"done", p.Done},
	} {
		for _, value := range field.values {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("handoff pack %s contains an empty entry", field.name)
			}
		}
	}
	if len(p.Must) > 0 && len(p.MustNot) > 0 {
		for _, must := range p.Must {
			for _, mustNot := range p.MustNot {
				if strings.EqualFold(strings.TrimSpace(must), strings.TrimSpace(mustNot)) {
					return fmt.Errorf("handoff pack contradicts itself: %q is both required and forbidden", must)
				}
			}
		}
	}
	if p.HandoffBudget < 0 || p.HandoffBudget > 128000 {
		return fmt.Errorf("handoff pack budget %d is out of range", p.HandoffBudget)
	}
	return nil
}

// RoundTrip serializes and parses a pack through JSON, the storage boundary.
// Validate runs on the decoded value so a hand-edited record cannot skip it.
func (p HandoffPack) RoundTrip() (HandoffPack, error) {
	if err := p.Validate(); err != nil {
		return HandoffPack{}, err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return HandoffPack{}, err
	}
	var decoded HandoffPack
	if err := json.Unmarshal(data, &decoded); err != nil {
		return HandoffPack{}, err
	}
	if err := decoded.Validate(); err != nil {
		return HandoffPack{}, err
	}
	return decoded, nil
}

// ComputeHash binds the pack contents so a persisted record can be checked for
// tampering without trusting the storage layer.
func (p HandoffPack) ComputeHash() (string, error) {
	p.Hash = ""
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// RenderShort produces the bounded text a successor reads first. It is much
// smaller than the transcript, and it labels unverified tests instead of
// implying they passed.
func (p HandoffPack) RenderShort() string {
	var b strings.Builder
	b.WriteString("Handoff pack\n")
	fmt.Fprintf(&b, "Objective: %s\n", p.Objective)
	if len(p.Decisions) > 0 {
		b.WriteString("Decisions:\n")
		for _, d := range p.Decisions {
			fmt.Fprintf(&b, "  - %s\n", d)
		}
	}
	if len(p.Must) > 0 {
		b.WriteString("Must:\n")
		for _, m := range p.Must {
			fmt.Fprintf(&b, "  - %s\n", m)
		}
	}
	if len(p.MustNot) > 0 {
		b.WriteString("Must not:\n")
		for _, m := range p.MustNot {
			fmt.Fprintf(&b, "  - %s\n", m)
		}
	}
	if len(p.Pending) > 0 {
		b.WriteString("Pending:\n")
		for _, item := range p.Pending {
			fmt.Fprintf(&b, "  - %s\n", item)
		}
	}
	if len(p.TestSummary()) > 0 {
		b.WriteString("Tests:\n")
		for _, item := range p.TestSummary() {
			fmt.Fprintf(&b, "  - %s\n", item)
		}
	}
	if p.TermCriteria != "" {
		fmt.Fprintf(&b, "Done when: %s\n", p.TermCriteria)
	}
	return b.String()
}

// TestSummary states whether tests verified the work, without ever turning an
// absence of evidence into a pass.
func (p HandoffPack) TestSummary() []string {
	if !p.VerifiedTests || len(p.Tests) == 0 {
		if len(p.Tests) == 0 {
			return []string{"no executable gate attached — handoff not verified"}
		}
		return []string{"NOT VERIFIED: tests declared but no evidence they ran"}
	}
	return append([]string(nil), p.Tests...)
}
