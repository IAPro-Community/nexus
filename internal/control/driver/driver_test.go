package driver

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/control/terminal"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestDriverRegistryAndCapabilities(t *testing.T) {
	reg := DefaultRegistry()
	ctx := context.Background()

	providers := []string{"codex", "agy", "claude", "opencode", "cursor", "fake"}
	for _, p := range providers {
		d, err := reg.Get(p)
		if err != nil {
			t.Fatalf("driver not found for %s: %v", p, err)
		}
		if d.ProviderID() != p {
			t.Errorf("expected provider ID %s, got %s", p, d.ProviderID())
		}

		effCaps := d.EffectiveCaps(ctx, model.Profile{Name: "default"})
		wantStatus := CapabilitySupported
		if p == "cursor" {
			detection, _ := d.Detect(ctx)
			if !detection.Installed {
				wantStatus = CapabilityUnsupported
			}
		}
		if effCaps.Process.Status != wantStatus || effCaps.Terminal.Status != wantStatus {
			t.Errorf("driver %s expected Process and Terminal to match actual discovery, got %+v", p, effCaps)
		}
		if p == "opencode" && effCaps.Terminal.Mechanism != terminal.BackendMechanismForProvider(p) {
			t.Errorf("OpenCode terminal mechanism = %q, want provider-specific %q", effCaps.Terminal.Mechanism, terminal.BackendMechanismForProvider(p))
		}

		// Truthful test: Codex and OpenCode without server adapters should NOT claim StructuredEvents supported
		if p == "codex" || p == "opencode" {
			if effCaps.StructuredEvents.Status == CapabilitySupported {
				t.Errorf("driver %s must not claim StructuredEvents supported without real adapter", p)
			}
		}

		// Test CanResume with valid and empty session ID
		canResumeEmpty, reason := d.CanResume(ctx, model.Profile{Name: "default"}, "")
		if canResumeEmpty {
			t.Errorf("driver %s should reject empty session ID for resume", p)
		}
		if reason == "" {
			t.Errorf("driver %s should provide reason when resume is rejected", p)
		}

		canResumeValid, _ := d.CanResume(ctx, model.Profile{Name: "default"}, "sess-123")
		if !canResumeValid {
			t.Errorf("driver %s should allow valid session ID", p)
		}

		resumeArgs, err := d.BuildResumeArgs(ctx, model.Profile{Name: "default"}, "sess-123")
		if err != nil || len(resumeArgs) == 0 {
			t.Errorf("driver %s failed to build resume args: %v", p, err)
		}
	}

	// Unknown provider check
	if _, err := reg.Get("non-existent"); err == nil {
		t.Errorf("expected error for non-existent driver")
	}
}

func TestRegisteredDriversBooleanCapabilitiesMatchTestedEvidence(t *testing.T) {
	ctx := context.Background()
	for _, d := range DefaultRegistry().List() {
		t.Run(d.ProviderID(), func(t *testing.T) {
			p := model.Profile{Name: "capability-contract", Provider: d.ProviderID()}
			evidence := d.EffectiveCaps(ctx, p)
			legacy := d.Capabilities(ctx, p)
			if want := evidence.ToBooleanCaps(); !reflect.DeepEqual(legacy, want) {
				t.Fatalf("legacy capability claim diverged from tested evidence: got %+v, want %+v", legacy, want)
			}
		})
	}
}

func TestOpenCodeReadOnlyReviewFollowsOSSandboxAvailability(t *testing.T) {
	// Without an OS sandbox the OpenCode permissions stay advisory: fail closed.
	if sandbox.SandboxAvailable(sandbox.SandboxReadOnly) {
		t.Skip("host has an OS sandbox; the fail-closed branch is covered by the sandbox package tests")
	}
	caps := NewOpenCodeDriver().EffectiveCaps(context.Background(), model.Profile{Name: "default"})
	if caps.ReadOnlyReview.Status != CapabilityUnsupported || caps.ReadOnlyReview.Tested {
		t.Fatalf("OpenCode read-only review without OS sandbox = %s tested=%v, want UNSUPPORTED/untested", caps.ReadOnlyReview.Status, caps.ReadOnlyReview.Tested)
	}
	if NewOpenCodeDriver().Capabilities(context.Background(), model.Profile{Name: "default"}).ReadOnlyReview {
		t.Fatal("boolean compatibility view must not promote unsupported read-only review")
	}
}

