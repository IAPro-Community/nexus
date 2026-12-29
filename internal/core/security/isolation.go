package security

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// Policy defines what paths and environment features are permitted to be shared.
type Policy struct {
	Preset          model.IsolationPreset `json:"preset"`
	AllowGitConfig  bool                  `json:"allow_git_config"`
	AllowSSHAgent   bool                  `json:"allow_ssh_agent"`
	AllowNpmrc      bool                  `json:"allow_npmrc"`
	AllowHostSSHDir bool                  `json:"allow_host_ssh_dir"`
	AllowGitCreds   bool                  `json:"allow_git_creds"`
	AllowKube       bool                  `json:"allow_kube"`
	AllowDocker     bool                  `json:"allow_docker"`
	AllowGPG        bool                  `json:"allow_gpg"`
}

// GetPolicy returns the policy configuration for a given preset.
func GetPolicy(preset model.IsolationPreset) Policy {
	switch preset {
	case model.IsolationStrict:
		return Policy{
			Preset:          model.IsolationStrict,
			AllowGitConfig:  false,
			AllowSSHAgent:   true, // Safe socket forwarding if present
			AllowNpmrc:      false,
			AllowHostSSHDir: false,
			AllowGitCreds:   false,
			AllowKube:       false,
			AllowDocker:     false,
			AllowGPG:        false,
		}
	case model.IsolationCompat:
		return Policy{
			Preset:          model.IsolationCompat,
			AllowGitConfig:  true,
			AllowSSHAgent:   true,
			AllowNpmrc:      true,
			AllowHostSSHDir: true,
			AllowGitCreds:   true,
			AllowKube:       true,
			AllowDocker:     true,
			AllowGPG:        true,
		}
	case model.IsolationDeveloper:
		fallthrough
	default:
		return Policy{
			Preset:          model.IsolationDeveloper,
			AllowGitConfig:  true,
			AllowSSHAgent:   true,
			AllowNpmrc:      true,
			AllowHostSSHDir: false, // Never share ~/.ssh private keys by default
			AllowGitCreds:   false, // Never share ~/.git-credentials by default
			AllowKube:       false, // Never share ~/.kube by default
			AllowDocker:     false, // Never share ~/.docker by default
			AllowGPG:        false, // Never share ~/.gnupg by default
		}
	}
}

// SecurityAudit represents the audited permissions for a profile.
type SecurityAudit struct {
	Profile   string                `json:"profile"`
	Preset    model.IsolationPreset `json:"preset"`
	Shared    []string              `json:"shared"`
	Protected []string              `json:"protected"`
	Warnings  []string              `json:"warnings,omitempty"`
}

// AuditProfile checks what host directories are shared vs protected for a profile home.
func AuditProfile(provider, profileName, profileHome, hostHome string, preset model.IsolationPreset) SecurityAudit {
	policy := GetPolicy(preset)
	audit := SecurityAudit{
		Profile:   fmt.Sprintf("%s:%s", provider, profileName),
		Preset:    policy.Preset,
		Shared:    []string{},
		Protected: []string{},
	}

	checkItem := func(name string, allowed bool, description string) {
		profilePath := filepath.Join(profileHome, name)
		fi, err := os.Lstat(profilePath)
		isLinked := err == nil && (fi.Mode()&os.ModeSymlink != 0 || fi.IsDir() || fi.Mode().IsRegular())

		if isLinked {
			if allowed {
				audit.Shared = append(audit.Shared, fmt.Sprintf("%s (%s)", name, description))
			} else {
				audit.Shared = append(audit.Shared, fmt.Sprintf("%s (EXPOSED - not permitted under %s preset)", name, preset))
				audit.Warnings = append(audit.Warnings, fmt.Sprintf("Sensitive path %s is linked into profile home despite %s preset", name, preset))
			}
		} else {
			audit.Protected = append(audit.Protected, fmt.Sprintf("%s (%s)", name, description))
		}
	}

	checkItem(".gitconfig", policy.AllowGitConfig, "Git user name/email configuration")
	checkItem(".git-credentials", policy.AllowGitCreds, "Git plain-text credentials store")
	checkItem(".ssh", policy.AllowHostSSHDir, "SSH directory and private keys")
	checkItem(".gnupg", policy.AllowGPG, "GPG keyrings and private secrets")
	checkItem(".kube", policy.AllowKube, "Kubernetes cluster credentials")
	checkItem(".docker", policy.AllowDocker, "Docker registry authentication tokens")
	checkItem(".npmrc", policy.AllowNpmrc, "NPM registry token config")

	if os.Getenv("SSH_AUTH_SOCK") != "" && policy.AllowSSHAgent {
		audit.Shared = append(audit.Shared, "SSH_AUTH_SOCK (SSH Agent socket forwarding - no private keys exposed)")
	}

	return audit
}

