package extensions

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

func actionable(a Action) bool { return a.Status != "ready" && a.Status != "conflict" }

// A missing marketplace or explicit provider decision needs user attention.
// Don't repeatedly isolate a linked cache or launch login prompts in the watcher.
func (l *library) needsReview(a Action) string {
	for _, last := range l.state.Last {
		if last.Item == a.Item && last.Target == a.Target {
			switch last.Status {
			case "disabled", "authorization", "unverified", "unavailable", "blocked":
				return last.Status
			}
		}
	}
	return ""
}

func (l *library) applyTarget(ctx context.Context, t Target, v *View, automatic, localOnly bool) error {
	var actions []*Action
	for j := range v.Actions {
		a := &v.Actions[j]
		if a.Target == t.ID && actionable(*a) {
			if i, _ := itemFor(a.Item); automatic && i.Provider != "" {
				if status := l.needsReview(*a); status != "" {
					a.Status = status
					continue
				}
				if localOnly {
					a.Status = "pending"
					continue
				}
			}
			actions = append(actions, a)
		}
	}
	if len(actions) == 0 {
		return nil
	}
	pending := func(code string) {
		for _, a := range actions {
			a.Status = code
		}
	}
	lease, err := profilepolicy.AdmitExecutionWithOptions(t.Provider, t.Name, profilepolicy.AdmissionOptions{Maintenance: true})
	if err != nil {
		pending("busy")
		return nil
	}
	defer lease.Release()
	current, valid := targetAt(t.Provider, t.Name)
	cfg, err := config.LoadConfig()
	if err != nil || cfg.Disabled[t.Provider][t.Name] || !valid || current != t {
		pending("blocked")
		return nil
	}
	if t.Provider == "codex" {
		lock, ok, err := codex.TryAcquireMaintenanceLock(t.home)
		if err != nil || !ok {
			pending("busy")
			return nil
		}
		defer lock.Release()
	}
	owned := l.state.Owned[t.ID]
	if owned == nil {
		owned = map[string]receipt{}
		l.state.Owned[t.ID] = owned
	}
	if t.Provider == "codex" {
		defer func() {
			for id := range owned {
				if strings.HasPrefix(id, "skill:") {
					return
				}
			}
			if marker := codex.ManagedSkillsMarker(t.home); ordinaryDir(marker) {
				_ = os.Remove(marker)
			}
		}()
	}
	for _, a := range actions {
		if err := ctx.Err(); err != nil {
			return err
		}
		item, err := itemFor(a.Item)
		if err != nil {
			return err
		}
		key := t.ID + "|" + a.Item
		if j, ok := l.state.Journal[key]; ok {
			if err := l.recoverSkill(t, item, j); err != nil {
				a.Status = "blocked"
				continue
			}
			delete(l.state.Journal, key)
			if err := l.save(); err != nil {
				return err
			}
			a.Status = "pending"
			continue
		}
		before := owned[item.ID]
		remove := a.Status == "remove"
		want := v.Policy.Items[item.ID].Digest
		if item.Provider != "" {
			pin := l.state.ClaudePins[item.ID+"|"+want]
			status, changed := syncPlugin(ctx, t, item, a.Status, want, before.Digest, pin)
			a.Status = status
			if !changed {
				continue
			}
		} else {
			status, original := l.skill(t, item, a.Status, want, before)
			a.Status = status
			if _, ok := l.state.Journal[key]; ok && status == "blocked" {
				continue
			}
			delete(l.state.Journal, key)
			delete(l.state.Replacements, key)
			if status != "applied" && status != "removed" {
				continue
			}
			before.Original = original
		}
		if remove {
			delete(owned, a.Item)
		} else {
			if before.Digest == "" {
				before.Since = l.state.Revision
			}
			before.Digest = want
			owned[a.Item] = before
		}
		if err := l.save(); err != nil {
			return err
		}
	}
	return nil
}

func (l *library) skill(t Target, item *Item, action, want string, before receipt) (string, string) {
	dir, err := privateDir(t.home, t.destination(), true)
	if err != nil {
		return "blocked", ""
	}
	dst := filepath.Join(dir, item.Name)
	old := l.observed[t.ID][item.ID]
	// Atomic rename within the same filesystem. A hidden previous directory is
	// recoverable if the process was interrupted between renames.
	backup := filepath.Join(dir, ".nexus-backup-"+item.Name)
	if _, err := os.Lstat(backup); !os.IsNotExist(err) {
		return "blocked", ""
	}
	if old != "" {
		actual, e := packageTree(dst, "")
		if e != nil || actual != old {
			return "conflict", ""
		}
		if e = l.snapshot(dst, old); e != nil {
			return "blocked", ""
		}
		if before.Digest == "" {
			before.Original = old
		}
	} else if _, e := os.Lstat(dst); !os.IsNotExist(e) {
		return "blocked", ""
	}
	if action == "remove" {
		want = before.Original
	}
	if want != "" && !digestRE.MatchString(want) {
		return "blocked", ""
	}
	if t.Provider == "codex" && action != "remove" {
		marker := codex.ManagedSkillsMarker(t.home)
		if err := os.Mkdir(marker, 0700); err != nil && !ordinaryDir(marker) {
			return "blocked", ""
		}
	}
	if l.state.Journal == nil {
		l.state.Journal = map[string]journalEntry{}
	}
	l.state.Journal[t.ID+"|"+item.ID] = journalEntry{Target: t.ID, Item: item.ID, Previous: old, Want: want, Original: before.Original, Remove: action == "remove"}
	if l.save() != nil {
		return "blocked", ""
	}
	if old != "" {
		if err = os.Rename(dst, backup); err != nil {
			return "blocked", ""
		}
	}
	if want != "" {
		packages, e := privateDir(l.dir, "packages", false)
		if e != nil || copyChecked(filepath.Join(packages, want), dir, item.Name, want) != nil {
			if old != "" {
				_ = os.Rename(backup, dst)
			}
			return "blocked", ""
		}
	}
	if old != "" {
		if err := os.RemoveAll(backup); err != nil {
			return "blocked", ""
		}
	}
	if action == "remove" {
		return "removed", ""
	}
	return "applied", before.Original
}

