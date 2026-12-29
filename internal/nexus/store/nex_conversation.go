package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNexConversationConflict = errors.New("nex conversation changed")

// NexConversationTurn is operational chat history, not semantic project memory.
// A paired remote Nexus client is the same local host owner; this store never
// copies conversation content to Maestro or a third-party persistence service.
type NexConversationTurn struct {
	EvidenceIDs []string  `json:"evidence_ids,omitempty"`
	Sequence    int64     `json:"sequence"`
	Role        string    `json:"role"`
	Content     string    `json:"content"`
	Source      string    `json:"source,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

const nexConversationHistoryLimit = 60
const MaxNexHistoryExchanges = 80

type NexExchangeOptions struct {
	ReplaceSequence  int64
	EvidenceIDs      []string
	HistoryExchanges int
}

func nexConversationScope(projectID string) string {
	if projectID == "" {
		return "@global"
	}
	return "project:" + projectID
}

// ListNexConversation returns only the most recent bounded turns, chronologically.
func (s *Store) ListNexConversation(projectID string) ([]NexConversationTurn, error) {
	return s.initialThread(projectID).ListNexConversation(nexConversationHistoryLimit)
}

const nexTurnQuery = `SELECT seq,role,content,source,created_at,COALESCE(ref.evidence_ids,'[]')
        FROM nex_conversation_turns LEFT JOIN nex_turn_references ref ON ref.turn_seq=seq WHERE project_scope=?
		ORDER BY seq DESC LIMIT ?`

func (s *NexThread) ListNexConversation(limit int) ([]NexConversationTurn, error) {
	return scanNexTurns(s.db.Query(nexTurnQuery, s.scope, limit))
}

func scanNexTurns(rows *sql.Rows, err error) ([]NexConversationTurn, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]NexConversationTurn, 0)
	for rows.Next() {
		var turn NexConversationTurn
		var created, refs string
		if err := rows.Scan(&turn.Sequence, &turn.Role, &turn.Content, &turn.Source, &created, &refs); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(refs), &turn.EvidenceIDs); err != nil {
			return nil, err
		}
		turn.CreatedAt, err = time.Parse(time.RFC3339Nano, created)
		if err != nil {
			return nil, fmt.Errorf("invalid Nex conversation timestamp: %w", err)
		}
		out = append(out, turn)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// NexConversationExchangeSequences returns the durable sequence numbers for a
// completed exchange. Callers use the user sequence as an optimistic lock when
// editing the latest question.
func (s *Store) NexConversationExchangeSequences(projectID, requestID string) (int64, int64, error) {
	return s.initialThread(projectID).NexConversationExchangeSequences(requestID)
}

func (s *NexThread) NexConversationExchangeSequences(requestID string) (int64, int64, error) {
	rows, err := s.db.Query(`SELECT role,seq FROM nex_conversation_turns
		WHERE project_scope=? AND request_id=? AND role IN ('user','assistant')`,
		s.scope, requestID)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	var userSequence, assistantSequence int64
	for rows.Next() {
		var role string
		var sequence int64
		if err := rows.Scan(&role, &sequence); err != nil {
			return 0, 0, err
		}
		switch role {
		case "user":
			userSequence = sequence
		case "assistant":
			assistantSequence = sequence
		}
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}
	if userSequence == 0 || assistantSequence == 0 {
		return 0, 0, ErrNotFound
	}
	return userSequence, assistantSequence, nil
}

// FindNexConversationReply makes a retry with the same request ID idempotent.
// A caller must never replace or reinterpret an already completed exchange.
func (s *Store) FindNexConversationReply(projectID, requestID, message string) (string, bool, error) {
	return s.initialThread(projectID).FindNexConversationReply(requestID, message)
}

func (s *NexThread) FindNexConversationReply(requestID, message string) (string, bool, error) {
	var original string
	err := s.db.QueryRow(`SELECT content FROM nex_conversation_turns
		WHERE project_scope=? AND request_id=? AND role='user'`,
		s.scope, requestID).Scan(&original)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if original != message {
		return "", false, fmt.Errorf("nex request ID conflict")
	}
	var reply string
	err = s.db.QueryRow(`SELECT content FROM nex_conversation_turns
		WHERE project_scope=? AND request_id=? AND role='assistant'`,
		s.scope, requestID).Scan(&reply)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return reply, true, nil
}

// StoreNexConversationExchange commits both turns atomically after the provider
// returns. Failed/canceled requests do not leave a misleading partial history.
// requestID deduplicates client retries after uncertain network completion.
func (s *Store) StoreNexConversationExchange(projectID, requestID, user, reply, source string) (string, error) {
	return s.SaveNexConversationExchange(projectID, requestID, user, reply, source, 0)
}

// SaveNexConversationExchange optionally replaces the last pair in the same
// transaction as the new answer. A retry is resolved before checking the old sequence.
func (s *Store) SaveNexConversationExchange(projectID, requestID, user, reply, source string, replaceSequence int64) (string, error) {
	return s.initialThread(projectID).SaveNexConversationExchange(requestID, user, reply, source, replaceSequence)
}

func (s *NexThread) SaveNexConversationExchange(requestID, user, reply, source string, replaceSequence int64) (string, error) {
	return s.SaveExchange(requestID, user, reply, source, NexExchangeOptions{ReplaceSequence: replaceSequence})
}

func (s *NexThread) SaveExchange(requestID, user, reply, source string, options NexExchangeOptions) (string, error) {
	replaceSequence, ids := options.ReplaceSequence, options.EvidenceIDs
	limit := options.HistoryExchanges
	if limit < 0 || limit > MaxNexHistoryExchanges {
		return "", fmt.Errorf("invalid Nex history retention")
	}
	if limit == 0 {
		limit = MaxNexHistoryExchanges
	}
	if len(requestID) < 8 || len(requestID) > 128 || strings.TrimSpace(requestID) != requestID {
		return "", fmt.Errorf("invalid Nex request ID")
	}
	if user == "" || len(user) > 8000 || reply == "" || len(reply) > 8000 {
		return "", fmt.Errorf("invalid Nex message size")
	}
	if source != "nexus_snapshot" && source != "configured_model" {
		return "", fmt.Errorf("invalid Nex source")
	}
	scope := s.scope
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err := s.checkWritable(tx); err != nil {
		return "", err
	}
	var previousUser, previousReply string
	err = tx.QueryRow(`SELECT content FROM nex_conversation_turns WHERE project_scope=?
		AND request_id=? AND role='user'`, scope, requestID).Scan(&previousUser)
	if err == nil {
		if previousUser != user {
			return "", fmt.Errorf("nex request ID conflict")
		}
		if err := tx.QueryRow(`SELECT content FROM nex_conversation_turns WHERE project_scope=?
			AND request_id=? AND role='assistant'`, scope, requestID).Scan(&previousReply); err != nil {
			return "", fmt.Errorf("incomplete Nex exchange: %w", err)
		}
		return previousReply, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if replaceSequence != 0 {
		if err := removeLatestNexExchange(tx, scope, replaceSequence); err != nil {
			return "", err
		}
	}
	if s.projectID != "" {
		var count int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM projects WHERE id=?`, s.projectID).Scan(&count); err != nil {
			return "", err
		}
		if count != 1 {
			return "", ErrNotFound
		}
	}
	now := time.Now().UTC()
	for _, turn := range []NexConversationTurn{
		{Role: "user", Content: user, CreatedAt: now},
		{Role: "assistant", Content: reply, Source: source, EvidenceIDs: ids, CreatedAt: now},
	} {
		if err := s.insertTurn(tx, requestID, turn); err != nil {
			return "", err
		}
	}
	// Prune complete pairs only when the new exchange commits in this scope.
	if err := s.checkExchangePairs(tx); err != nil {
		return "", err
	}
	if _, err := tx.Exec(`DELETE FROM nex_conversation_turns WHERE seq IN (
		SELECT seq FROM nex_conversation_turns WHERE project_scope=?
		ORDER BY seq DESC LIMIT -1 OFFSET ?)`, scope, 2*limit); err != nil {
		return "", err
	}
	if err := s.captureRecoveryPoint(tx, limit); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return reply, nil
}

