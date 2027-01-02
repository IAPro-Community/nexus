package store

import (
	"database/sql"
	"errors"
	"time"
)

type NexRecoveryPoint struct {
	Sequence  int64     `json:"sequence"`
	CreatedAt time.Time `json:"created_at"`
	Exchanges int       `json:"exchanges"`
}

type NexRecoveryState struct {
	Enabled bool               `json:"enabled"`
	Points  []NexRecoveryPoint `json:"points"`
}

// SetRecovery explicitly enables local checkpoints or purges all copies for
// this thread. Restoring a backup never carries consent into the new thread.
func (t *NexThread) SetRecovery(enabled bool, limit int) error {
	if !enabled {
		_, err := t.db.Exec("DELETE FROM nex_recovery_settings WHERE scope=?", t.scope)
		return err
	}
	if limit < 1 || limit > MaxNexHistoryExchanges {
		return ErrNexConversationConflict
	}
	tx, err := t.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := t.checkWritable(tx); err != nil {
		return err
	}
	if err := t.checkExchangePairs(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO nex_recovery_settings(scope,project_id,thread_id)
		VALUES(?,NULLIF(?,''),NULLIF(?,'')) ON CONFLICT(scope) DO NOTHING`, t.scope, t.projectID, t.id); err != nil {
		return err
	}
	if err := t.captureRecoveryPoint(tx, limit); err != nil {
		return err
	}
	return tx.Commit()
}

func (t *NexThread) captureRecoveryPoint(tx *sql.Tx, limit int) error {
	result, err := tx.Exec(`INSERT INTO nex_recovery_turns(seq,scope,role,content,source,created_at,evidence_ids)
		SELECT seq,project_scope,role,content,source,created_at,COALESCE(ref.evidence_ids,'[]')
		FROM nex_conversation_turns JOIN nex_recovery_settings ON scope=project_scope
		LEFT JOIN nex_turn_references ref ON ref.turn_seq=seq
		WHERE project_scope=? ORDER BY seq DESC LIMIT ?
		ON CONFLICT(seq) DO NOTHING`, t.scope, 2*limit)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil || inserted == 0 {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO nex_recovery_points(last_seq,scope,created_at)
		SELECT seq,scope,? FROM nex_recovery_turns WHERE scope=? ORDER BY seq DESC LIMIT 1
		ON CONFLICT(last_seq) DO NOTHING`, formatStoreTime(time.Now()), t.scope); err != nil {
		return err
	}
	_, err = tx.Exec(`DELETE FROM nex_recovery_points WHERE last_seq IN (
		SELECT last_seq FROM nex_recovery_points WHERE scope=? ORDER BY last_seq DESC LIMIT -1 OFFSET 3)`, t.scope)
	return err
}

func (t *NexThread) RecoveryState(limit int) (NexRecoveryState, error) {
	state := NexRecoveryState{Points: []NexRecoveryPoint{}}
	if limit < 1 || limit > MaxNexHistoryExchanges {
		return state, ErrNexConversationConflict
	}
	rows, err := t.db.Query(`WITH retained AS (
		SELECT seq FROM nex_conversation_turns WHERE project_scope=? ORDER BY seq DESC LIMIT ?
	) SELECT p.last_seq,p.created_at,
		(SELECT COUNT(*) FROM nex_recovery_turns r JOIN retained USING(seq) WHERE r.scope=s.scope AND r.seq<=p.last_seq)
		FROM nex_recovery_settings s LEFT JOIN nex_recovery_points p ON p.scope=s.scope
		WHERE s.scope=? ORDER BY p.last_seq DESC`, t.scope, 2*limit, t.scope)
	if err != nil {
		return state, err
	}
	defer rows.Close()
	for rows.Next() {
		var seq sql.NullInt64
		var created sql.NullString
		var count int
		if err := rows.Scan(&seq, &created, &count); err != nil {
			return state, err
		}
		state.Enabled = true
		if !seq.Valid || count == 0 {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, created.String)
		if err != nil {
			return state, err
		}
		state.Points = append(state.Points, NexRecoveryPoint{seq.Int64, at, count / 2})
	}
	return state, rows.Err()
}

// RestoreRecoveryPoint copies the still-retained portion into a separate
// thread. Keep the lookup and insert in one transaction to serialize erasure.
func (t *NexThread) RestoreRecoveryPoint(sequence int64, title string, limit int) (string, error) {
	if sequence <= 0 || limit < 1 || limit > MaxNexHistoryExchanges {
		return "", ErrNexConversationConflict
	}
	tx, err := t.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var head int64
	err = tx.QueryRow("SELECT last_seq FROM nex_recovery_points WHERE scope=? AND last_seq=?", t.scope, sequence).Scan(&head)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	turns, err := scanNexTurns(tx.Query(`SELECT seq,role,content,source,created_at,evidence_ids
		FROM nex_recovery_turns WHERE scope=? AND seq<=? AND seq IN (
			SELECT seq FROM nex_conversation_turns WHERE project_scope=? ORDER BY seq DESC LIMIT ?
		) ORDER BY seq DESC`, t.scope, head, t.scope, 2*limit))
	if err != nil {
		return "", err
	}
	return restoreNexTurns(tx, t.projectID, title, turns, limit)
}
