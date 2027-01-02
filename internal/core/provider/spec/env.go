package spec

import (
	"maps"

	"github.com/IAPro-Community/nexus/internal/runtime"
)

func overlayEnv(base []string, profileHome string, overrides map[string]string, unset []string) []string {
	merged := make(map[string]string, len(overrides)+10)
	maps.Copy(merged, overrides)
	runtime.ShareToolchainCaches(base, merged)
	return runtime.EnvSet(base, runtime.ApplyProfileIsolationEnv(profileHome, merged), unset...)
}
