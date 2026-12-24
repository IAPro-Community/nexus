package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/executil"
)

func validVersion(v string) bool { return safeName(v) && v != "unknown" }

type registration struct {
	Source     json.RawMessage `json:"source"`
	Commit     string          `json:"gitCommitSha"`
	Scope      string          `json:"scope"`
	Version    string          `json:"version"`
	ID         string          `json:"id"`
	PluginID   string          `json:"pluginId"`
	Enabled    bool            `json:"enabled"`
	Installed  bool            `json:"installed"`
	AuthPolicy string          `json:"authPolicy"`
}

// Only read installation declarations. A cached download is not evidence of
// activation. No CLI, network request or workspace trust prompt during preview.
func (l *library) plugins(provider, home, id, source string) {
	if provider != "claude" && provider != "codex" {
		return
	}
	if !ordinaryDir(home) {
		return
	}
	record := func(name, version string, enabled bool) {
		key := "plugin:" + provider + ":" + name
		if _, err := itemFor(key); err != nil {
			return
		}
		if enabled && validVersion(version) {
			l.add(key, version, source, "")
			if id != "" {
				l.observed[id][key] = version
			}
		} else if id != "" {
			l.observed[id][key] = "!"
		}
	}
	if provider == "claude" {
		dir, err := privateDir(home, ".claude/plugins", false)
		if err != nil {
			return
		}
		data, err := readFile(filepath.Join(dir, "installed_plugins.json"))
		if err != nil {
			return
		}
		var reg struct {
			Plugins map[string][]registration `json:"plugins"`
		}
		var settings struct {
			Enabled map[string]bool `json:"enabledPlugins"`
		}
		raw, _ := readFile(filepath.Join(home, ".claude", "settings.json"))
		if json.Unmarshal(data, &reg) != nil || json.Unmarshal(raw, &settings) != nil {
			l.warnings = append(l.warnings, source+"/plugins")
			return
		}
		for name, entries := range reg.Plugins {
			for _, e := range entries {
				if e.Scope == "user" {
					record(name, e.Version, settings.Enabled[name])
					if settings.Enabled[name] {
						l.observeClaudeCommit(name, e.Version, e.Commit)
					}
					break
				}
			}
		}
		return
	}
	cfg, _ := readFile(filepath.Join(home, "config.toml"))
	enabled := pluginTables(cfg)
	dir, err := privateDir(home, "plugins/cache", false)
	if err != nil {
		return
	}
	markets, _ := os.ReadDir(dir)
	for _, market := range markets {
		if !market.IsDir() || !safeName(market.Name()) {
			continue
		}
		names, _ := os.ReadDir(filepath.Join(dir, market.Name()))
		for _, name := range names {
			if !name.IsDir() || !safeName(name.Name()) {
				continue
			}
			selector := name.Name() + "@" + market.Name()
			versions, _ := os.ReadDir(filepath.Join(dir, market.Name(), name.Name()))
			for _, version := range versions {
				if !version.IsDir() || !validVersion(version.Name()) {
					continue
				}
				path, err := privateDir(dir, filepath.Join(market.Name(), name.Name(), version.Name(), ".codex-plugin"), false)
				if err != nil {
					continue
				}
				var meta struct{ Name, Version string }
				b, _ := readFile(filepath.Join(path, "plugin.json"))
				if json.Unmarshal(b, &meta) != nil || meta.Name != name.Name() {
					continue
				}
				key := "plugin:codex:" + selector
				// Remote plugins may be managed by a workspace, with no local TOML.
				// Offer them for review but confirm their state via the provider.
				if !enabled[selector] || len(versions) != 1 {
					l.add(key, version.Name(), source+"/cache", "")
					if id != "" {
						l.observed[id][key] = "!"
					}
				} else {
					record(selector, version.Name(), true)
				}
			}
		}
	}
}

var pluginHeader = regexp.MustCompile(`^\[plugins\.["']([^"']+)["']\]\s*(#.*)?$`)
var enabledLine = regexp.MustCompile(`^enabled\s*=\s*true\s*(#.*)?$`)

// Recognize only declarations emitted by the official CLI. Anything more
// elaborate requires confirmation by plugin list, never editing user TOML.
func pluginTables(b []byte) map[string]bool {
	result := map[string]bool{}
	name := ""
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			name = ""
			if m := pluginHeader.FindStringSubmatch(line); m != nil {
				name = m[1]
			}
		} else if name != "" && enabledLine.MatchString(line) {
			result[name] = true
		}
	}
	return result
}

type limitedOutput struct{ buf bytes.Buffer }

func (b *limitedOutput) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > 16<<20 {
		return 0, io.ErrShortBuffer
	}
	return b.buf.Write(p)
}

