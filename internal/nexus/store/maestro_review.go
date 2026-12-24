package store

import (
	"context"
	"fmt"
)

// RecordMaestroApproval preserves the operator's decision against an immutable
// plan revision before the first outbound side effect. Maestro owns the queue.
// A lost response must not make the reviewed revision eligible for deletion.
func (s *Store) RecordMaestroApproval(ctx context.Context, actor, planID string, revision int, digest [32]byte) error {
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
	_, err = appendAuditTx(ctx, tx, AuditAppendRequest{Actor: actor, Action: "maestro.approve", Subject: planID, Decision: "approved", Reason: fmt.Sprintf("revision=%d review=%x", revision, digest)})
	if err != nil {
		return err
	}
	return tx.Commit()
}
