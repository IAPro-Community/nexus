package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/notify"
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
	if session == nil || session.ProjectID != parts[0] {
		// Cross-project IDOR: treat a foreign-project session as missing.
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}

	var body struct {
		Content        string `json:"content"`
		PreferProvider string `json:"prefer_provider"`
		IdempotencyKey string `json:"idempotency_key"`
		// ExecutionMode: "" (SAFE default) keeps write tasks with the Lead;
		// "YOLO" is the explicit consent to let the delegated specialist
		// modify files without interactive approvals.
		ExecutionMode string `json:"execution_mode"`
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
	executionMode := strings.ToUpper(strings.TrimSpace(body.ExecutionMode))
	if executionMode != "" && executionMode != "SAFE" && executionMode != "YOLO" {
		writeError(w, http.StatusBadRequest, "execution_mode must be SAFE or YOLO")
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
	// The cancel handle is registered before the 202 so an explicit cancel
	// request always finds the live execution.
	runCtx, cancelRun := context.WithCancel(context.Background())
	h.workspaceChatCancels.Store(run.ID, cancelRun)
	go h.executeWorkspaceChatRun(runCtx, cancelRun, st, run, userTurn, content, strings.TrimSpace(body.PreferProvider), executionMode)

	// 202 Accepted: accepted for processing; poll for the outcome.
	writeJSON(w, http.StatusAccepted, workspaceRunView(run))
}

// executeWorkspaceChatRun runs the delegated turn to a terminal state. It
// always persists the outcome — ASSISTANT turn on success, SYSTEM error turn
// on failure — so the thread history stays complete regardless of the client.
func (h *NexusHandler) executeWorkspaceChatRun(ctx context.Context, cancelRun context.CancelFunc, st *store.Store, run *store.WorkspaceChatRun, userTurn *store.WorkspaceChatTurn, content, preferProvider, executionMode string) {
	defer func() {
		h.workspaceChatCancels.Delete(run.ID)
		cancelRun()
	}()

	// fail writes the honest SYSTEM note and the terminal FAILED state, but
	// never overwrites a state that already became terminal (cancel wins).
	fail := func(stage, message string) {
		won, err := st.FinishWorkspaceChatRun(run.ID, store.WorkspaceChatRunFailed, "", "", "", "", message)
		if err != nil || !won {
			return
		}
		_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
			SessionID: run.SessionID,
			Role:      store.WorkspaceChatSystem,
			Content:   stage + ": " + message,
			Kind:      "error",
		})
	}

	// The turn completed (or failed) in a background goroutine: the user may
	// be in another window. An OS notification closes the async loop — but
	// only the honest outcome, with the thread name. Never the content.
	notifyWorkspaceChatCompletion := func(status, detail string) {
		session, err := st.GetWorkspaceChatSession(run.SessionID)
		if err != nil {
			return
		}
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = "Conversa do workspace"
		}
		heading := "Nexus · Resposta pronta"
		if status != store.WorkspaceChatRunCompleted {
			heading = "Nexus · Turno falhou"
		}
		_ = notify.Default().Notify(notify.Payload{
			Title:    heading,
			Body:     title + " · " + detail,
			Tag:      "workspace-chat-run:" + run.ID,
			Category: notify.CategoryCompletionRecovery,
		})
	}

	if err := st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, "", "", "", ""); err != nil {
		fail("dispatch", "run row vanished: "+err.Error())
		return
	}

	runCtx, stopTimeout := context.WithTimeout(ctx, workspaceChatRunTimeout)
	defer stopTimeout()
	currentProvider, currentProfile := "", ""
	result, runErr := h.nexus.DelegateSingleTurn(runCtx, nexus.SingleTurnDelegateRequest{
		ProjectID:      workspaceChatProjectID(st, run.SessionID),
		Prompt:         content,
		PreferProvider: preferProvider,
		// The provider selector in the chat is an explicit user choice: a
		// provider without quota evidence (UNSUPPORTED/UNKNOWN) is allowed
		// for this turn; auth/health/capabilities remain hard gates.
		ExplicitSelection: strings.TrimSpace(preferProvider) != "",
		// Multi-turn memory: the delegated turn sees the prior conversation.
		// Providers get fresh sessions per turn (durable continuity is the
		// persisted thread + this transcript), so "e depois disso?" works.
		History: workspaceChatHistory(st, run.SessionID, userTurn.ID),
		// Cost correlation: the observation carries this chat session id so
		// per-turn cost can be attributed back to this conversation.
		ObservationSessionID: run.SessionID,
		// Execution mode chosen in the chat: YOLO is the explicit consent
		// that the delegated specialist may modify files without interactive
		// approvals (the backend still verifies the provider's YOLO
		// contract and fails closed when it cannot).
		ExecutionMode: executionMode,
		// A question is a consultation: it runs in a read-only sandboxed turn
		// (provider-enforced read-only agent + OS boundary) and never needs
		// write consent. Implementation orders keep the Agent path.
		Consult: strings.EqualFold(executionMode, "SAFE") && nexus.IsConsultationPrompt(content),
		// Honest attribution during the turn: the scheduler fires this before
		// the CLI launches, so the poll shows "running via codex" instead of
		// "provider not chosen yet" for minutes.
		OnResourceSelected: func(provider, profile string) {
			currentProvider, currentProfile = provider, profile
			_ = st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, "", provider, profile, "")
		},
		// Streaming + cancel while running: persist the runtime id as soon as
		// the process exists so the poll (and the run view) can expose it
		// before the turn completes.
		OnRuntimeLaunched: func(runtimeID string) {
			_ = st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, "", currentProvider, currentProfile, "")
			_ = st.SetWorkspaceChatRunRuntime(run.ID, runtimeID)
		},
	})
	if runErr != nil {
		// A canceled context means the user aborted the turn: report it as a
		// cancellation, not as a provider failure.
		if runCtx.Err() != nil {
			message := "turn canceled by the user"
			if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
				message = "turn exceeded the 10 minute budget and was stopped"
			}
			won, err := st.FinishWorkspaceChatRun(run.ID, store.WorkspaceChatRunCancelled, "", "", "", "", message)
			if err == nil && won {
				_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
					SessionID: run.SessionID,
					Role:      store.WorkspaceChatSystem,
					Content:   message,
					Kind:      "cancelled", //nolint:misspell // persisted workspace chat event token
				})
			}
			return
		}
		fail("delegated turn", runErr.Error())
		notifyWorkspaceChatCompletion(store.WorkspaceChatRunFailed, runErr.Error())
		return
	}

	// The terminal transition happens before the answer is attached: if the
	// user canceled while the provider was finishing, the cancel already won
	// and the answer is not presented as a reply to a canceled turn.
	won, err := st.FinishWorkspaceChatRun(run.ID, store.WorkspaceChatRunCompleted, result.AgentID, result.Provider, result.Profile, result.RuntimeID, "")
	if err != nil {
		fail("persist", "run terminal state storage failed: "+err.Error())
		return
	}
	if !won {
		return
	}
	if _, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: run.SessionID,
		Role:      store.WorkspaceChatAssistant,
		Content:   result.Output,
		PayloadJSON: mustJSON(map[string]any{
			"agent_id":    result.AgentID,
			"provider":    result.Provider,
			"profile":     result.Profile,
			"model":       result.Model,
			"duration_ms": result.DurationMS,
			"runtime_id":  result.RuntimeID,
			"run_id":      run.ID,
		}),
	}); err != nil {
		// The run is already COMPLETED; record the storage problem in the
		// thread instead of pretending a reply exists.
		_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
			SessionID: run.SessionID,
			Role:      store.WorkspaceChatSystem,
			Content:   "persist: assistant turn storage failed: " + err.Error(),
			Kind:      "error",
		})
	}
	// Answer persisted: the async loop can be closed from the OS itself.
	notifyWorkspaceChatCompletion(store.WorkspaceChatRunCompleted, "resposta pronta")
}