func (s *NexThread) insertTurn(tx *sql.Tx, requestID string, turn NexConversationTurn) error {
	result, err := tx.Exec(`INSERT INTO nex_conversation_turns
		(project_scope,project_id,request_id,role,content,source,created_at)
		VALUES(?,NULLIF(?,''),?,?,?,?,?)`, s.scope, s.projectID, requestID,
		turn.Role, turn.Content, turn.Source, turn.CreatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return ErrNexConversationConflict
	}
	if turn.Role != "assistant" || turn.Source != "nexus_snapshot" || len(turn.EvidenceIDs) == 0 {
		return nil
	}
	seq, err := result.LastInsertId()
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(turn.EvidenceIDs)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO nex_turn_references(turn_seq,evidence_ids) VALUES(?,?)", seq, string(encoded))
	return err
}

// DeleteNexConversation permanently removes operational dialog for one scope.
func (s *Store) DeleteNexConversation(projectID string) error {
	return s.initialThread(projectID).DeleteNexConversation()
}

func (s *NexThread) DeleteNexConversation() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.checkWritable(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM nex_conversation_turns WHERE project_scope=?`, s.scope); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteLatestNexConversationExchange removes only the latest complete user / assistant
// pair when its user sequence still matches. The transaction prevents an edit
// from silently deleting newer history written by another HUD window.
func (s *Store) DeleteLatestNexConversationExchange(projectID string, expectedUserSequence int64) error {
	return s.initialThread(projectID).DeleteLatestNexConversationExchange(expectedUserSequence)
}

func (s *NexThread) DeleteLatestNexConversationExchange(expectedUserSequence int64) error {
	if expectedUserSequence <= 0 {
		return ErrNexConversationConflict
	}
	scope := s.scope
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.checkWritable(tx); err != nil {
		return err
	}
	if err := removeLatestNexExchange(tx, scope, expectedUserSequence); err != nil {
		return err
	}
	return tx.Commit()
}

func removeLatestNexExchange(tx *sql.Tx, scope string, expectedUserSequence int64) error {
	rows, err := tx.Query(`SELECT seq,request_id,role FROM nex_conversation_turns
		WHERE project_scope=? ORDER BY seq DESC LIMIT 2`, scope)
	if err != nil {
		return err
	}
	type latestTurn struct {
		sequence  int64
		requestID string
		role      string
	}
	latest := make([]latestTurn, 0, 2)
	for rows.Next() {
		var turn latestTurn
		if err := rows.Scan(&turn.sequence, &turn.requestID, &turn.role); err != nil {
			rows.Close()
			return err
		}
		latest = append(latest, turn)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if len(latest) != 2 || latest[0].role != "assistant" || latest[1].role != "user" ||
		latest[0].requestID == "" || latest[0].requestID != latest[1].requestID ||
		latest[1].sequence != expectedUserSequence {
		return ErrNexConversationConflict
	}
	result, err := tx.Exec(`DELETE FROM nex_conversation_turns
		WHERE project_scope=? AND request_id=? AND role IN ('user','assistant')`,
		scope, latest[1].requestID)
	if err != nil {
		return err
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if deleted != 2 {
		return ErrNexConversationConflict
	}
	return nil
}

// NexCompletedReply reconciles an uncertain transport result in one snapshot.
// Absence is not proof that the provider never received the prompt.
func (s *Store) NexCompletedReply(projectID, requestID string) (string, int64, error) {
	return s.initialThread(projectID).NexCompletedReply(requestID)
}

func (s *NexThread) NexCompletedReply(requestID string) (string, int64, error) {
	var answer string
	var sequence int64
	err := s.db.QueryRow(`SELECT a.content,u.seq FROM nex_conversation_turns u
 JOIN nex_conversation_turns a ON u.project_scope=a.project_scope AND u.request_id=a.request_id
 WHERE u.project_scope=? AND u.request_id=? AND u.role='user' AND a.role='assistant'`, s.scope, requestID).Scan(&answer, &sequence)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, ErrNotFound
	}
	return answer, sequence, err
}
