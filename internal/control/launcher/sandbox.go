package launcher

import "github.com/IAPro-Community/nexus/internal/control/sandbox"

// SandboxMode and friends are re-exported so launcher callers keep one import.
type SandboxMode = sandbox.SandboxMode

const (
	SandboxNone           = sandbox.SandboxNone
	SandboxReadOnly       = sandbox.SandboxReadOnly
	SandboxWorkspaceWrite = sandbox.SandboxWorkspaceWrite
	SandboxEnvMarker      = sandbox.SandboxEnvMarker
	NetworkEnvMarker      = sandbox.NetworkEnvMarker
	NetworkLoopbackOnly   = sandbox.NetworkLoopbackOnly
)

type SandboxSpec = sandbox.SandboxSpec

func ParseSandboxMode(raw string) (SandboxMode, error) { return sandbox.ParseSandboxMode(raw) }
func SandboxAvailable(mode SandboxMode) bool           { return sandbox.SandboxAvailable(mode) }
func EnsureSandboxAvailable(mode SandboxMode) error    { return sandbox.EnsureSandboxAvailable(mode) }
func BuildSandbox(mode SandboxMode, workspace, providerBinary string, providerArgs, env []string) (*SandboxSpec, []string, []string, error) {
	return sandbox.BuildSandbox(mode, workspace, providerBinary, providerArgs, env)
}
func BuildSandboxWithOptions(mode SandboxMode, workspace, providerBinary string, providerArgs, env []string, opts sandbox.SandboxOptions) (*SandboxSpec, []string, []string, error) {
	return sandbox.BuildSandboxWithOptions(mode, workspace, providerBinary, providerArgs, env, opts)
}

type SandboxOptions = sandbox.SandboxOptions
type HostMount = sandbox.HostMount
type LoopbackForward = sandbox.LoopbackForward

func ProviderSandboxMode(opts map[string]any) SandboxMode { return sandbox.ProviderSandboxMode(opts) }
