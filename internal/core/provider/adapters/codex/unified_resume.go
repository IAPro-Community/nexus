package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// UnifiedResumeSession is a read-only description of one local Codex thread.
// Source paths and account IDs remain local and are rechecked before use.
type UnifiedResumeSession struct {
	ID                string
	Title             string
	Workspace         string
	Account           string
	Profile           string
	UpdatedAt         time.Time
	UnavailableReason string
	SourcePath        string
	SourceHome        string
	AccountID         string
	// Automation marks scripted runs and subagent threads.
	Automation bool
	// Diverged means accounts continued this conversation separately; only
	// Profile holds the latest version.
	Diverged bool
}

type resumeSource struct {
	home      string
	profile   string
	accountID string
	email     string
	active    bool
	host      bool
}

type resumeCandidate struct {
	UnifiedResumeSession
	imported bool
	active   bool
	creator  string
}

// ListUnifiedResumeSessions reads all profile and legacy stores without
// creating profiles, copying sessions, or changing authentication state.
func ListUnifiedResumeSessions(ctx context.Context) ([]UnifiedResumeSession, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	homes, err := codexHomes()
	if err != nil {
		return nil, err
	}
	var sources []resumeSource
	for _, home := range homes {
		active := false
		if home.profile != "" {
			var p model.Profile
			if raw, readErr := os.ReadFile(filepath.Join(filepath.Dir(home.path), "profile.json")); readErr == nil {
				_ = json.Unmarshal(raw, &p)
			}
			active = p.Provider == "codex" && p.Name == home.profile && config.ValidateProfileName(p.Name) == nil && !p.Disabled && !cfg.Disabled["codex"][home.profile]
		}
		sources = append(sources, makeResumeSource(home.path, home.profile, active, home.host))
	}

	candidates := make(map[string][]resumeCandidate)
	joined, _ := readSharedStoreState()
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		collectResumeSource(ctx, source, candidates)
	}
	result := make([]UnifiedResumeSession, 0, len(candidates))
	for id, group := range candidates {
		if group[0].creator == "" {
			group[0].creator = joined.Origins[id]
		}
		result = append(result, chooseResumeCandidate(group, sources, cfg.Defaults["codex"]))
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].UpdatedAt.Equal(result[j].UpdatedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func makeResumeSource(home, profile string, active, host bool) resumeSource {
	source := resumeSource{home: home, profile: profile, active: active, host: host}
	for _, path := range []string{filepath.Join(home, "auth.json"), filepath.Join(home, ".codex", "auth.json")} {
		if raw, err := os.ReadFile(path); err == nil && len(raw) > 0 {
			source.accountID, source.email, _, _ = parseCodexAuthBytes(raw)
			break
		}
	}
	return source
}

func collectResumeSource(ctx context.Context, source resumeSource, out map[string][]resumeCandidate) {
	index := readResumeSQLiteIndex(ctx, source.home)
	for _, path := range []string{filepath.Join(source.home, "session_index.jsonl"), filepath.Join(source.home, ".codex", "session_index.jsonl")} {
		entries, _ := readSessionIndexEntries(path)
		for _, entry := range entries {
			previous, ok := index[entry.ID]
			if !ok || indexEntryNewer(entry, previous.sessionIndexEntry) {
				if entry.CWD == "" {
					entry.CWD = previous.CWD
				}
				previous.sessionIndexEntry = entry
				index[entry.ID] = previous
			}
		}
	}
	markers := readCrossAccountSessionIDs(source.home)
	seen := make(map[string]bool)
	for _, root := range sessionRoots(source.home) {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if walkErr != nil || entry == nil || entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if !isRolloutName(entry.Name()) {
				return nil
			}
			id := rolloutSessionID(entry.Name())
			if id == "" {
				return nil
			}
			info, statErr := entry.Info()
			if statErr != nil {
				return nil
			}
			indexed, inIndex := index[id]
			meta := readRolloutMeta(path)
			item := resumeCandidate{UnifiedResumeSession: UnifiedResumeSession{
				ID: id, Workspace: meta.CWD, UpdatedAt: info.ModTime(), Automation: meta.Automation || indexed.automation,
				SourcePath: path, SourceHome: source.home, Profile: source.profile, AccountID: source.accountID, Account: source.email,
			}, imported: markers[id], active: source.active, creator: meta.CreatorID}
			if item.creator == "" {
				item.creator = indexed.creatorID
			}
			if strings.TrimSpace(indexed.ThreadName) == "" {
				item.Title = resumeTitle(path, id)
			}
			if inIndex {
				if strings.TrimSpace(indexed.ThreadName) != "" {
					item.Title = indexed.ThreadName
				}
				if item.Workspace == "" {
					item.Workspace = indexed.CWD
				}
				if t, parseErr := time.Parse(time.RFC3339Nano, indexed.UpdatedAt); parseErr == nil && t.After(item.UpdatedAt) {
					item.UpdatedAt = t
				}
			}
			account := item.creator
			if account == "" {
				account = readRolloutAccountID(path)
			}
			if account != "" {
				if source.host && !strings.EqualFold(account, item.AccountID) {
					item.AccountID, item.Account = account, ""
				} else if item.AccountID != "" && !strings.EqualFold(account, item.AccountID) {
					item.AccountID, item.Account = "", ""
				} else {
					item.AccountID = account
				}
			} else if source.host {
				// The current host login alone cannot identify historical ownership.
				item.AccountID, item.Account = "", ""
			}
			item.active = source.active && source.accountID != "" && strings.EqualFold(source.accountID, item.AccountID)
			out[id] = append(out[id], item)
			seen[id] = true
			return nil
		})
	}
	for id, entry := range index {
		if seen[id] {
			continue
		}
		updated, _ := time.Parse(time.RFC3339Nano, entry.UpdatedAt)
		out[id] = append(out[id], resumeCandidate{UnifiedResumeSession: UnifiedResumeSession{
			ID: id, Title: entry.ThreadName, Workspace: entry.CWD, UpdatedAt: updated, Automation: entry.automation,
			SourceHome: source.home, Profile: source.profile, AccountID: source.accountID, Account: source.email,
		}, imported: markers[id], active: source.active, creator: entry.creatorID})
	}
}