// workspaceChatHistory renders the prior conversation (before the current
// user turn) as bounded history for the delegated turn. System notes are
// skipped: they are Nexus plumbing, not conversation content.
func workspaceChatHistory(st *store.Store, sessionID, currentUserTurnID string) []nexus.SingleTurnHistoryEntry {
	turns, err := st.ListWorkspaceChatTurns(sessionID, workspaceChatMaxTurns)
	if err != nil {
		return nil
	}
	out := make([]nexus.SingleTurnHistoryEntry, 0, len(turns))
	for _, turn := range turns {
		if turn.ID == currentUserTurnID {
			continue
		}
		var role string
		switch turn.Role {
		case store.WorkspaceChatUser:
			role = "user"
		case store.WorkspaceChatAssistant:
			role = "assistant"
		default:
			continue
		}
		out = append(out, nexus.SingleTurnHistoryEntry{Role: role, Text: turn.Content})
	}
	return out
}

// workspaceChatProjectID resolves the owning project of a chat thread.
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
		"runtime_id":   run.RuntimeID,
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
	if session, serr := st.GetWorkspaceChatSession(run.SessionID); serr != nil || session == nil || session.ProjectID != parts[0] {
		// Cross-project IDOR: the run exists but not under this project.
		writeError(w, http.StatusNotFound, "workspace chat run not found")
		return
	}
	writeJSON(w, http.StatusOK, workspaceRunView(run))
}

