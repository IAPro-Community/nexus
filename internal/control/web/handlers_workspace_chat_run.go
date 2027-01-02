package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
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
		Content        string  `json:"content"`
		PreferProvider *string `json:"prefer_provider"`
		PreferProfile  *string `json:"prefer_profile"`
		PreferModel    *string `json:"prefer_model"`
		IdempotencyKey string  `json:"idempotency_key"`
		// ExecutionMode: "" (session default or SAFE) keeps write tasks with
		// the Lead; "YOLO" is the explicit consent to modify files without
		// interactive approvals.
		ExecutionMode *string `json:"execution_mode"`
		// ViaMaestro overrides the saved choice of the conversation.
		ViaMaestro *bool `json:"via_maestro"`
		// AttachmentIDs are files already stored in this conversation.
		AttachmentIDs []string `json:"attachment_ids"`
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
	files, err := resolveChatTurnFiles(st, sessionID, body.AttachmentIDs)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	preferProvider := session.Provider
	preferProfile := session.Profile
	preferModel := session.Model
	executionMode := session.ExecutionMode
	if body.PreferProvider != nil {
		preferProvider = strings.TrimSpace(*body.PreferProvider)
	}
	if body.PreferProfile != nil {
		preferProfile = strings.TrimSpace(*body.PreferProfile)
	}
	if body.PreferModel != nil {
		preferModel = strings.TrimSpace(*body.PreferModel)
	}
	if body.ExecutionMode != nil {
		executionMode = strings.ToUpper(strings.TrimSpace(*body.ExecutionMode))
	}
	if executionMode == "" {
		executionMode = "SAFE"
	}
	if executionMode != "SAFE" && executionMode != "YOLO" {
		writeError(w, http.StatusBadRequest, "execution_mode must be SAFE or YOLO")
		return
	}

	viaMaestro := session.ViaMaestro
	if body.ViaMaestro != nil {
		viaMaestro = *body.ViaMaestro
	}
	if viaMaestro {
		// Refused before anything is stored: the message stays with the person.
		if err := chatMaestroProblem(); err != nil {
			writeError(w, http.StatusServiceUnavailable, chatMaestroRefusal+err.Error())
			return
		}
	}

	if h.workspaceChatStopping.Load() {
		writeError(w, http.StatusServiceUnavailable, "Nexus is shutting down")
		return
	}
	// Resolve the executing resource before returning 202 so the account
	// displayed to the user matches the exact account pinned for execution.
	admittedProvider := preferProvider
	admittedProfile := preferProfile
	admittedModel := preferModel
	if resolved, rerr := h.nexus.ResolveSingleTurnResource(r.Context(), nexus.SingleTurnDelegateRequest{
		ProjectID:         session.ProjectID,
		Prompt:            content,
		PreferProvider:    preferProvider,
		PreferProfile:     preferProfile,
		PreferModel:       preferModel,
		ExplicitSelection: preferProvider != "" || preferProfile != "",
		ExecutionMode:     executionMode,
		Consult:           executionMode != "YOLO",
	}); rerr == nil && resolved != nil && resolved.Eligible {
		admittedProvider = resolved.Provider
		admittedProfile = resolved.Profile
		if resolved.Model != "" {
			admittedModel = resolved.Model
		}
		preferProvider = resolved.Provider
		preferProfile = resolved.Profile
	}

	run, replay, err := st.AdmitWorkspaceChatRunWithControls(
		sessionID, body.IdempotencyKey, content,
		admittedProvider, admittedProfile, admittedModel, executionMode, files.payloadJSON,
	)
	if errors.Is(err, store.ErrWorkspaceChatRunActive) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":      store.ErrWorkspaceChatRunActive.Error(),
			"active_run": workspaceRunView(run),
		})
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store the chat request")
		return
	}
	if replay {
		writeJSON(w, http.StatusOK, workspaceRunView(run))
		return
	}

	// Background execution owns its own context: an HTTP disconnect must not
	// cancel a dispatched provider turn (that would orphan the user turn).
	// The cancel handle is registered before the 202 so an explicit cancel
	// request always finds the live execution.
	runCtx, finish := h.beginChatExecution(run.ID, run.SessionID)
	go h.executeWorkspaceChatRun(runCtx, finish, st, *run, content, files, preferProvider, preferProfile, admittedModel, executionMode, viaMaestro)

	// 202 Accepted: accepted for processing; poll for the outcome.
	writeJSON(w, http.StatusAccepted, workspaceRunView(run))
}

// executeWorkspaceChatRun runs the delegated turn to a terminal state. It
// always persists the outcome — ASSISTANT turn on success, SYSTEM error turn
// on failure — so the thread history stays complete regardless of the client.
// delegateChatTurn runs one chat turn; tests replace it to see what is asked.
var delegateChatTurn = (*nexus.Nexus).DelegateSingleTurn

