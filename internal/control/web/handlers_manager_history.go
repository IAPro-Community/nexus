package web

import "net/http"

func (h *NexusHandler) handleManagerHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	if session := h.auth.AuthenticateRequest(r); session == nil || !session.CanManage() {
		writeError(w, http.StatusForbidden, "manager permission required")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	history, err := h.nexus.Store().ListManagerHistory(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "manager history unavailable")
		return
	}
	writeJSON(w, http.StatusOK, history)
}
