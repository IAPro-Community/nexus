package nexus

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/core/model"
	projection "github.com/IAPro-Community/nexus/internal/core/provider/agentprojection"
	opencodeprojection "github.com/IAPro-Community/nexus/internal/core/provider/agentprojection/opencode"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

// ReadOnlyAgentDiscovery reports how Nexus obtained the native read-only agent
// used for a sandboxed turn.
type ReadOnlyAgentDiscovery struct {
	Provider      string `json:"provider"`
	Profile       string `json:"profile"`
	AgentName     string `json:"agent_name"`
	AgentPath     string `json:"agent_path"`
	Discovered    bool   `json:"discovered"`
	Mechanism     string `json:"mechanism"`
	WasPresent    bool   `json:"agent_was_already_present"`
	DiscoveryNote string `json:"discovery_note,omitempty"`
}

// readOnlyProjectionRoleID is the execution role whose access intent is
// READ_ONLY (repo review). The projected agent inherits the role instructions
// and the provider-enforced deny rules.
const readOnlyProjectionRoleID = "review"

func providerProfile(providerID, profileName string) model.Profile {
	return model.Profile{Provider: providerID, Name: profileName}
}

// EnsureProviderReadOnlyProjection renders the native read-only agent into the
// provider profile (through the provider's projection adapter) and proves the
// provider discovers it before returning its name. The write is confined to
// the provider profile home and a pre-existing file is never overwritten
// (plan conflicts fail closed).
func (n *Nexus) EnsureProviderReadOnlyProjection(ctx context.Context, providerID, profileName, providerVersion string) (*ReadOnlyAgentDiscovery, error) {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	profileName = strings.TrimSpace(profileName)
	if providerID != "opencode" {
		return nil, fmt.Errorf("native read-only projection is not implemented for provider %q", providerID)
	}
	// The projection writes into the profile home and runs the provider CLI to
	// discover its native agent, so the persisted policy is revalidated before
	// any of that work starts.
	if err := launcher.EnsureProfileExecutable(providerID, profileName); err != nil {
		return nil, err
	}
	agentName, err := opencodeprojection.AgentName(readOnlyProjectionRoleID)
	if err != nil {
		return nil, err
	}
	root, err := launcher.ProviderProfileHome(providerID, profileName)
	if err != nil {
		return nil, err
	}
	// The projection adapter refuses symlinked path components. The profile
	// may deliberately link its config dir to a shared user directory (as some
	// isolation presets do), so resolve every component and use the real paths:
	// the managed root becomes the shared config home and Nexus only owns its
	// marked artifact inside it.
	if resolved, resolveErr := filepath.EvalSymlinks(root); resolveErr == nil {
		root = resolved
	}
	configRoot := filepath.Join(root, ".config", "opencode")
	if resolved, resolveErr := filepath.EvalSymlinks(configRoot); resolveErr == nil && filepath.Dir(resolved) != filepath.Join(root, ".config") {
		root = filepath.Dir(filepath.Dir(resolved))
	}
	adapter := opencodeprojection.New()
	req := projection.Request{
		Provider:        providerID,
		Profile:         profileName,
		ProviderVersion: providerVersion,
		ProviderHome:    root,
		RoleID:          readOnlyProjectionRoleID,
		AccessIntent:    "READ_ONLY",
		Instructions:    []string{"Answer questions and analyze the workspace. Never modify files or run shell commands."},
	}
	agentPath := filepath.Join(root, ".config", "opencode", "agents", agentName+".md")
	_, statErr := os.Stat(agentPath)
	wasPresent := statErr == nil
	plan, err := adapter.Plan(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(plan.Conflicts) > 0 {
		// Only an unmanaged leftover is repairable automatically: a foreign
		// file is never overwritten. Managed-modified/unsafe targets fail
		// closed and must be reviewed.
		repairable := wasPresent
		for _, conflict := range plan.Conflicts {
			if conflict.Kind != projection.ConflictUnmanaged {
				repairable = false
			}
		}
		if !repairable {
			details := make([]string, 0, len(plan.Conflicts))
			for _, conflict := range plan.Conflicts {
				details = append(details, fmt.Sprintf("%s (%s): %s", conflict.Path, conflict.Kind, conflict.Detail))
			}
			return nil, fmt.Errorf("agent projection has %d conflict(s); refusing to apply: %s", len(plan.Conflicts), strings.Join(details, "; "))
		}
		for _, conflict := range plan.Conflicts {
			if err := os.Remove(conflict.Path); err != nil {
				return nil, fmt.Errorf("remove stale unmanaged read-only agent: %w", err)
			}
		}
		plan, err = adapter.Plan(ctx, req)
		if err != nil {
			return nil, err
		}
		if len(plan.Conflicts) > 0 {
			return nil, fmt.Errorf("agent projection has %d conflict(s); refusing to apply", len(plan.Conflicts))
		}
	}
	if _, err := adapter.Apply(ctx, plan); err != nil {
		return nil, err
	}

	driver, err := n.controlDrivers().Get(providerID)
	if err != nil {
		return nil, err
	}
	discoveryArgs, err := opencodeprojection.DiscoveryArgs(providerVersion)
	if err != nil {
		return nil, err
	}
	if _, ok := spec.Get(providerID); !ok {
		return nil, fmt.Errorf("provider contract is unknown")
	}
	bin, args, env, err := driver.BuildCommand(ctx, providerProfile(providerID, profileName), discoveryArgs)
	if err != nil {
		return nil, fmt.Errorf("build discovery command: %w", err)
	}
	// The provider's server-side agent scan can lag a just-written projection
	// file (observed live: a fresh --standalone server occasionally answers
	// before its scan completes). Retry briefly before failing closed; a
	// genuinely undiscoverable agent still errors after the loop.
	var output string
	var runErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		probeCtx, cancel := context.WithTimeout(ctx, agentDiscoveryTimeout)
		output, runErr = runtime.RunCommandCapture(probeCtx, bin, args, env, root)
		cancel()
		if runErr == nil && strings.Contains(output, agentName) {
			break
		}
	}
	discovery := &ReadOnlyAgentDiscovery{
		Provider:   providerID,
		Profile:    profileName,
		AgentName:  agentName,
		AgentPath:  agentPath,
		WasPresent: wasPresent,
		Mechanism:  "OpenCode native agent permission rules (edit/shell/browser deny, read/glob/grep/list allow)",
	}
	if runErr != nil {
		discovery.DiscoveryNote = "discovery command failed: " + runErr.Error()
		return discovery, fmt.Errorf("OpenCode did not complete read-only agent discovery: %w", runErr)
	}
	if !strings.Contains(output, agentName) {
		discovery.DiscoveryNote = "the provider does not list the projected agent"
		return discovery, fmt.Errorf("OpenCode does not discover the projected read-only agent %q", agentName)
	}
	discovery.Discovered = true
	return discovery, nil
}
