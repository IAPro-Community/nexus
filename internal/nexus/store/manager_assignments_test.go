package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/testutil"
)

func TestManagerAssignmentCASAndIdentityIsolation(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	a := ManagerAssignment{ScopeKey: "codex/opaque/1", Ownership: "company", AssignedTo: " Dev A ", Team: "Engineering"}
	first, err := s.PutManagerAssignment(ctx, a, time.Now())
	if err != nil || first.Revision != 1 || first.AssignedTo != "Dev A" {
		t.Fatalf("insert: %+v %v", first, err)
	}
	if _, err := s.PutManagerAssignment(ctx, a, time.Now()); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("stale insert: %v", err)
	}
	first.AssignedTo = ""
	next, err := s.PutManagerAssignment(ctx, first, time.Now())
	if err != nil || next.Revision != 2 || next.AssignedTo != "" {
		t.Fatalf("unassign: %+v %v", next, err)
	}
	a.ScopeKey = "codex/opaque/2"
	a.Ownership = "personal"
	if _, err := s.PutManagerAssignment(ctx, a, time.Now()); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListManagerAssignments(ctx)
	if err != nil || len(rows) != 2 || rows[0].AssignedTo != "" || rows[1].AssignedTo != "Dev A" {
		t.Fatalf("identity separation: %+v %v", rows, err)
	}
	if got, found, err := s.GetManagerAssignmentByScope(ctx, "codex/opaque/1"); err != nil || !found || got.AssignedTo != "" {
		t.Fatalf("GetManagerAssignmentByScope(opaque/1) = %+v found=%v err=%v", got, found, err)
	}
	if got, found, err := s.GetManagerAssignmentByScope(ctx, "codex/opaque/2"); err != nil || !found || got.AssignedTo != "Dev A" {
		t.Fatalf("GetManagerAssignmentByScope(opaque/2) = %+v found=%v err=%v", got, found, err)
	}
	if name := s.LookupManagerAssignedName(ctx, "codex/opaque/2"); name != "Dev A" {
		t.Fatalf("LookupManagerAssignedName = %q, want Dev A", name)
	}
	if name := s.LookupManagerAssignedName(ctx, "codex/missing/1"); name != "" {
		t.Fatalf("expected empty name for missing scope, got %q", name)
	}
	a.ScopeKey = "codex/invalid/1"
	a.Ownership = "invalid"
	if _, err := s.PutManagerAssignment(ctx, a, time.Now()); !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("invalid ownership: %v", err)
	}
}

func TestManagerTargetPreservesAssignmentBoundary(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	target := 80
	a, err := s.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey: "codex/opaque/1", Ownership: "company", AssignedTo: "Dev", TargetPercent: &target,
	}, now)
	if err != nil || a.AssignedAt != formatStoreTime(now) {
		t.Fatalf("initial assignment: %+v %v", a, err)
	}
	target = 90
	a.TargetPercent = &target
	a, err = s.PutManagerAssignment(ctx, a, now.Add(time.Hour))
	if err != nil || a.AssignedAt != formatStoreTime(now) {
		t.Fatalf("target edit reset allocation: %+v %v", a, err)
	}
	a.Team = "Platform"
	a, err = s.PutManagerAssignment(ctx, a, now.Add(90*time.Minute))
	if err != nil || a.AssignedAt != formatStoreTime(now.Add(90*time.Minute)) {
		t.Fatalf("team transfer did not reset attribution boundary: %+v %v", a, err)
	}
	a.AssignedTo = "Other"
	a, err = s.PutManagerAssignment(ctx, a, now.Add(2*time.Hour))
	if err != nil || a.AssignedAt != formatStoreTime(now.Add(2*time.Hour)) {
		t.Fatalf("reallocation did not reset boundary: %+v %v", a, err)
	}
	target = 101
	if _, err := s.PutManagerAssignment(ctx, a, now); !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("invalid target accepted: %v", err)
	}
}

