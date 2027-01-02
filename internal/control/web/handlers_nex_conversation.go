package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Saved clients need the same retention limit as SQLite to avoid keeping
// evicted messages in the HUD or handing them off to Workspace Chat.
func nexHistoryLimit(w http.ResponseWriter) (int, bool) {
	cfg, err := coreconfig.LoadConfig()
	if err != nil || cfg.NexHistoryExchanges < 0 || cfg.NexHistoryExchanges > store.MaxNexHistoryExchanges {
		writeError(w, http.StatusServiceUnavailable, "Nex history configuration unavailable")
		return 0, false
	}
	limit := cfg.NexHistoryExchanges
	if limit == 0 {
		limit = store.MaxNexHistoryExchanges
	}
	w.Header().Set("X-Nex-History-Exchanges", strconv.Itoa(limit))
	return limit, true
}

// handleNexConversation exposes operational conversation history to clients
// of the same authenticated local Nexus owner. No Maestro dependency and no
// export of provider credentials. All mutations require CSRF via authMiddleware.
func (h *NexusHandler) handleNexConversation(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.nexus == nil {
		writeError(w, http.StatusServiceUnavailable, "Nex unavailable")
		return
	}
	query := r.URL.Query()
	conversationID := query.Get("conversation_id")
	named := r.URL.Path == nexNamedConversationPath
	if named && (len(query["conversation_id"]) != 1 || strings.TrimSpace(conversationID) == "" ||
		len(conversationID) > 128 || query.Get("list") == "true" || query.Get("import") == "true") {
		writeError(w, http.StatusBadRequest, "named Nex conversation required")
		return
	}
	projectID := strings.TrimSpace(query.Get("project_id"))
	if len(projectID) > 128 {
		writeError(w, http.StatusBadRequest, "invalid project id")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodDelete && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Nex conversation unavailable")
		return
	}
	if projectID != "" {
		if _, err := st.GetProject(projectID); err != nil {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
	}
	if query.Get("import") == "true" {
		if r.Method != http.MethodPost || conversationID != "" {
			writeError(w, http.StatusBadRequest, "import requires a new conversation")
			return
		}
		importNexConversation(w, r, st, projectID)
		return
	}
	if query.Get("recovery") == "true" && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	key := [2]string{projectID, conversationID}
	if r.Method == http.MethodDelete || (r.Method == http.MethodPost && (conversationID != "" || query.Get("recovery") == "true")) {
		if _, busy := h.nexPendingRequests.LoadOrStore(key, ""); busy {
			writeError(w, http.StatusConflict, "Nex request in progress")
			return
		}
		defer h.nexPendingRequests.Delete(key)
	}
	if r.Method == http.MethodPost {
		if query.Get("recovery") == "true" {
			changeNexRecovery(w, r, st, projectID, conversationID)
			return
		}
		var body struct {
			Operation string `json:"operation"`
			Title     string `json:"title"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		if decoder.Decode(&body) != nil || decoder.Decode(&struct{}{}) != io.EOF || (named && body.Operation == "create") {
			writeError(w, http.StatusBadRequest, "invalid conversation request")
			return
		}
		id, err := st.ChangeNexThread(projectID, body.Operation, conversationID, body.Title)
		if err != nil {
			writeNexSaveError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"conversation_id": id})
		return
	}
	thread, err := st.OpenNexThread(projectID, conversationID, r.Method == http.MethodDelete)
	if err != nil {
		writeNexSaveError(w, err)
		return
	}
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Cache-Control", "no-store")
		if query.Get("list") == "true" {
			threads, err := st.ListNexThreads(projectID, query.Get("q"))
			if err != nil {
				writeError(w, http.StatusServiceUnavailable, "Nex conversations unavailable")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"conversations": threads})
			return
		}
		exchanges, ok := nexHistoryLimit(w)
		if !ok {
			return
		}
		if query.Has("request_id") {
			id := query.Get("request_id")
			if len(id) < 8 || len(id) > 128 || strings.TrimSpace(id) != id {
				writeError(w, http.StatusBadRequest, "invalid request id")
				return
			}
			if current, pending := h.nexPendingRequests.Load(key); pending && current == id {
				writeJSON(w, http.StatusAccepted, map[string]string{"status": "pending"})
				return
			}
			answer, sequence, err := thread.NexCompletedReply(id)
			if err == store.ErrNotFound {
				writeJSON(w, http.StatusOK, map[string]string{"status": "unknown"})
				return
			}
			if err != nil {
				writeError(w, http.StatusServiceUnavailable, "Nex conversation unavailable")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "completed", "source": "stored", "answer": answer, "user_sequence": sequence})
			return
		}
		if query.Get("export") == "true" {
			backup, err := thread.ConversationSnapshot(store.MaxNexHistoryExchanges)
			if err != nil {
				writeNexSaveError(w, err)
				return
			}
			w.Header().Set("Content-Disposition", `attachment; filename="nex-conversation.json"`)
			writeJSON(w, http.StatusOK, backup)
			return
		}
		if query.Get("preview") == "true" {
			previewNexConversation(w, thread, exchanges)
			return
		}
		turns, err := thread.ListNexConversation(min(60, 2*exchanges))
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "Nex conversation unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"turns": turns, "persisted": true})
	case http.MethodDelete:
		if rawSequence, ok := query["user_sequence"]; ok {
			if len(rawSequence) != 1 {
				writeError(w, http.StatusBadRequest, "invalid user sequence")
				return
			}
			sequence, parseErr := strconv.ParseInt(rawSequence[0], 10, 64)
			if parseErr != nil || sequence <= 0 {
				writeError(w, http.StatusBadRequest, "invalid user sequence")
				return
			}
			if err := thread.DeleteLatestNexConversationExchange(sequence); err != nil {
				if err == store.ErrNexConversationConflict {
					writeError(w, http.StatusConflict, "Nex conversation changed")
					return
				}
				writeError(w, http.StatusServiceUnavailable, "could not edit Nex conversation")
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "exchange_removed"})
			return
		}
		if err := thread.DeleteNexConversation(); err != nil {
			writeNexSaveError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	}
}

// Keep the schema contract explicit at compilation time. The Nex assistant
// never needs direct access to Composer's semantic planning turn schema.
var _ = store.NexConversationTurn{}
