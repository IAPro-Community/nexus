package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	devinadapter "github.com/IAPro-Community/nexus/internal/core/provider/adapters/devin"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

// DevinDriver controls the Devin CLI agent.
type DevinDriver struct{}

// NewDevinDriver creates a new DevinDriver.
func NewDevinDriver() *DevinDriver { return &DevinDriver{} }

// ProviderID returns "devin".
func (d *DevinDriver) ProviderID() string { return "devin" }

// Detect checks whether the devin binary is installed.
func (d *DevinDriver) Detect(ctx context.Context) (model.DetectionResult, error) {
	bin, err := spec.MustGet("devin").ResolveBinary()
	if err != nil {
		return model.DetectionResult{Installed: false, Error: "devin binary not found in PATH"}, nil
	}
	out, err := runtime.RunCommandCapture(ctx, bin, []string{"--version"}, os.Environ(), "")
	version := devinadapter.ParseVersion(out)
	if err != nil && version == "" {
		return model.DetectionResult{Installed: false, BinaryPath: bin, Error: strings.TrimSpace(out)}, nil
	}
	return model.DetectionResult{Installed: true, BinaryPath: bin, Version: version}, nil
}

// EffectiveCaps returns the live capability matrix for Devin. Only what this
// driver wires is claimed; Devin's ACP server mode is not used yet.
func (d *DevinDriver) EffectiveCaps(ctx context.Context, p model.Profile) EffectiveCapabilities {
	det, _ := d.Detect(ctx)
	version := det.Version

	status := CapabilitySupported
	if !det.Installed {
		status = CapabilityUnsupported
	}

	return EffectiveCapabilities{
		Process:  CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "os/exec", Tested: true},
		Terminal: CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "PTY / ConPTY TerminalBackend", Tested: true},
		Attach:   CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "Nexus Control IPC Socket/Pipe", Tested: true},
		StructuredEvents: CapabilityEvidence{
			Status:          CapabilityUnsupported,
			ProviderVersion: version,
			Reason:          "Devin ACP (`devin acp`) not wired; running in TERMINAL mode",
		},
		Sessions: CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "devin list / local sessions", Tested: false},
		Resume:   CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "devin --resume <id> / --continue", Tested: false},
		Fork:     CapabilityEvidence{Status: CapabilityUnsupported},
		SubmitPrompt: CapabilityEvidence{
			Status: status, ProviderVersion: version, Mechanism: "devin -- <prompt>", Tested: false,
		},
		CancelTurn: CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "SIGINT (Ctrl+C) via PTY", Tested: false},
		Approvals:  CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "devin --permission-mode", Tested: false},
		NativeUIAttach: CapabilityEvidence{
			Status: CapabilityUnsupported,
			Reason: "Devin Desktop is a separate app; Nexus does not attach to it",
		},
		Headless: CapabilityEvidence{Status: status, ProviderVersion: version, Mechanism: "devin -p / --print", Tested: false},
		SlashControl: CapabilityEvidence{
			Status:    CapabilitySupported,
			Mechanism: "Universal /ai slash command router",
			Tested:    true,
		},
		ControlLevel: registry.ControlLevelTerminal,
	}
}

func (d *DevinDriver) Capabilities(ctx context.Context, p model.Profile) ControlCapabilities {
	return d.EffectiveCaps(ctx, p).ToBooleanCaps()
}

func (d *DevinDriver) BuildCommand(ctx context.Context, p model.Profile, extraArgs []string) (string, []string, []string, error) {
	s := spec.MustGet("devin")
	bin, err := s.ResolveBinary()
	if err != nil {
		return "", nil, nil, err
	}

	home, err := config.ProfileHome("devin", p.Name)
	if err != nil {
		return "", nil, nil, err
	}
	for _, dir := range spec.DevinProfileDirs(home) {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", nil, nil, err
		}
	}

	cfgObj, _ := config.LoadConfig()
	_ = security.ApplyIsolation(home, security.GetPolicy(cfgObj.IsolationPreset))

	env := s.OverlayEnv(os.Environ(), home, filepath.Dir(bin), p.Name)
	args := append(append([]string(nil), spec.DevinInProcessArgs...), extraArgs...)
	return bin, args, env, nil
}

func (d *DevinDriver) CanResume(ctx context.Context, p model.Profile, providerSessionID string) (bool, string) {
	if strings.TrimSpace(providerSessionID) == "" {
		return false, "Provider session ID is empty or unknown"
	}
	return true, ""
}

func (d *DevinDriver) BuildResumeArgs(ctx context.Context, p model.Profile, providerSessionID string) ([]string, error) {
	if strings.TrimSpace(providerSessionID) != "" {
		return spec.MustGet("devin").Resume(providerSessionID), nil
	}
	return []string{"--continue"}, nil
}

func (d *DevinDriver) BuildKickoffArgs(ctx context.Context, p model.Profile, kickoffPrompt string) ([]string, error) {
	return spec.MustGet("devin").Kickoff(kickoffPrompt), nil
}
