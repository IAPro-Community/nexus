package runtime

import (
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// ShareToolchainCaches points strictly non-credential compiler and package
// manager caches at one directory, so account profiles do not duplicate
// gigabytes of the same downloads. The strict preset and
// NEXUS_ISOLATE_BUILD_CACHES=1 keep them inside each profile.
func ShareToolchainCaches(base []string, overrides map[string]string) {
	if os.Getenv("NEXUS_ISOLATE_BUILD_CACHES") == "1" {
		return
	}
	if cfg, err := config.LoadConfig(); err == nil && cfg.IsolationPreset == model.IsolationStrict {
		return
	}
	baseHome := strings.TrimSpace(config.BaseHome())
	if baseHome == "" {
		return
	}
	sharedRoot := filepath.Join(baseHome, ".cache", "nexus-toolchains")
	mappings := [][2]string{
		{"GOCACHE", "go-build"},
		{"GOMODCACHE", "go-mod"},
		{"NPM_CONFIG_CACHE", "npm"},
		{"npm_config_cache", "npm"},
		{"YARN_CACHE_FOLDER", "yarn"},
		{"YARN_GLOBAL_FOLDER", "yarn-berry"},
		{"PLAYWRIGHT_BROWSERS_PATH", "ms-playwright"},
		{"CYPRESS_CACHE_FOLDER", "Cypress"},
		{"ELECTRON_CACHE", "electron"},
		{"electron_config_cache", "electron"},
	}
	for _, pair := range mappings {
		key, dir := pair[0], filepath.Join(sharedRoot, pair[1])
		if _, exists := overrides[key]; exists {
			continue
		}
		if existing := lookupEnvValue(base, key); existing != "" && config.StripProfileSandboxPath(existing) == existing {
			overrides[key] = existing
			continue
		}
		overrides[key] = dir
	}
}

func lookupEnvValue(env []string, key string) string {
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, key+"="); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// ApplyProviderEnv is ApplyProfileIsolationEnv for launching a provider: the
// account is isolated while its tool caches are shared.
func ApplyProviderEnv(profileHome string, overrides map[string]string) map[string]string {
	merged := make(map[string]string, len(overrides)+10)
	maps.Copy(merged, overrides)
	if strings.TrimSpace(profileHome) != "" {
		ShareToolchainCaches(os.Environ(), merged)
	}
	return ApplyProfileIsolationEnv(profileHome, merged)
}
