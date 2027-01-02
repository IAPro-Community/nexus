package extensions

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
)

var claudeCommitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Remember only complete commit IDs from active user installs. If accounts
// disagree about a version, neither commit is sufficient proof for a new one.
func (l *library) observeClaudeCommit(selector, version, commit string) {
	id := "plugin:claude:" + selector
	if l.items[id] == nil || !validVersion(version) || !claudeCommitRE.MatchString(commit) {
		return
	}
	if l.claudeCommits == nil {
		l.claudeCommits = make(map[string]string)
	}
	key := id + "|" + version
	if old, seen := l.claudeCommits[key]; seen && old != commit {
		commit = ""
	}
	l.claudeCommits[key] = commit
}

// Only a confirmed preview may bind a catalog commit to a selected version.
// The background worker never learns a new pin from another account.
func (l *library) approveClaudePins(policy Policy) {
	pins := make(map[string]string)
	for id, choice := range policy.Items {
		key := id + "|" + choice.Digest
		if commit := l.claudeCommits[key]; commit != "" {
			pins[key] = commit
		}
	}
	l.state.ClaudePins = pins
}

// Claude may omit version in "plugin list --available". Accept a pinned
// source or a matching manifest inside the target's own registered marketplace.
// Never follow an arbitrary catalog path or invoke the plugin to get its version.
func claudeSourceMatches(home string, entry registration, want, pin string) bool {
	name, market, ok := strings.Cut(entry.PluginID, "@")
	if !ok || !safeName(name) || !safeName(market) || !validVersion(want) {
		return false
	}
	var git struct{ Source, SHA string }
	if json.Unmarshal(entry.Source, &git) == nil {
		return (git.Source == "url" || git.Source == "github") && claudeCommitRE.MatchString(pin) && git.SHA == pin
	}
	var rel string
	if json.Unmarshal(entry.Source, &rel) != nil || !strings.HasPrefix(rel, "./") {
		return false
	}
	rel = strings.TrimPrefix(rel, "./")
	if !filepath.IsLocal(rel) || filepath.ToSlash(filepath.Clean(rel)) != rel {
		return false
	}
	dir, err := privateDir(home, ".claude/plugins", false)
	if err != nil {
		return false
	}
	catalog, err := privateDir(dir, filepath.Join("marketplaces", market), false)
	if err != nil {
		return false
	}
	var known map[string]struct{ InstallLocation string }
	b, err := readFile(filepath.Join(dir, "known_marketplaces.json"))
	if err != nil || json.Unmarshal(b, &known) != nil || filepath.Clean(known[market].InstallLocation) != catalog {
		return false
	}
	meta, err := privateDir(catalog, filepath.Join(rel, ".claude-plugin"), false)
	if err != nil {
		return false
	}
	var plugin struct{ Name, Version string }
	b, err = readFile(filepath.Join(meta, "plugin.json"))
	return err == nil && json.Unmarshal(b, &plugin) == nil && plugin.Name == name && plugin.Version == want
}
