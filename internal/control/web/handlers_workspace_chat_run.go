package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// workspaceChatRunTimeout bounds one delegated CLI turn. A headless provider
// turn can legitimately take minutes; 10 minutes matches the longest sane
// single-turn execution and stays under the 120s HTTP write timeout is NOT
// possible, so the handler releases the HTTP response only after the turn
// finishes or the timeout hits. Clients get the persisted turn either way by
// re-fetching the thread.
const workspaceChatRunTimeout = 10 * time.Minute

// handleWorkspaceChatRun executes one delegated CLI turn for a chat thread
// and appends the assistant reply as a durable turn. It reuses the canonical
// DelegateSingleTurn path (dedicated agent, provider recommendation, autonomy
// contract) — no Maestro involvement, no second execution loop.
func (h *NexusHandler) handleWorkspaceChatRun(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat/sessions/{sid}/run -> 5 segments
	if len(parts) != 5 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[3] == "" || parts[4] != "run" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	sessionID := parts[3]
	st := h.projectStore(w)
	if st == nil {
		return
	}
	session, err := st.GetWorkspaceChatSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if session == nil {
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}

	var body struct {
		Content        string `json:"content"`
		PreferProvider string `json:"prefer_provider"`
	}
	if err := decodeWorkspaceChatBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	content := strings.TrimSpace(body.Content)
	if content == "" || utf8.RuneCountInString(content) > workspaceChatMaxPromptRunes {
		writeError(w, http.StatusBadRequest, "content must be 1..65536 characters")
		return
	}

	// Record the user turn first so the thread shows the request even if the
	// delegated turn fails before the provider answered.
	userTurn, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: sessionID,
		Role:      store.WorkspaceChatUser,
		Content:   content,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), workspaceChatRunTimeout)
	defer cancel()
	result, runErr := h.nexus.DelegateSingleTurn(ctx, nexus.SingleTurnDelegateRequest{
		ProjectID:      session.ProjectID,
		Prompt:         content,
		PreferProvider: strings.TrimSpace(body.PreferProvider),
	})
	if runErr != nil {
		note := "delegated turn failed: " + runErr.Error()
		if _, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
			SessionID: sessionID,
			Role:      store.WorkspaceChatSystem,
			Content:   note,
			Kind:      "error",
		}); err != nil {
			writeError(w, http.StatusInternalServerError, note+" (turn persistence failed)")
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"status":    "failed",
			"user_turn": userTurn,
			"error":     runErr.Error(),
		})
		return
	}

	assistantTurn, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: sessionID,
		Role:      store.WorkspaceChatAssistant,
		Content:   result.Output,
		PayloadJSON: mustJSON(map[string]any{
			"agent_id": result.AgentID,
			"provider": result.Provider,
			"profile":  result.Profile,
		}),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "completed",
		"user_turn":      userTurn,
		"assistant_turn": assistantTurn,
		"provider":       result.Provider,
		"profile":        result.Profile,
	})
}

// mustJSON encodes v compactly or returns an empty string on failure.
func mustJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(raw)
}