func runPlugin(ctx context.Context, t Target, args ...string) ([]byte, error) {
	s := spec.MustGet(t.Provider)
	bin, err := s.ResolveBinary()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cmd := executil.CommandContext(ctx, bin, append([]string{"plugin"}, args...)...)
	cmd.Dir = t.home
	// The entire ambient environment may include the source profile's API keys.
	base := []string{"PATH=" + os.Getenv("PATH"), "DISABLE_AUTOUPDATER=1", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1"}
	for _, k := range []string{"SystemRoot", "WINDIR", "PATHEXT", "LANG", "TMPDIR", "TMP", "TEMP"} {
		if v := os.Getenv(k); v != "" {
			base = append(base, k+"="+v)
		}
	}
	cmd.Env = s.OverlayEnv(base, t.home, filepath.Dir(bin), t.Name)
	var output limitedOutput
	cmd.Stdout = &output
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return output.buf.Bytes(), nil
}

func lookupPlugin(ctx context.Context, t Target, name string) (registration, bool, error) {
	args := []string{"list", "--json"}
	if t.Provider == "codex" {
		_, market, _ := strings.Cut(name, "@")
		args = append(args, "--marketplace", market)
	}
	b, err := runPlugin(ctx, t, args...)
	if err != nil {
		return registration{}, false, err
	}
	var list []registration
	if t.Provider == "codex" {
		var result struct {
			Installed []registration `json:"installed"`
		}
		if json.Unmarshal(b, &result) != nil || result.Installed == nil {
			return registration{}, false, ErrInvalid
		}
		list = result.Installed
	} else if json.Unmarshal(b, &list) != nil || list == nil {
		return registration{}, false, ErrInvalid
	}
	for _, p := range list {
		if (t.Provider == "claude" && p.ID == name && p.Scope == "user") || (t.Provider == "codex" && p.PluginID == name && p.Installed) {
			return p, true, nil
		}
	}
	return registration{}, false, nil
}

func pluginCommand(provider, name, action string) []string {
	if provider == "codex" {
		op := "add"
		if action == "remove" {
			op = "remove"
		}
		return []string{op, name, "--json"}
	}
	op := "install"
	switch action {
	case "remove":
		op = "uninstall"
	case "update":
		op = "update"
	}
	args := []string{op, name, "--scope", "user", "--json"}
	if action == "remove" {
		args = append(args, "--keep-data")
	}
	return args
}

// Both CLIs install by marketplace selector, not by version. Decline an
// unpinned upgrade when the catalog cannot confirm the reviewed version.
func availableVersion(ctx context.Context, t Target, name, want, pin string) bool {
	args := []string{"list", "--available", "--json"}
	if t.Provider == "codex" {
		_, market, _ := strings.Cut(name, "@")
		args = append(args, "--marketplace", market)
	}
	raw, err := runPlugin(ctx, t, args...)
	if err != nil {
		return false
	}
	var result struct{ Available []registration }
	if json.Unmarshal(raw, &result) != nil {
		return false
	}
	for _, entry := range result.Available {
		if entry.PluginID == name {
			if entry.Version == "" && t.Provider == "claude" {
				return claudeSourceMatches(t.home, entry, want, pin)
			}
			return entry.Version == want
		}
	}
	return false
}

func syncPlugin(ctx context.Context, t Target, i *Item, action, want, previous, pin string) (outcome string, modified bool) {
	linked := sharedPluginLink(t)
	if err := preparePlugins(t); err != nil {
		return "blocked", false
	}
	if linked {
		defer func() {
			if !modified && !restorePluginLink(t) {
				outcome = "blocked"
			}
		}()
	}
	old, exists, err := lookupPlugin(ctx, t, i.Name)
	if err != nil {
		return "unavailable", false
	}
	if exists && !old.Enabled {
		return "disabled", false
	}
	if action == "remove" && !exists {
		return "removed", true
	}
	if exists && old.Version == want && action != "remove" {
		if old.AuthPolicy == "ON_INSTALL" {
			return "authorization", false
		}
		return "ready", false
	}
	if exists && (previous == "" || previous != old.Version) {
		return "conflict", false
	}
	if exists && action != "remove" {
		action = "update"
	}
	if action != "remove" && !availableVersion(ctx, t, i.Name, want, pin) {
		return "unverified", false
	}
	if _, err = runPlugin(ctx, t, pluginCommand(t.Provider, i.Name, action)...); err != nil {
		return "unavailable", false
	}
	current, present, err := lookupPlugin(ctx, t, i.Name)
	if err != nil {
		return "unverified", false
	}
	if action == "remove" {
		if !present {
			return "removed", true
		}
		return "unverified", false
	}
	if !present || !current.Enabled || current.Version != want {
		return "unverified", false
	}
	if current.AuthPolicy == "ON_INSTALL" {
		return "authorization", true
	}
	return "applied", true
}
