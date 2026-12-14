package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	workspaceChatMaxTurns       = 500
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
	switch r.Method {
	case http.MethodGet:
		sessions, err := h.projectStore(w).ListWorkspaceChatSessions(projectID, 50)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sessions)
	case http.MethodPost:
		var body struct {
			Title    string `json:"title"`
			Provider string `json:"provider"`
		}
		if err := decodeWorkspaceChatBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		session, err := h.projectStore(w).CreateWorkspaceChatSession(store.WorkspaceChatSession{
			ProjectID: projectID,
			Title:     strings.TrimSpace(body.Title),
			Provider:  strings.TrimSpace(body.Provider),
		})
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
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
	session, err := h.projectStore(w).GetWorkspaceChatSession(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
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
		if err := h.projectStore(w).DeleteWorkspaceChatSession(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	case http.MethodPatch:
		var body struct {
			Title string `json:"title"`
		}
		if err := decodeWorkspaceChatBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		title := strings.TrimSpace(body.Title)
		if title == "" || utf8.RuneCountInString(title) > workspaceChatMaxTitleRunes {
			writeError(w, http.StatusBadRequest, "title must be 1..200 characters")
			return
		}
		if err := h.projectStore(w).UpdateWorkspaceChatSessionTitle(id, title); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		updated, err := h.projectStore(w).GetWorkspaceChatSession(id)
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
	session, err := h.projectStore(w).GetWorkspaceChatSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if session == nil {
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		turns, err := h.projectStore(w).ListWorkspaceChatTurns(sessionID, workspaceChatMaxTurns)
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
		turn, err := h.projectStore(w).AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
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
