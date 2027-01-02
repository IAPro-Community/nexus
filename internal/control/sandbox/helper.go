package sandbox

import (
	"os"
	"strings"
)

// The OS sandbox needs two small network helpers inside the private network
// namespace: a filter proxy (denies every non-allowed CONNECT) and a
// loopback bridge (relays explicitly forwarded host ports). They run as the
// Nexus binary itself exec'd with a helper subcommand, so the boundary never
// depends on an interpreter installed on the host.

// HelperEnv marks the helper invocation mode.
const HelperEnv = "NEXUS_SANDBOX_HELPER"

// Helper modes passed on argv after `sandbox-helper`.
const (
	HelperFilterProxy    = "filter_proxy"
	HelperLoopbackBridge = "loopback_bridge"
)

// RunHelper executes the requested helper and reports whether the current
// process was a helper invocation (`nexus sandbox-helper <mode>`).
func RunHelper(args []string) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch strings.TrimSpace(args[0]) {
	case HelperFilterProxy:
		return runFilterProxy(args[1:]), true
	case HelperLoopbackBridge:
		return runLoopbackBridge(args[1:]), true
	default:
		return 0, false
	}
}

func sandboxHelperExecutable() (string, error) {
	return os.Executable()
}

// helperLaunchArgs is the argv prefix used to start a helper from exe. The
// production binary accepts `sandbox-helper <mode>`; tests override the prefix.
var helperLaunchArgs = []string{"sandbox-helper"}