func (h *NexusHandler) executeWorkspaceChatRun(ctx context.Context, finish func(), st *store.Store, admitted store.WorkspaceChatRun, content string, files chatTurnFiles, preferProvider, preferProfile, preferModel, executionMode string, viaMaestro bool) {
	defer finish()
	run := &admitted

	// The turn completed (or failed) in a background goroutine: the user may
	// be in another window. An OS notification closes the async loop — but
	// only the honest outcome, with the thread name. Never the content.
	notifyWorkspaceChatCompletion := func(status, detail string) {
		session, err := st.GetWorkspaceChatSession(run.SessionID)
		if err != nil || session == nil {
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
		failWorkspaceChatRun(st, run, "dispatch", "could not start the chat turn")
		return
	}

	runCtx, stopTimeout := context.WithTimeout(ctx, workspaceChatRunTimeout)
	defer stopTimeout()
	var route *handoff.MaestroTurnRoute
	guidance := ""
	if viaMaestro {
		prepared, err := chatMaestroRoute(runCtx, st, run.SessionID, content)
		if runCtx.Err() != nil {
			h.endInterruptedChatRun(st, run, context.Cause(runCtx))
			return
		}
		if err != nil {
			if failWorkspaceChatRun(st, run, "maestro route", chatMaestroRefusal+err.Error()) {
				notifyWorkspaceChatCompletion(store.WorkspaceChatRunFailed, "falha no preparo do Maestro")
			}
			return
		}
		route, guidance = &prepared, prepared.Guidance()
	}
	currentProvider, currentProfile := "", ""
	defer h.chatProgress.Delete(run.ID)
	result, runErr := delegateChatTurn(h.nexus, runCtx, nexus.SingleTurnDelegateRequest{
		Workspace:      files.folder,
		OnOutput:       func(progress string) { h.chatProgress.Store(run.ID, progress) },
		ProjectID:      workspaceChatProjectID(st, run.SessionID),
		Prompt:         content,
		Guidance:       guidance,
		Attachments:    files.files,
		AttachmentDir:  files.dir,
		PreferProvider: preferProvider,
		PreferProfile:  preferProfile,
		PreferModel:    preferModel,
		// The provider/profile selector in the chat is an explicit user choice:
		// a resource without quota evidence (UNSUPPORTED/UNKNOWN) is allowed
		// for this turn; auth/health/capabilities remain hard gates.
		ExplicitSelection: strings.TrimSpace(preferProvider) != "" || strings.TrimSpace(preferProfile) != "",
		// Multi-turn memory: the delegated turn sees the prior conversation.
		// Providers get fresh sessions per turn (durable continuity is the
		// persisted thread + this transcript), so "e depois disso?" works.
		History: workspaceChatHistory(st, run.SessionID, run.UserTurnID),
		// Cost correlation: the observation carries this chat session id so
		// per-turn cost can be attributed back to this conversation.
		ObservationSessionID: run.SessionID,
		// Execution mode chosen in the chat: YOLO is the explicit consent
		// that the delegated specialist may modify files without interactive
		// approvals (the backend still verifies the provider's YOLO
		// contract and fails closed when it cannot).
		ExecutionMode: executionMode,
		// Without the explicit consent to change files, every message is a
		// read-only sandboxed turn (provider-enforced read-only agent + OS
		// boundary). The boundary decides what the agent can do, so nobody has
		// to guess from the words whether a message is a question.
		Consult: executionMode != "YOLO",
		// Honest attribution during the turn: the scheduler fires this before
		// the CLI launches, so the poll shows "running via codex" instead of
		// "provider not chosen yet" for minutes.
		OnResourceSelected: func(provider, profile string) {
			currentProvider, currentProfile = provider, profile
			_ = st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, "", provider, profile, "")
		},
		// Recorded before the launch: a server that dies while the process
		// starts still leaves a way to find it.
		OnAgentReady: func(agentID string) {
			run.AgentID = agentID
			_ = st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, agentID, currentProvider, currentProfile, "")
		},
		// Streaming + cancel while running: persist the runtime id as soon as
		// the process exists so the poll (and the run view) can expose it
		// before the turn completes.
		OnRuntimeLaunched: func(runtimeID string) {
			run.RuntimeID = runtimeID
			_ = st.SetWorkspaceChatRunRuntime(run.ID, runtimeID)
		},
	})
	run.Provider, run.Profile = currentProvider, currentProfile
	if runCtx.Err() != nil {
		h.endInterruptedChatRun(st, run, context.Cause(runCtx))
		return
	}
	if runErr != nil {
		if failWorkspaceChatRun(st, run, "delegated turn", runErr.Error()) {
			notifyWorkspaceChatCompletion(store.WorkspaceChatRunFailed, "falha na execução")
		}
		return
	}

	completeWorkspaceChatAnswer(st, run, result, route, notifyWorkspaceChatCompletion)
}

