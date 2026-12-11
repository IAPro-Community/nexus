package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

type workspaceChatSendBody struct {
	TurnID  string `json:"turn_id"`
	Profile string `json:"profile"`
	Prompt  string `json:"prompt"`
}

func parseWorkspaceChatSend(reader io.Reader) (workspaceChatSendBody, error) {
	var body workspaceChatSendBody
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return body, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return body, maestro.ErrInvalidRequest
	}
	if body.TurnID == "" || body.Profile == "" || profile.ValidateName(body.Profile) != nil ||
		strings.TrimSpace(body.Prompt) == "" || len(body.Prompt) > protocol.MaxWorkspaceChatPromptBytes {
		return body, maestro.ErrInvalidRequest
	}
	return body, nil
}

// Serialize dedicated launch admission in the web controller; no lock is held
// during native model execution. The runtime ID is stable for this chat.
// The SessionHost separately serializes and durably reserves each turn.
var workspaceChatLaunchMu sync.Mutex

// Fence exact duplicate HTTP admissions before launcher/runtime resolution.
// The durable ledger and host admission remain authoritative across requests.
var workspaceChatAdmissions sync.Map

func dedicatedChatRuntime(ctx context.Context, st *store.Store, project store.Project, chat store.WorkspaceChatSession, profileName string) (registry.RuntimeSession, error) {
	registered, err := profile.Get("opencode", profileName)
	if err != nil || registered.Disabled {
		return registry.RuntimeSession{}, errors.New("OpenCode profile unavailable")
	}
	info, err := profile.GetAccountInfoContext(ctx, "opencode", profileName)
	if err != nil || !info.Authenticated || info.Email == "" || info.Health != model.HealthHealthy || !info.AccountScope.Verifiable() {
		return registry.RuntimeSession{}, errors.New("OpenCode profile scope unavailable")
	}
	runtimeID := "workspace-chat-" + chat.ID
	if !workspaceChatLaunchMu.TryLock() {
		return registry.RuntimeSession{}, errors.New("workspace chat launch admission busy")
	}
	defer workspaceChatLaunchMu.Unlock()
	reg := registry.DefaultRegistry()
	latest, historyErr := st.LatestWorkspaceChatTurn(ctx, project.ID, chat.ID)
	if historyErr != nil && !errors.Is(historyErr, store.ErrNotFound) {
		return registry.RuntimeSession{}, historyErr
	}
	if historyErr == nil && (latest.Outcome == "pending" || latest.Outcome == "unverified" || latest.RuntimeID != runtimeID || latest.AccountID != info.AccountScope.AccountID) {
		return registry.RuntimeSession{}, store.ErrWorkspaceChatConflict
	}
	if existing, ok := reg.Get(runtimeID); ok {
		if existing.ProjectID != project.ID || existing.Workspace != project.CanonicalPath ||
			existing.ProviderID != "opencode" || existing.ProfileID != profileName ||
			existing.AccountScope != info.AccountScope || existing.Labels["nexus.workspace_chat"] != "true" ||
			existing.Labels["nexus.workspace_chat_id"] != chat.ID || !existing.IsActive() || !existing.HostLive() {
			return registry.RuntimeSession{}, errors.New("existing runtime requires explicit reconciliation")
		}
		return existing, nil
	}
	if historyErr == nil {
		return registry.RuntimeSession{}, errors.New("native conversation must be reconciled; no silent replacement")
	}
	created, err := launcher.Default().Launch(ctx, launcher.LaunchOptions{
		RuntimeID: runtimeID, ProjectID: project.ID, ProjectName: project.Name,
		Title: "Workspace Chat", ProviderID: "opencode", ProfileID: profileName,
		AccountScope: info.AccountScope, Workspace: project.CanonicalPath,
		Timeout: 30 * time.Second,
		Options: map[string]any{"agent_protocol": "acp"},
		Labels: map[string]string{"nexus.workspace_chat": "true", "nexus.workspace_chat_id": chat.ID},
	})
	if err != nil || created == nil {
		return registry.RuntimeSession{}, errors.New("dedicated Maestro runtime unavailable")
	}
	return *created, nil
}

// POST .../workspace-chat/{session}/send: an explicit user send, never a
// browser-supplied executable, account scope, path, preparation or event.
// Keep the existing structured-harness opt-in for local certification.
func workspaceChatNotDispatched(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message, "code": "WORKSPACE_CHAT_NOT_DISPATCHED"})
}