// FindHostHome determines the real host home directory dynamically without hardcoded usernames.
func FindHostHome() string {
	if v := os.Getenv("NEXUS_REAL_HOME"); v != "" {
		if st, err := os.Stat(v); err == nil && st.IsDir() {
			return v
		}
	}
	if v := os.Getenv("AI_REAL_HOME"); v != "" {
		if st, err := os.Stat(v); err == nil && st.IsDir() {
			return v
		}
	}
	if v := os.Getenv("USERPROFILE"); v != "" {
		v = config.StripProfileSandboxPath(v)
		if st, err := os.Stat(v); err == nil && st.IsDir() {
			return v
		}
	}
	// HOME is the profile sandbox home on every platform Nexus isolates, but
	// Windows tools (Git Bash, MSYS, Node) also expose it as the host home
	// candidate. Strip the sandbox prefix exactly like USERPROFILE so both
	// platforms resolve the same real host home.
	if v := os.Getenv("HOME"); v != "" {
		v = config.StripProfileSandboxPath(v)
		if st, err := os.Stat(v); err == nil && st.IsDir() {
			return v
		}
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		h = config.StripProfileSandboxPath(h)
		if st, err := os.Stat(h); err == nil && st.IsDir() {
			return h
		}
	}
	if d, p := os.Getenv("HOMEDRIVE"), os.Getenv("HOMEPATH"); d != "" && p != "" {
		full := filepath.Join(d, p)
		if st, err := os.Stat(full); err == nil && st.IsDir() {
			return full
		}
	}
	if u := os.Getenv("USERNAME"); u != "" {
		p := filepath.Join(`C:\Users`, u)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	if u := os.Getenv("USER"); u != "" {
		p := filepath.Join("/home", u)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}

// ApplyIsolation links allowed files and cleans disallowed links from a profile home.
func ApplyIsolation(profileHome string, policy Policy) error {
	return applyIsolation(profileHome, policy, nil)
}

// ApplyIsolationPreservingConfigDirs applies the isolation policy while
// preserving named, populated profile-owned directories below ~/.config.
// Empty or missing directories still receive the host config through the
// normal sharing policy.
func ApplyIsolationPreservingConfigDirs(profileHome string, policy Policy, configDirs ...string) error {
	preservedConfigDirs := make(map[string]struct{}, len(configDirs))
	for _, name := range configDirs {
		if name != "" && filepath.Base(name) == name {
			preservedConfigDirs[name] = struct{}{}
		}
	}
	return applyIsolation(profileHome, policy, preservedConfigDirs)
}

func applyIsolation(profileHome string, policy Policy, preservedConfigDirs map[string]struct{}) error {
	hostHome := FindHostHome()
	if hostHome == "" || profileHome == "" || hostHome == profileHome {
		return nil
	}

	syncLink := func(name string, allow bool) {
		src := filepath.Join(hostHome, name)
		dst := filepath.Join(profileHome, name)

		if !allow {
			if fi, err := os.Lstat(dst); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				_ = os.Remove(dst)
			}
			return
		}

		linkHostEntry(src, dst)
	}

	syncLink(".gitconfig", policy.AllowGitConfig)
	syncLink(".git-credentials", policy.AllowGitCreds)
	syncLink(".ssh", policy.AllowHostSSHDir)
	syncLink(".gnupg", policy.AllowGPG)
	syncLink(".kube", policy.AllowKube)
	syncLink(".docker", policy.AllowDocker)
	syncLink(".npmrc", policy.AllowNpmrc)

	if policy.Preset != model.IsolationStrict {
		hostConfig := filepath.Join(hostHome, ".config")
		profileConfig := filepath.Join(profileHome, ".config")
		_ = os.MkdirAll(profileConfig, 0700)
		if entries, err := os.ReadDir(hostConfig); err == nil {
			for _, e := range entries {
				name := e.Name()
				if name == "ai-cli" || name == "ai-manager" {
					continue
				}
				if !shareHostConfigEntry(name, preservedConfigDirs, false) {
					unlinkHostConfigEntry(profileConfig, hostConfig, name)
					continue
				}
				src := filepath.Join(hostConfig, name)
				dst := filepath.Join(profileConfig, name)
				if _, preserve := preservedConfigDirs[name]; preserve {
					// Provider config trees may contain large dependencies. Seed an
					// empty directory once, then preserve its profile-owned contents
					// on later launches instead of copying them before IPC startup.
					if existing, statErr := os.Lstat(dst); statErr == nil && existing.IsDir() && existing.Mode()&os.ModeSymlink == 0 {
						if entries, readErr := os.ReadDir(dst); readErr == nil && len(entries) > 0 {
							continue
						}
					}
					_ = SafeLinkOrCopy(src, dst)
					continue
				}
				linkHostEntry(src, dst)
			}
		}
		unlinkHostConfigLinks(profileConfig, hostConfig, preservedConfigDirs, false)
		shareHostCaches(profileHome, hostHome)
	} else {
		profileConfig := filepath.Join(profileHome, ".config")
		unlinkHostConfigLinks(profileConfig, filepath.Join(hostHome, ".config"), preservedConfigDirs, true)
		unlinkHostCacheLinks(profileHome, hostHome)
	}

	return nil
}

// sensitiveHostConfigEntries are directories under ~/.config that store
// account credentials, browser sessions, API tokens or other authentication
// state. They must never be linked into an isolated profile home: each
// account keeps its own auth. Entries are matched by exact name because
// Linux and macOS are case-sensitive.
var sensitiveHostConfigEntries = map[string]struct{}{
	".wrangler":                 {},
	"@ai-workspace":             {},
	"ai.opencode.desktop":       {},
	"AionUi":                    {},
	"antigravity":               {},
	"Antigravity":               {},
	"Antigravity IDE":           {},
	"Calango Desktop":           {},
	"calango":                   {},
	"chromium":                  {},
	"Code":                      {},
	"Codex":                     {},
	"configstore":               {},
	"cursor":                    {},
	"Cursor":                    {},
	"cursor-manager":            {},
	"Electron":                  {},
	"gh":                        {},
	"GitHub":                    {},
	"github-copilot":            {},
	"google-chrome":             {},
	"google-chrome-for-testing": {},
	"google-chrome-headless":    {},
	"herdr-app":                 {},
	"Omega":                     {},
	"omega-gitlab":              {},
	"omega-ia-bridge":           {},
	"orca":                      {},
	"zed":                       {},
}

// shareHostConfigEntry reports whether a host ~/.config entry may be exposed
// to an isolated profile. OpenCode config is shared only by the OpenCode
// provider (whose Prepare preserves its own config tree); every other provider
// would inherit OpenCode's gateway token and plugin credentials. Strict preset
// shares no host config entries.
func shareHostConfigEntry(name string, preservedConfigDirs map[string]struct{}, strict bool) bool {
	if strict {
		return false
	}
	if name == "opencode" {
		_, preserved := preservedConfigDirs[name]
		return preserved
	}
	_, sensitive := sensitiveHostConfigEntries[name]
	return !sensitive
}

// unlinkHostConfigEntry removes a profile symlink that points into host
// ~/.config/<name>, leaving profile-owned regular files and directories and
// unrelated symlinks intact.
func unlinkHostConfigEntry(profileConfig, hostConfig, name string) {
	dst := filepath.Join(profileConfig, name)
	if !isLinkTarget(dst, filepath.Join(hostConfig, name)) {
		return
	}
	_ = os.Remove(dst)
}

// unlinkHostConfigLinks removes shared config links that are no longer allowed,
// including links left behind when a profile switches to strict mode. It never
// removes profile-owned files or directories.
func unlinkHostConfigLinks(profileConfig, hostConfig string, preservedConfigDirs map[string]struct{}, strict bool) {
	entries, err := os.ReadDir(profileConfig)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if _, preserve := preservedConfigDirs[name]; preserve && !strict {
			continue
		}
		if shareHostConfigEntry(name, preservedConfigDirs, strict) {
			continue
		}
		dst := filepath.Join(profileConfig, name)
		if isLinkTarget(dst, filepath.Join(hostConfig, name)) {
			_ = os.Remove(dst)
		}
	}
}

