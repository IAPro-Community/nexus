package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ManualSubscription is declared inventory and never grants provider access.
type ManualSubscription struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Provider     string              `json:"provider"`
	AssignedTo   string              `json:"assigned_to"`
	Team         string              `json:"team"`
	PlanLabel    string              `json:"plan_label"`
	Ownership    string              `json:"ownership"`
	Subscription ManagerSubscription `json:"subscription"`
	Archived     bool                `json:"archived"`
	LinkedScope  string              `json:"linked_scope"`
	Revision     int64               `json:"revision"`
	UpdatedAt    string              `json:"updated_at"`
}

func (s *Store) ListManualSubscriptions(ctx context.Context) ([]ManualSubscription, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,provider,assigned_to,team,plan_label,ownership,monthly_cost_minor,currency,renewal_date,archived,linked_scope,revision,updated_at FROM manager_manual_subscriptions ORDER BY name,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManualSubscription, 0)
	for rows.Next() {
		var a ManualSubscription
		if err := rows.Scan(&a.ID, &a.Name, &a.Provider, &a.AssignedTo, &a.Team, &a.PlanLabel, &a.Ownership, &a.Subscription.MonthlyCostMinor, &a.Subscription.Currency, &a.Subscription.RenewalDate, &a.Archived, &a.LinkedScope, &a.Revision, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) ListManualSubscriptionHistory(ctx context.Context) ([]ManualSubscription, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,provider,assigned_to,team,plan_label,ownership,monthly_cost_minor,currency,renewal_date,archived,linked_scope,revision,changed_at FROM manager_manual_subscription_history ORDER BY changed_at DESC,id,revision DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManualSubscription, 0)
	for rows.Next() {
		var a ManualSubscription
		if err := rows.Scan(&a.ID, &a.Name, &a.Provider, &a.AssignedTo, &a.Team, &a.PlanLabel, &a.Ownership, &a.Subscription.MonthlyCostMinor, &a.Subscription.Currency, &a.Subscription.RenewalDate, &a.Archived, &a.LinkedScope, &a.Revision, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// PutManualSubscription uses optimistic concurrency and never links an account.
func (s *Store) PutManualSubscription(ctx context.Context, a ManualSubscription, now time.Time) (ManualSubscription, error) {
	a.Name = strings.TrimSpace(a.Name)
	a.Provider = strings.TrimSpace(a.Provider)
	a.AssignedTo = strings.TrimSpace(a.AssignedTo)
	a.Team = strings.TrimSpace(a.Team)
	a.PlanLabel = strings.TrimSpace(a.PlanLabel)
	if a.Name == "" || !validManagerLabel(a.Name) || !validManagerLabel(a.Provider) || !validManagerLabel(a.AssignedTo) || !validManagerLabel(a.Team) || !validManagerLabel(a.PlanLabel) || (a.Ownership != "company" && a.Ownership != "personal" && a.Ownership != "unknown") || !a.Subscription.valid() || now.IsZero() || a.Revision < 0 || a.LinkedScope != "" {
		return ManualSubscription{}, ErrInvalidManagerAssignment
	}
	a.UpdatedAt = formatStoreTime(now)
	var err error
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ManualSubscription{}, err
	}
	defer tx.Rollback()
	if a.Revision == 0 {
		if a.ID != "" {
			return ManualSubscription{}, ErrInvalidManagerAssignment
		}
		raw := make([]byte, 16)
		if _, err = rand.Read(raw); err != nil {
			return ManualSubscription{}, err
		}
		a.ID = hex.EncodeToString(raw)
		err = tx.QueryRowContext(ctx, `INSERT INTO manager_manual_subscriptions(id,name,provider,assigned_to,team,plan_label,ownership,monthly_cost_minor,currency,renewal_date,archived,revision,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,1,?) RETURNING revision`, a.ID, a.Name, a.Provider, a.AssignedTo, a.Team, a.PlanLabel, a.Ownership, a.Subscription.MonthlyCostMinor, a.Subscription.Currency, a.Subscription.RenewalDate, a.Archived, a.UpdatedAt).Scan(&a.Revision)
	} else {
		if len(a.ID) != 32 {
			return ManualSubscription{}, ErrInvalidManagerAssignment
		}
		err = tx.QueryRowContext(ctx, `UPDATE manager_manual_subscriptions SET name=?,provider=?,assigned_to=?,team=?,plan_label=?,ownership=?,monthly_cost_minor=?,currency=?,renewal_date=?,archived=?,revision=revision+1,updated_at=? WHERE id=? AND revision=? AND linked_scope='' RETURNING revision`, a.Name, a.Provider, a.AssignedTo, a.Team, a.PlanLabel, a.Ownership, a.Subscription.MonthlyCostMinor, a.Subscription.Currency, a.Subscription.RenewalDate, a.Archived, a.UpdatedAt, a.ID, a.Revision).Scan(&a.Revision)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ManualSubscription{}, ErrManagerAssignmentConflict
	}
	if err != nil {
		return ManualSubscription{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO manager_manual_subscription_history SELECT id,revision,updated_at,name,provider,assigned_to,team,plan_label,ownership,monthly_cost_minor,currency,renewal_date,archived,linked_scope FROM manager_manual_subscriptions WHERE id=?`, a.ID)
	if err != nil {
		return ManualSubscription{}, err
	}
	decision := "created"
	if a.Revision > 1 {
		decision = "updated"
	}
	if _, err := appendAuditTx(ctx, tx, AuditAppendRequest{
		Action:   "manager.subscription." + decision,
		Subject:  a.ID,
		Decision: decision,
		Reason:   fmt.Sprintf("revision %d name=%q", a.Revision, a.Name),
	}); err != nil {
		return ManualSubscription{}, err
	}
	if err = tx.Commit(); err != nil {
		return ManualSubscription{}, err
	}
	return a, nil
}

// LinkManualSubscription moves a declaration into an unpriced verified account.
// Both revisions are checked and both history records commit together.
func (s *Store) LinkManualSubscription(ctx context.Context, id string, revision int64, scope string, assignmentRevision int64, now time.Time) error {
	if len(id) != 32 || revision <= 0 || scope == "" || len(scope) > 512 || assignmentRevision < 0 || now.IsZero() {
		return ErrInvalidManagerAssignment
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var m ManualSubscription
	var alreadyLinked int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM manager_manual_subscriptions WHERE linked_scope=?)`, scope).Scan(&alreadyLinked); err != nil {
		return err
	}
	if alreadyLinked != 0 {
		return ErrManagerAssignmentConflict
	}
	err = tx.QueryRowContext(ctx, `SELECT name,provider,assigned_to,team,plan_label,ownership,monthly_cost_minor,currency,renewal_date FROM manager_manual_subscriptions WHERE id=? AND revision=? AND archived=0 AND linked_scope=''`, id, revision).Scan(&m.Name, &m.Provider, &m.AssignedTo, &m.Team, &m.PlanLabel, &m.Ownership, &m.Subscription.MonthlyCostMinor, &m.Subscription.Currency, &m.Subscription.RenewalDate)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrManagerAssignmentConflict
	}
	if err != nil {
		return err
	}
	stamp := formatStoreTime(now)
	savedAssignment, assignmentDecision := int64(1), "created"
	if assignmentRevision == 0 {
		result, insertErr := tx.ExecContext(ctx, `INSERT INTO manager_assignments(scope_key,ownership,assigned_to,team,plan_label,revision,updated_at,assigned_at,monthly_cost_minor,currency,renewal_date) VALUES(?,?,?,?,?,1,?,?,?,?,?) ON CONFLICT(scope_key) DO NOTHING`, scope, m.Ownership, m.AssignedTo, m.Team, m.PlanLabel, stamp, stamp, m.Subscription.MonthlyCostMinor, m.Subscription.Currency, m.Subscription.RenewalDate)
		err = insertErr
		if err != nil {
			return err
		}
		count, countErr := result.RowsAffected()
		if countErr != nil {
			return countErr
		}
		if count != 1 {
			return ErrManagerAssignmentConflict
		}
	} else {
		assignmentDecision = "updated"
		err = tx.QueryRowContext(ctx, `UPDATE manager_assignments SET monthly_cost_minor=?,currency=?,renewal_date=?,revision=revision+1,updated_at=? WHERE scope_key=? AND revision=? AND monthly_cost_minor IS NULL AND currency='' AND renewal_date='' RETURNING revision`, m.Subscription.MonthlyCostMinor, m.Subscription.Currency, m.Subscription.RenewalDate, stamp, scope, assignmentRevision).Scan(&savedAssignment)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrManagerAssignmentConflict
		}
		if err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO manager_assignment_history SELECT scope_key,revision,updated_at,ownership,assigned_to,team,plan_label,assigned_at,target_percent,monthly_cost_minor,currency,renewal_date FROM manager_assignments WHERE scope_key=?`, scope); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE manager_manual_subscriptions SET linked_scope=?,archived=1,revision=revision+1,updated_at=? WHERE id=? AND revision=? AND archived=0 AND linked_scope=''`, scope, stamp, id, revision)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrManagerAssignmentConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO manager_manual_subscription_history SELECT id,revision,updated_at,name,provider,assigned_to,team,plan_label,ownership,monthly_cost_minor,currency,renewal_date,archived,linked_scope FROM manager_manual_subscriptions WHERE id=?`, id); err != nil {
		return err
	}
	// Linking creates one revision on each side; both need their own record.
	if _, err = appendAuditTx(ctx, tx, AuditAppendRequest{
		Action:   "manager.assignment." + assignmentDecision,
		Subject:  scope,
		Decision: assignmentDecision,
		Reason:   fmt.Sprintf("revision %d linked_subscription=%s", savedAssignment, id),
	}); err != nil {
		return err
	}
	if _, err = appendAuditTx(ctx, tx, AuditAppendRequest{
		Action:   "manager.subscription.link",
		Subject:  id,
		Decision: "linked",
		Reason:   fmt.Sprintf("revision %d scope=%s", revision+1, scope),
	}); err != nil {
		return err
	}
	return tx.Commit()
}
