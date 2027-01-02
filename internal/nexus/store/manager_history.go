package store

import (
	"context"
	"fmt"
)

// ListManagerAuditEntries returns audit provenance for Manager revisions
// without exposing unrelated governance decisions to the Manager surface.
func (s *Store) ListManagerAuditEntries(ctx context.Context) ([]AuditEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT sequence, recorded_at, actor, action, subject, decision, reason,
		previous_hash, entry_hash FROM audit_log
		WHERE action LIKE 'manager.assignment.%' OR action LIKE 'manager.subscription.%'
		ORDER BY sequence`)
	if err != nil {
		return nil, fmt.Errorf("list manager audit entries: %w", err)
	}
	defer rows.Close()
	entries := make([]AuditEntry, 0)
	for rows.Next() {
		entry, scanErr := scanAuditEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// ListManagerHistory returns recorded revisions, beginning with the state
// available when history was enabled. It does not infer earlier changes.
func (s *Store) ListManagerHistory(ctx context.Context) ([]ManagerAssignment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT scope_key, ownership, assigned_to, team, plan_label, revision, changed_at, assigned_at, target_percent, monthly_cost_minor, currency, renewal_date FROM manager_assignment_history ORDER BY changed_at DESC, scope_key, revision DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManagerAssignment, 0)
	for rows.Next() {
		var a ManagerAssignment
		var sub ManagerSubscription
		if err := rows.Scan(&a.ScopeKey, &a.Ownership, &a.AssignedTo, &a.Team, &a.PlanLabel, &a.Revision, &a.UpdatedAt, &a.AssignedAt, &a.TargetPercent, &sub.MonthlyCostMinor, &sub.Currency, &sub.RenewalDate); err != nil {
			return nil, err
		}
		a.Subscription = &sub
		out = append(out, a)
	}
	return out, rows.Err()
}