// SharedHomeCacheDirs is the strict allowlist of regenerable host cache
// directories exposed to isolated profiles. Entries such as ai-manager,
// antigravity, copilot, Codex, claude-cli-nodejs, gh, google-chrome and
// opencode can contain account credentials or session state and MUST stay
// profile-local.
var SharedHomeCacheDirs = []string{
	"go-build", "go-tmp", "npm", "yarn", "pnpm", "pip", "uv", "node-gyp",
	"golangci-lint", "ms-playwright", "Cypress", "electron", "electron-builder",
	"google-chrome-headless", "node", "bun", "staticcheck", "prisma",
	"puppeteer", "nexus-toolchains", "codex-runtimes", "omega-m2",
	"omega-bridge-electron",
}

// shareHostCaches links only allowlisted, regenerable caches to the host.
// Accounts keep their own auth and configuration; Wine prefixes and Yarn's
// package cache are stored once per machine.
func shareHostCaches(profileHome, hostHome string) {
	if os.Getenv("NEXUS_ISOLATE_BUILD_CACHES") == "1" {
		unlinkHostCacheLinks(profileHome, hostHome)
		return
	}
	hostCache := filepath.Join(hostHome, ".cache")
	profileCache := filepath.Join(profileHome, ".cache")

	// A legacy whole-directory link exposed credential-bearing caches. Replace
	// it with a real directory containing only the allowlisted entries; host
	// files stay untouched.
	if fi, err := os.Lstat(profileCache); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if isLinkTarget(profileCache, hostCache) {
			_ = os.Remove(profileCache)
		} else if target, readErr := os.Readlink(profileCache); readErr == nil {
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(profileCache), target)
			}
			if target == hostCache {
				_ = os.Remove(profileCache)
			}
		}
	}
	_ = os.MkdirAll(profileCache, 0700)
	_ = os.MkdirAll(hostCache, 0700)

	allowed := make(map[string]struct{}, len(SharedHomeCacheDirs))
	for _, name := range SharedHomeCacheDirs {
		allowed[name] = struct{}{}
		src := filepath.Join(hostCache, name)
		dst := filepath.Join(profileCache, name)
		if _, statErr := os.Stat(src); statErr != nil {
			if _, localErr := os.Lstat(dst); localErr == nil {
				// Profile-local allowlisted cache: merge it once into the host
				// and replace it with the canonical link.
				_ = os.MkdirAll(src, 0700)
				linkSharedCacheDir(src, dst)
			}
			continue
		}
		linkSharedCacheDir(src, dst)
	}
	if entries, err := os.ReadDir(profileCache); err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if _, ok := allowed[name]; ok {
				continue
			}
			dst := filepath.Join(profileCache, name)
			if isLinkTarget(dst, filepath.Join(hostCache, name)) {
				_ = os.Remove(dst)
			}
		}
	}

	// Yarn's cache lives below ~/.local/share. Only attach it when the profile
	// already has a ~/.local/share tree (providers that never use it stay clean).
	profileShare := filepath.Join(profileHome, ".local", "share")
	if info, err := os.Lstat(profileShare); err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		hostYarn := filepath.Join(hostHome, ".local", "share", "yarn")
		_ = os.MkdirAll(hostYarn, 0700)
		linkSharedCacheDir(hostYarn, filepath.Join(profileShare, "yarn"))
	}

	// Wine prefixes are machine-wide runtime state, not account state. Link
	// only when the host already has one, so profiles that never use Wine are
	// not given an empty prefix.
	hostWine := filepath.Join(hostHome, ".wine")
	if info, err := os.Stat(hostWine); err == nil && info.IsDir() {
		linkSharedCacheDir(hostWine, filepath.Join(profileHome, ".wine"))
	}
}

