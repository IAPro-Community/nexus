package extensions

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

func TestMaintenanceExcludesLaunch(t *testing.T) {
	sandbox(t)
	addProfile(t, "claude", "busy")
	m, err := profilepolicy.AdmitExecutionWithOptions("claude", "busy", profilepolicy.AdmissionOptions{Maintenance: true})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Release()
	if a, err := profilepolicy.AdmitExecution("claude", "busy"); err == nil {
		_ = a.Release()
		t.Fatal("launch raced maintenance")
	}
}

func TestMissingPluginCLIAndSharedCache(t *testing.T) {
	host := sandbox(t)
	home := addProfile(t, "codex", "work")
	addProfile(t, "claude", "other")
	file(t, filepath.Join(host, ".codex/plugins/cache/store/demo/1.0/.codex-plugin/plugin.json"), `{"name":"demo","version":"1.0"}`)
	file(t, filepath.Join(host, ".codex/config.toml"), "[plugins.\"demo@store\"]\nenabled = true\n")
	file(t, filepath.Join(host, ".codex/plugins/data/private"), "private")
	plugins := filepath.Join(home, "plugins")
	if err := os.Symlink(filepath.Join(host, ".codex/plugins"), plugins); err != nil {
		t.Skip(err)
	}
	req := selectFirst(t)
	v := preview(t, req)
	if len(v.Actions) != 1 || v.Actions[0].Status != "isolate" {
		t.Fatal(v.Actions)
	}
	if !sharedPluginLink(v.Targets[1]) {
		t.Fatal("preview mutated link")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	outcome, _ := syncPlugin(ctx, v.Targets[1], &v.Items[0], "install", "1.0", "", "")
	if outcome != "unavailable" || !sharedPluginLink(v.Targets[1]) {
		t.Fatal(outcome)
	}
	if dirs, err := filepath.Glob(filepath.Join(filepath.Dir(home), "extensions-interrupted-*")); err != nil || len(dirs) != 0 {
		t.Fatal("empty lookup left backup directories", dirs, err)
	}
	if err := preparePlugins(v.Targets[1]); err != nil {
		t.Fatal(err)
	}
	file(t, filepath.Join(plugins, "partial"), "preserved")
	if !restorePluginLink(v.Targets[1]) || !sharedPluginLink(v.Targets[1]) {
		t.Fatal("could not restore original link")
	}
	dirs, err := filepath.Glob(filepath.Join(filepath.Dir(home), "extensions-interrupted-*"))
	if err != nil || len(dirs) != 1 {
		t.Fatal("missing backup of provider data", dirs, err)
	}
	wantFile(t, filepath.Join(dirs[0], "plugins/partial"), "preserved")
	wantFile(t, filepath.Join(host, ".codex/plugins/data/private"), "private")
}

func TestPluginScopeAndSelector(t *testing.T) {
	host := sandbox(t)
	file(t, filepath.Join(host, ".claude/plugins/installed_plugins.json"), `{"plugins":{"x@abc":[{"scope":"project","version":"1"}],"demo@store":[{"scope":"user","version":"1"}]}}`)
	file(t, filepath.Join(host, ".claude/settings.json"), `{"enabledPlugins":{"demo@store":true,"x@abc":true}}`)
	addProfile(t, "codex", "work")
	addProfile(t, "claude", "work")
	v := preview(t, selectFirst(t))
	if len(v.Actions) != 1 || v.Actions[0].Item != "plugin:claude:demo@store" {
		t.Fatal(v.Actions)
	}
	for _, bad := range []string{"plugin:claude:--yes@fixture", "plugin:codex:demo@../other", "skill:../foo", "skill:synced", "plugin:claude:demo@builtin"} {
		if _, err := itemFor(bad); err == nil {
			t.Fatal(bad)
		}
	}
}

// Opt in to the installed CLIs only with isolated, local marketplaces. No
// profile login or host content is required. Unit tests above run offline.
func TestNativePluginDistribution(t *testing.T) {
	if os.Getenv("NEXUS_EXTENSION_CLI_TEST") != "1" {
		t.Skip("requires installed Claude Code and Codex CLIs")
	}
	for _, provider := range []string{"claude", "codex"} {
		t.Run(provider, func(t *testing.T) {
			sandbox(t)
			marketplace := t.TempDir()
			// Claude's official catalog often leaves version in the plugin
			// manifest rather than repeating it in the marketplace listing.
			entry := `{"name":"demo","source":"./demo"}`
			meta := ".claude-plugin"
			if provider == "codex" {
				meta = ".agents/plugins"
				entry = `{"name":"demo","source":{"source":"local","path":"./demo"},"category":"Productivity","policy":{"installation":"AVAILABLE","authentication":"ON_USE"}}`
			}
			file(t, filepath.Join(marketplace, meta, "marketplace.json"), fmt.Sprintf(`{"name":"fixture","owner":{"name":"Fixture"},"plugins":[%s]}`, entry))
			file(t, filepath.Join(marketplace, "demo", "."+provider+"-plugin/plugin.json"), `{"name":"demo","version":"1.0.0","description":"Fixture"}`)
			bin, err := exec.LookPath(provider)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"origin", "destination"} {
				home := addProfile(t, provider, name)
				if err := os.Remove(filepath.Join(home, "auth.json")); err != nil {
					t.Fatal(err)
				}
				registered := marketplace
				if provider == "claude" {
					// Match the default location of a locally cached Claude catalog.
					registered = filepath.Join(home, ".claude/plugins/marketplaces/fixture")
					if err := os.CopyFS(registered, os.DirFS(marketplace)); err != nil {
						t.Fatal(err)
					}
				}
				cmd := exec.Command(bin, "plugin", "marketplace", "add", registered)
				cmd.Dir = home
				cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "CODEX_HOME=" + home, "CLAUDE_CONFIG_DIR=" + filepath.Join(home, ".claude"), "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1", "DISABLE_AUTOUPDATER=1"}
				if err := cmd.Run(); err != nil {
					t.Fatal(err)
				}
				if name == "origin" {
					target, ok := targetAt(provider, name)
					if !ok {
						t.Fatal(name)
					}
					if _, err := runPlugin(t.Context(), target, pluginCommand(provider, "demo@fixture", "install")...); err != nil {
						t.Fatal(err)
					}
				}
			}
			req := selectFirst(t)
			for id := range req.Policy.Items {
				if !strings.HasSuffix(id, ":demo@fixture") {
					t.Fatal("unexpected plugin")
				}
			}
			v := apply(t, req)
			if len(v.Actions) != 2 || v.Actions[0].Status != "applied" || v.Actions[1].Status != "ready" {
				t.Fatal(v.Actions)
			}
			v = apply(t, Request{Operation: "rollback"})
			if len(v.Actions) != 1 || v.Actions[0].Status != "removed" {
				t.Fatal(v.Actions)
			}
		})
	}
}
