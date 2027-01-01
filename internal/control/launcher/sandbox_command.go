package launcher

import (
	"context"
	"fmt"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// BuildSandboxedCommand resolves a provider command exactly like the runtime
// launch does (driver config + profile home) and wraps it in the OS sandbox.
// It is the bounded path used to probe enforcement and to run read-only or
// message turns without exposing host egress.
func BuildSandboxedCommand(ctx context.Context, d ProviderBuilder, profile model.Profile, args []string, workspace string, mode SandboxMode) (*sandbox.SandboxSpec, []string, []string, error) {
	spec, wrappedArgs, wrappedEnv, _, err := BuildSandboxedCommandWithOptions(ctx, d, profile, args, workspace, mode, sandbox.SandboxOptions{})
	return spec, wrappedArgs, wrappedEnv, err
}

// BuildSandboxedCommandWithOptions is BuildSandboxedCommand with caller-owned
// sandbox options (mounts, forwarded loopback ports, bridge socket).
func BuildSandboxedCommandWithOptions(ctx context.Context, d ProviderBuilder, profile model.Profile, args []string, workspace string, mode SandboxMode, opts sandbox.SandboxOptions) (*sandbox.SandboxSpec, []string, []string, func(), error) {
	if d == nil {
		return nil, nil, nil, nil, fmt.Errorf("provider builder is required")
	}
	if profile.Provider != "" && profile.Name != "" {
		if err := profilepolicy.CheckExecution(profile.Provider, profile.Name); err != nil {
			return nil, nil, nil, nil, err
		}
	}
	bin, builtArgs, env, err := d.BuildCommand(ctx, profile, args)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("build command for %s:%s: %w", profile.Provider, profile.Name, err)
	}
	options := buildSandboxOptions(mode, env)
	options.Mounts = append(options.Mounts, opts.Mounts...)
	if opts.Forward != nil {
		options.Forward = opts.Forward
		options.NoProxyPorts = opts.Forward.Ports
	}
	if opts.BridgeSocket != "" {
		options.BridgeSocket = opts.BridgeSocket
	}
	spec, wrappedArgs, wrappedEnv, err := sandbox.BuildSandboxWithOptions(mode, workspace, bin, builtArgs, env, options)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	network := NetworkLoopbackOnly
	if mode == sandbox.SandboxReadOnlyOnline {
		network = sandbox.NetworkOpen
	}
	wrappedEnv = append(wrappedEnv, SandboxEnvMarker+"="+string(mode), NetworkEnvMarker+"="+string(network))
	cleanup := func() {}
	if spec != nil && spec.Cleanup != nil {
		cleanup = spec.Cleanup
	}
	return spec, wrappedArgs, wrappedEnv, cleanup, nil
}

// ProviderBuilder is the minimal provider surface BuildSandboxedCommand needs.
type ProviderBuilder interface {
	BuildCommand(ctx context.Context, p model.Profile, extraArgs []string) (string, []string, []string, error)
}

// GatewayLoopbackPortsFromEnv parses a "127.0.0.1:PORT" base URL into the
// loopback port list the sandbox should forward.
func GatewayLoopbackPortsFromEnv(baseURL string) []int {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return nil
	}
	trimmed := strings.TrimPrefix(strings.TrimPrefix(baseURL, "http://"), "https://")
	hostPort := strings.SplitN(trimmed, "/", 2)[0]
	port := ""
	if idx := strings.LastIndex(hostPort, ":"); idx >= 0 {
		port = hostPort[idx+1:]
	}
	if port == "" {
		return nil
	}
	forward, err := sandbox.ParseLoopbackPorts(port)
	if err != nil {
		return nil
	}
	return forward.Ports
}