// unlinkHostCacheLinks removes only links we own when switching to strict mode.
func unlinkHostCacheLinks(profileHome, hostHome string) {
	hostCache := filepath.Join(hostHome, ".cache")
	profileCache := filepath.Join(profileHome, ".cache")
	if fi, err := os.Lstat(profileCache); err == nil && fi.Mode()&os.ModeSymlink != 0 && isLinkTarget(profileCache, hostCache) {
		_ = os.Remove(profileCache)
	}
	for _, name := range SharedHomeCacheDirs {
		dst := filepath.Join(profileCache, name)
		if isLinkTarget(dst, filepath.Join(hostCache, name)) {
			_ = os.Remove(dst)
		}
	}
	for _, pair := range [][2]string{
		{filepath.Join(hostHome, ".local", "share", "yarn"), filepath.Join(profileHome, ".local", "share", "yarn")},
		{filepath.Join(hostHome, ".wine"), filepath.Join(profileHome, ".wine")},
	} {
		target, dst := pair[0], pair[1]
		if isLinkTarget(dst, target) {
			_ = os.Remove(dst)
		}
	}
}

func isLinkTarget(path, target string) bool {
	got, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(got) {
		got = filepath.Join(filepath.Dir(path), got)
	}
	return filepath.Clean(got) == filepath.Clean(target)
}