func resumeTitle(path, id string) string {
	title := ""
	if strings.HasSuffix(path, ".zst") {
		return "Codex " + shortSessionTitle(id)
	}
	_ = forEachJSONLFile(path, 100, func(line []byte) error {
		if !bytes.Contains(line, []byte(`"user_message"`)) {
			return nil // Decoding every large line made the list take seconds.
		}
		var event struct {
			Type    string `json:"type"`
			Payload struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"payload"`
		}
		if json.Unmarshal(line, &event) != nil || event.Type != "event_msg" || event.Payload.Type != "user_message" {
			return nil
		}
		if text := strings.TrimSpace(event.Payload.Message); text != "" {
			runes := []rune(strings.Join(strings.Fields(text), " "))
			if len(runes) > 120 {
				runes = runes[:120]
			}
			title = string(runes)
			return errStopJSONL
		}
		return nil
	})
	if title != "" {
		return title
	}
	return "Codex " + shortSessionTitle(id)
}

// chooseResumeCandidate merges the copies of one conversation into a single row:
// the most complete copy, attributed to the account that created it. Any account
// may continue it, so an unknown origin does not make it unavailable.
func chooseResumeCandidate(group []resumeCandidate, sources []resumeSource, defaultProfile string) UnifiedResumeSession {
	byPath := make(map[string]resumeCandidate)
	var paths []string
	for _, item := range group {
		if item.SourcePath != "" {
			byPath[item.SourcePath] = item
			paths = append(paths, item.SourcePath)
		}
	}
	origin := originAccountID(group)
	if len(paths) == 0 {
		item := group[0].UnifiedResumeSession
		item.Account, item.Profile, item.AccountID = unknownOrigin, "", ""
		item.UnavailableReason = "Origem ou arquivo original indisponível"
		return item
	}
	best, diverged := mostCompleteCopy(paths)
	selected := byPath[best].UnifiedResumeSession
	for _, item := range group {
		selected.Automation = selected.Automation || item.Automation
		if selected.Workspace == "" {
			selected.Workspace = item.Workspace
		}
		if item.UpdatedAt.After(selected.UpdatedAt) {
			selected.UpdatedAt = item.UpdatedAt
		}
	}
	selected.AccountID, selected.Account = origin, accountLabel(origin, sources)
	selected.Diverged = diverged
	if diverged {
		// Only an account holding the latest version, or none, can open it.
		if selected.Profile == "" {
			selected.Profile = profileWithoutCopy(group, sources)
		}
		return selected
	}
	for _, item := range group {
		if item.active && item.Profile != "" && strings.EqualFold(item.AccountID, origin) {
			selected.Profile = item.Profile
			return selected
		}
	}
	selected.Profile = profileForAccount(origin, sources, defaultProfile)
	return selected
}

const unknownOrigin = "Desconhecida"

// originAccountID is the account that created the conversation, or "" when the
// copies do not agree on one.
func originAccountID(group []resumeCandidate) string {
	for _, item := range group {
		if item.creator != "" {
			return item.creator
		}
	}
	origin := ""
	for _, item := range group {
		if item.imported || item.SourcePath == "" || item.AccountID == "" {
			continue
		}
		if origin != "" && !strings.EqualFold(origin, item.AccountID) {
			return ""
		}
		origin = item.AccountID
	}
	return origin
}

func profileWithoutCopy(group []resumeCandidate, sources []resumeSource) string {
	for _, source := range sources {
		if source.active && !slices.ContainsFunc(group, func(item resumeCandidate) bool { return item.SourceHome == source.home }) {
			return source.profile
		}
	}
	return ""
}

func accountLabel(accountID string, sources []resumeSource) string {
	if accountID == "" {
		return unknownOrigin
	}
	for _, source := range sources {
		if source.email != "" && strings.EqualFold(source.accountID, accountID) {
			return source.email
		}
	}
	return accountID
}

func profileForAccount(accountID string, sources []resumeSource, defaultProfile string) string {
	found := ""
	for _, source := range sources {
		if accountID == "" || !source.active || !strings.EqualFold(source.accountID, accountID) {
			continue
		}
		if source.profile == defaultProfile {
			return source.profile
		}
		if found == "" {
			found = source.profile
		}
	}
	return found
}
