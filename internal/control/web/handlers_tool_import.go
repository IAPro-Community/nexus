package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// toolImportAllowed keeps other tools' folders and conversation titles for the
// person in front of this computer. It applies to reading too.
func (h *NexusHandler) toolImportAllowed(w http.ResponseWriter, r *http.Request) bool {
	if h.projectRegistrationAllowed(r) && (h.auth == nil || h.auth.AuthenticateRequest(r).CanControl()) {
		return true
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "available only on this computer", "code": "LOCAL_ONLY"})
	return false
}

// writeToolImportError never repeats the reason in words: it could name a
// folder or a conversation.
func writeToolImportError(w http.ResponseWriter, err error) {
	var refused nexus.ToolImportError
	switch {
	case !errors.As(err, &refused):
		writeError(w, http.StatusServiceUnavailable, "the other tools could not be read")
	case refused.Code == nexus.ImportTooMany:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "too many items", "code": refused.Code})
	default:
		writeJSON(w, http.StatusConflict, map[string]string{"error": "not possible now", "code": refused.Code})
	}
}

// handleToolImport GET shows what other tools have; POST brings the choices.
func (h *NexusHandler) handleToolImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.toolImportAllowed(w, r) {
		return
	}
	if r.Method == http.MethodGet {
		preview, err := h.toolImport.Preview(r.Context())
		if err != nil {
			writeToolImportError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, preview)
		return
	}
	var body struct {
		Items []nexus.ToolImportItem `json:"items"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body) != nil || len(body.Items) == 0 {
		writeError(w, http.StatusBadRequest, "items are required")
		return
	}
	results, err := h.toolImport.Bring(r.Context(), body.Items)
	if err != nil {
		writeToolImportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": results})
}

// handleToolImportConversations GET lists the conversations of one folder.
func (h *NexusHandler) handleToolImportConversations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !h.toolImportAllowed(w, r) {
		return
	}
	list, err := h.toolImport.Conversations(r.Context(), r.URL.Query().Get("path"))
	if err != nil {
		writeToolImportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": list})
}
