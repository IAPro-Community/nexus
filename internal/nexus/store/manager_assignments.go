package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var ErrManagerAssignmentConflict = errors.New("manager assignment changed; reload before editing")
var ErrInvalidManagerAssignment = errors.New("invalid manager assignment")

// ManagerAssignment records a declared allocation, not observed user activity.
// The scope key contains only the existing opaque local account identity.
// ManagerSubscription contains declared monthly subscription metadata, not API
// billing or observed token cost. A nil subscription on PUT preserves existing
// data; an explicit empty object clears it.
type ManagerSubscription struct {
	MonthlyCostMinor *int64 `json:"monthly_cost_minor"`
	Currency         string `json:"currency"`
	RenewalDate      string `json:"renewal_date"`
}

func (s ManagerSubscription) valid() bool {
	if s.MonthlyCostMinor == nil {
		if s.Currency != "" {
			return false
		}
	} else {
		if *s.MonthlyCostMinor < 0 || *s.MonthlyCostMinor > 1000000000 {
			return false
		}
		switch s.Currency {
		case "BRL", "USD", "EUR", "GBP":
		default:
			return false
		}
	}
	if s.RenewalDate != "" {
		d, err := time.Parse("2006-01-02", s.RenewalDate)
		if err != nil || d.Year() < 2000 || d.Year() > 2100 {
			return false
		}
	}
	return true
}

type ManagerAssignment struct {
	ScopeKey      string               `json:"scope_key"`
	Ownership     string               `json:"ownership"`
	AssignedTo    string               `json:"assigned_to"`
	Team          string               `json:"team"`
	PlanLabel     string               `json:"plan_label"`
	Revision      int64                `json:"revision"`
	UpdatedAt     string               `json:"updated_at"`
	AssignedAt    string               `json:"assigned_at"`
	TargetPercent *int                 `json:"target_percent"`
	Subscription  *ManagerSubscription `json:"subscription,omitempty"`
}

func (s *Store) ListManagerAssignments(ctx context.Context) ([]ManagerAssignment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT scope_key, ownership, assigned_to, team, plan_label, revision, updated_at, assigned_at, target_percent, monthly_cost_minor, currency, renewal_date
		FROM manager_assignments ORDER BY scope_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManagerAssignment, 0)
	for rows.Next() {
		var a ManagerAssignment
		var subscription ManagerSubscription
		if err := rows.Scan(&a.ScopeKey, &a.Ownership, &a.AssignedTo, &a.Team, &a.PlanLabel, &a.Revision, &a.UpdatedAt, &a.AssignedAt, &a.TargetPercent, &subscription.MonthlyCostMinor, &subscription.Currency, &subscription.RenewalDate); err != nil {
			return nil, err
		}
		a.Subscription = &subscription
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetManagerAssignmentByScope loads the declared Manager allocation for one
// verified opaque scope key. Missing keys return found=false without error.
func (s *Store) GetManagerAssignmentByScope(ctx context.Context, scopeKey string) (ManagerAssignment, bool, error) {
	scopeKey = strings.TrimSpace(scopeKey)
	if scopeKey == "" || s == nil || s.db == nil {
		return ManagerAssignment{}, false, nil
	}
	var a ManagerAssignment
	var subscription ManagerSubscription
	err := s.db.QueryRowContext(ctx, `SELECT scope_key, ownership, assigned_to, team, plan_label, revision, updated_at, assigned_at, target_percent, monthly_cost_minor, currency, renewal_date
		FROM manager_assignments WHERE scope_key = ? LIMIT 1`, scopeKey).
		Scan(&a.ScopeKey, &a.Ownership, &a.AssignedTo, &a.Team, &a.PlanLabel, &a.Revision, &a.UpdatedAt, &a.AssignedAt, &a.TargetPercent, &subscription.MonthlyCostMinor, &subscription.Currency, &subscription.RenewalDate)
	if errors.Is(err, sql.ErrNoRows) {
		return ManagerAssignment{}, false, nil
	}
	if err != nil {
		return ManagerAssignment{}, false, err
	}
	a.Subscription = &subscription
	return a, true, nil
}

// LookupManagerAssignedName returns the trimmed human name assigned by Manager
// for the given scope key, or "" when absent or unavailable.
func (s *Store) LookupManagerAssignedName(ctx context.Context, scopeKey string) string {
	a, found, err := s.GetManagerAssignmentByScope(ctx, scopeKey)
	if err != nil || !found {
		return ""
	}
	return strings.TrimSpace(a.AssignedTo)
}

func validManagerLabel(s string) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= 120 &&
		strings.IndexFunc(s, unicode.IsControl) == -1
}