// Stable, actionable errors for known pre-reservation failures. Unknown
// responses remain uncertain: never tell the UI that a replay is safe.
func workspaceChatAdmissionRemediation(code string) (int, string, bool) {
	switch code {
	case "WORKSPACE_CHAT_MAESTRO_PREPARATION":
		return http.StatusServiceUnavailable, "Maestro preparation failed; verify the installed official CLI with route explain --compact and check project access", true
	case "WORKSPACE_CHAT_MAESTRO_BUDGET":
		return http.StatusUnprocessableEntity, "Maestro context budget exceeded; reduce the message or split the task", true
	case "WORKSPACE_CHAT_ADMISSION_REJECTED":
		return http.StatusConflict, "turn admission rejected; verify the selected OpenCode account, quotas and conversation runtime", true
	default:
		return 0, "", false
	}
}

func (h *NexusHandler) handleWorkspaceChatSend(w http.ResponseWriter, r *http.Request, projectID, sessionID string) {
	if r.Method != http.MethodPost {
		workspaceChatNotDispatched(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if os.Getenv("NEXUS_EXPERIMENTAL_HARNESSES") != "1" {
		workspaceChatNotDispatched(w, http.StatusServiceUnavailable, "structured harness local validation is not enabled")
		return
	}
	body, err := parseWorkspaceChatSend(http.MaxBytesReader(w, r.Body, 64*1024))
	if err != nil {
		workspaceChatNotDispatched(w, http.StatusBadRequest, "invalid workspace chat send")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		workspaceChatNotDispatched(w, http.StatusServiceUnavailable, "workspace chat store unavailable")
		return
	}
	project, err := st.GetProject(projectID)
	if err != nil {
		workspaceChatNotDispatched(w, http.StatusNotFound, "project not found")
		return
	}
	chat, err := st.GetWorkspaceChat(r.Context(), projectID, sessionID)
	if err != nil {
		workspaceChatNotDispatched(w, http.StatusNotFound, "workspace chat not found")
		return
	}
	request := maestro.TurnRequest{
		SchemaVersion: maestro.SchemaVersion, SessionID: chat.ID, TurnID: body.TurnID,
		Provider: "opencode", CWD: project.CanonicalPath, Prompt: body.Prompt,
	}
	if err := request.Validate(); err != nil {
		workspaceChatNotDispatched(w, http.StatusBadRequest, "invalid workspace chat turn")
		return
	}
	// A concurrent request for the exact turn might be launching or preparing
	// but not yet reserved. Report uncertainty instead of a definitive rejection.
	admissionKey := [3]string{projectID, sessionID, body.TurnID}
	if _, loaded := workspaceChatAdmissions.LoadOrStore(admissionKey, struct{}{}); loaded {
		writeJSON(w, http.StatusAccepted, map[string]any{
			"session_id": sessionID, "turn_id": body.TurnID,
			"runtime_id": "workspace-chat-" + chat.ID,
			"reserved": false, "admission_uncertain": true,
		})
		return
	}
	defer workspaceChatAdmissions.Delete(admissionKey)
	// An existing ID is never sent again, even after the native host exits.
	if existing, err := st.GetWorkspaceChatTurn(r.Context(), projectID, sessionID, body.TurnID); err == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "turn already reserved", "code": "WORKSPACE_CHAT_ALREADY_RESERVED", "turn": existing})
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		workspaceChatNotDispatched(w, http.StatusServiceUnavailable, "workspace chat history unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	runtime, err := dedicatedChatRuntime(ctx, st, project, chat, body.Profile)
	if err != nil {
		workspaceChatNotDispatched(w, http.StatusConflict, "profile/runtime unavailable or conversation requires reconciliation")
		return
	}
	client, err := protocol.NewClientContext(ctx, runtime.RuntimeID)
	if err != nil {
		workspaceChatNotDispatched(w, http.StatusServiceUnavailable, "dedicated runtime not reachable")
		return
	}
	defer client.Close()
	resp, err := client.SendContext(ctx, protocol.CmdWorkspaceChatTurn, protocol.WorkspaceChatTurnPayload{
		ProjectID: projectID, SessionID: sessionID, TurnID: body.TurnID, Prompt: body.Prompt,
	})
	if err != nil {
		// A lost ACK can mean a durable reservation already exists. Return
		// the exact turn ID for polling; never retry or launch a replacement.
		if resp.Code == "WORKSPACE_CHAT_TURN_CONFLICT" {
			// A concurrent client may have reserved this exact ID after our
			// initial lookup. Return durable evidence, not a safe-retry code.
			if existing, lookupErr := st.GetWorkspaceChatTurn(r.Context(), projectID, sessionID, body.TurnID); lookupErr == nil {
				writeJSON(w, http.StatusConflict, map[string]any{"error": "turn already reserved", "code": "WORKSPACE_CHAT_ALREADY_RESERVED", "turn": existing})
				return
			} else if errors.Is(lookupErr, store.ErrNotFound) {
				workspaceChatNotDispatched(w, http.StatusConflict, "another turn is active or conversation requires reconciliation")
				return
			}
		}
		if status, message, ok := workspaceChatAdmissionRemediation(resp.Code); ok {
			workspaceChatNotDispatched(w, status, message)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"session_id": sessionID, "turn_id": body.TurnID, "runtime_id": runtime.RuntimeID,
			"reserved": false, "admission_uncertain": true,
		})
		return
	}
	var admission protocol.WorkspaceChatTurnAdmission
	if json.Unmarshal(resp.Data, &admission) != nil || !admission.Reserved ||
		admission.SessionID != sessionID || admission.TurnID != body.TurnID || admission.RuntimeID != runtime.RuntimeID {
		writeJSON(w, http.StatusAccepted, map[string]any{
			"session_id": sessionID, "turn_id": body.TurnID, "runtime_id": runtime.RuntimeID,
			"reserved": false, "admission_uncertain": true,
		})
		return
	}
	writeJSON(w, http.StatusAccepted, admission)
}