// Only the winner of a terminal transition can publish an outcome.
func failWorkspaceChatRun(st *store.Store, run *store.WorkspaceChatRun, stage, message string) bool {
	won, err := st.FinishWorkspaceChatRun(run.ID, store.WorkspaceChatRunFailed, run.AgentID, run.Provider, run.Profile, run.RuntimeID, message)
	if err != nil || !won {
		return false
	}
	_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: run.SessionID,
		Role:      store.WorkspaceChatSystem,
		Content:   stage + ": " + message,
		Kind:      "error",
	})
	return true
}

func completeWorkspaceChatAnswer(st *store.Store, run *store.WorkspaceChatRun, result *nexus.SingleTurnDelegateResult, route *handoff.MaestroTurnRoute, notifyOutcome func(string, string)) {
	if result == nil || strings.TrimSpace(result.Output) == "" {
		if failWorkspaceChatRun(st, run, "delegated turn", "provider returned an empty answer") {
			notifyOutcome(store.WorkspaceChatRunFailed, "resposta vazia")
		}
		return
	}
	facts := map[string]any{
		"agent_id": result.AgentID, "provider": result.Provider, "profile": result.Profile,
		"model": result.Model, "duration_ms": result.DurationMS, "runtime_id": result.RuntimeID, "run_id": run.ID,
	}
	if route != nil {
		facts["maestro"] = route
	}
	won, err := st.CompleteWorkspaceChatRun(store.WorkspaceChatRun{
		ID: run.ID, AgentID: result.AgentID, Provider: result.Provider, Profile: result.Profile, RuntimeID: result.RuntimeID,
	}, result.Output, mustJSON(facts))
	if err != nil {
		if failWorkspaceChatRun(st, run, "persist", "could not store the assistant answer") {
			notifyOutcome(store.WorkspaceChatRunFailed, "falha ao salvar resposta")
		}
		return
	}
	if won {
		notifyOutcome(store.WorkspaceChatRunCompleted, "resposta pronta")
	}
}

// workspaceChatHistory renders the prior conversation (before the current
// user turn) as bounded history for the delegated turn. System notes are
// skipped: they are Nexus plumbing, not conversation content.
func workspaceChatHistory(st *store.Store, sessionID, currentUserTurnID string) []nexus.SingleTurnHistoryEntry {
	turns, err := st.ListWorkspaceChatTurns(sessionID, workspaceChatMaxTurns)
	if err != nil {
		return nil
	}
	files := map[string]store.WorkspaceChatAttachment{}
	if stored, err := st.ListWorkspaceChatAttachments(sessionID); err == nil {
		for _, item := range stored {
			files[item.ID] = item
		}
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
		out = append(out, nexus.SingleTurnHistoryEntry{Role: role, Text: chatTurnHistoryText(turn, files)})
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
		"id":             run.ID,
		"session_id":     run.SessionID,
		"user_turn_id":   run.UserTurnID,
		"seq":            run.Seq,
		"status":         run.Status,
		"agent_id":       run.AgentID,
		"provider":       run.Provider,
		"profile":        run.Profile,
		"model":          run.Model,
		"execution_mode": run.ExecutionMode,
		"runtime_id":     run.RuntimeID,
		"error":          run.Error,
		"created_at":     run.CreatedAt,
		"updated_at":     run.UpdatedAt,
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
	view := workspaceRunView(run)
	if progress, ok := h.chatProgress.Load(run.ID); ok {
		view["progress"] = progress
	}
	writeJSON(w, http.StatusOK, view)
}

// handleWorkspaceChatRunCancel aborts the delegated turn of one run. It is
// idempotent: canceling an already terminal run returns its final state
// instead of failing. The answer is sent only after the agent stopped: the
// background execution confirms it and records an honest SYSTEM turn, so the
// thread never silently loses a request.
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

	if execution := h.chatExecution(run.ID); execution != nil {
		execution.cancel(errChatCanceledByUser)
		if !execution.wait(time.After(workspaceChatStopWait)) {
			writeChatStopUnconfirmed(w)
			return
		}
	} else {
		// The server that started this run is gone, but its agent may not be.
		if err := h.stopRunRuntime(run); err != nil {
			writeChatStopUnconfirmed(w)
			return
		}
		closeChatRun(st, run, store.WorkspaceChatRunCancelled, "cancelled", chatNoteCanceled) //nolint:misspell // persisted workspace chat event token
	}
	final, err := st.GetWorkspaceChatRun(run.ID)
	if err != nil || final == nil {
		final = run
	}
	writeJSON(w, http.StatusOK, workspaceRunView(final))
}
