package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type managerAssignmentHistoryResponse struct {
	store.ManagerAssignment
	AuditActor     string `json:"audit_actor,omitempty"`
	AuditAction    string `json:"audit_action,omitempty"`
	AuditSequence  int64  `json:"audit_sequence,omitempty"`
	AuditEntryHash string `json:"audit_entry_hash,omitempty"`
}

type managerSubscriptionHistoryResponse struct {
	store.ManualSubscription
	AuditActor     string `json:"audit_actor,omitempty"`
	AuditAction    string `json:"audit_action,omitempty"`
	AuditSequence  int64  `json:"audit_sequence,omitempty"`
	AuditEntryHash string `json:"audit_entry_hash,omitempty"`
}

func managerAuditRevision(reason string) (int64, bool) {
	fields := strings.Fields(reason)
	// Links recorded before the shared format carry the revision they replaced
	// ("scope=<scope> revision=<n>"); the link itself produced the next one.
	if len(fields) >= 2 && strings.HasPrefix(fields[0], "scope=") {
		if previous, found := strings.CutPrefix(fields[len(fields)-1], "revision="); found {
			revision, err := strconv.ParseInt(previous, 10, 64)
			return revision + 1, err == nil && revision > 0
		}
	}
	if len(fields) < 2 || fields[0] != "revision" {
		return 0, false
	}
	revision, err := strconv.ParseInt(fields[1], 10, 64)
	return revision, err == nil && revision > 0
}

func findManagerAuditProvenance(entries []store.AuditEntry, subject string, revision int64, actionPrefix string) *store.AuditEntry {
	for index := len(entries) - 1; index >= 0; index-- {
		entry := entries[index]
		auditRevision, validRevision := managerAuditRevision(entry.Reason)
		if entry.Subject == subject && strings.HasPrefix(entry.Action, actionPrefix) &&
			validRevision && auditRevision == revision {
			return &entries[index]
		}
	}
	return nil
}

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
	audit, err := h.nexus.Store().ListManagerAuditEntries(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "manager history provenance unavailable")
		return
	}
	out := make([]managerAssignmentHistoryResponse, 0, len(history))
	for _, entry := range history {
		row := managerAssignmentHistoryResponse{ManagerAssignment: entry}
		if provenance := findManagerAuditProvenance(audit, entry.ScopeKey, entry.Revision, "manager.assignment."); provenance != nil {
			row.AuditActor = provenance.Actor
			row.AuditAction = provenance.Action
			row.AuditSequence = provenance.Sequence
			row.AuditEntryHash = provenance.EntryHash
		}
		out = append(out, row)
	}
	writeJSON(w, http.StatusOK, out)
}
