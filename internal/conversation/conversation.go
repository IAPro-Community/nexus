package conversation

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/agy"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/cursor"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/opencode"
	"github.com/IAPro-Community/nexus/internal/core/session"
	"github.com/IAPro-Community/nexus/internal/profile"
)

type Conversation struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Provider     string    `json:"provider"`
	Profile      string    `json:"profile,omitempty"`
	Workspace    string    `json:"workspace"`
	LastModified time.Time `json:"last_modified"`
	Automation   bool      `json:"automation,omitempty"`
}

// sharedStorePaths are the profile-relative history folders that accounts of a
// provider link to one common location.
var sharedStorePaths = map[string]string{
	"agy":    filepath.Join("home", ".gemini", "antigravity-cli", "conversations"),
	"claude": filepath.Join("home", ".claude", "projects"),
}

// storeKey resolves where a profile's history really lives, or "" when the
// provider has no shareable store or the folder does not exist yet.
func storeKey(data, providerID, profileName string) string {
	rel, ok := sharedStorePaths[providerID]
	if !ok {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(data, "profiles", providerID, profileName, rel))
	if err != nil {
		return ""
	}
	return resolved
}

// listProfiles reads each distinct history store once. Conversations in a store
// used by several accounts carry no profile: any of them can resume it.
func listProfiles(ctx context.Context, data string, adapter provider.ConversationProvider, profiles []model.Profile, workspace string) []model.Session {
	var keys []string
	users := make(map[string]int)
	for _, p := range profiles {
		key := storeKey(data, p.Provider, p.Name)
		keys = append(keys, key)
		if key != "" {
			users[key]++
		}
	}
	var sessions []model.Session
	listed := make(map[string]bool)
	for i, p := range profiles {
		key := keys[i]
		if key != "" && listed[key] {
			continue
		}
		list, err := adapter.ListConversations(ctx, p, workspace)
		if err != nil {
			continue
		}
		if key != "" {
			listed[key] = true
		}
		if users[key] > 1 {
			for j := range list {
				list[j].ProfileID = ""
			}
		}
		sessions = append(sessions, list...)
	}
	return sessions
}

// WithoutAutomation drops sessions started by programs.
func WithoutAutomation(conversations []Conversation) []Conversation {
	out := make([]Conversation, 0, len(conversations))
	for _, c := range conversations {
		if !c.Automation {
			out = append(out, c)
		}
	}
	return out
}

func toConversation(s model.Session) Conversation {
	return Conversation{ID: s.ID, Title: s.Title, Provider: s.ProviderID, Profile: s.ProfileID, Workspace: s.Workspace, LastModified: s.UpdatedAt, Automation: s.Automation}
}

