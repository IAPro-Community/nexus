package launcher

import (
	"context"
	"fmt"
	"os"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// SandboxedRunResult is one completed sandboxed provider turn.
type SandboxedRunResult struct {
	Output          string
	Args            []string
	BridgeSocket    string
	ForwardedPorts  []int
	EnforcementCopy string
}

// RunSandboxedProvider runs one provider command inside the OS sandbox and
// returns its output. The caller owns cleanup via the returned function.
func RunSandboxedProvider(ctx context.Context, d ProviderBuilder, profile model.Profile, args []string, workspace string, mode SandboxMode, forwardPorts []int, mounts ...sandbox.HostMount) (*SandboxedRunResult, func(), error) {
	result := &SandboxedRunResult{ForwardedPorts: append([]int(nil), forwardPorts...)}
	var bridge *sandbox.HostBridge
	var bridgeDir string
	if len(forwardPorts) > 0 {
		dir, err := os.MkdirTemp("", "nexus-sandbox-bridge-*")
		if err != nil {
			return nil, nil, err
		}
		bridgeDir = dir
		bridge, err = sandbox.StartHostBridge(dir, forwardPorts)
		if err != nil {
			_ = os.RemoveAll(dir)
			return nil, nil, err
		}
		result.BridgeSocket = bridge.SocketPath
	}
	cleanup := func() {
		if bridge != nil {
			bridge.Close()
		}
		if bridgeDir != "" {
			_ = os.RemoveAll(bridgeDir)
		}
	}
	spec, wrappedArgs, env, specCleanup, err := BuildSandboxedCommandWithOptions(ctx, d, profile, args, workspace, mode, sandbox.SandboxOptions{
		BridgeSocket: result.BridgeSocket,
		Mounts:       mounts,
	})
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	runCleanup := func() {
		specCleanup()
		cleanup()
	}
	result.Args = wrappedArgs
	var binary string
	runArgs := wrappedArgs
	if spec == nil {
		if len(wrappedArgs) == 0 {
			return result, runCleanup, fmt.Errorf("unwrapped provider command is empty")
		}
		binary, runArgs = wrappedArgs[0], wrappedArgs[1:]
	} else {
		binary = spec.Binary
	}
	output, runErr := runContainedCapture(ctx, binary, runArgs, env, workspace, profile)
	result.Output = output
	if runErr != nil {
		return result, runCleanup, fmt.Errorf("sandboxed provider run: %w", runErr)
	}
	return result, runCleanup, nil
}
