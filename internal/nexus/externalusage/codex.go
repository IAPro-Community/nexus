package externalusage

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type codexTokens struct {
	Input      int64 `json:"input_tokens"`
	Cached     int64 `json:"cached_input_tokens"`
	CacheWrite int64 `json:"cache_write_input_tokens"`
	Output     int64 `json:"output_tokens"`
	Total      int64 `json:"total_tokens"`
}

type codexLine struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Payload   struct {
		Type  string `json:"type"`
		ID    string `json:"id"`
		CWD   string `json:"cwd"`
		Model string `json:"model"`
		Info  *struct {
			Total *codexTokens `json:"total_token_usage"`
			Last  *codexTokens `json:"last_token_usage"`
		} `json:"info"`
	} `json:"payload"`
}

// parseCodexLine follows the session header, the turn context (which names the
// model) and the token counters of a rollout file.
func parseCodexLine(raw []byte, context *store.LocalUsageCursor) (store.LocalUsageEvent, bool) {
	var event store.LocalUsageEvent
	head := raw[:min(len(raw), 512)]
	if !bytes.Contains(head, []byte(`"token_count"`)) && !bytes.Contains(head, []byte(`"turn_context"`)) &&
		!bytes.Contains(head, []byte(`"session_meta"`)) {
		return event, false
	}
	var item codexLine
	if json.Unmarshal(raw, &item) != nil {
		return event, false
	}
	switch item.Type {
	case "session_meta":
		// A forked session repeats the header of its parent after its own.
		if item.Payload.ID != "" && context.SessionHash == "" {
			context.SessionHash = Digest(item.Payload.ID)
		}
		if name := projectName(item.Payload.CWD); name != "" {
			context.Project = name
		}
		return event, false
	case "turn_context":
		if item.Payload.Model != "" && len(item.Payload.Model) <= 128 {
			context.Model = item.Payload.Model
		}
		if name := projectName(item.Payload.CWD); name != "" {
			context.Project = name
		}
		return event, false
	}
	info := item.Payload.Info
	if item.Type != "event_msg" || item.Payload.Type != "token_count" || info == nil || info.Last == nil || info.Total == nil {
		return event, false
	}
	last, total := *info.Last, *info.Total
	when, ok := plausibleTime(item.Timestamp)
	if !ok || last.Input+last.Output == 0 || min(last.Input, last.Output, last.Cached, last.CacheWrite) < 0 {
		return event, false
	}
	// The same counters are written again when only the limits changed, and
	// copied into forked sessions. The running totals identify the response.
	return store.LocalUsageEvent{
		EventHash: Digest(fmt.Sprintf("codex:%+v:%+v", total, last)),
		Model:     context.Model, Project: context.Project, SessionHash: context.SessionHash,
		// Codex includes the cached part in its input; Claude does not.
		InputTokens: max(0, last.Input-last.Cached-last.CacheWrite), OutputTokens: last.Output,
		CacheReadTokens: last.Cached, CacheWriteTokens: last.CacheWrite, ObservedAt: when,
	}, true
}
