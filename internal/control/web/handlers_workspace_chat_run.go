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

const (
	workspaceChatRunTimeout    = 10 * time.Minute
	workspaceChatMaxConcurrent = 1
)

// handleWorkspaceChatRun starts ONE delegated CLI turn for a chat thread and
// returns immediately with 202 + the run id. The execution happens in the
// background: the HTTP connection never holds the turn, so server write
// timeouts and client navigation cannot orphan a user request. Clients poll
// GET .../runs/{runId} (or the thread turns) for the outcome.
//
// Invariants:
//   - at most one in-flight run per thread (409 otherwise);
//   - client idempotency key returns the existing run instead of duplicating;
//   - every run reaches a terminal state (COMPLETED with ASSISTANT turn, or
//     FAILED with SYSTEM turn) even if the HTTP client disappears.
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
		IdempotencyKey string `json:"idempotency_key"`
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

	// Idempotent retry: same client key on the same thread returns the
	// original run instead of dispatching a duplicate delegation.
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		existing, err := st.GetWorkspaceChatRunByIdempotencyKey(sessionID, key)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if existing != nil {
			writeJSON(w, http.StatusOK, workspaceRunView(existing))
			return
		}
	}

	// One in-flight execution per thread: a second concurrent request gets a
	// deterministic 409 instead of interleaved turns.
	active, err := st.ActiveWorkspaceChatRun(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if active != nil {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":      "a turn is already running in this conversation",
			"active_run": workspaceRunView(active),
		})
		return
	}

	userTurn, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: sessionID,
		Role:      store.WorkspaceChatUser,
		Content:   content,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	run, _, err := st.CreateWorkspaceChatRun(store.WorkspaceChatRun{
		SessionID:      sessionID,
		UserTurnID:     userTurn.ID,
		IdempotencyKey: strings.TrimSpace(body.IdempotencyKey),
		Status:         store.WorkspaceChatRunQueued,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Background execution owns its own context: an HTTP disconnect must not
	// cancel a dispatched provider turn (that would orphan the user turn).
	go h.executeWorkspaceChatRun(context.Background(), st, run, userTurn, content, strings.TrimSpace(body.PreferProvider))

	// 202 Accepted: accepted for processing; poll for the outcome.
	writeJSON(w, http.StatusAccepted, workspaceRunView(run))
}

// executeWorkspaceChatRun runs the delegated turn to a terminal state. It
// always persists the outcome — ASSISTANT turn on success, SYSTEM error turn
// on failure — so the thread history stays complete regardless of the client.
func (h *NexusHandler) executeWorkspaceChatRun(ctx context.Context, st *store.Store, run *store.WorkspaceChatRun, userTurn *store.WorkspaceChatTurn, content, preferProvider string) {
	fail := func(stage, message string) {
		if _, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
			SessionID: run.SessionID,
			Role:      store.WorkspaceChatSystem,
			Content:   stage + ": " + message,
			Kind:      "error",
		}); err != nil {
			_ = err
		}
		_ = st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunFailed, "", "", "", message)
	}

	if err := st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, "", "", "", ""); err != nil {
		fail("dispatch", "run row vanished: "+err.Error())
		return
	}

	runCtx, cancel := context.WithTimeout(ctx, workspaceChatRunTimeout)
	defer cancel()
	result, runErr := h.nexus.DelegateSingleTurn(runCtx, nexus.SingleTurnDelegateRequest{
		ProjectID:      workspaceChatProjectID(st, run.SessionID),
		Prompt:         content,
		PreferProvider: preferProvider,
	})
	if runErr != nil {
		fail("delegated turn", runErr.Error())
		return
	}

	assistantTurn, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: run.SessionID,
		Role:      store.WorkspaceChatAssistant,
		Content:   result.Output,
		PayloadJSON: mustJSON(map[string]any{
			"agent_id": result.AgentID,
			"provider": result.Provider,
			"profile":  result.Profile,
			"run_id":   run.ID,
		}),
	})
	if err != nil {
		fail("persist", "assistant turn storage failed: "+err.Error())
		return
	}
	_ = assistantTurn
	_ = st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunCompleted, result.AgentID, result.Provider, result.Profile, "")
}

// content_projectID resolves the owning project of a chat thread.
func workspaceChatProjectID(st *store.Store, sessionID string) string {
	session, err := st.GetWorkspaceChatSession(sessionID)
	if err != nil || session == nil {
		return ""
	}
	return session.ProjectID
}

// workspaceRunView is the JSON shape clients poll.
func workspaceRunView(run *store.WorkspaceChatRun) map[string]any {
	return map[string]any{
		"id":           run.ID,
		"session_id":   run.SessionID,
		"user_turn_id": run.UserTurnID,
		"seq":          run.Seq,
		"status":       run.Status,
		"agent_id":     run.AgentID,
		"provider":     run.Provider,
		"profile":      run.Profile,
		"error":        run.Error,
		"created_at":   run.CreatedAt,
		"updated_at":   run.UpdatedAt,
	}
}

// mustJSON encodes v compactly or returns an empty string on failure.
func mustJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(raw)
}

// handleWorkspaceChatRunStatus serves one run row for polling.
func (h *NexusHandler) handleWorkspaceChatRunStatus(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat/sessions/{sid}/runs/{rid} -> 6 segments
	if len(parts) != 6 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[3] == "" || parts[4] != "runs" || parts[5] == "" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	st := h.projectStore(w)
	if st == nil {
		return
	}
	run, err := st.GetWorkspaceChatRun(parts[5])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if run == nil || run.SessionID != parts[3] {
		writeError(w, http.StatusNotFound, "workspace chat run not found")
		return
	}
	writeJSON(w, http.StatusOK, workspaceRunView(run))
}
