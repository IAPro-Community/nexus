package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

var ErrInvalidNexBackup = errors.New("invalid Nex conversation backup")

// NexConversationBackup extends the original export. The checksum detects
// accidental changes. Treat all imported data as untrusted regardless.
type NexConversationBackup struct {
	Version        int                   `json:"version"`
	ProjectID      string                `json:"project_id"`
	ConversationID string                `json:"conversation_id"`
	Persisted      bool                  `json:"persisted"`
	Turns          []NexConversationTurn `json:"turns"`
	Checksum       string                `json:"checksum_sha256,omitempty"`
}

func (b NexConversationBackup) checksum() (string, error) {
	b.Checksum = ""
	data, err := json.Marshal(b)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// ConversationSnapshot is read-only. A damaged transcript remains exportable
// for manual recovery but omits the checksum required for structured import.
func (t *NexThread) ConversationSnapshot(limit int) (NexConversationBackup, error) {
	var b NexConversationBackup
	if limit < 1 || limit > MaxNexHistoryExchanges {
		return b, ErrInvalidNexBackup
	}
	tx, err := t.db.Begin()
	if err != nil {
		return b, err
	}
	defer tx.Rollback()
	pairErr := t.checkExchangePairs(tx)
	if pairErr != nil && !errors.Is(pairErr, ErrNexConversationConflict) {
		return b, pairErr
	}
	turns, err := scanNexTurns(tx.Query(nexTurnQuery, t.scope, 2*limit))
	if err != nil {
		return b, err
	}
	for i := range turns {
		turns[i].Content = security.Redact(turns[i].Content)
		turns[i].EvidenceIDs = security.RedactSlice(turns[i].EvidenceIDs)
	}
	b = NexConversationBackup{Version: 1, ProjectID: t.projectID, ConversationID: t.id, Persisted: true, Turns: turns}
	if pairErr == nil {
		b.Checksum, err = b.checksum()
	}
	return b, err
}

// ImportNexBackup always creates a new conversation in the original project.
// Imported turns get fresh sequence and request IDs to isolate charge guards.
func (s *Store) ImportNexBackup(projectID, title string, b NexConversationBackup, limit int) (string, error) {
	if b.Version != 1 || !b.Persisted || b.ProjectID != projectID || len(b.ConversationID) > 128 ||
		len(b.Turns) > 2*MaxNexHistoryExchanges {
		return "", ErrInvalidNexBackup
	}
	sum, err := b.checksum()
	if err != nil || b.Checksum != sum {
		return "", ErrInvalidNexBackup
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	return restoreNexTurns(tx, projectID, title, b.Turns, limit)
}

func restoreNexTurns(tx *sql.Tx, projectID, title string, turns []NexConversationTurn, limit int) (string, error) {
	title = strings.TrimSpace(security.Redact(title))
	if title == "" || utf8.RuneCountInString(title) > 120 || limit < 1 || limit > MaxNexHistoryExchanges ||
		len(turns) == 0 || len(turns)%2 != 0 || len(turns) > 2*limit {
		return "", ErrInvalidNexBackup
	}
	id := ids.NewRuntimeID()
	if _, err := tx.Exec(`INSERT INTO nex_threads(id,project_scope,project_id,title,created_at)
		VALUES(?,?,NULLIF(?,''),?,?)`, id, nexConversationScope(projectID), projectID, title, formatStoreTime(time.Now())); err != nil {
		return "", err
	}
	thread := NexThread{projectID: projectID, scope: "thread:" + id, id: id}
	var request string
	var seq int64
	for i, turn := range turns {
		turn.Content = security.Redact(turn.Content)
		if turn.Sequence <= seq || turn.CreatedAt.IsZero() || !utf8.ValidString(turn.Content) ||
			strings.TrimSpace(turn.Content) == "" || len(turn.Content) > 8000 || len(turn.EvidenceIDs) > 8 {
			return "", ErrInvalidNexBackup
		}
		if i%2 == 0 {
			if turn.Role != "user" || turn.Source != "" || len(turn.EvidenceIDs) != 0 {
				return "", ErrInvalidNexBackup
			}
			request = ids.NewRuntimeID()
		} else if turn.Role != "assistant" || (turn.Source != "nexus_snapshot" &&
			(turn.Source != "configured_model" || len(turn.EvidenceIDs) != 0)) {
			return "", ErrInvalidNexBackup
		}
		for _, evidence := range turn.EvidenceIDs {
			if evidence == "" || len(evidence) > 512 || security.Redact(evidence) != evidence {
				return "", ErrInvalidNexBackup
			}
		}
		seq = turn.Sequence
		if err := thread.insertTurn(tx, request, turn); err != nil {
			return "", err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return id, nil
}