func TestManagerSubscriptionPreserveClearAndCurrency(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	amount := int64(11000)
	a, err := s.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey: "claude/opaque/1", Ownership: "company",
		Subscription: &ManagerSubscription{MonthlyCostMinor: &amount, Currency: "BRL", RenewalDate: "2027-01-17"},
	}, now)
	if err != nil || a.Subscription == nil || a.Subscription.MonthlyCostMinor == nil || *a.Subscription.MonthlyCostMinor != amount {
		t.Fatalf("save: %+v %v", a, err)
	}
	a.Subscription = nil
	a.AssignedTo = "Dev"
	a, err = s.PutManagerAssignment(ctx, a, now.Add(time.Hour))
	if err != nil || a.Subscription == nil || a.Subscription.Currency != "BRL" {
		t.Fatalf("preserve: %+v %v", a, err)
	}
	a.Subscription = &ManagerSubscription{MonthlyCostMinor: &amount, Currency: "JPY"}
	if _, err := s.PutManagerAssignment(ctx, a, now); !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("invalid currency: %v", err)
	}
	a.Subscription = &ManagerSubscription{}
	a, err = s.PutManagerAssignment(ctx, a, now.Add(2*time.Hour))
	if err != nil || a.Subscription.MonthlyCostMinor != nil || a.Subscription.Currency != "" || a.Subscription.RenewalDate != "" {
		t.Fatalf("clear: %+v %v", a, err)
	}
}

