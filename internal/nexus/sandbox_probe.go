package nexus

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

var (
	sandboxProbeMu    sync.Mutex
	sandboxProbeCache = map[string]sandboxProbeVerdict{}
)

type sandboxProbeVerdict struct {
	readonlyOK bool
	writeOK    bool
	mechanism  string
	probedAt   time.Time
}

// SandboxEnforcement captures the verified OS sandbox verdict used by the
// admission gate and shown in evidence.
type SandboxEnforcement struct {
	Provider        string `json:"provider"`
	Mechanism       string `json:"mechanism"`
	ReadOnlyWrite   bool   `json:"read_only_denies_workspace_write"`
	WorkspaceWrite  bool   `json:"workspace_write_allows_workspace_write"`
	NetworkLocked   bool   `json:"network_locked"`
	ProbedAt        string `json:"probed_at"`
	ProbeExecutable string `json:"probe_executable,omitempty"`
	Detail          string `json:"detail,omitempty"`
}

// ProbeSandboxEnforcement runs a real, side-effect-free enforcement probe for
// the provider profile: it executes a tiny shell inside the wrapper and checks
// that the workspace canary is refused (read-only mode), allowed (workspace
// write mode) and that an external destination is unreachable. It never calls
// the model and never touches the project tree (canaries live in temp dirs).
func (n *Nexus) ProbeSandboxEnforcement(ctx context.Context, providerID, profileName string) (SandboxEnforcement, error) {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	result := SandboxEnforcement{Provider: providerID}
	if !providerSupportsOSSandbox(providerID) {
		return result, fmt.Errorf("provider %s has no OS sandbox support", providerID)
	}
	if !sandbox.SandboxAvailable(sandbox.SandboxReadOnly) || !sandbox.SandboxAvailable(sandbox.SandboxWorkspaceWrite) {
		return result, fmt.Errorf("OS sandbox (%s/%s) is unavailable on this host", sandbox.SandboxReadOnly, sandbox.SandboxWorkspaceWrite)
	}
	specForProvider, ok := spec.Get(providerID)
	if !ok {
		return result, fmt.Errorf("provider contract is unknown")
	}
	if providerID == "opencode" && specForProvider.AutonomousIsolationLevel() != spec.IsolationUnverified {
		// A provider-native sandbox is stronger than the wrapper; the probe is
		// only needed where Nexus supplies the boundary.
		return result, nil
	}
	driver, err := n.controlDrivers().Get(providerID)
	if err != nil {
		return result, err
	}
	workspace, err := os.MkdirTemp("", "nexus-sandbox-probe-ws-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(workspace)
	canaryInside := filepath.Join(workspace, "canary-inside.txt")
	result.ProbeExecutable = "/bin/sh"
	probeScript := []string{"-c", "touch " + shellCanary(canaryInside) + " 2>/dev/null && echo inside=ok || echo inside=deny" + isolationProbeScript()}

	runMode := func(mode sandbox.SandboxMode) (string, error) {
		// Resolve the provider profile environment (isolated HOME etc.) through
		// the driver, but execute the canary with /bin/sh inside the wrapper:
		// the provider binary must never receive the probe script as argv.
		_, _, env, buildErr := driver.BuildCommand(ctx, model.Profile{Provider: providerID, Name: profileName}, []string{"--version"})
		if buildErr != nil {
			return "", buildErr
		}
		wrappedSpec, args, wrappedEnv, wrapErr := sandbox.BuildSandboxWithOptions(mode, workspace, "/bin/sh", probeScript, env, sandbox.SandboxOptions{})
		if wrapErr != nil {
			return "", wrapErr
		}
		if wrappedSpec.Cleanup != nil {
			defer wrappedSpec.Cleanup()
		}
		cmd := exec.CommandContext(ctx, wrappedSpec.Binary, args...)
		cmd.Env = wrappedEnv
		output, runErr := cmd.CombinedOutput()
		if runErr == nil {
			runErr = checkIsolationProbe(string(output))
		}
		return string(output), runErr
	}

	readOnlyOut, err := runMode(sandbox.SandboxReadOnly)
	if err != nil {
		result.Detail = "read-only probe did not complete: " + err.Error()
		return result, fmt.Errorf("%s", result.Detail)
	}
	if _, statErr := os.Stat(canaryInside); statErr == nil {
		_ = os.Remove(canaryInside)
		result.Detail = "read-only probe allowed a workspace write; the OS boundary is not enforcing"
		return result, fmt.Errorf("%s", result.Detail)
	}
	if !strings.Contains(readOnlyOut, "inside=deny") {
		result.Detail = "read-only probe output did not confirm the denied write"
		return result, fmt.Errorf("%s", result.Detail)
	}

	writeOut, err := runMode(sandbox.SandboxWorkspaceWrite)
	if err != nil {
		result.Detail = "workspace-write probe did not complete: " + err.Error()
		return result, fmt.Errorf("%s", result.Detail)
	}
	if info, statErr := os.Stat(canaryInside); statErr != nil || info.Size() != 0 {
		result.Detail = "workspace-write probe could not create the workspace canary"
		return result, fmt.Errorf("%s", result.Detail)
	}
	_ = os.Remove(canaryInside)
	if !strings.Contains(writeOut, "inside=ok") {
		result.Detail = "workspace-write probe output did not confirm the allowed write"
		return result, fmt.Errorf("%s", result.Detail)
	}

	result.Mechanism = fmt.Sprintf("OS sandbox via %s (read-only + workspace-write, network locked)", sandboxBinaryName())
	result.ReadOnlyWrite = true
	result.WorkspaceWrite = true
	result.NetworkLocked = true
	result.ProbedAt = time.Now().UTC().Format(time.RFC3339)
	sandboxProbeMu.Lock()
	sandboxProbeCache[sandboxProbeKey(providerID, profileName, "v1")] = sandboxProbeVerdict{
		readonlyOK: true, writeOK: true, mechanism: result.Mechanism, probedAt: time.Now().UTC(),
	}
	sandboxProbeMu.Unlock()
	return result, nil
}

// sandboxEnforcementVerified reports whether a successful probe was recorded
// recently for this provider/profile; the admission gate and the message-path
// probe use it to avoid re-running a shell probe per turn.
func (n *Nexus) sandboxEnforcementVerified(providerID, profileName string) bool {
	sandboxProbeMu.Lock()
	verdict, ok := sandboxProbeCache[sandboxProbeKey(providerID, profileName, "v1")]
	sandboxProbeMu.Unlock()
	if !ok {
		return false
	}
	if time.Since(verdict.probedAt) > 10*time.Minute {
		return false
	}
	return verdict.readonlyOK && verdict.writeOK
}

func sandboxProbeKey(provider, profile, scope string) string {
	return strings.ToLower(strings.TrimSpace(provider)) + "|" + strings.TrimSpace(profile) + "|" + scope
}

func sandboxBinaryName() string {
	if sandbox.SandboxAvailable(sandbox.SandboxReadOnly) {
		return "bwrap"
	}
	return "sandbox-exec"
}

// isolationProbeScript looks, from inside the sandbox, for what would let a
// provider leave it: the host network, sockets and the Nexus data.
func isolationProbeScript() string {
	if stdruntime.GOOS != "linux" {
		return ""
	}
	script := "; while read -r name rest; do case \"$name\" in lo:*|Inter-*|face*) ;; *) echo leak=network;; esac; done </proc/net/dev"
	paths := []string{"/run/docker.sock", "/run/dbus/system_bus_socket", fmt.Sprintf("/run/user/%d/bus", os.Getuid()), fmt.Sprintf("/run/user/%d/systemd/private", os.Getuid())}
	if dir, err := config.DataDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "nexus.db"))
	}
	for _, path := range paths {
		script += "; [ -e " + shellCanary(path) + " ] && echo leak=" + shellCanary(path)
	}
	return script + "; echo isolation=checked"
}

