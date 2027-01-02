package store

import (
	"context"
	"errors"
	"fmt"
)

var ErrMaestroUnconfirmed = errors.New("previous Maestro admission unconfirmed")

// RecordMaestroApproval preserves the operator's decision against an immutable
// plan revision before the first outbound side effect. Maestro owns the queue.
// A lost response must not make the reviewed revision eligible for deletion.
func (s *Store) RecordMaestroApproval(ctx context.Context, actor, planID, artifactID string, revision int, digest [32]byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var current int
	if err := tx.QueryRowContext(ctx, "SELECT current_revision FROM work_plans WHERE id=? AND status='READY' AND execution_owner='MAESTRO'", planID).Scan(&current); err != nil {
		return err
	}
	if current != revision {
		return ErrPlanRevisionConflict
	}
	// The Bridge key follows the finalized artifact, including when another
	// plan or session is opened. Reserve it in the same write transaction
	// as the approval. A disconnected caller cannot clear this reservation.
	var pending bool
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE((
		SELECT action = 'maestro.dispatch' FROM audit_log
		WHERE subject=? AND action IN ('maestro.dispatch','maestro.receipt','maestro.rejected')
		ORDER BY sequence DESC LIMIT 1), 0)`, artifactID).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return ErrMaestroUnconfirmed
	}
	_, err = appendAuditTx(ctx, tx, AuditAppendRequest{Actor: actor, Action: "maestro.approve", Subject: planID, Decision: "approved", Reason: fmt.Sprintf("revision=%d review=%x", revision, digest)})
	if err != nil {
		return err
	}
	_, err = appendAuditTx(ctx, tx, AuditAppendRequest{
		Actor: actor, Action: "maestro.dispatch", Subject: artifactID, Decision: "pending",
		Reason: fmt.Sprintf("plan=%s revision=%d review=%x", planID, revision, digest),
	})
	if err != nil {
		return err
	}
	return tx.Commit()
}
