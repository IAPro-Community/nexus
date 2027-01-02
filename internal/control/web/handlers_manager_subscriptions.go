package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func (h *NexusHandler) handleManagerSubscriptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	session := h.auth.AuthenticateRequest(r)
	if session == nil || !session.CanManage() {
		writeError(w, http.StatusForbidden, "manager permission required")
		return
	}
	// Writes are attributed to the authenticated session in the audit chain.
	actor := "session:" + session.ID
	if session.Role != "" {
		actor = actor + " role=" + session.Role
	}
	auditCtx := store.WithAuditActor(r.Context(), actor)
	if h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	st := h.nexus.Store()
	if r.URL.Path == "/api/v1/manager/subscriptions/history" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		rows, err := st.ListManualSubscriptionHistory(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "subscription history unavailable")
			return
		}
		audit, err := st.ListManagerAuditEntries(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "subscription history provenance unavailable")
			return
		}
		out := make([]managerSubscriptionHistoryResponse, 0, len(rows))
		for _, entry := range rows {
			row := managerSubscriptionHistoryResponse{ManualSubscription: entry}
			if provenance := findManagerAuditProvenance(audit, entry.ID, entry.Revision, "manager.subscription."); provenance != nil {
				row.AuditActor = provenance.Actor
				row.AuditAction = provenance.Action
				row.AuditSequence = provenance.Sequence
				row.AuditEntryHash = provenance.EntryHash
			}
			out = append(out, row)
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	if r.URL.Path == "/api/v1/manager/subscriptions/link" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var body struct {
			ID                 string `json:"id"`
			Revision           int64  `json:"revision"`
			Provider           string `json:"provider"`
			Profile            string `json:"profile"`
			ScopeKey           string `json:"scope_key"`
			AssignmentRevision int64  `json:"assignment_revision"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid link")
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
		for _, a := range accounts {
			if a.Provider == body.Provider && a.Profile == body.Profile && a.Authenticated && a.AccountWarning == "" && a.Scope.Verifiable() && a.Scope.Key() == body.ScopeKey {
				matched = true
				break
			}
		}
		if !matched {
			writeError(w, http.StatusConflict, "account identity unavailable or changed")
			return
		}
		err = st.LinkManualSubscription(auditCtx, body.ID, body.Revision, body.ScopeKey, body.AssignmentRevision, time.Now().UTC())
		switch {
		case errors.Is(err, store.ErrInvalidManagerAssignment):
			writeError(w, http.StatusBadRequest, "invalid link")
		case errors.Is(err, store.ErrManagerAssignmentConflict):
			writeError(w, http.StatusConflict, "subscription or account changed; reload before linking")
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not link subscription")
		default:
			writeJSON(w, http.StatusOK, map[string]bool{"linked": true})
		}
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := st.ListManualSubscriptions(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "subscriptions unavailable")
			return
		}
		writeJSON(w, http.StatusOK, rows)
	case http.MethodPut:
		var body store.ManualSubscription
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid subscription")
			return
		}
		saved, err := st.PutManualSubscription(auditCtx, body, time.Now().UTC())
		switch {
		case errors.Is(err, store.ErrInvalidManagerAssignment):
			writeError(w, http.StatusBadRequest, "invalid subscription")
		case errors.Is(err, store.ErrManagerAssignmentConflict):
			writeError(w, http.StatusConflict, "subscription changed; reload before editing")
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not save subscription")
		default:
			writeJSON(w, http.StatusOK, saved)
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
