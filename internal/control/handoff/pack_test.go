package handoff

import (
	"strings"
	"testing"
	"time"
)

func validPack() HandoffPack {
	return HandoffPack{
		SchemaVersion:  HandoffPackSchemaVersion,
		PackID:         "pack-1",
		SourceProvider: "codex",
		Objective:      "Terminar a migração do ledger de auditoria",
		Decisions:      []string{"não reescrever entradas de auditoria"},
		Must:           []string{"rodar go test ./internal/nexus/store"},
		MustNot:        []string{"fazer push"},
		Files:          []string{"internal/nexus/store/audit_log.go"},
		Tests:          []string{"go test ./internal/nexus/store"},
		Pending:        []string{"ligar budget por pessoa"},
		Done:           []string{"migração 0054 criada"},
		TermCriteria:   "suite do store passa e audit verify confirma a cadeia",
		VerifiedTests:  true,
		HandoffBudget:  8000,
		CreatedAt:      time.Now().UTC(),
	}
}

func TestHandoffPackRoundTripPreservesFields(t *testing.T) {
	pack := validPack()
	decoded, err := pack.RoundTrip()
	if err != nil {
		t.Fatalf("round trip: %v", err)
	}
	if decoded.Objective != pack.Objective || len(decoded.MustNot) != 1 || decoded.MustNot[0] != "fazer push" {
		t.Fatalf("decoded pack lost fields: %+v", decoded)
	}
	if decoded.HandoffBudget != pack.HandoffBudget || !decoded.VerifiedTests {
		t.Fatalf("decoded pack lost budget or verification: %+v", decoded)
	}
	hashA, err := pack.ComputeHash()
	if err != nil {
		t.Fatal(err)
	}
	hashB, err := decoded.ComputeHash()
	if err != nil {
		t.Fatal(err)
	}
	if hashA != hashB {
		t.Fatalf("hash is not stable across a round trip: %s vs %s", hashA, hashB)
	}
}

func TestHandoffPackRejectsUnsafeOrContradictoryContent(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*HandoffPack)
		want   string
	}{
		{name: "missing objective", mutate: func(p *HandoffPack) { p.Objective = "  " }, want: "objective is required"},
		{name: "missing id", mutate: func(p *HandoffPack) { p.PackID = "" }, want: "pack id is required"},
		{name: "unknown schema", mutate: func(p *HandoffPack) { p.SchemaVersion = 99 }, want: "unsupported handoff pack schema"},
		{name: "empty entry", mutate: func(p *HandoffPack) { p.Pending = []string{" "} }, want: "empty entry"},
		{name: "self contradiction", mutate: func(p *HandoffPack) {
			p.Must = []string{"fazer push"}
			p.MustNot = []string{"fazer push"}
		}, want: "contradicts itself"},
		{name: "budget out of range", mutate: func(p *HandoffPack) { p.HandoffBudget = -1 }, want: "out of range"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pack := validPack()
			test.mutate(&pack)
			err := pack.Validate()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Validate() = %v, want %q", err, test.want)
			}
			if _, err := pack.RoundTrip(); err == nil {
				t.Fatal("RoundTrip must refuse an invalid pack")
			}
		})
	}
}

// A pack whose tests never ran must say so. Turning absence of evidence into a
// green result would let a successor believe work was verified when it was not.
func TestHandoffPackNeverClaimsUnverifiedTestsPassed(t *testing.T) {
	unverified := validPack()
	unverified.VerifiedTests = false
	summary := unverified.TestSummary()
	if len(summary) != 1 || !strings.Contains(summary[0], "NOT VERIFIED") {
		t.Fatalf("unverified tests must be labeled, got %v", summary)
	}
	rendered := unverified.RenderShort()
	if !strings.Contains(rendered, "NOT VERIFIED") {
		t.Fatalf("rendered pack hides unverified state:\n%s", rendered)
	}

	noGate := validPack()
	noGate.Tests = nil
	if summary := noGate.TestSummary(); len(summary) != 1 || !strings.Contains(summary[0], "no executable gate") {
		t.Fatalf("missing gate must be explicit, got %v", summary)
	}

	verified := validPack()
	if summary := verified.TestSummary(); len(summary) != 1 || summary[0] != "go test ./internal/nexus/store" {
		t.Fatalf("verified tests must render verbatim, got %v", summary)
	}
}

// The short render is the contract for size: it must stay far below the
// transcript it replaces, and must carry the constraints.
func TestHandoffPackRenderShortIsBoundedAndCarriesConstraints(t *testing.T) {
	pack := validPack()
	rendered := pack.RenderShort()
	for _, want := range []string{"Objective:", "Must not:", "fazer push", "Done when:"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("render missing %q:\n%s", want, rendered)
		}
	}
	if len(rendered) > 4096 {
		t.Fatalf("short render grew to %d bytes; it is meant to be much smaller than a transcript", len(rendered))
	}
}
