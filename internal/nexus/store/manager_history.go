package store

import "context"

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
