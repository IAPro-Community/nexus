package launcher

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
)

// providerHomeMount exposes the isolated provider profile home (CLI auth and
// session state) to a sandboxed launch. It stays writable because the CLI must
// persist its own session/config; credentials are private to that profile and
// the host system remains read-only.
func providerHomeMount(env []string) []sandbox.HostMount {
	home := launcherEnvValue(env, "HOME")
	if home == "" || !filepath.IsAbs(home) {
		return nil
	}
	return []sandbox.HostMount{{Path: filepath.Clean(home), Writable: true}}
}

// runtimeStateMounts exposes Nexus state directories that a delegated turn may
// legitimately write (session/browser env leak guards and the Nexus data root
// behind the provider profile overlay).
func runtimeStateMounts(env []string) []sandbox.HostMount {
	var mounts []sandbox.HostMount
	for _, key := range []string{"NEXUS_STATE_DIR", "NEXUS_DATA_DIR"} {
		value := launcherEnvValue(env, key)
		if value == "" || !filepath.IsAbs(value) {
			continue
		}
		mounts = append(mounts, sandbox.HostMount{Path: filepath.Clean(value), Writable: true})
	}
	return mounts
}

// gatewayForward exposes loopback Nexus gateway ports to a sandboxed turn so
// local model routing keeps working while external egress stays blocked.
func gatewayForward(env []string) *sandbox.LoopbackForward {
	raw := launcherEnvValue(env, "NEXUS_SANDBOX_LOOPBACK_PORTS")
	if raw == "" {
		return nil
	}
	forward, err := sandbox.ParseLoopbackPorts(raw)
	if err != nil || len(forward.Ports) == 0 {
		return nil
	}
	return forward
}

func launcherEnvValue(env []string, key string) string {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		if len(env[i]) > len(prefix) && env[i][:len(prefix)] == prefix {
			return env[i][len(prefix):]
		}
	}
	return ""
}

// buildSandboxOptions assembles the host surface for a sandboxed launch: the
// provider profile home, Nexus runtime state and (when configured) the local
// gateway loopback ports.
func buildSandboxOptions(mode sandbox.SandboxMode, env []string) sandbox.SandboxOptions {
	if mode == sandbox.SandboxNone {
		return sandbox.SandboxOptions{}
	}
	mounts := append(providerHomeMount(env), runtimeStateMounts(env)...)
	forward := gatewayForward(env)
	if forward == nil {
		// Default: keep the local Nexus gateway reachable; external egress
		// stays locked by the private network namespace.
		forward = &sandbox.LoopbackForward{Ports: append([]int(nil), sandbox.DefaultForwardPorts...)}
	}
	options := sandbox.SandboxOptions{
		Mounts:       mounts,
		Forward:      forward,
		NoProxyPorts: forward.Ports,
	}
	if len(forward.Ports) > 0 {
		// The launcher path runs supervised sessions directly (no per-run
		// sandbox runner to own a bridge), so it shares one process-lifetime
		// host bridge per forwarded port-set. Without it the in-sandbox
		// bridge helper has no control socket to dial and the gateway stays
		// unreachable from the private namespace.
		if bridge, bridgeErr := sharedHostBridge(forward.Ports); bridgeErr == nil && bridge != nil {
			options.BridgeSocket = bridge.SocketPath
		}
	}
	return options
}

// BuildSandboxOptions assembles sandbox options for a launch environment.
// Exported for the detached control host, which wraps the provider command
// after rebuilding it from the launch envelope (see controlHostCmd): only
// the host process lifetime can own the shared loopback bridge there.
func BuildSandboxOptions(mode sandbox.SandboxMode, env []string) sandbox.SandboxOptions {
	return buildSandboxOptions(mode, env)
}

// sharedHostBridges holds one process-lifetime host bridge per forwarded
// port-set. Sandboxed sessions are long-lived supervised runtimes, so the
// bridge cannot be scoped to a single launch the way the one-shot consult
// runner scopes it; the socket lives in a private temp dir for the lifetime
// of the Nexus process.
var (
	sharedHostBridgesMu sync.Mutex
	sharedHostBridges   = map[string]*sandbox.HostBridge{}
)

func sharedHostBridge(ports []int) (*sandbox.HostBridge, error) {
	sorted := append([]int(nil), ports...)
	sort.Ints(sorted)
	parts := make([]string, 0, len(sorted))
	for _, port := range sorted {
		parts = append(parts, strconv.Itoa(port))
	}
	key := strings.Join(parts, ",")
	sharedHostBridgesMu.Lock()
	defer sharedHostBridgesMu.Unlock()
	if bridge, ok := sharedHostBridges[key]; ok {
		return bridge, nil
	}
	dir, err := os.MkdirTemp("", "nexus-sandbox-bridge-*")
	if err != nil {
		return nil, fmt.Errorf("create sandbox bridge dir: %w", err)
	}
	bridge, err := sandbox.StartHostBridge(dir, sorted)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	sharedHostBridges[key] = bridge
	return bridge, nil
}

// CloseSharedHostBridges closes every process-wide loopback bridge and removes
// the temp dir holding its socket. Call it on process shutdown (detached
// control hosts and test binaries) so bridges do not outlive their owner.
func CloseSharedHostBridges() {
	sharedHostBridgesMu.Lock()
	defer sharedHostBridgesMu.Unlock()
	for key, bridge := range sharedHostBridges {
		if bridge != nil {
			bridge.Close()
			_ = os.RemoveAll(filepath.Dir(bridge.SocketPath))
		}
		delete(sharedHostBridges, key)
	}
}

// ProviderProfileHome returns the isolated home directory of a provider
// profile. Sandboxed launches mount it writable so the CLI keeps its own
// session/config while the host system stays read-only.
func ProviderProfileHome(providerID, profileName string) (string, error) {
	return coreconfig.ProfileHome(strings.ToLower(strings.TrimSpace(providerID)), strings.TrimSpace(profileName))
}
