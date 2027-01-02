package externalusage

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type claudeLine struct {
	Type      string `json:"type"`
	UUID      string `json:"uuid"`
	SessionID string `json:"sessionId"`
	CWD       string `json:"cwd"`
	Timestamp string `json:"timestamp"`
	Message   struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage *struct {
			InputTokens              int64 `json:"input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

func parseClaudeLine(raw []byte, _ *store.LocalUsageCursor) (store.LocalUsageEvent, bool) {
	var event store.LocalUsageEvent
	if !bytes.Contains(raw, []byte(`"usage"`)) {
		return event, false
	}
	var item claudeLine
	if json.Unmarshal(raw, &item) != nil || item.Type != "assistant" || item.Message.Usage == nil ||
		item.Message.Model == "" || item.Message.Model == "<synthetic>" || len(item.Message.Model) > 128 {
		return event, false
	}
	id := strings.TrimSpace(item.Message.ID)
	if id == "" {
		id = strings.TrimSpace(item.UUID)
	}
	when, ok := plausibleTime(item.Timestamp)
	u := item.Message.Usage
	if id == "" || !ok || min(u.InputTokens, u.OutputTokens, u.CacheReadInputTokens, u.CacheCreationInputTokens) < 0 {
		return event, false
	}
	event = store.LocalUsageEvent{
		EventHash: Digest(id), Model: item.Message.Model, Project: projectName(item.CWD),
		InputTokens: u.InputTokens, OutputTokens: u.OutputTokens,
		CacheReadTokens: u.CacheReadInputTokens, CacheWriteTokens: u.CacheCreationInputTokens,
		ObservedAt: when,
	}
	if item.SessionID != "" {
		event.SessionHash = Digest(item.SessionID)
	}
	return event, true
}
