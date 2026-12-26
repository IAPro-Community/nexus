package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

var roots = map[string][]string{
	"claude":   {".claude/skills"},
	"codex":    {".agents/skills", "skills", ".codex/skills"},
	"agy":      {".agents/skills", ".gemini/config/skills", ".gemini/antigravity-cli/skills", ".gemini/skills"},
	"gemini":   {".agents/skills", ".gemini/skills"},
	"cursor":   {".agents/skills", ".cursor/skills"},
	"opencode": {".agents/skills", ".config/opencode/skills", ".claude/skills"},
}

func load() (*library, error) {
	data, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	l := &library{dir: filepath.Join(data, "extensions"), state: defaults(), items: map[string]*Item{}, observed: map[string]map[string]string{}}
	if _, err := os.Lstat(l.dir); err == nil && !ordinaryDir(l.dir) {
		return nil, ErrInvalid
	}
	b, err := readFile(filepath.Join(l.dir, "state.json"))
	if err == nil {
		l.state = manifest{}
		if json.Unmarshal(b, &l.state) != nil || l.state.Schema != 1 || l.state.Policy.Items == nil || l.state.Owned == nil {
			return nil, ErrInvalid
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return l, nil
}

func (l *library) save() error { return writeJSON(filepath.Join(l.dir, "state.json"), l.state) }

func targetAt(provider, name string) (Target, bool) {
	data, err := config.DataDir()
	if err != nil || !slices.Contains(providers, provider) || config.ValidateProfileName(name) != nil {
		return Target{}, false
	}
	root, err := privateDir(data, filepath.Join("profiles", provider, name), false)
	if err != nil {
		return Target{}, false
	}
	b, err := readFile(filepath.Join(root, "profile.json"))
	var p model.Profile
	if err != nil || json.Unmarshal(b, &p) != nil || p.Provider != provider || p.Name != name || p.Disabled || p.MonitoringOnly {
		return Target{}, false
	}
	if profilepolicy.CheckExecution(provider, name) != nil {
		return Target{}, false
	}
	home, err := privateDir(root, "home", false)
	if err != nil {
		return Target{}, false
	}
	scope, ok := usagegen.ReadGeneration(provider, name)
	key := hash([]string{provider, name, p.CreatedAt.String()})
	if ok && scope.AccountID != "" {
		key = hash([]string{provider, scope.AccountID})
	}
	return Target{ID: provider + ":" + key[:24], Name: name, Provider: provider, home: home, generation: scope.IdentityVersion}, true
}

func (l *library) scan(onlyProvider, onlyName string, full bool) error {
	data, err := config.DataDir()
	if err != nil {
		return err
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}
	if full {
		host := config.BaseHome()
		for _, rel := range []string{".agents/skills", ".claude/skills", ".codex/skills", ".nexus/skills", ".gemini/config/skills", ".gemini/skills", ".gemini/antigravity-cli/skills", ".cursor/skills", ".config/opencode/skills"} {
			l.skills(host, rel, "", "~/"+rel)
		}
		l.plugins("claude", host, "", "~/.claude")
		l.plugins("codex", filepath.Join(host, ".codex"), "", "~/.codex")
	}
	for _, provider := range providers {
		if onlyProvider != "" && onlyProvider != provider {
			continue
		}
		entries, err := os.ReadDir(filepath.Join(data, "profiles", provider))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		for _, e := range entries {
			if !e.IsDir() || (onlyName != "" && onlyName != e.Name()) || cfg.Disabled[provider][e.Name()] {
				continue
			}
			t, ok := targetAt(provider, e.Name())
			if !ok {
				continue
			}
			l.targets = append(l.targets, t)
			if !full && !l.state.Policy.includes(t) {
				continue
			}
			source := provider + ":" + t.Name
			l.observed[t.ID] = map[string]string{}
			for _, rel := range roots[provider] {
				if !full && rel != t.destination() {
					continue
				}
				l.skills(t.home, rel, t.ID, source+"/"+rel)
			}
			l.plugins(provider, t.home, t.ID, source)
		}
	}
	return nil
}

func (l *library) skills(home, rel, id, source string) {
	dir, err := privateDir(home, rel, false)
	if err != nil {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for i, e := range entries {
		if i >= 512 {
			l.warnings = append(l.warnings, source)
			break
		}
		if !safeName(e.Name()) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if !e.IsDir() {
			if e.Type()&os.ModeSymlink != 0 {
				l.warnings = append(l.warnings, source+"/"+e.Name())
			}
			continue
		}
		if _, err := os.Lstat(filepath.Join(path, "SKILL.md")); os.IsNotExist(err) {
			continue
		}
		digest, err := packageTree(path, "")
		if err != nil {
			l.warnings = append(l.warnings, source+"/"+e.Name())
			continue
		}
		key := "skill:" + e.Name()
		l.add(key, digest, source, path)
		if id != "" && rel == roots[strings.SplitN(id, ":", 2)[0]][0] {
			l.observed[id][key] = digest
		}
	}
}

func itemFor(id string) (*Item, error) {
	parts := strings.Split(id, ":")
	if len(parts) == 2 && parts[0] == "skill" && safeName(parts[1]) {
		return &Item{ID: id, Name: parts[1], Kind: "skill"}, nil
	}
	if len(parts) == 3 && parts[0] == "plugin" && (parts[1] == "claude" || parts[1] == "codex") {
		name, market, ok := strings.Cut(parts[2], "@")
		if ok && safeName(name) && safeName(market) && market != "builtin" && market != "skills-dir" {
			return &Item{ID: id, Name: parts[2], Kind: "plugin", Provider: parts[1]}, nil
		}
	}
	return nil, ErrInvalid
}

func (l *library) add(id, digest, source, path string) {
	item := l.items[id]
	if item == nil {
		var err error
		item, err = itemFor(id)
		if err != nil {
			return
		}
		l.items[id] = item
	}
	for i, v := range item.Variants {
		if v.Digest == digest {
			if !slices.Contains(v.Sources, source) {
				item.Variants[i].Sources = append(v.Sources, source)
			}
			return
		}
	}
	v := Variant{Digest: digest, Sources: []string{source}, path: path}
	if item.Provider != "" {
		v.Version = digest
	}
	item.Variants = append(item.Variants, v)
}

func (l *library) view(p Policy) View {
	v := View{Revision: l.state.Revision, Policy: p, Targets: l.targets, History: l.state.History, CanRollback: l.state.Previous != nil, Warnings: l.warnings}
	for _, i := range l.items {
		v.Items = append(v.Items, *i)
	}
	sort.Slice(v.Items, func(i, j int) bool { return v.Items[i].ID < v.Items[j].ID })
	return v
}

func (p Policy) includes(t Target) bool {
	return slices.Contains(p.Providers, t.Provider) && !slices.Contains(p.Excluded, t.ID)
}

func (l *library) includeStored(p Policy) error {
	for id, c := range p.Items {
		item, err := itemFor(id)
		if err != nil {
			return err
		}
		if item.Provider == "" {
			if !digestRE.MatchString(c.Digest) {
				return ErrInvalid
			}
		} else if !validVersion(c.Digest) {
			return ErrInvalid
		}
		l.add(id, c.Digest, "nexus", filepath.Join(l.dir, "packages", c.Digest))
	}
	return nil
}
