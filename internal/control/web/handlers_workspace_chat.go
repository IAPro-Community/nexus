package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/handoff"
)

type workspaceChatPrepareBody struct {
	TurnID    string `json:"turn_id"`
	SessionID string `json:"session_id"`
	Provider  string `json:"provider"`
	Prompt    string `json:"prompt"`
}

func parseWorkspaceChatPrepare(reader io.Reader) (workspaceChatPrepareBody, error) {
	var body workspaceChatPrepareBody
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return body, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return body, errors.New("exactly one request object is required")
	}
	if strings.TrimSpace(body.Prompt) == "" || len(body.Prompt) > maestro.MaxPromptBytes ||
		maestro.CanonicalProvider(body.Provider) == "" || body.TurnID == "" || body.SessionID == "" {
		return body, maestro.ErrInvalidRequest
	}
	return body, nil
}

// POST /api/v1/projects/{id}/workspace-chat/prepare
// The existing route enforces auth, CSRF and control access. No browser-supplied
// filesystem path, permissions or executable is accepted. No LLM or runtime is
// launched: the returned route is advisory and must never be treated as consent.
func (h *NexusHandler) handleWorkspaceChatPrepare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/projects/"), "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] != "workspace-chat" || parts[2] != "prepare" {
		writeError(w, http.StatusNotFound, "invalid project route")
		return
	}
	body, err := parseWorkspaceChatPrepare(http.MaxBytesReader(w, r.Body, 512*1024))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid workspace chat preparation request")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Nexus project store unavailable")
		return
	}
	project, err := st.GetProject(parts[0])
	if err != nil {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	if _, err := st.GetWorkspaceChat(r.Context(), parts[0], body.SessionID); err != nil {
		writeError(w, http.StatusNotFound, "workspace chat not found")
		return
	}
	request := maestro.TurnRequest{
		SchemaVersion: maestro.SchemaVersion,
		TurnID:        body.TurnID, SessionID: body.SessionID,
		Provider: maestro.CanonicalProvider(body.Provider),
		CWD:      project.CanonicalPath, Prompt: body.Prompt,
	}
	if err := request.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid workspace chat preparation request")
		return
	}
	prepared, err := handoff.FetchMaestroWorkspaceTurn(r.Context(), request)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Maestro workspace turn preparation unavailable or rejected; verify the installed Maestro CLI supports route explain --compact")
		return
	}
	writeJSON(w, http.StatusOK, prepared)
}