func (h *NexusHandler) handleWorkspaceChatTurnStatus(w http.ResponseWriter, r *http.Request, projectID, sessionID, turnID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "workspace chat store unavailable")
		return
	}
	turn, err := st.GetWorkspaceChatTurn(r.Context(), projectID, sessionID, turnID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "turn not recorded")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "workspace chat history unavailable")
		return
	}
	writeJSON(w, http.StatusOK, turn)
}

// Read the durable head and the existing dedicated profile binding without
// starting a provider or probing account credentials.
func (h *NexusHandler) handleWorkspaceChatState(w http.ResponseWriter, r *http.Request, projectID, sessionID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "workspace chat store unavailable")
		return
	}
	chat, err := st.GetWorkspaceChat(r.Context(), projectID, sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace chat not found")
		return
	}
	var latest *store.WorkspaceChatTurn
	v, err := st.LatestWorkspaceChatTurn(r.Context(), projectID, chat.ID)
	if err == nil {
		latest = &v
	} else if !errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusServiceUnavailable, "workspace chat history unavailable")
		return
	}
	profileName := ""
	enabled := os.Getenv("NEXUS_EXPERIMENTAL_HARNESSES") == "1"
	reason := ""
	if !enabled {
		reason = "experimental_harness_disabled"
	}
	if runtime, ok := registry.DefaultRegistry().Get("workspace-chat-" + chat.ID); ok {
		if runtime.ProjectID != projectID || runtime.Labels["nexus.workspace_chat_id"] != chat.ID ||
			runtime.Labels["nexus.workspace_chat"] != "true" || runtime.ProviderID != "opencode" {
			enabled, reason = false, "runtime_reconciliation_required"
		} else {
			profileName = runtime.ProfileID
			if !runtime.IsActive() || !runtime.HostLive() {
				enabled, reason = false, "runtime_reconciliation_required"
			}
		}
	} else if latest != nil {
		enabled, reason = false, "runtime_reconciliation_required"
	}
	if latest != nil && latest.Outcome == "unverified" {
		enabled, reason = false, "turn_reconciliation_required"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"latest": latest, "profile": profileName, "send_enabled": enabled, "reason": reason,
	})
}

// handleWorkspaceChatCancel requests provider cancellation, not runtime
// termination. Only native terminal evidence may finalize the stored turn.
func (h *NexusHandler) handleWorkspaceChatCancel(w http.ResponseWriter, r *http.Request, projectID, sessionID, turnID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "workspace chat store unavailable")
		return
	}
	turn, err := st.GetWorkspaceChatTurn(r.Context(), projectID, sessionID, turnID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "turn not recorded")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "workspace chat history unavailable")
		return
	}
	if turn.Outcome != "pending" || turn.RuntimeID != "workspace-chat-"+sessionID {
		writeError(w, http.StatusConflict, "turn is not pending")
		return
	}
	runtime, ok := registry.DefaultRegistry().Get(turn.RuntimeID)
	if !ok || runtime.ProjectID != projectID || runtime.ProviderID != "opencode" ||
		runtime.Labels["nexus.workspace_chat"] != "true" || runtime.Labels["nexus.workspace_chat_id"] != sessionID ||
		!runtime.HostLive() || runtime.AccountScope.AccountID != turn.AccountID {
		writeError(w, http.StatusConflict, "turn runtime unavailable; reconcile the same turn")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	client, err := protocol.NewClientContext(ctx, turn.RuntimeID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "dedicated runtime not reachable")
		return
	}
	defer client.Close()
	if _, err := client.SendContext(ctx, protocol.CmdWorkspaceChatCancel, protocol.WorkspaceChatCancelPayload{
		ProjectID: projectID, SessionID: sessionID, TurnID: turnID,
	}); err != nil {
		writeError(w, http.StatusConflict, "cancellation not confirmed; inspect the same turn")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"turn_id": turnID, "cancel_requested": true})
}