func TestOpenCodeReadOnlyReviewPromotedOnlyWithOSSandbox(t *testing.T) {
	caps := NewOpenCodeDriver().EffectiveCaps(context.Background(), model.Profile{Name: "default"})
	if sandbox.SandboxAvailable(sandbox.SandboxReadOnly) {
		if caps.ReadOnlyReview.Status != CapabilitySupported || !caps.ReadOnlyReview.Tested {
			t.Fatalf("OpenCode read-only review with OS sandbox = %s tested=%v, want SUPPORTED/tested", caps.ReadOnlyReview.Status, caps.ReadOnlyReview.Tested)
		}
		if !strings.Contains(caps.ReadOnlyReview.Mechanism, "OS sandbox") {
			t.Fatalf("mechanism must name the OS sandbox boundary, got %q", caps.ReadOnlyReview.Mechanism)
		}
		return
	}
	if caps.ReadOnlyReview.Status == CapabilitySupported {
		t.Fatal("OpenCode read-only review must stay unsupported without an OS sandbox")
	}
}

func TestCodexReadOnlyReviewUsesVerifiedCodexExecIsolation(t *testing.T) {
	caps := NewCodexDriver().EffectiveCaps(context.Background(), model.Profile{Name: "default"})
	if caps.ReadOnlyReview.Status != CapabilitySupported {
		t.Fatalf("Codex read-only review status=%s, want %s", caps.ReadOnlyReview.Status, CapabilitySupported)
	}
	if caps.ReadOnlyReview.Mechanism == "" {
		t.Fatal("Codex read-only review must identify its enforced mechanism")
	}
	if !NewCodexDriver().Capabilities(context.Background(), model.Profile{Name: "default"}).ReadOnlyReview {
		t.Fatal("Codex read-only review capability must project as supported")
	}
}

func TestHeadlessKickoffArgsMatchProviderCLIContracts(t *testing.T) {
	ctx := context.Background()
	profile := model.Profile{Name: "default"}
	cases := []struct {
		name string
		d    ControlDriver
		want []string
	}{
		{name: "claude", d: NewClaudeDriver(), want: []string{"-p", "ship it"}},
		{name: "agy", d: NewAGYDriver(), want: []string{"-p", "ship it"}},
		{name: "opencode", d: NewOpenCodeDriver(), want: []string{"run", "ship it"}},
		{name: "cursor", d: NewCursorDriver(), want: []string{"-p", "ship it", "--output-format", "text"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.d.BuildKickoffArgs(ctx, profile, "ship it")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("kickoff args mismatch: got %#v want %#v", got, tc.want)
			}
		})
	}
}

func TestReadOnlyReviewBooleanEvidenceProjection(t *testing.T) {
	cases := []struct {
		name     string
		evidence CapabilityEvidence
		want     bool
	}{
		{name: "supported and tested", evidence: CapabilityEvidence{Status: CapabilitySupported, Tested: true}, want: true},
		{name: "supported but untested", evidence: CapabilityEvidence{Status: CapabilitySupported}, want: false},
		{name: "partial", evidence: CapabilityEvidence{Status: CapabilityPartial, Tested: true}, want: false},
		{name: "unsupported", evidence: CapabilityEvidence{Status: CapabilityUnsupported, Tested: true}, want: false},
		{name: "unknown", evidence: CapabilityEvidence{Status: CapabilityUnknown, Tested: true}, want: false},
		{name: "not tested", evidence: CapabilityEvidence{Status: CapabilityNotTested}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caps := EffectiveCapabilities{
				ReadOnlyReview: tc.evidence,
			}
			if got := caps.ToBooleanCaps().ReadOnlyReview; got != tc.want {
				t.Fatalf("read_only_review = %t for %+v; want %t", got, tc.evidence, tc.want)
			}
		})
	}
}