// ListOtherReadOnly keeps the existing non-Codex resume entries available
// while avoiding profile repair or authentication writes during discovery.
func ListOtherReadOnly(ctx context.Context) ([]Conversation, error) {
	data, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	adapters := map[string]provider.ConversationProvider{
		"agy": agy.New(), "claude": claude.New(), "cursor": cursor.New(), "opencode": opencode.New(),
	}
	var sessions []model.Session
	for _, name := range []string{"agy", "claude", "cursor", "opencode"} {
		adapter := adapters[name]
		entries, readErr := os.ReadDir(filepath.Join(data, "profiles", name))
		if readErr != nil && !os.IsNotExist(readErr) {
			return nil, readErr
		}
		var profiles []model.Profile
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			raw, readErr := os.ReadFile(filepath.Join(data, "profiles", name, entry.Name(), "profile.json"))
			var p model.Profile
			if readErr != nil || json.Unmarshal(raw, &p) != nil || p.Provider != name || p.Name != entry.Name() {
				continue
			}
			profiles = append(profiles, p)
		}
		sessions = append(sessions, listProfiles(ctx, data, adapter, profiles, "")...)
		if list, listErr := adapter.ListConversations(ctx, model.Profile{Name: "default"}, ""); listErr == nil {
			sessions = append(sessions, list...)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	var result []Conversation
	for _, s := range session.NewStore().Aggregate(sessions, "") {
		result = append(result, toConversation(s))
	}
	return result, nil
}

// ListRecent returns unique recent conversations a person started, across all
// providers and profile stores.
func ListRecent(limit int, workspaceFilter string) []Conversation {
	return listRecent(limit, workspaceFilter, false)
}

// ListRecentWithAutomation also includes sessions started by programs.
func ListRecentWithAutomation(limit int, workspaceFilter string) []Conversation {
	return listRecent(limit, workspaceFilter, true)
}

func listRecent(limit int, workspaceFilter string, includeAutomation bool) []Conversation {
	ctx := context.Background()
	var allSessions []model.Session

	profs, _ := profile.List()
	data, _ := config.DataDir()

	// 1. Query each configured account store once
	codexAdapter := codex.New()
	agyAdapter := agy.New()
	claudeAdapter := claude.New()
	cursorAdapter := cursor.New()
	opencodeAdapter := opencode.New()

	byProvider := make(map[string][]model.Profile)
	for _, p := range profs {
		byProvider[p.Provider] = append(byProvider[p.Provider], p)
	}
	for _, entry := range []struct {
		name    string
		adapter provider.ConversationProvider
	}{
		{"codex", codexAdapter}, {"agy", agyAdapter}, {"claude", claudeAdapter},
		{"cursor", cursorAdapter}, {"opencode", opencodeAdapter},
	} {
		allSessions = append(allSessions, listProfiles(ctx, data, entry.adapter, byProvider[entry.name], workspaceFilter)...)
	}

	// 2. Query host-level default directories as fallback
	dummyProf := model.Profile{Name: "default"}
	if list, err := codexAdapter.ListConversations(ctx, dummyProf, workspaceFilter); err == nil {
		allSessions = append(allSessions, list...)
	}
	if list, err := agyAdapter.ListConversations(ctx, dummyProf, workspaceFilter); err == nil {
		allSessions = append(allSessions, list...)
	}
	if list, err := claudeAdapter.ListConversations(ctx, dummyProf, workspaceFilter); err == nil {
		allSessions = append(allSessions, list...)
	}
	if list, err := cursorAdapter.ListConversations(ctx, dummyProf, workspaceFilter); err == nil {
		allSessions = append(allSessions, list...)
	}
	if list, err := opencodeAdapter.ListConversations(ctx, dummyProf, workspaceFilter); err == nil {
		allSessions = append(allSessions, list...)
	}

	store := session.NewStore()
	aggregated := store.Aggregate(allSessions, workspaceFilter)
	if !includeAutomation {
		kept := aggregated[:0]
		for _, s := range aggregated {
			if !s.Automation {
				kept = append(kept, s)
			}
		}
		aggregated = kept
	}

	// A plain cut keeps whichever provider produced the most recent sessions
	// and silently hides the rest (AGY has hundreds of native entries that
	// lost every slot to harness fixtures). Interleaving by provider keeps
	// every harness visible in the recent list.
	if limit > 0 && len(aggregated) > limit {
		aggregated = balanceRecentByProvider(aggregated, limit)
	}

	var result []Conversation
	for _, s := range aggregated {
		result = append(result, toConversation(s))
	}
	return result
}

// balanceRecentByProvider round-robins the sessions across providers so the
// cut never hides a whole harness. Each provider keeps its own recency order
// (pinned first), and the alphabetical provider order is stable between
// rounds. Sorting by recency inside each queue matters: the aggregate order
// prefixes the caller's workspace affinity, which can bury a harness that was
// just used elsewhere behind hundreds of old local sessions.
func balanceRecentByProvider(sessions []model.Session, limit int) []model.Session {
	var order []string
	queues := make(map[string][]model.Session)
	for _, s := range sessions {
		if _, exists := queues[s.ProviderID]; !exists {
			order = append(order, s.ProviderID)
		}
		queues[s.ProviderID] = append(queues[s.ProviderID], s)
	}
	sort.Strings(order)
	for _, queue := range queues {
		sort.SliceStable(queue, func(i, j int) bool {
			if queue[i].Pinned != queue[j].Pinned {
				return queue[i].Pinned
			}
			return queue[i].UpdatedAt.After(queue[j].UpdatedAt)
		})
	}

	balanced := make([]model.Session, 0, limit)
	for len(balanced) < limit {
		remaining := false
		for _, provider := range order {
			queue := queues[provider]
			if len(queue) == 0 {
				continue
			}
			remaining = true
			balanced = append(balanced, queue[0])
			queues[provider] = queue[1:]
			if len(balanced) == limit {
				break
			}
		}
		if !remaining {
			break
		}
	}
	return balanced
}
