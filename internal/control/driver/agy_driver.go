package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/agy"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

type AGYDriver struct{}

func NewAGYDriver() *AGYDriver { return &AGYDriver{} }

func (d *AGYDriver) ProviderID() string { return "agy" }

func (d *AGYDriver) Detect(ctx context.Context) (model.DetectionResult, error) {
	return detectProviderCLI(ctx, "agy", "agy binary not found in PATH", "--version")
}

func (d *AGYDriver) EffectiveCaps(ctx context.Context, p model.Profile) EffectiveCapabilities {
	det, _ := d.Detect(ctx)
	version := det.Version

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
			Mechanism:       "PTY / ConPTY TerminalBackend",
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
			Reason:          "AGY CLI operates as standalone binary without remote daemon protocol",
			Tested:          false,
		},
		Sessions: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "~/.gemini/antigravity-cli session transcript files",
			Tested:          true,
		},
		Resume: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "agy --conversation=<session-id>",
			Tested:          true,
		},
		Fork: CapabilityEvidence{
			Status: CapabilityUnsupported,
			Tested: false,
		},
		SubmitPrompt: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "agy -p / --prompt",
			Tested:          true,
		},
		CancelTurn: CapabilityEvidence{
			Status:    CapabilitySupported,
			Mechanism: "Ctrl+C signal passthrough",
			Tested:    true,
		},
		Approvals: CapabilityEvidence{
			Status: CapabilityUnsupported,
			Reason: "AGY tool approvals handled interactively in terminal",
			Tested: false,
		},
		NativeUIAttach: CapabilityEvidence{
			Status: CapabilityUnsupported,
			Tested: false,
		},
		Headless: CapabilityEvidence{
			Status:          CapabilitySupported,
			ProviderVersion: version,
			Mechanism:       "agy -p (print mode)",
			Tested:          true,
		},
		SlashControl: CapabilityEvidence{
			Status:    CapabilitySupported,
			Mechanism: "Universal /ai slash command router",
			Tested:    true,
		},
		ControlLevel: registry.ControlLevelTerminal,
	}
}

func (d *AGYDriver) Capabilities(ctx context.Context, p model.Profile) ControlCapabilities {
	return d.EffectiveCaps(ctx, p).ToBooleanCaps()
}

func (d *AGYDriver) BuildCommand(ctx context.Context, p model.Profile, extraArgs []string) (string, []string, []string, error) {
	if err := ensureProfileExecution("agy", p); err != nil {
		return "", nil, nil, err
	}
	s := spec.MustGet("agy")
	bin, err := s.ResolveBinary()
	if err != nil {
		return "", nil, nil, err
	}

	home, err := bootstrapProfile("agy", p)
	if err != nil {
		return "", nil, nil, err
	}
	env := s.OverlayEnv(os.Environ(), home, filepath.Dir(bin), p.Name)

	// AGY >= 1.4.0 emits native status over OSC 7501 when enabled.
	// Nexus owns this supervised PTY and supports the signal. Respect a
	// user's explicit opt-out (AGY_CLI_OSC7501=off).
	if _, explicitlyConfigured := os.LookupEnv("AGY_CLI_OSC7501"); !explicitlyConfigured {
		env = append(env, "AGY_CLI_OSC7501=on")
	}

	wrappedBin, wrappedArgs := bin, extraArgs
	// Keep supervised AGY launches prompt-free by default. The isolated
	// Secret Service is available as an explicit opt-in for profiles that
	// genuinely require keyring-backed credentials.
	if os.Getenv("NEXUS_AGY_ENABLE_SECRET_SERVICE") == "1" {
		wrappedBin, wrappedArgs, err = runtime.WrapWithIsolatedSecretServiceChecked(bin, extraArgs)
		if err != nil {
			return "", nil, nil, err
		}
	}
	return wrappedBin, wrappedArgs, env, nil
}

func (d *AGYDriver) CanResume(ctx context.Context, p model.Profile, providerSessionID string) (bool, string) {
	if strings.TrimSpace(providerSessionID) == "" {
		return false, "Provider session ID is empty or unknown"
	}
	return true, ""
}

func (d *AGYDriver) BuildResumeArgs(ctx context.Context, p model.Profile, providerSessionID string) ([]string, error) {
	if err := ensureProfileExecution("agy", p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(providerSessionID) == "" {
		return nil, fmt.Errorf("cannot resume agy session without valid session ID")
	}
	return spec.MustGet("agy").Resume(providerSessionID), nil
}

func (d *AGYDriver) BuildKickoffArgs(ctx context.Context, p model.Profile, kickoffPrompt string) ([]string, error) {
	if err := ensureProfileExecution("agy", p); err != nil {
		return nil, err
	}
	return spec.MustGet("agy").Kickoff(kickoffPrompt), nil
}

// DiscoverSessionID implements driver.SessionIDDiscoverer for supervised AGY
// TUI runtimes by reading conversation_summaries.db / history.jsonl in the
// profile's own home directory without modifying provider state.
func (d *AGYDriver) DiscoverSessionID(ctx context.Context, p model.Profile, workspace string, since time.Time) (string, error) {
	home, err := config.ProfileHome(d.ProviderID(), p.Name)
	if err != nil {
		return "", err
	}
	return agy.FindActiveSessionID(ctx, home, since, workspace)
}
