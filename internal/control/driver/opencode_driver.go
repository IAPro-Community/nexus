package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/control/terminal"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

type OpenCodeDriver struct{}

func NewOpenCodeDriver() *OpenCodeDriver { return &OpenCodeDriver{} }

func (d *OpenCodeDriver) ProviderID() string { return "opencode" }

func (d *OpenCodeDriver) Detect(ctx context.Context) (model.DetectionResult, error) {
	return detectProviderCLI(ctx, "opencode", "opencode binary not found in PATH", "--version")
}

func (d *OpenCodeDriver) EffectiveCaps(ctx context.Context, p model.Profile) EffectiveCapabilities {
	det, _ := d.Detect(ctx)
	version := det.Version

	// OpenCode enforces read-only through per-agent permission config. Nexus V1
	// can materialize and discover permission-scoped agents, but the current
	// terminal session is not automatically rebound to that native agent yet.
	// When the host OS sandbox (bwrap/sandbox-exec) is available, Nexus wraps
	// the provider launch in an enforced read-only/no-network boundary; the
	// capability is then supported with that explicit mechanism. Without the
	// wrapper the permission rules stay advisory and read-only stays
	// UNSUPPORTED (fail closed).
	readOnlyReviewStatus := CapabilityUnsupported
	readOnlyReviewReason := "permission-scoped Agent Projection exists, but native activation/enforcement for the current runtime is not yet E2E-verified"
	readOnlyMechanism := "OpenCode per-agent permissions via Nexus Agent Projection (activation not yet verified)"
	if sandbox.SandboxAvailable(sandbox.SandboxReadOnly) {
		readOnlyReviewStatus = CapabilitySupported
		readOnlyReviewReason = ""
		readOnlyMechanism = "OS sandbox read-only/no-network wrapper (bwrap/sandbox-exec) around the provider launch"
	}

	return EffectiveCapabilities{
		Process: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "os/exec",
			Tested:          true,
		},
		Terminal: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       terminal.BackendMechanismForProvider(d.ProviderID()),
			Tested:          true,
		},
		Attach: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "Nexus Control IPC Socket/Pipe",
			Tested:          true,
		},
		StructuredEvents: CapabilityEvidence{
			Status:          CapabilityUnsupported,
			ProviderVersion: version,
			Mechanism:       "opencode serve HTTP/events adapter",
			Reason:          "Server adapter disabled; running in truthful TERMINAL mode",
			Tested:          false,
		},
		Sessions: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "opencode session list / database",
			Tested:          true,
		},
		Resume: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "opencode -s <session-id>",
			Reason:          "resume command supported by signature; not runtime-verified against a live opencode session",
			Tested:          false,
		},
		Fork: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "opencode --fork",
			Tested:          true,
		},
		SubmitPrompt: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "opencode run [message..] / --prompt",
			Tested:          true,
		},
		CancelTurn: CapabilityEvidence{
			Status:    CapabilitySupported,
			Mechanism: "Ctrl+C signal passthrough",
			Tested:    true,
		},
		Approvals: CapabilityEvidence{
			Status: CapabilityUnsupported,
			Reason: "Structured approvals require server adapter; interact via terminal",
			Tested: false,
		},
		NativeUIAttach: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "opencode attach <url>",
			Tested:          false,
		},
		Headless: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "opencode serve / opencode run",
			Tested:          true,
		},
		SlashControl: CapabilityEvidence{
			Status:    CapabilitySupported,
			Mechanism: "Universal /ai slash command router",
			Tested:    true,
		},
		ReadOnlyReview: CapabilityEvidence{
			Status:          readOnlyReviewStatus,
			ProviderVersion: version,
			Mechanism:       readOnlyMechanism,
			Reason:          readOnlyReviewReason,
			Tested:          sandbox.SandboxAvailable(sandbox.SandboxReadOnly),
		},
		ControlLevel: registry.ControlLevelTerminal,
	}
}

func (d *OpenCodeDriver) Capabilities(ctx context.Context, p model.Profile) ControlCapabilities {
	return d.EffectiveCaps(ctx, p).ToBooleanCaps()
}

func (d *OpenCodeDriver) BuildCommand(ctx context.Context, p model.Profile, extraArgs []string) (string, []string, []string, error) {
	if err := ensureProfileExecution("opencode", p); err != nil {
		return "", nil, nil, err
	}
	s := spec.MustGet("opencode")
	bin, err := s.ResolveBinary()
	if err != nil {
		return "", nil, nil, err
	}

	home, err := bootstrapProfile("opencode", p)
	if err != nil {
		return "", nil, nil, err
	}
	env := s.OverlayEnv(os.Environ(), home, filepath.Dir(bin), p.Name)

	// Headless `opencode run` shares the managed background server by default
	// (a server that outlives the launch environment and escapes any OS
	// sandbox). `--standalone` keeps the turn private, but OpenCode resolves it
	// before subcommands, so it must come first.
	if len(extraArgs) > 0 && (extraArgs[0] == "run" || extraArgs[0] == "debug") {
		hasStandalone := false
		for _, arg := range extraArgs {
			if arg == "--standalone" {
				hasStandalone = true
				break
			}
		}
		if !hasStandalone {
			extraArgs = append([]string{"--standalone"}, extraArgs...)
		}
	}

	det, _ := d.Detect(ctx)
	return bin, spec.OpenCodePrivateServer(det.Version, extraArgs), env, nil
}

func (d *OpenCodeDriver) CanResume(ctx context.Context, p model.Profile, providerSessionID string) (bool, string) {
	if strings.TrimSpace(providerSessionID) == "" {
		return false, "Provider session ID is empty or unknown"
	}
	return true, ""
}

func (d *OpenCodeDriver) BuildResumeArgs(ctx context.Context, p model.Profile, providerSessionID string) ([]string, error) {
	if err := ensureProfileExecution("opencode", p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(providerSessionID) == "" {
		return nil, fmt.Errorf("cannot resume opencode session without valid session ID")
	}
	return spec.MustGet("opencode").Resume(providerSessionID), nil
}

func (d *OpenCodeDriver) BuildKickoffArgs(ctx context.Context, p model.Profile, kickoffPrompt string) ([]string, error) {
	if err := ensureProfileExecution("opencode", p); err != nil {
		return nil, err
	}
	return spec.MustGet("opencode").Kickoff(kickoffPrompt), nil
}
