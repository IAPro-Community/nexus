package conversation

import (
	"context"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

// FolderConversation is a conversation a person had in a folder and can
// continue. Profile is empty when it belongs to no single account.
type FolderConversation struct {
	Provider, ID, Title, Profile string
	UpdatedAt                    time.Time
	// Codex tells which accounts may continue a conversation of Codex.
	Codex *codex.UnifiedResumeSession
}

var (
	listClaudeFolder  = claude.ListFolder
	listCodexSessions = codex.ListUnifiedResumeSessions
	now               = time.Now
	codexSessions     codexCache
)

// codexCacheAge: Codex is read whole, which takes seconds, and a person looks
// at several folders in a row.
const codexCacheAge = 30 * time.Second

type codexCache struct {
	mu   sync.Mutex
	at   time.Time
	list []codex.UnifiedResumeSession
}

func (c *codexCache) get(ctx context.Context) ([]codex.UnifiedResumeSession, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.at.IsZero() && now().Sub(c.at) < codexCacheAge {
		return c.list, nil
	}
	list, err := listCodexSessions(ctx)
	if err != nil {
		return nil, err
	}
	c.list, c.at = list, now()
	return list, nil
}

// InFolder lists what people talked about in a folder with Claude and Codex,
// newest first. Conversations started by programs stay out.
func InFolder(ctx context.Context, folder string) ([]FolderConversation, error) {
	folder = realPath(folder)
	out := []FolderConversation{}
	for _, s := range listClaudeFolder(folder) {
		if !s.Automation {
			out = append(out, FolderConversation{Provider: "claude", ID: s.ID, Title: s.Title, Profile: s.ProfileID, UpdatedAt: s.UpdatedAt})
		}
	}
	sessions, err := codexSessions.get(ctx)
	if err != nil {
		return nil, err
	}
	real := map[string]string{}
	for i := range sessions {
		s := sessions[i]
		if s.Automation || s.UnavailableReason != "" || s.Workspace == "" {
			continue
		}
		if _, known := real[s.Workspace]; !known {
			real[s.Workspace] = realPath(s.Workspace)
		}
		if real[s.Workspace] == folder {
			out = append(out, FolderConversation{Provider: "codex", ID: s.ID, Title: s.Title, Profile: s.Profile, UpdatedAt: s.UpdatedAt, Codex: &s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// Open returns the conversations some agent is writing to now, by provider and
// id. known is false when this computer cannot tell, which is not "closed".
func Open() (open map[string]bool, known bool) {
	threads, known := codex.OpenThreads()
	if !known || runtime.GOOS != "linux" {
		return nil, false
	}
	open = map[string]bool{}
	for id := range threads {
		open[Key("codex", id)] = true
	}
	for id := range claude.OpenEverywhere() {
		open[Key("claude", id)] = true
	}
	return open, true
}

// Key names a conversation in the answer of Open.
func Key(provider, id string) string { return provider + ":" + id }

func realPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}
