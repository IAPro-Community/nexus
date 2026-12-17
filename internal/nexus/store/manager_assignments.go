package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var ErrManagerAssignmentConflict = errors.New("manager assignment changed; reload before editing")
var ErrInvalidManagerAssignment = errors.New("invalid manager assignment")

// ManagerAssignment records a declared allocation, not observed user activity.
// The scope key contains only the existing opaque local account identity.
type ManagerAssignment struct {
	ScopeKey   string `json:"scope_key"`
	Ownership  string `json:"ownership"`
	AssignedTo string `json:"assigned_to"`
	Team       string `json:"team"`
	PlanLabel  string `json:"plan_label"`
	Revision   int64  `json:"revision"`
	UpdatedAt  string `json:"updated_at"`
}

func (s *Store) ListManagerAssignments(ctx context.Context) ([]ManagerAssignment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT scope_key, ownership, assigned_to, team, plan_label, revision, updated_at
		FROM manager_assignments ORDER BY scope_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ManagerAssignment, 0)
	for rows.Next() {
		var a ManagerAssignment
		if err := rows.Scan(&a.ScopeKey, &a.Ownership, &a.AssignedTo, &a.Team, &a.PlanLabel, &a.Revision, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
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
		!validManagerLabel(a.AssignedTo) || !validManagerLabel(a.Team) || !validManagerLabel(a.PlanLabel) {
		return ManagerAssignment{}, ErrInvalidManagerAssignment
	}
	a.UpdatedAt = formatStoreTime(now)
	var result sql.Result
	var err error
	if a.Revision == 0 {
		result, err = s.db.ExecContext(ctx, `INSERT INTO manager_assignments
			(scope_key, ownership, assigned_to, team, plan_label, revision, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, ?) ON CONFLICT(scope_key) DO NOTHING`,
			a.ScopeKey, a.Ownership, a.AssignedTo, a.Team, a.PlanLabel, a.UpdatedAt)
	} else {
		result, err = s.db.ExecContext(ctx, `UPDATE manager_assignments SET ownership=?, assigned_to=?,
			team=?, plan_label=?, revision=revision+1, updated_at=? WHERE scope_key=? AND revision=?`,
			a.Ownership, a.AssignedTo, a.Team, a.PlanLabel, a.UpdatedAt, a.ScopeKey, a.Revision)
	}
	if err != nil {
		return ManagerAssignment{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return ManagerAssignment{}, err
	}
	if n != 1 {
		return ManagerAssignment{}, ErrManagerAssignmentConflict
	}
	a.Revision++
	return a, nil
}