// linkSharedCacheDir replaces a profile-local cache dir with a symlink to the
// host cache. Existing profile content is merged into the host first without
// overwriting host entries, matching the one-time manual migration.
func linkSharedCacheDir(src, dst string) {
	if isLinkTarget(dst, src) {
		return
	}
	if fi, err := os.Lstat(dst); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			_ = os.Remove(dst)
		} else if fi.IsDir() {
			if err := mergeDirIntoHost(dst, src); err != nil {
				return
			}
			if err := os.RemoveAll(dst); err != nil {
				return
			}
		} else {
			if err := os.Remove(dst); err != nil {
				return
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return
	}
	_ = os.Symlink(src, dst)
}

// mergeDirIntoHost copies entries missing on the host and keeps host data on
// conflicts. It never follows symlinks in the profile tree.
func mergeDirIntoHost(src, dst string) error {
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == src {
			return nil
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dst, rel)
		if entry.Type()&os.ModeSymlink != 0 {
			if _, statErr := os.Lstat(target); statErr == nil {
				return nil
			}
			link, readErr := os.Readlink(path)
			if readErr != nil {
				return nil
			}
			return os.Symlink(link, target)
		}
		if entry.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if _, statErr := os.Lstat(target); statErr == nil {
			return nil
		}
		if os.Link(path, target) == nil {
			return nil
		}
		return CopyFile(path, target)
	})
}

// linkHostEntry exposes a host entry inside the profile home through a link.
//
// The profile home may already own a real directory at the destination, for
// example an application cache created while the profile was active. A real
// directory cannot be replaced by a link, and the recursive copy fallback
// would duplicate the whole host tree - caches included - on every launch,
// blocking runtime startup. Profile-owned content is preserved instead, and
// an empty directory is replaced so the host entry can be linked.
func linkHostEntry(src, dst string) {
	if fi, err := os.Lstat(dst); err == nil && fi.Mode()&os.ModeSymlink == 0 {
		if fi.IsDir() {
			if entries, readErr := os.ReadDir(dst); readErr != nil || len(entries) > 0 {
				return
			}
		}
		if err := os.Remove(dst); err != nil {
			return
		}
	}
	_ = SafeLinkOrCopy(src, dst)
}