// PutManagerAssignment uses compare-and-swap so concurrent managers cannot
// silently overwrite one another. Clearing fields unassigns the account.
func (s *Store) PutManagerAssignment(ctx context.Context, a ManagerAssignment, now time.Time) (ManagerAssignment, error) {
	a.AssignedTo = strings.TrimSpace(a.AssignedTo)
	a.Team = strings.TrimSpace(a.Team)
	a.PlanLabel = strings.TrimSpace(a.PlanLabel)
	if a.ScopeKey == "" || len(a.ScopeKey) > 512 || now.IsZero() || a.Revision < 0 ||
		(a.Ownership != "company" && a.Ownership != "personal" && a.Ownership != "unknown") ||
		!validManagerLabel(a.AssignedTo) || !validManagerLabel(a.Team) || !validManagerLabel(a.PlanLabel) ||
		(a.TargetPercent != nil && (*a.TargetPercent < 1 || *a.TargetPercent > 100)) ||
		(a.Subscription != nil && !a.Subscription.valid()) {
		return ManagerAssignment{}, ErrInvalidManagerAssignment
	}
	a.UpdatedAt = formatStoreTime(now)
	hasSubscription := a.Subscription != nil
	subscription := ManagerSubscription{}
	if hasSubscription {
		subscription = *a.Subscription
	}
	var savedSubscription ManagerSubscription
	var err error
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ManagerAssignment{}, err
	}
	defer tx.Rollback()
	if a.Revision == 0 {
		err = tx.QueryRowContext(ctx, `INSERT INTO manager_assignments
			(scope_key, ownership, assigned_to, team, plan_label, revision, updated_at, assigned_at, target_percent, monthly_cost_minor, currency, renewal_date)
			VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?) ON CONFLICT(scope_key) DO NOTHING
			RETURNING revision, assigned_at, monthly_cost_minor, currency, renewal_date`,
			a.ScopeKey, a.Ownership, a.AssignedTo, a.Team, a.PlanLabel, a.UpdatedAt, a.UpdatedAt, a.TargetPercent, subscription.MonthlyCostMinor, subscription.Currency, subscription.RenewalDate).Scan(&a.Revision, &a.AssignedAt, &savedSubscription.MonthlyCostMinor, &savedSubscription.Currency, &savedSubscription.RenewalDate)
	} else {
		err = tx.QueryRowContext(ctx, `UPDATE manager_assignments SET
			assigned_at=CASE WHEN assigned_to<>? OR ownership<>? OR team<>? OR assigned_at='' THEN ? ELSE assigned_at END,
			ownership=?, assigned_to=?, team=?, plan_label=?, target_percent=?, revision=revision+1, updated_at=?,
            monthly_cost_minor=CASE WHEN ? THEN ? ELSE monthly_cost_minor END,
            currency=CASE WHEN ? THEN ? ELSE currency END,
            renewal_date=CASE WHEN ? THEN ? ELSE renewal_date END
            WHERE scope_key=? AND revision=? RETURNING revision, assigned_at, monthly_cost_minor, currency, renewal_date`,
			a.AssignedTo, a.Ownership, a.Team, a.UpdatedAt, a.Ownership, a.AssignedTo, a.Team, a.PlanLabel, a.TargetPercent,
			a.UpdatedAt, hasSubscription, subscription.MonthlyCostMinor, hasSubscription, subscription.Currency,
			hasSubscription, subscription.RenewalDate, a.ScopeKey, a.Revision).Scan(&a.Revision, &a.AssignedAt,
			&savedSubscription.MonthlyCostMinor, &savedSubscription.Currency, &savedSubscription.RenewalDate)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ManagerAssignment{}, ErrManagerAssignmentConflict
	}
	if err != nil {
		return ManagerAssignment{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO manager_assignment_history
		SELECT scope_key, revision, updated_at, ownership, assigned_to, team, plan_label,
		assigned_at, target_percent, monthly_cost_minor, currency, renewal_date
		FROM manager_assignments WHERE scope_key=?`, a.ScopeKey)
	if err != nil {
		return ManagerAssignment{}, err
	}
	// The decision and the allocation commit together: an allocation change
	// without its audit record would break accountability, and an audit record
	// without the change would misstate what happened.
	decision := "created"
	if a.Revision > 1 {
		decision = "updated"
	}
	if _, err := appendAuditTx(ctx, tx, AuditAppendRequest{
		Action:   "manager.assignment." + decision,
		Subject:  a.ScopeKey,
		Decision: decision,
		Reason:   fmt.Sprintf("revision %d assigned_to=%q team=%q", a.Revision, a.AssignedTo, a.Team),
	}); err != nil {
		return ManagerAssignment{}, err
	}
	if err = tx.Commit(); err != nil {
		return ManagerAssignment{}, err
	}
	a.Subscription = &savedSubscription
	return a, nil
}
