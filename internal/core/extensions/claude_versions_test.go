package extensions

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClaudeLocalSourceNeedsExactPrivateManifest(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".claude/plugins")
	catalog := filepath.Join(dir, "marketplaces", "official")
	file(t, filepath.Join(dir, "known_marketplaces.json"), fmt.Sprintf(`{"official":{"installLocation":%q}}`, catalog))
	plugin := filepath.Join(catalog, "plugins/demo/.claude-plugin/plugin.json")
	file(t, plugin, `{"name":"demo","version":"1.2.3"}`)
	entry := registration{PluginID: "demo@official", Source: json.RawMessage(`"./plugins/demo"`)}
	if !claudeSourceMatches(home, entry, "1.2.3", "") || claudeSourceMatches(home, entry, "2.0", "") {
		t.Fatal("expected exact metadata match")
	}
	for _, bad := range []string{`"../demo"`, `"./../demo"`, `"/plugins/demo"`, `"./a/../plugins/demo"`, `null`, `{"source":"url","sha":"abc"}`} {
		altered := entry
		altered.Source = json.RawMessage(bad)
		if claudeSourceMatches(home, altered, "1.2.3", "abc") {
			t.Fatal(bad)
		}
	}
	entry.PluginID = "other@official"
	if claudeSourceMatches(home, entry, "1.2.3", "") {
		t.Fatal("wrong name accepted")
	}
	external := t.TempDir()
	file(t, filepath.Join(external, ".claude-plugin/plugin.json"), `{"name":"other","version":"1.2.3"}`)
	if err := os.Symlink(external, filepath.Join(catalog, "plugins/other")); err == nil {
		entry.Source = json.RawMessage(`"./plugins/other"`)
		if claudeSourceMatches(home, entry, "1.2.3", "") {
			t.Fatal("followed a linked source")
		}
	}
}

func TestClaudeSourcePinBoundToApproval(t *testing.T) {
	host := sandbox(t)
	sha := strings.Repeat("a", 40)
	other := strings.Repeat("b", 40)
	selector := "demo@official"
	id := "plugin:claude:" + selector
	install := func(home, commit string) {
		file(t, filepath.Join(home, ".claude/plugins/installed_plugins.json"), fmt.Sprintf(`{"plugins":{"demo@official":[{"scope":"user","version":"2.0","gitCommitSha":%q}]}}`, commit))
		file(t, filepath.Join(home, ".claude/settings.json"), `{"enabledPlugins":{"demo@official":true}}`)
	}
	install(host, sha)
	req := selectFirst(t)
	first := preview(t, req)
	install(host, other)
	if preview(t, req).Token == first.Token {
		t.Fatal("commit changed without invalidating preview")
	}
	install(host, sha)
	apply(t, req)
	l, err := load()
	if err != nil {
		t.Fatal(err)
	}
	pin := l.state.ClaudePins[id+"|2.0"]
	entry := registration{PluginID: selector, Source: json.RawMessage(fmt.Sprintf(`{"source":"url","sha":%q}`, sha))}
	if pin != sha || !claudeSourceMatches(host, entry, "2.0", pin) || claudeSourceMatches(host, entry, "2.0", other) {
		t.Fatal("wrong commit accepted or pin lost")
	}
	install(addProfile(t, "claude", "other"), other)
	if err := l.scan("", "", true); err != nil {
		t.Fatal(err)
	}
	l.approveClaudePins(l.state.Policy)
	if len(l.state.ClaudePins) != 0 {
		t.Fatal("ambiguous commit was approved")
	}
}