// handleWorkspaceChatRunCancel aborts the delegated turn of one run. It is
// idempotent: canceling an already terminal run returns its final state
// instead of failing. Cancellation stops the provider runtime through the
// context that owns the background execution and records an honest SYSTEM
// turn, so the thread never silently loses a request.
func (h *NexusHandler) handleWorkspaceChatRunCancel(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../sessions/{sid}/runs/{rid}/cancel -> 7 segments
	if len(parts) != 7 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[3] == "" ||
		parts[4] != "runs" || parts[5] == "" || parts[6] != "cancel" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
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
	if session, serr := st.GetWorkspaceChatSession(run.SessionID); serr != nil || session == nil || session.ProjectID != parts[0] {
		// Cross-project IDOR: the run exists but not under this project.
		writeError(w, http.StatusNotFound, "workspace chat run not found")
		return
	}
	if run.Status == store.WorkspaceChatRunCompleted || run.Status == store.WorkspaceChatRunFailed || run.Status == store.WorkspaceChatRunCancelled {
		writeJSON(w, http.StatusOK, workspaceRunView(run))
		return
	}

	// Stop the provider runtime first: canceling the context makes the
	// background turn unwind and kills the launched process. Then claim the
	// terminal state so the executor cannot turn the cancellation into a
	// failure or a late success.
	if handle, ok := h.workspaceChatCancels.Load(run.ID); ok {
		if cancel, ok := handle.(context.CancelFunc); ok {
			cancel()
		}
	} else {
		writeError(w, http.StatusConflict, "run is not cancellable: its execution is not attached to this server process anymore")
		return
	}
	won, err := st.FinishWorkspaceChatRun(run.ID, store.WorkspaceChatRunCancelled, run.AgentID, run.Provider, run.Profile, run.RuntimeID, "turn canceled by the user")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if won {
		_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
			SessionID: run.SessionID,
			Role:      store.WorkspaceChatSystem,
			Content:   "turn canceled by the user",
			Kind:      "cancelled", //nolint:misspell // persisted workspace chat event token
		})
	}
	final, err := st.GetWorkspaceChatRun(run.ID)
	if err != nil || final == nil {
		final = run
	}
	writeJSON(w, http.StatusOK, workspaceRunView(final))
}

// ReconcileWorkspaceChatRuns closes runs left in-flight by a previous server
// process. At startup no CancelFunc exists in memory, so a QUEUED/RUNNING row
// is by definition orphaned: without this, the thread is permanently bricked
// (POST /run 409s, POST /cancel 409s, no way out except deleting it). Each
// orphaned run gets an honest SYSTEM cancellation turn.
func (h *NexusHandler) ReconcileWorkspaceChatRuns() {
	st, err := h.nexus.OpenProject()
	if err != nil || st == nil {
		return
	}
	active, err := st.ListActiveWorkspaceChatRuns()
	if err != nil {
		return
	}
	for _, run := range active {
		won, ferr := st.FinishWorkspaceChatRun(
			run.ID, store.WorkspaceChatRunCancelled,
			run.AgentID, run.Provider, run.Profile, run.RuntimeID,
			"turn interrupted: Nexus restarted while the delegated turn was running",
		)
		if ferr == nil && won {
			_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
				SessionID: run.SessionID,
				Role:      store.WorkspaceChatSystem,
				Content:   "turn interrupted: Nexus restarted while the delegated turn was running",
				Kind:      "cancelled", //nolint:misspell // persisted workspace chat event token
			})
		}
	}
}