// Legacy Codex installs sometimes point the complete plugin tree at the host.
// Preserve the link itself outside CODEX_HOME; never copy caches or plugin data.
func preparePlugins(t Target) error {
	base := t.home
	if t.Provider == "claude" {
		dir, err := privateDir(t.home, ".claude", true)
		if err != nil {
			return err
		}
		base = dir
	}
	for _, file := range []string{"config.toml", "settings.json", "auth.json", ".credentials.json", ".claude.json"} {
		fi, err := os.Lstat(filepath.Join(base, file))
		if err == nil && !fi.Mode().IsRegular() {
			return ErrInvalid
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	plugins := filepath.Join(base, "plugins")
	if fi, err := os.Lstat(plugins); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if t.Provider != "codex" {
			return ErrInvalid
		}
		target, err := filepath.EvalSymlinks(plugins)
		host := filepath.Join(config.BaseHome(), ".codex", "plugins")
		if err != nil || target != host {
			return ErrInvalid
		}
		backup := filepath.Join(filepath.Dir(t.home), "extensions-legacy-plugins")
		if _, err = os.Lstat(backup); !os.IsNotExist(err) {
			return ErrInvalid
		}
		if err = os.Rename(plugins, backup); err != nil {
			return err
		}
		if err = os.Mkdir(plugins, 0700); err != nil {
			_ = os.Rename(backup, plugins)
			return err
		}
	}
	if _, err := privateDir(base, "plugins", true); err != nil {
		return err
	}
	return filepath.WalkDir(plugins, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return ErrInvalid
		}
		return nil
	})
}

func sharedPluginLink(t Target) bool {
	if t.Provider != "codex" {
		return false
	}
	fi, err := os.Lstat(filepath.Join(t.home, "plugins"))
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

// If the marketplace is unavailable, preserve any provider-created files in a
// private directory and reinstate the original link. Never write through it.
func restorePluginLink(t Target) bool {
	parent := filepath.Dir(t.home)
	backup := filepath.Join(parent, "extensions-legacy-plugins")
	plugins := filepath.Join(t.home, "plugins")
	// Failed catalog lookups commonly leave an empty private directory.
	// Remove it only when empty. Preserve anything the provider created.
	if ordinaryDir(plugins) && os.Remove(plugins) == nil {
		return os.Rename(backup, plugins) == nil
	}
	dir, err := os.MkdirTemp(parent, "extensions-interrupted-*")
	if err != nil {
		return false
	}
	if os.Rename(plugins, filepath.Join(dir, "plugins")) != nil {
		_ = os.Remove(dir)
		return false
	}
	return os.Rename(backup, plugins) == nil
}

// Finish a committed rename or restore the previous bytes after an interrupted
// swap. An unknown directory is never overwritten or deleted during recovery.
func (l *library) recoverSkill(t Target, item *Item, j journalEntry) error {
	if item.Provider != "" || j.Target != t.ID || item.ID != j.Item {
		return ErrInvalid
	}
	dir, err := privateDir(t.home, t.destination(), false)
	if err != nil {
		return err
	}
	dst := filepath.Join(dir, item.Name)
	backup := filepath.Join(dir, ".nexus-backup-"+item.Name)
	read := func(path string) (string, error) {
		if _, e := os.Lstat(path); os.IsNotExist(e) {
			return "", nil
		}
		return packageTree(path, "")
	}
	current, err := read(dst)
	if err != nil {
		return err
	}
	old, err := read(backup)
	if err != nil {
		return err
	}
	if old != "" && old != j.Previous {
		return ErrStale
	}
	switch {
	case current == j.Want:
		if old != "" {
			if err = os.RemoveAll(backup); err != nil {
				return err
			}
		}
		if j.Remove {
			delete(l.state.Owned[t.ID], j.Item)
		} else {
			since := l.state.Owned[t.ID][j.Item].Since
			if since == 0 {
				since = l.state.Revision
			}
			l.state.Owned[t.ID][j.Item] = receipt{Digest: j.Want, Original: j.Original, Since: since}
		}
	case current == "" && old != "":
		return os.Rename(backup, dst)
	case current != j.Previous || old != "":
		return ErrStale
	}
	return nil
}
