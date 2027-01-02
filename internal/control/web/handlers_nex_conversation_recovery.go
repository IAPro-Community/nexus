package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type nexSummaryEntry struct {
	UserSequence      int64     `json:"user_sequence"`
	AssistantSequence int64     `json:"assistant_sequence"`
	Question          string    `json:"question"`
	Answer            string    `json:"answer"`
	Source            string    `json:"source"`
	EvidenceIDs       []string  `json:"evidence_ids,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

func nexExcerpt(content string) string {
	text := []rune(strings.Join(strings.Fields(content), " "))
	if len(text) > 160 {
		return string(text[:159]) + "…"
	}
	return string(text)
}

// The digest is extractive and local. It never changes personal preferences
// or the model prompt. Only the recent history projection omits citations.
func previewNexConversation(w http.ResponseWriter, thread *store.NexThread, limit int) {
	snapshot, err := thread.ConversationSnapshot(limit)
	if err != nil {
		writeNexSaveError(w, err)
		return
	}
	recovery, err := thread.RecoveryState(limit)
	if err != nil {
		writeNexSaveError(w, err)
		return
	}
	summary := make([]nexSummaryEntry, 0, len(snapshot.Turns)/2)
	history := make([]nexAssistantTurn, 0, len(snapshot.Turns))
	if snapshot.Checksum != "" {
		for i := 1; i < len(snapshot.Turns); i += 2 {
			user, reply := snapshot.Turns[i-1], snapshot.Turns[i]
			summary = append(summary, nexSummaryEntry{
				UserSequence: user.Sequence, AssistantSequence: reply.Sequence,
				Question: nexExcerpt(user.Content), Answer: nexExcerpt(reply.Content),
				Source: reply.Source, EvidenceIDs: reply.EvidenceIDs, CreatedAt: reply.CreatedAt,
			})
			history = append(history, nexAssistantTurn{Role: user.Role, Content: user.Content},
				nexAssistantTurn{Role: reply.Role, Content: reply.Content})
		}
	}
	context, ok := boundNexHistory(history)
	if !ok {
		writeNexSaveError(w, store.ErrNexConversationConflict)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"project_id": snapshot.ProjectID, "conversation_id": snapshot.ConversationID,
		"summary": summary, "context": context, "external_sent": false,
		"complete": snapshot.Checksum != "", "recovery": recovery,
	})
}

// Allow the maximum bounded history even when JSON escapes each byte.
const nexBackupBodyLimit = 10 << 20

func decodeNexRecoveryRequest(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) bool {
	w.Header().Set("Cache-Control", "no-store")
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(dst)
	if err == nil {
		err = decoder.Decode(&struct{}{})
		if errors.Is(err, io.EOF) {
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "Nex backup too large")
	} else {
		writeError(w, http.StatusBadRequest, "invalid Nex recovery request")
	}
	return false
}

func importNexConversation(w http.ResponseWriter, r *http.Request, st *store.Store, projectID string) {
	var body struct {
		Confirmed bool                        `json:"confirmed"`
		Title     string                      `json:"title"`
		Backup    store.NexConversationBackup `json:"backup"`
	}
	if !decodeNexRecoveryRequest(w, r, nexBackupBodyLimit, &body) {
		return
	}
	if !body.Confirmed {
		writeError(w, http.StatusBadRequest, "Nex import requires confirmation")
		return
	}
	limit, ok := nexHistoryLimit(w)
	if !ok {
		return
	}
	id, err := st.ImportNexBackup(projectID, body.Title, body.Backup, limit)
	writeNexRestore(w, id, err)
}

func changeNexRecovery(w http.ResponseWriter, r *http.Request, st *store.Store, projectID, conversationID string) {
	var body struct {
		Operation string `json:"operation"`
		Confirmed bool   `json:"confirmed"`
		Title     string `json:"title"`
		Sequence  int64  `json:"sequence"`
	}
	if !decodeNexRecoveryRequest(w, r, 4096, &body) {
		return
	}
	if !body.Confirmed || (body.Operation != "enable" && body.Operation != "disable" && body.Operation != "restore") {
		writeError(w, http.StatusBadRequest, "invalid Nex recovery operation")
		return
	}
	thread, err := st.OpenNexThread(projectID, conversationID, body.Operation == "enable")
	if err != nil {
		writeNexSaveError(w, err)
		return
	}
	limit := store.MaxNexHistoryExchanges
	if body.Operation != "disable" {
		var ok bool
		if limit, ok = nexHistoryLimit(w); !ok {
			return
		}
	}
	if body.Operation == "restore" {
		id, err := thread.RestoreRecoveryPoint(body.Sequence, body.Title, limit)
		writeNexRestore(w, id, err)
		return
	}
	if err := thread.SetRecovery(body.Operation == "enable", limit); err != nil {
		writeNexSaveError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": body.Operation == "enable"})
}

func writeNexRestore(w http.ResponseWriter, id string, err error) {
	if errors.Is(err, store.ErrInvalidNexBackup) {
		writeError(w, http.StatusBadRequest, "invalid or out-of-scope Nex backup")
		return
	}
	if err != nil {
		writeNexSaveError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"conversation_id": id})
}