func TestManagerAssignmentHistoryIsAtomicAndPreservesChanges(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	price := int64(2000)
	a, err := s.PutManagerAssignment(ctx, ManagerAssignment{ScopeKey: "codex/id/1", Ownership: "company", AssignedTo: "Ana", Subscription: &ManagerSubscription{MonthlyCostMinor: &price, Currency: "USD"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	old := a
	a.AssignedTo = "Bia"
	price = 3000
	a.Subscription = &ManagerSubscription{MonthlyCostMinor: &price, Currency: "USD", RenewalDate: "2027-01-01"}
	if _, err = s.PutManagerAssignment(ctx, a, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PutManagerAssignment(ctx, old, now.Add(2*time.Hour)); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("expected conflict: %v", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT assigned_to, monthly_cost_minor FROM manager_assignment_history WHERE scope_key=? ORDER BY revision`, a.ScopeKey)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	var amounts []int64
	for rows.Next() {
		var name string
		var amount int64
		if err := rows.Scan(&name, &amount); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
		amounts = append(amounts, amount)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "Ana" || names[1] != "Bia" || amounts[0] != 2000 || amounts[1] != 3000 {
		t.Fatalf("unexpected history %v %v", names, amounts)
	}
}

func TestManagerHistoryUpgradeCapturesExistingState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`DROP TABLE manager_assignment_history`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`DELETE FROM schema_migrations WHERE version=52`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`INSERT INTO manager_assignments(scope_key,ownership,assigned_to,team,plan_label,revision,updated_at,assigned_at,currency,renewal_date) VALUES('codex/a/1','company','Ana','Equipe','Pro',4,'2026-12-01T00:00:00Z','2026-11-01T00:00:00Z','USD','2027-01-01')`); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	history, err := s.ListManagerHistory(context.Background())
	if err != nil || len(history) != 1 || history[0].Revision != 4 || history[0].AssignedTo != "Ana" {
		t.Fatalf("upgrade history=%+v err=%v", history, err)
	}
}

// TestManagerBackupUpgradeRestore proves the manager slice can be backed up
// consistently while the WAL still holds committed pages, upgraded through
// 0052/0053, reopened idempotently and restored into another directory without
// duplicating revisions, dropping assignments or rewriting declared prices.
func TestManagerBackupUpgradeRestore(t *testing.T) {
	ctx := context.Background()
	spec := testutil.LoadUsageFixtureSpec(t)
	clock := managerSpecClock(t, spec)
	work := t.TempDir()
	seed := managerUpgradeSeedRows(t, spec, clock)
	path := filepath.Join(work, "nexus.db")
	s := managerPre0052Store(t, path, seed)
	if pending := managerWALBytes(t, path); pending <= 0 {
		t.Fatalf("expected committed pages pending in the WAL before the backup, got %d bytes", pending)
	}

	backupPath := filepath.Join(work, "backup", "manager-pre-0052.db")
	managerConsistentBackup(t, s, backupPath)
	for _, sidecar := range []string{"-wal", "-journal"} {
		if _, err := os.Stat(backupPath + sidecar); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("backup left %s behind (%v); it must be a self-contained snapshot", sidecar, err)
		}
	}
	for _, version := range []int{52, 53} {
		if managerReadOnlyMigrationApplied(t, backupPath, version) {
			t.Fatalf("backup already records migration %d; it must be a pre-history snapshot", version)
		}
	}
	if version := managerReadOnlyVersion(t, backupPath); version < 51 {
		t.Fatalf("backup schema version = %d, want the last pre-history migration 51", version)
	}
	managerRequireIntegrity(t, backupPath)
	if rows := managerReadOnlyCount(t, backupPath, "manager_assignments"); rows != len(seed) {
		t.Fatalf("backup holds %d assignments, want %d including the pages pending in the WAL", rows, len(seed))
	}

	// Copying only the main database file is the common manual "backup" and is
	// not a consistent snapshot while the WAL owns committed frames. If the copy
	// already showed every row the WAL assertion above would prove nothing.
	naivePath := filepath.Join(work, "main-file-only", "nexus.db")
	managerCopyFile(t, path, naivePath)
	if rows, err := managerTryReadOnlyCount(t, naivePath, "manager_assignments"); err == nil && rows == len(seed) {
		t.Fatalf("main-file copy already held all %d assignments; the WAL expectation is not meaningful", rows)
	}

	// Upgrade: reopening applies 0052 and 0053 exactly like the product does.
	if err := s.Close(); err != nil {
		t.Fatalf("close before upgrade: %v", err)
	}
	s = managerOpenStoreAt(t, path)
	if version, err := s.SchemaVersion(); err != nil || version < 53 {
		t.Fatalf("upgraded schema version = %d, err = %v, want at least 53", version, err)
	}
	if !managerTableExists(t, s, "manager_assignment_history") || !managerTableExists(t, s, "manager_manual_subscriptions") {
		t.Fatal("upgrade did not create the 0052 and 0053 tables")
	}
	upgraded := managerListAssignments(t, s, "upgraded")
	history := managerListHistory(t, s, "upgraded")
	managerRequireAssignments(t, "after 0052/0053", upgraded, seed)
	managerRequireAssignments(t, "history captured by 0052", history, seed)
	if duplicates := managerDuplicateRevisions(upgraded); len(duplicates) != 0 {
		t.Fatalf("upgrade duplicated revisions: %v", duplicates)
	}
	if duplicates := managerDuplicateRevisions(history); len(duplicates) != 0 {
		t.Fatalf("recorded history has duplicate revisions: %v", duplicates)
	}
	if len(history) != len(seed) {
		t.Fatalf("history rows = %d, want one recorded revision per existing assignment (%d)", len(history), len(seed))
	}

	// Reopening an already migrated database must not mark anything twice.
	if err := s.Close(); err != nil {
		t.Fatalf("close before second open: %v", err)
	}
	s = managerOpenStoreAt(t, path)
	if version, err := s.SchemaVersion(); err != nil || version < 53 {
		t.Fatalf("second open schema version = %d, err = %v, want at least 53", version, err)
	}
	managerRequireAssignments(t, "second open", managerListAssignments(t, s, "second open"), seed)
	managerRequireAssignments(t, "second open history", managerListHistory(t, s, "second open"), seed)

	// Restore the pre-0052 snapshot into another directory. Applying 0052/0053
	// there must reproduce the upgraded values, including declared prices.
	restorePath := filepath.Join(work, "restore", "nexus.db")
	managerCopyFile(t, backupPath, restorePath)
	restored := managerOpenStoreAt(t, restorePath)
	if version, err := restored.SchemaVersion(); err != nil || version < 53 {
		t.Fatalf("restored schema version = %d, err = %v, want at least 53", version, err)
	}
	restoredAssignments := managerListAssignments(t, restored, "restored")
	restoredHistory := managerListHistory(t, restored, "restored")
	managerRequireAssignments(t, "restored assignments", restoredAssignments, seed)
	managerRequireAssignments(t, "restored history", restoredHistory, seed)
	if duplicates := managerDuplicateRevisions(restoredHistory); len(duplicates) != 0 {
		t.Fatalf("restore duplicated revisions: %v", duplicates)
	}

	// A later edit extends the restored history instead of replaying it, keeps
	// the declared price and resets only the allocation boundary.
	scope := seed[0].ScopeKey
	current := managerAssignmentFor(t, restoredAssignments, scope)
	edit := current
	edit.AssignedTo = "Pessoa Reatribuída"
	editedAt := clock.Add(48 * time.Hour)
	saved, err := restored.PutManagerAssignment(ctx, edit, editedAt)
	if err != nil || saved.Revision != current.Revision+1 {
		t.Fatalf("edit after restore: %+v %v", saved, err)
	}
	if saved.AssignedAt != formatStoreTime(editedAt) {
		t.Fatalf("reassignment kept assigned_at %q, want %q", saved.AssignedAt, formatStoreTime(editedAt))
	}
	if saved.Subscription == nil || saved.Subscription.MonthlyCostMinor == nil || *saved.Subscription.MonthlyCostMinor != *seed[0].Subscription.MonthlyCostMinor || saved.Subscription.Currency != seed[0].Subscription.Currency {
		t.Fatalf("edit changed the declared price: %+v", saved.Subscription)
	}
	afterEdit := managerListHistory(t, restored, "after edit")
	if duplicates := managerDuplicateRevisions(afterEdit); len(duplicates) != 0 {
		t.Fatalf("edit after restore duplicated revisions: %v", duplicates)
	}
	if len(afterEdit) != len(seed)+1 {
		t.Fatalf("history after one edit has %d rows, want %d", len(afterEdit), len(seed)+1)
	}
	if revisions := managerRevisionsFor(afterEdit, scope); !reflect.DeepEqual(revisions, []int64{current.Revision, current.Revision + 1}) {
		t.Fatalf("recorded revisions for %s = %v, want [%d %d]", scope, revisions, current.Revision, current.Revision+1)
	}
	// The backup itself and the live database were never rewritten by the
	// restore.
	if managerReadOnlyMigrationApplied(t, backupPath, 52) {
		t.Fatal("restore rewrote the backup with migration 52")
	}
	if version := managerReadOnlyVersion(t, backupPath); version > 53 {
		t.Fatalf("backup schema version moved to %d", version)
	}
	managerRequireAssignments(t, "live database after restore", managerListAssignments(t, s, "live"), upgraded)
	managerRequireAssignments(t, "live history after restore", managerListHistory(t, s, "live"), history)
}

// managerOpenStoreAt opens a disposable database and closes it at cleanup.
func managerOpenStoreAt(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open store at %s: %v", path, err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// managerPre0052Store builds a disposable database in the 0051 shape: the
// manager tables exist as they did before 0052, the registry records only
// migrations up to 51 and the rows are inserted with the WAL untouched, so the
// backup has to include committed pages that still live in the WAL.
func managerPre0052Store(t *testing.T, path string, seed []ManagerAssignment) *Store {
	t.Helper()
	s := managerOpenStoreAt(t, path)
	for _, version := range []int{52, 53} {
		if !managerMigrationApplied(t, s, version) {
			t.Fatalf("disposable database did not apply migration %d, so it cannot be downgraded", version)
		}
	}
	// Disabling the auto-checkpoint keeps every later write in the WAL, which is
	// what makes a plain file copy an inconsistent snapshot.
	if _, err := s.db.Exec(`PRAGMA wal_autocheckpoint=0`); err != nil {
		t.Fatalf("disable WAL auto-checkpoint: %v", err)
	}
	for _, stmt := range append([]string{
		`DROP TABLE IF EXISTS manager_assignment_history`,
		`DROP TABLE IF EXISTS manager_manual_subscription_history`,
		`DROP TABLE IF EXISTS manager_manual_subscriptions`,
		`DELETE FROM schema_migrations WHERE version >= 52`,
	}, dropWorkspaceChatControls...) {
		if _, err := s.db.Exec(stmt); err != nil {
			t.Fatalf("prepare pre-0052 database (%s): %v", stmt, err)
		}
	}

	var highestPreHistory int
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(version),0) FROM schema_migrations WHERE version < 52`).Scan(&highestPreHistory); err != nil {
		t.Fatalf("inspect the pre-history schema version: %v", err)
	}
	if highestPreHistory == 0 || highestPreHistory >= 52 {
		t.Fatalf("disposable database did not retain a pre-history migration: %d", highestPreHistory)
	}
	if version, err := s.SchemaVersion(); err != nil || version != highestPreHistory {
		t.Fatalf("pre-0052 schema version = %d, err = %v, want %d", version, err, highestPreHistory)
	}
	if managerTableExists(t, s, "manager_assignment_history") || managerTableExists(t, s, "manager_manual_subscriptions") {
		t.Fatal("pre-0052 fixture still contains the 0052/0053 tables")
	}
	for _, row := range seed {
		if _, err := s.db.Exec(`INSERT INTO manager_assignments
			(scope_key, ownership, assigned_to, team, plan_label, revision, updated_at, assigned_at, target_percent, monthly_cost_minor, currency, renewal_date)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row.ScopeKey, row.Ownership, row.AssignedTo, row.Team, row.PlanLabel, row.Revision,
			row.UpdatedAt, row.AssignedAt, row.TargetPercent,
			row.Subscription.MonthlyCostMinor, row.Subscription.Currency, row.Subscription.RenewalDate); err != nil {
			t.Fatalf("seed pre-0052 assignment %s: %v", row.ScopeKey, err)
		}
	}
	return s
}

// managerUpgradeSeedRows reuses the shared synthetic scenario so the test never
// touches host accounts, and keeps one legacy row with an unknown assignment
// start, one priced row per currency and one unpriced allocation.
func managerUpgradeSeedRows(t *testing.T, spec testutil.UsageFixtureSpec, clock time.Time) []ManagerAssignment {
	t.Helper()
	price := spec.Subscription.MonthlyCostMinor
	stamp := func(offset time.Duration) string { return formatStoreTime(clock.Add(offset)) }
	primaryPlan := managerSpecAccount(t, spec, "A").Plan
	secondaryPlan := managerSpecAccount(t, spec, "B").Plan
	return []ManagerAssignment{
		{
			ScopeKey:      managerSpecScopeKey(t, spec, "A"),
			Ownership:     spec.Subscription.Ownership,
			AssignedTo:    spec.Subscription.AssignedTo,
			Team:          spec.Subscription.Team,
			PlanLabel:     primaryPlan,
			Revision:      4,
			UpdatedAt:     stamp(0),
			AssignedAt:    stamp(-17 * 24 * time.Hour),
			TargetPercent: managerIntPtr(70),
			Subscription: &ManagerSubscription{
				MonthlyCostMinor: &price,
				Currency:         spec.Subscription.Currency,
				RenewalDate:      managerRenewalDate(clock),
			},
		},
		{
			ScopeKey:     managerSpecScopeKey(t, spec, "B"),
			Ownership:    "personal",
			AssignedTo:   "Pessoa B Sintética",
			PlanLabel:    secondaryPlan,
			Revision:     2,
			UpdatedAt:    stamp(-24 * time.Hour),
			Subscription: &ManagerSubscription{},
		},
		{
			ScopeKey:      managerSpecScopeKey(t, spec, "C"),
			Ownership:     "unknown",
			Revision:      1,
			UpdatedAt:     stamp(-48 * time.Hour),
			TargetPercent: managerIntPtr(50),
			Subscription:  &ManagerSubscription{},
		},
	}
}

// managerConsistentBackup writes a self-contained snapshot while the store is
// open. VACUUM INTO reads through the normal code path, so committed frames
// that still live in the WAL are included, unlike a plain file copy.
func managerConsistentBackup(t *testing.T, s *Store, dest string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		t.Fatalf("create backup directory for %s: %v", dest, err)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Fatalf("backup destination already exists: %s", dest)
	}
	stmt := "VACUUM INTO '" + strings.ReplaceAll(dest, "'", "''") + "'"
	if _, err := s.db.Exec(stmt); err != nil {
		t.Fatalf("consistent backup into %s: %v", dest, err)
	}
}

// managerCopyFile copies one file only, deliberately ignoring WAL sidecars.
func managerCopyFile(t *testing.T, src, dest string) {
	t.Helper()
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		t.Fatalf("create directory for %s: %v", dest, err)
	}
	if err := os.WriteFile(dest, raw, 0o600); err != nil {
		t.Fatalf("write %s: %v", dest, err)
	}
}

func managerWALBytes(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path + "-wal")
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatalf("inspect WAL of %s: %v", path, err)
	}
	return info.Size()
}

// managerOpenSnapshot opens a snapshot read-only, so validation cannot repair,
// checkpoint or otherwise rewrite the file under test.
func managerOpenSnapshot(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func managerReadOnlyVersion(t *testing.T, path string) int {
	t.Helper()
	db, err := managerOpenSnapshot(path)
	if err != nil {
		t.Fatalf("open %s read-only: %v", path, err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&version); err != nil {
		t.Fatalf("read schema version of %s: %v", path, err)
	}
	return version
}

func managerRequireIntegrity(t *testing.T, path string) {
	t.Helper()
	db, err := managerOpenSnapshot(path)
	if err != nil {
		t.Fatalf("open %s read-only: %v", path, err)
	}
	defer db.Close()
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil {
		t.Fatalf("integrity check of %s: %v", path, err)
	}
	if result != "ok" {
		t.Fatalf("integrity check of %s reported %q", path, result)
	}
}

func managerReadOnlyCount(t *testing.T, path, table string) int {
	t.Helper()
	count, err := managerTryReadOnlyCount(t, path, table)
	if err != nil {
		t.Fatalf("count %s in %s: %v", table, path, err)
	}
	return count
}

func managerTryReadOnlyCount(t *testing.T, path, table string) (int, error) {
	t.Helper()
	db, err := managerOpenSnapshot(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func managerTableExists(t *testing.T, s *Store, table string) bool {
	t.Helper()
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&count); err != nil {
		t.Fatalf("inspect sqlite_master for %s: %v", table, err)
	}
	return count > 0
}

func managerListAssignments(t *testing.T, s *Store, label string) []ManagerAssignment {
	t.Helper()
	rows, err := s.ListManagerAssignments(context.Background())
	if err != nil {
		t.Fatalf("%s assignments: %v", label, err)
	}
	return rows
}

func managerListHistory(t *testing.T, s *Store, label string) []ManagerAssignment {
	t.Helper()
	rows, err := s.ListManagerHistory(context.Background())
	if err != nil {
		t.Fatalf("%s history: %v", label, err)
	}
	return rows
}

func managerRequireAssignments(t *testing.T, label string, got, want []ManagerAssignment) {
	t.Helper()
	got = managerSortedByScope(got)
	want = managerSortedByScope(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s differ\ngot:  %#v\nwant: %#v", label, got, want)
	}
}

func managerSortedByScope(rows []ManagerAssignment) []ManagerAssignment {
	out := append([]ManagerAssignment(nil), rows...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].ScopeKey != out[j].ScopeKey {
			return out[i].ScopeKey < out[j].ScopeKey
		}
		return out[i].Revision < out[j].Revision
	})
	return out
}

func managerDuplicateRevisions(rows []ManagerAssignment) []string {
	seen := make(map[string]struct{}, len(rows))
	var duplicates []string
	for _, row := range rows {
		key := fmt.Sprintf("%s@%d", row.ScopeKey, row.Revision)
		if _, ok := seen[key]; ok {
			duplicates = append(duplicates, key)
		}
		seen[key] = struct{}{}
	}
	return duplicates
}

func managerRevisionsFor(rows []ManagerAssignment, scope string) []int64 {
	revisions := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.ScopeKey == scope {
			revisions = append(revisions, row.Revision)
		}
	}
	sort.Slice(revisions, func(i, j int) bool { return revisions[i] < revisions[j] })
	return revisions
}

func managerAssignmentFor(t *testing.T, rows []ManagerAssignment, scope string) ManagerAssignment {
	t.Helper()
	for _, row := range rows {
		if row.ScopeKey == scope {
			return row
		}
	}
	t.Fatalf("no assignment for scope %s in %+v", scope, rows)
	return ManagerAssignment{}
}

func managerSpecClock(t *testing.T, spec testutil.UsageFixtureSpec) time.Time {
	t.Helper()
	clock, err := time.Parse(time.RFC3339, spec.Clock)
	if err != nil {
		t.Fatalf("parse shared scenario clock %q: %v", spec.Clock, err)
	}
	return clock.UTC()
}

func managerSpecAccount(t *testing.T, spec testutil.UsageFixtureSpec, label string) testutil.UsageFixtureAccount {
	t.Helper()
	for _, account := range spec.Accounts {
		if account.Label == label {
			return account
		}
	}
	t.Fatalf("shared usage scenario has no account %q", label)
	return testutil.UsageFixtureAccount{}
}

// managerSpecScopeKey is the verified identity key the store persists: the SDK
// AccountScope.Key format over the synthetic fixture identity.
func managerSpecScopeKey(t *testing.T, spec testutil.UsageFixtureSpec, label string) string {
	t.Helper()
	account := managerSpecAccount(t, spec, label)
	scope := model.AccountScope{
		ProviderID:      account.Provider,
		ProfileID:       account.Profile,
		AccountID:       account.AccountID,
		IdentityVersion: account.IdentityVersion,
	}
	if !scope.Verifiable() {
		t.Fatalf("fixture account %q has an unverifiable scope: %+v", label, scope)
	}
	return scope.Key()
}

func managerRenewalDate(clock time.Time) string {
	return clock.AddDate(0, 1, 0).Format("2006-01-02")
}

func managerIntPtr(value int) *int {
	return &value
}

func managerMigrationApplied(t *testing.T, s *Store, version int) bool {
	t.Helper()
	var exists int
	if err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=?)`, version).Scan(&exists); err != nil {
		t.Fatalf("inspect applied migration %d: %v", version, err)
	}
	return exists == 1
}

func managerReadOnlyMigrationApplied(t *testing.T, path string, version int) bool {
	t.Helper()
	db, err := managerOpenSnapshot(path)
	if err != nil {
		t.Fatalf("open %s read-only: %v", path, err)
	}
	defer db.Close()
	var exists int
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=?)`, version).Scan(&exists); err != nil {
		t.Fatalf("inspect migration %d in %s: %v", version, path, err)
	}
	return exists == 1
}
