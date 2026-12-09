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
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			raw, readErr := os.ReadFile(filepath.Join(data, "profiles", name, entry.Name(), "profile.json"))
			var p model.Profile
			if readErr != nil || json.Unmarshal(raw, &p) != nil || p.Provider != name || p.Name != entry.Name() {
				continue
			}
			if list, listErr := adapter.ListConversations(ctx, p, ""); listErr == nil {
				sessions = append(sessions, list...)
			}
		}
		if list, listErr := adapter.ListConversations(ctx, model.Profile{Name: "default"}, ""); listErr == nil {
			sessions = append(sessions, list...)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	var result []Conversation
	for _, s := range session.NewStore().Aggregate(sessions, "") {
		result = append(result, Conversation{ID: s.ID, Title: s.Title, Provider: s.ProviderID, Profile: s.ProfileID, Workspace: s.Workspace, LastModified: s.UpdatedAt})
	}
	return result, nil
}

// ListRecent returns unique recent conversations across all providers and profile stores.
func ListRecent(limit int, workspaceFilter string) []Conversation {
	ctx := context.Background()
	var allSessions []model.Session

	profs, _ := profile.List()

	// 1. Query for each configured profile
	codexAdapter := codex.New()
	agyAdapter := agy.New()
	claudeAdapter := claude.New()
	cursorAdapter := cursor.New()
	opencodeAdapter := opencode.New()

	for _, p := range profs {
		switch p.Provider {
		case "codex":
			if list, err := codexAdapter.ListConversations(ctx, p, workspaceFilter); err == nil {
				allSessions = append(allSessions, list...)
			}
		case "agy":
			if list, err := agyAdapter.ListConversations(ctx, p, workspaceFilter); err == nil {
				allSessions = append(allSessions, list...)
			}
		case "claude":
			if list, err := claudeAdapter.ListConversations(ctx, p, workspaceFilter); err == nil {
				allSessions = append(allSessions, list...)
			}
		case "cursor":
			if list, err := cursorAdapter.ListConversations(ctx, p, workspaceFilter); err == nil {
				allSessions = append(allSessions, list...)
			}
		case "opencode":
			if list, err := opencodeAdapter.ListConversations(ctx, p, workspaceFilter); err == nil {
				allSessions = append(allSessions, list...)
			}
		}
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

	// A plain cut keeps whichever provider produced the most recent sessions
	// and silently hides the rest (AGY has hundreds of native entries that
	// lost every slot to harness fixtures). Interleaving by provider keeps
	// every harness visible in the recent list.
	if limit > 0 && len(aggregated) > limit {
		aggregated = balanceRecentByProvider(aggregated, limit)
	}

	var result []Conversation
	for _, s := range aggregated {
		result = append(result, Conversation{
			ID:           s.ID,
			Title:        s.Title,
			Provider:     s.ProviderID,
			Profile:      s.ProfileID,
			Workspace:    s.Workspace,
			LastModified: s.UpdatedAt,
		})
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
