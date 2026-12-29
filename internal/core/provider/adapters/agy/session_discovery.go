package agy

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

// FindActiveSessionID returns the most recently updated AGY conversation
// created or modified after `since` inside the given profile home directory.
// When `workspace` is non-empty, matching workspace entries are preferred and
// unrelated workspaces are ignored.
func FindActiveSessionID(ctx context.Context, home string, since time.Time, workspace string) (string, error) {
	home = strings.TrimSpace(home)
	if home == "" {
		return "", fmt.Errorf("agy profile home is empty")
	}

	var sessions []model.Session
	seen := make(map[string]bool)
	summaryDB := filepath.Join(home, ".gemini", "antigravity-cli", "conversation_summaries.db")
	if _, err := os.Stat(summaryDB); err == nil {
		if err := appendAGYSummarySessions(ctx, summaryDB, "", workspace, seen, &sessions); err != nil && ctx.Err() != nil {
			return "", ctx.Err()
		}
	}

	histCandidates := []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "history.jsonl"),
		filepath.Join(home, "antigravity-cli", "history.jsonl"),
		filepath.Join(home, "history.jsonl"),
	}
	for _, histFile := range histCandidates {
		f, err := os.Open(histFile)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var entry struct {
				Timestamp      int64  `json:"timestamp"`
				Workspace      string `json:"workspace"`
				ConversationID string `json:"conversationId"`
			}
			if json.Unmarshal([]byte(line), &entry) != nil || strings.TrimSpace(entry.ConversationID) == "" {
				continue
			}
			if seen[entry.ConversationID] {
				continue
			}
			seen[entry.ConversationID] = true
			t := time.UnixMilli(entry.Timestamp)
			sessions = append(sessions, model.Session{
				ProviderID: "agy",
				ID:         strings.TrimSpace(entry.ConversationID),
				Workspace:  strings.TrimSpace(entry.Workspace),
				CreatedAt:  t,
				UpdatedAt:  t,
			})
		}
		_ = f.Close()
	}

	if len(sessions) == 0 {
		return "", nil
	}

	cutoff := since.Add(-2 * time.Second)
	targetWS := cleanAGYWorkspace(workspace)

	var bestID string
	var bestAt time.Time
	var bestMatchedWS bool

	for _, s := range sessions {
		if strings.TrimSpace(s.ID) == "" || s.UpdatedAt.IsZero() {
			continue
		}
		if !since.IsZero() && s.UpdatedAt.Before(cutoff) {
			continue
		}
		sessWS := cleanAGYWorkspace(s.Workspace)
		matchedWS := false
		if targetWS != "" {
			if sessWS != "" {
				if sessWS != targetWS {
					continue
				}
				matchedWS = true
			}
		}
		if bestID == "" ||
			(matchedWS && !bestMatchedWS) ||
			(matchedWS == bestMatchedWS && s.UpdatedAt.After(bestAt)) {
			bestID = s.ID
			bestAt = s.UpdatedAt
			bestMatchedWS = matchedWS
		}
	}
	return bestID, nil
}

func cleanAGYWorkspace(raw string) string {
	trimmed := strings.TrimSpace(strings.TrimPrefix(raw, "file://"))
	if trimmed == "" {
		return ""
	}
	return filepath.Clean(trimmed)
}