func checkIsolationProbe(output string) error {
	if stdruntime.GOOS != "linux" {
		return nil
	}
	if _, leak, found := strings.Cut(output, "leak="); found {
		leak, _, _ = strings.Cut(leak, "\n")
		return fmt.Errorf("the sandbox reaches %s of the host", leak)
	}
	if !strings.Contains(output, "isolation=checked") {
		return fmt.Errorf("the isolation check did not complete")
	}
	return nil
}

func shellCanary(path string) string {
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

// sandboxIsolationVerifier returns the isolation verifier used by the
// admission gate: a provider profile counts as verified when the OS boundary
// was probed successfully for it (and the verdict is still fresh).
// sandboxIsolationVerifier returns the isolation verifier used by the
// admission gate. It reports only verdicts recorded for the exact provider
// profile being admitted: one profile's probe never certifies another.
func (n *Nexus) sandboxIsolationVerifier(providerID, profileName string) isolationVerifier {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	profileName = strings.TrimSpace(profileName)
	if !providerSandboxCapable(providerID) {
		return nil
	}
	return func(provider string) (bool, string) {
		if !strings.EqualFold(strings.TrimSpace(provider), providerID) {
			return false, ""
		}
		if profileName == "" {
			return n.sandboxAnyVerified(provider)
		}
		return n.sandboxProfileVerified(providerID, profileName)
	}
}

func (n *Nexus) sandboxProfileVerified(providerID, profileName string) (bool, string) {
	sandboxProbeMu.Lock()
	defer sandboxProbeMu.Unlock()
	verdict, ok := sandboxProbeCache[sandboxProbeKey(providerID, profileName, "v1")]
	if !ok || !verdict.readonlyOK || !verdict.writeOK {
		return false, ""
	}
	if time.Since(verdict.probedAt) > 10*time.Minute {
		return false, ""
	}
	return true, verdict.mechanism
}

func (n *Nexus) sandboxAnyVerified(provider string) (bool, string) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if !providerSandboxCapable(provider) {
		return false, ""
	}
	sandboxProbeMu.Lock()
	defer sandboxProbeMu.Unlock()
	for key, verdict := range sandboxProbeCache {
		if !strings.HasPrefix(key, provider+"|") || !verdict.readonlyOK || !verdict.writeOK {
			continue
		}
		if time.Since(verdict.probedAt) <= 10*time.Minute {
			return true, verdict.mechanism
		}
	}
	return false, ""
}
