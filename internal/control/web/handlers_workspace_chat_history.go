package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func parseWorkspaceChatTitle(reader io.Reader) (string, error) {
	var body struct {
		Title string `json:"title"`
	}
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return "", err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return "", store.ErrWorkspaceChatInvalid
	}
	title := strings.TrimSpace(body.Title)
	if title == "" || len(title) > 256 {
		return "", store.ErrWorkspaceChatInvalid
	}
	return title, nil
}

// Local operational chat history. Project routes enforce authenticated owner
// control and CSRF before invoking this handler. There is deliberately no
// provider dispatch or browser-authored turn/event endpoint.
func (h *NexusHandler) handleWorkspaceChatHistory(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/projects/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] != "workspace-chat" {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	if len(parts) != 2 && (len(parts) != 4 || parts[2] == "" || parts[3] != "turns") {
		writeError(w, http.StatusNotFound, "invalid workspace chat route")
		return
	}
	if r.Method != http.MethodGet && (r.Method != http.MethodPost || len(parts) != 2) {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if h == nil || h.nexus == nil {
		writeError(w, http.StatusServiceUnavailable, "Nexus project store unavailable")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Nexus project store unavailable")
		return
	}
	if _, err := st.GetProject(parts[0]); err != nil {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	if len(parts) == 2 {
		if r.Method == http.MethodGet {
			chats, err := st.ListWorkspaceChats(r.Context(), parts[0])
			if err != nil {
				writeError(w, http.StatusServiceUnavailable, "workspace chat history unavailable")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"sessions": chats})
			return
		}
		title, err := parseWorkspaceChatTitle(http.MaxBytesReader(w, r.Body, 4096))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid workspace chat title")
			return
		}
		chat, err := st.CreateWorkspaceChat(r.Context(), parts[0], title)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "workspace chat creation unavailable")
			return
		}
		writeJSON(w, http.StatusCreated, chat)
		return
	}
	var after int64
	if raw := r.URL.Query().Get("after"); raw != "" {
		after, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || after < 0 {
			writeError(w, http.StatusBadRequest, "invalid history cursor")
			return
		}
	}
	turns, err := st.ListWorkspaceChatTurns(r.Context(), parts[0], parts[2], after)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "workspace chat not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "workspace chat history unavailable")
		return
	}
	next := after
	if len(turns) > 0 {
		next = turns[len(turns)-1].Sequence
	}
	writeJSON(w, http.StatusOK, map[string]any{"turns": turns, "next_cursor": next})
}
