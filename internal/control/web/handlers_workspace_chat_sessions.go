package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	workspaceChatMaxTurns       = 500
	workspaceChatListPage       = 50
	workspaceChatMaxListed      = 500
	workspaceChatMaxTitleRunes  = 200
	workspaceChatMaxBodyBytes   = 1 << 20
	workspaceChatMaxPromptRunes = 64 << 10
)

// projectStore resolves the project store or answers 503 for the handler.
func (h *NexusHandler) projectStore(w http.ResponseWriter) *store.Store {
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Nexus project store unavailable")
		return nil
	}
	return st
}

func workspaceChatParts(path string) []string {
	return strings.Split(strings.TrimPrefix(path, "/api/v1/projects/"), "/")
}

func decodeWorkspaceChatBody(r *http.Request, into any) error {
	if r.Body == nil {
		return errors.New("request body is required")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, workspaceChatMaxBodyBytes))
	if err := decoder.Decode(into); err != nil {
		return errors.New("invalid JSON body")
	}
	return nil
}

// chatListLimit is how many conversations a request gets.
func chatListLimit(raw string) int {
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return workspaceChatListPage
	}
	return min(limit, workspaceChatMaxListed)
}

// handleWorkspaceChatSessions serves the durable chat threads of one project:
// GET lists threads, POST creates one.
func (h *NexusHandler) handleWorkspaceChatSessions(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat or .../projects/{id}/workspace-chat/sessions
	if len(parts) < 2 || len(parts) > 3 || parts[0] == "" || parts[1] != "workspace-chat" || (len(parts) == 3 && parts[2] != "sessions") {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	projectID := parts[0]
	st := h.projectStore(w)
	if st == nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		// ?q= looks inside the messages too; ?limit= asks for older ones.
		limit := chatListLimit(r.URL.Query().Get("limit"))
		var err error
		var sessions []store.WorkspaceChatMatch
		if words := strings.TrimSpace(r.URL.Query().Get("q")); words != "" {
			sessions, err = st.SearchWorkspaceChatSessions(projectID, words, limit)
		} else {
			var listed []store.WorkspaceChatSession
			listed, err = st.ListWorkspaceChatSessions(projectID, limit)
			for _, session := range listed {
				sessions = append(sessions, store.WorkspaceChatMatch{WorkspaceChatSession: session})
			}
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// First-use visibility: a reload/mount that happens during an accepted
		// run must be able to reattach to the live execution instead of
		// pretending the thread is idle. Each session carries its active run
		// (if any) so the client can poll the real state by id.
		type sessionWithRun struct {
			store.WorkspaceChatMatch
			ActiveRun *store.WorkspaceChatRun `json:"active_run,omitempty"`
		}
		out := make([]sessionWithRun, 0, len(sessions))
		for _, session := range sessions {
			item := sessionWithRun{WorkspaceChatMatch: session}
			if active, aerr := st.ActiveWorkspaceChatRun(session.ID); aerr == nil && active != nil {
				item.ActiveRun = active
			}
			out = append(out, item)
		}
		writeJSON(w, http.StatusOK, out)
	case http.MethodPost:
		var body struct {
			Title         string `json:"title"`
			Provider      string `json:"provider"`
			Profile       string `json:"profile"`
			Model         string `json:"model"`
			ExecutionMode string `json:"execution_mode"`
			ViaMaestro    bool   `json:"via_maestro"`
			RequestID     string `json:"request_id,omitempty"`
		}
		if err := decodeWorkspaceChatBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if body.ViaMaestro && !chatMaestroEnabled() {
			writeError(w, http.StatusBadRequest, chatMaestroOff)
			return
		}
		requested := body
		requested.RequestID = ""
		admission, ok := h.admitAsk(w, "create-chat:"+projectID, body.RequestID, requested)
		if !ok {
			return
		}
		session, err := st.CreateWorkspaceChatSession(store.WorkspaceChatSession{
			ProjectID:     projectID,
			Title:         strings.TrimSpace(body.Title),
			Provider:      strings.TrimSpace(body.Provider),
			Profile:       strings.TrimSpace(body.Profile),
			Model:         strings.TrimSpace(body.Model),
			ExecutionMode: strings.TrimSpace(body.ExecutionMode),
			ViaMaestro:    body.ViaMaestro,
		})
		if err != nil {
			admission.failed(err)
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		admission.delivered(session)
		writeJSON(w, http.StatusCreated, session)
	default:
		writeError(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

// handleWorkspaceChatSession serves one chat thread: GET loads it, DELETE
// removes it (turns cascade) and PATCH renames it.
func (h *NexusHandler) handleWorkspaceChatSession(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat/sessions/{sid} -> 4 segments
	if len(parts) != 4 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[3] == "" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	id := parts[3]
	st := h.projectStore(w)
	if st == nil {
		return
	}
	session, err := st.GetWorkspaceChatSession(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if session != nil && session.ProjectID != parts[0] {
		// Cross-project IDOR: the session exists but belongs to another
		// project; answering would leak its existence and content.
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}
	if session == nil {
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, session)
	case http.MethodDelete:
		// The conversation is the only place to follow and stop its agents, so
		// they are stopped first. If that cannot be confirmed it stays.
		if err := h.stopChatSession(st, id); errors.Is(err, errChatStopUnconfirmed) {
			writeChatStopUnconfirmed(w)
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := st.DeleteWorkspaceChatSession(id); errors.Is(err, store.ErrWorkspaceChatRunActive) {
			writeChatStopUnconfirmed(w)
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		sweepChatAttachments(st)
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	case http.MethodPatch:
		var body struct {
			Title         *string `json:"title"`
			Provider      *string `json:"provider"`
			Profile       *string `json:"profile"`
			Model         *string `json:"model"`
			ExecutionMode *string `json:"execution_mode"`
			ViaMaestro    *bool   `json:"via_maestro"`
		}
		if err := decodeWorkspaceChatBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if body.Title == nil && body.Provider == nil && body.Profile == nil && body.Model == nil && body.ExecutionMode == nil && body.ViaMaestro == nil {
			writeError(w, http.StatusBadRequest, "no fields to update")
			return
		}
		if body.ViaMaestro != nil && *body.ViaMaestro && !chatMaestroEnabled() {
			writeError(w, http.StatusBadRequest, chatMaestroOff)
			return
		}
		if body.Title != nil {
			title := strings.TrimSpace(*body.Title)
			if title == "" || utf8.RuneCountInString(title) > workspaceChatMaxTitleRunes {
				writeError(w, http.StatusBadRequest, "title must be 1..200 characters")
				return
			}
			if err := st.UpdateWorkspaceChatSessionTitle(id, title); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		if body.Provider != nil || body.Profile != nil || body.Model != nil || body.ExecutionMode != nil {
			nextProvider := session.Provider
			nextProfile := session.Profile
			nextModel := session.Model
			nextMode := session.ExecutionMode
			if body.Provider != nil {
				nextProvider = strings.TrimSpace(*body.Provider)
			}
			if body.Profile != nil {
				nextProfile = strings.TrimSpace(*body.Profile)
			}
			if body.Model != nil {
				nextModel = strings.TrimSpace(*body.Model)
			}
			if body.ExecutionMode != nil {
				nextMode = strings.TrimSpace(*body.ExecutionMode)
			}
			if err := st.UpdateWorkspaceChatSessionControls(id, nextProvider, nextProfile, nextModel, nextMode); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
		if body.ViaMaestro != nil {
			if err := st.SetWorkspaceChatSessionMaestro(id, *body.ViaMaestro); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		updated, err := st.GetWorkspaceChatSession(id)
		if err != nil || updated == nil {
			writeError(w, http.StatusInternalServerError, "workspace chat session reload failed")
			return
		}
		writeJSON(w, http.StatusOK, updated)
	default:
		writeError(w, http.StatusMethodNotAllowed, "GET, DELETE or PATCH required")
	}
}

// handleWorkspaceChatTurns serves the turn list of one chat thread (GET) and
// appends user turns (POST). Assistant turns are appended by the execution
// path only; the UI never fabricates assistant content.
func (h *NexusHandler) handleWorkspaceChatTurns(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat/sessions/{sid}/turns -> 5 segments
	if len(parts) != 5 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[3] == "" || parts[4] != "turns" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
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
	if session != nil && session.ProjectID != parts[0] {
		// Cross-project IDOR: never answer across project boundaries.
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}
	if session == nil {
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		turns, err := st.ListWorkspaceChatTurns(sessionID, workspaceChatMaxTurns)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, turns)
	case http.MethodPost:
		var body struct {
			Content     string          `json:"content"`
			Kind        string          `json:"kind"`
			PayloadJSON json.RawMessage `json:"payload_json,omitempty"`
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
		payload := ""
		if len(body.PayloadJSON) > 0 {
			compact := &bytes.Buffer{}
			if err := json.Compact(compact, body.PayloadJSON); err != nil {
				writeError(w, http.StatusBadRequest, "payload_json must be a JSON value")
				return
			}
			payload = compact.String()
		}
		turn, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
			SessionID:   sessionID,
			Role:        store.WorkspaceChatUser,
			Content:     content,
			Kind:        strings.TrimSpace(body.Kind),
			PayloadJSON: payload,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, turn)
	default:
		writeError(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

// handleWorkspaceChatResolve previews the exact resource that would run a turn
// for either a project draft (.../workspace-chat/resolve) or an existing
// session (.../workspace-chat/sessions/{sid}/resolve) without launching a CLI
// or spending quota.
func (h *NexusHandler) handleWorkspaceChatResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	parts := workspaceChatParts(r.URL.Path)
	if len(parts) < 3 || parts[0] == "" || parts[1] != "workspace-chat" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	projectID := parts[0]
	var session *store.WorkspaceChatSession
	if len(parts) == 5 && parts[2] == "sessions" && parts[3] != "" && parts[4] == "resolve" {
		st := h.projectStore(w)
		if st == nil {
			return
		}
		var err error
		session, err = st.GetWorkspaceChatSession(parts[3])
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if session == nil || session.ProjectID != projectID {
			writeError(w, http.StatusNotFound, "workspace chat session not found")
			return
		}
	} else if len(parts) != 3 || parts[2] != "resolve" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}

	var body struct {
		Provider      *string `json:"provider"`
		Profile       *string `json:"profile"`
		Model         *string `json:"model"`
		ExecutionMode *string `json:"execution_mode"`
		Content       string  `json:"content"`
	}
	if err := decodeWorkspaceChatBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	provider := ""
	profile := ""
	model := ""
	mode := "SAFE"
	if session != nil {
		provider = session.Provider
		profile = session.Profile
		model = session.Model
		if session.ExecutionMode != "" {
			mode = session.ExecutionMode
		}
	}
	if body.Provider != nil {
		provider = strings.TrimSpace(*body.Provider)
	}
	if body.Profile != nil {
		profile = strings.TrimSpace(*body.Profile)
	}
	if body.Model != nil {
		model = strings.TrimSpace(*body.Model)
	}
	if body.ExecutionMode != nil {
		mode = strings.ToUpper(strings.TrimSpace(*body.ExecutionMode))
		if mode == "" {
			mode = "SAFE"
		}
		if mode != "SAFE" && mode != "YOLO" {
			writeError(w, http.StatusBadRequest, "execution_mode must be SAFE or YOLO")
			return
		}
	}

	resolved, err := h.nexus.ResolveSingleTurnResource(r.Context(), nexus.SingleTurnDelegateRequest{
		ProjectID:         projectID,
		Prompt:            strings.TrimSpace(body.Content),
		PreferProvider:    provider,
		PreferProfile:     profile,
		PreferModel:       model,
		ExplicitSelection: provider != "" || profile != "",
		ExecutionMode:     mode,
		Consult:           mode != "YOLO",
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, chatResolvedView{
		SingleTurnResolvedResource: resolved,
		Maestro:                    chatMaestroState(),
		Models:                     chatModelsFor(resolved.Provider, resolved.Profile),
	})
}
