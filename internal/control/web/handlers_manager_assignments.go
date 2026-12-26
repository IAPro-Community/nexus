package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Manager metadata is available only to existing controller sessions.
// A narrower manager-only remote role is a separate authorization feature.
func (h *NexusHandler) handleManagerAssignments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	// Authorization runs before any availability check. Reporting an internal
	// resource state to an unauthenticated caller would leak server state and
	// mask the real 403 from remote clients.
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	session := h.auth.AuthenticateRequest(r)
	if session == nil || !session.CanManage() {
		writeError(w, http.StatusForbidden, "manager permission required")
		return
	}
	if h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	st := h.nexus.Store()
	switch r.Method {
	case http.MethodGet:
		rows, err := st.ListManagerAssignments(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "manager assignments unavailable")
			return
		}
		writeJSON(w, http.StatusOK, rows)
	case http.MethodPut:
		var body struct {
			Provider string `json:"provider"`
			Profile  string `json:"profile"`
			store.ManagerAssignment
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil || dec.Decode(new(any)) != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid manager assignment")
			return
		}
		if h.resources == nil {
			writeError(w, http.StatusServiceUnavailable, "account registry unavailable")
			return
		}
		accounts, err := h.listManagerResources(r.Context())
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "account registry unavailable")
			return
		}
		matched := false
		for _, account := range accounts {
			if account.Provider == body.Provider && account.Profile == body.Profile &&
				account.Authenticated && account.AccountWarning == "" &&
				account.Scope.Verifiable() && account.Scope.Key() == body.ScopeKey {
				matched = true
				break
			}
		}
		if !matched {
			writeError(w, http.StatusConflict, "account identity unavailable or changed; refresh and reconnect")
			return
		}
		// The audit actor is the authenticated session, never a client field.
		actor := "session:" + session.ID
		if session.Role != "" {
			actor = actor + " role=" + session.Role
		}
		saved, err := st.PutManagerAssignment(store.WithAuditActor(r.Context(), actor), body.ManagerAssignment, time.Now().UTC())
		switch {
		case errors.Is(err, store.ErrInvalidManagerAssignment):
			writeError(w, http.StatusBadRequest, "invalid manager assignment")
		case errors.Is(err, store.ErrManagerAssignmentConflict):
			writeError(w, http.StatusConflict, "assignment changed; reload before editing")
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not save manager assignment")
		default:
			writeJSON(w, http.StatusOK, saved)
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
