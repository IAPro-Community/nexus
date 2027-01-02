package store

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/testutil"
)

func TestManualSubscriptionLifecycleAndAtomicLink(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	amount := int64(1250)
	a, err := s.PutManualSubscription(ctx, ManualSubscription{Name: "Team plan", Provider: "codex", AssignedTo: "Ana", Ownership: "company", Subscription: ManagerSubscription{MonthlyCostMinor: &amount, Currency: "USD"}}, now)
	if err != nil || a.Revision != 1 {
		t.Fatalf("create: %+v %v", a, err)
	}
	old := a
	a.Archived = true
	a, err = s.PutManualSubscription(ctx, a, now.Add(time.Minute))
	if err != nil || !a.Archived {
		t.Fatalf("archive: %+v %v", a, err)
	}
	if _, err = s.PutManualSubscription(ctx, old, now); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("stale write: %v", err)
	}
	a.Archived = false
	a, err = s.PutManualSubscription(ctx, a, now.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LinkManualSubscription(ctx, a.ID, a.Revision, "codex/id/1", 0, now.Add(3*time.Minute)); err != nil {
		t.Fatalf("link: %v", err)
	}
	items, err := s.ListManualSubscriptions(ctx)
	if err != nil || len(items) != 1 || !items[0].Archived || items[0].LinkedScope != "codex/id/1" {
		t.Fatalf("manual: %+v %v", items, err)
	}
	assignments, err := s.ListManagerAssignments(ctx)
	if err != nil || len(assignments) != 1 || assignments[0].Subscription.MonthlyCostMinor == nil || *assignments[0].Subscription.MonthlyCostMinor != amount {
		t.Fatalf("assignment: %+v %v", assignments, err)
	}
	if err = s.LinkManualSubscription(ctx, a.ID, a.Revision, "codex/id/2", 0, now); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("duplicate link: %v", err)
	}
	other, err := s.PutManualSubscription(ctx, ManualSubscription{Name: "Other", Ownership: "unknown"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LinkManualSubscription(ctx, other.ID, other.Revision, "codex/id/1", assignments[0].Revision, now); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("multiple manual links to one account: %v", err)
	}
}

func TestManualLinkDoesNotOverwriteExistingPrice(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	amount := int64(100)
	a, err := s.PutManualSubscription(ctx, ManualSubscription{Name: "Manual", Ownership: "company", Subscription: ManagerSubscription{MonthlyCostMinor: &amount, Currency: "USD"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	existing, err := s.PutManagerAssignment(ctx, ManagerAssignment{ScopeKey: "codex/id/1", Ownership: "company", Subscription: &ManagerSubscription{MonthlyCostMinor: &amount, Currency: "USD"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LinkManualSubscription(ctx, a.ID, a.Revision, existing.ScopeKey, existing.Revision, now.Add(time.Minute)); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("expected conflict: %v", err)
	}
	items, err := s.ListManualSubscriptions(ctx)
	if err != nil || items[0].Archived || items[0].LinkedScope != "" {
		t.Fatalf("manual changed on failed link: %+v %v", items, err)
	}
}

func TestManualLinkExistingUnpricedAssignmentPreservesOwnership(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	amount := int64(2500)
	account, err := s.PutManagerAssignment(ctx, ManagerAssignment{ScopeKey: "codex/id/1", Ownership: "personal", AssignedTo: "Bia"}, now)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := s.PutManualSubscription(ctx, ManualSubscription{Name: "Plan", Ownership: "company", AssignedTo: "Ana", Subscription: ManagerSubscription{MonthlyCostMinor: &amount, Currency: "BRL"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.LinkManualSubscription(ctx, manual.ID, manual.Revision, account.ScopeKey, account.Revision, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListManagerAssignments(ctx)
	if err != nil || len(rows) != 1 || rows[0].AssignedTo != "Bia" || rows[0].Ownership != "personal" || rows[0].Subscription.MonthlyCostMinor == nil || *rows[0].Subscription.MonthlyCostMinor != amount {
		t.Fatalf("assignment changed incorrectly: %+v %v", rows, err)
	}
	history, err := s.ListManualSubscriptionHistory(ctx)
	if err != nil || len(history) != 2 || history[0].LinkedScope != "codex/id/1" {
		t.Fatalf("history: %+v %v", history, err)
	}
}

// TestManualLinkRefusesStaleDeclarationRevision proves the link compares the
// revision it received with the stored one: an older revision cannot move a
// price that a newer edit already changed, and the history keeps only what the
// database accepted.
func TestManualLinkRefusesStaleDeclarationRevision(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	amount := int64(1200)
	created, err := s.PutManualSubscription(ctx, ManualSubscription{
		Name:       "Plano sintético",
		Provider:   "codex",
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Subscription: ManagerSubscription{
			MonthlyCostMinor: &amount,
			Currency:         "USD",
		},
	}, now)
	if err != nil || created.Revision != 1 {
		t.Fatalf("create: %+v %v", created, err)
	}
	edited := created
	edited.Name = "Plano editado"
	edited, err = s.PutManualSubscription(ctx, edited, now.Add(time.Minute))
	if err != nil || edited.Revision != 2 {
		t.Fatalf("edit: %+v %v", edited, err)
	}
	if err = s.LinkManualSubscription(ctx, edited.ID, created.Revision, "codex/acc_synthetic/1", 0, now.Add(2*time.Minute)); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("stale revision link = %v, want conflict", err)
	}
	if rows, err := s.ListManagerAssignments(ctx); err != nil || len(rows) != 0 {
		t.Fatalf("stale link created an account: %+v %v", rows, err)
	}
	rows, err := s.ListManualSubscriptions(ctx)
	if err != nil || len(rows) != 1 || rows[0].Archived || rows[0].LinkedScope != "" ||
		rows[0].Revision != 2 || rows[0].Name != "Plano editado" {
		t.Fatalf("stale link changed the declaration: %+v %v", rows, err)
	}
	history, err := s.ListManualSubscriptionHistory(ctx)
	if err != nil || len(history) != 2 {
		t.Fatalf("history after the stale link = %d rows (err %v), want create and edit", len(history), err)
	}
	if err = s.LinkManualSubscription(ctx, edited.ID, edited.Revision, "codex/acc_synthetic/1", 0, now.Add(3*time.Minute)); err != nil {
		t.Fatalf("link with the current revision: %v", err)
	}
	rows, err = s.ListManualSubscriptions(ctx)
	if err != nil || len(rows) != 1 || !rows[0].Archived ||
		rows[0].LinkedScope != "codex/acc_synthetic/1" || rows[0].Revision != 3 {
		t.Fatalf("linked declaration = %+v %v", rows, err)
	}
}

// TestManagerManualSubscriptionBackupUpgradeRestore covers the 0053 manual
// inventory across a WAL-consistent backup, the 0052/0053 upgrade, idempotent
// reopening and a restore into another directory. It uses the shared synthetic
// scenario and never touches host accounts.
func TestManagerManualSubscriptionBackupUpgradeRestore(t *testing.T) {
	ctx := context.Background()
	spec := testutil.LoadUsageFixtureSpec(t)
	clock := managerSpecClock(t, spec)
	work := t.TempDir()
	seed := managerUpgradeSeedRows(t, spec, clock)
	path := filepath.Join(work, "nexus.db")
	s := managerPre0052Store(t, path, seed)
	if managerTableExists(t, s, "manager_manual_subscriptions") {
		t.Fatal("pre-0052 fixture already contains the 0053 table")
	}
	preBackup := filepath.Join(work, "backup", "manager-pre-0052.db")
	managerConsistentBackup(t, s, preBackup)
	managerRequireIntegrity(t, preBackup)
	if managerReadOnlyMigrationApplied(t, preBackup, 53) {
		t.Fatal("pre-0052 backup already records migration 53")
	}

	// Reopening applies 0052 and 0053 and records the existing state once.
	if err := s.Close(); err != nil {
		t.Fatalf("close before upgrade: %v", err)
	}
	s = managerOpenStoreAt(t, path)
	if version, err := s.SchemaVersion(); err != nil || version < 53 {
		t.Fatalf("upgraded schema version = %d, err = %v, want at least 53", version, err)
	}
	if !managerTableExists(t, s, "manager_manual_subscriptions") {
		t.Fatal("upgrade did not create the 0053 manual subscriptions table")
	}
	managerRequireAssignments(t, "upgraded assignments", managerListAssignments(t, s, "upgraded"), seed)
	managerRequireAssignments(t, "upgraded history", managerListHistory(t, s, "upgraded"), seed)

	declared := spec.Subscription
	price := declared.MonthlyCostMinor
	manual, err := s.PutManualSubscription(ctx, ManualSubscription{
		Name:       declared.Name,
		Provider:   declared.Provider,
		Ownership:  declared.Ownership,
		AssignedTo: declared.AssignedTo,
		Team:       declared.Team,
		PlanLabel:  declared.PlanLabel,
		Subscription: ManagerSubscription{
			MonthlyCostMinor: &price,
			Currency:         declared.Currency,
			RenewalDate:      managerRenewalDate(clock),
		},
	}, clock)
	if err != nil || manual.Revision != 1 {
		t.Fatalf("create manual subscription: %+v %v", manual, err)
	}
	unpriced := seed[1]
	if err := s.LinkManualSubscription(ctx, manual.ID, manual.Revision, unpriced.ScopeKey, unpriced.Revision, clock.Add(time.Minute)); err != nil {
		t.Fatalf("link manual subscription to %s: %v", unpriced.ScopeKey, err)
	}
	linkedState := captureManagerBackupState(t, s, "linked")
	linked := managerAssignmentFor(t, linkedState.Assignments, unpriced.ScopeKey)
	if linked.Subscription == nil || linked.Subscription.MonthlyCostMinor == nil || *linked.Subscription.MonthlyCostMinor != price {
		t.Fatalf("linked assignment price = %+v, want %d minor units", linked.Subscription, price)
	}
	if linked.Revision != unpriced.Revision+1 {
		t.Fatalf("linked assignment revision = %d, want %d", linked.Revision, unpriced.Revision+1)
	}
	var linkedManual *ManualSubscription
	for i := range linkedState.Manuals {
		if linkedState.Manuals[i].ID == manual.ID {
			linkedManual = &linkedState.Manuals[i]
		}
		if !linkedState.Manuals[i].Archived && linkedState.Manuals[i].LinkedScope == "" && linkedState.Manuals[i].Subscription.MonthlyCostMinor != nil {
			t.Fatalf("active unlinked manual %s would be counted twice", linkedState.Manuals[i].ID)
		}
	}
	if linkedManual == nil || !linkedManual.Archived || linkedManual.LinkedScope != unpriced.ScopeKey {
		t.Fatalf("linked manual = %+v, want archived and linked to %s", linkedManual, unpriced.ScopeKey)
	}
	if revisions := managerManualRevisionsFor(linkedState.ManualHistory, manual.ID); !reflect.DeepEqual(revisions, []int64{1, 2}) {
		t.Fatalf("manual history revisions = %v, want [1 2]", revisions)
	}

	// The link write is still in the WAL; the backup has to carry it.
	if pending := managerWALBytes(t, path); pending <= 0 {
		t.Fatalf("expected the link write pending in the WAL, got %d bytes", pending)
	}
	upgradedBackup := filepath.Join(work, "backup", "manager-upgraded.db")
	managerConsistentBackup(t, s, upgradedBackup)
	managerRequireIntegrity(t, upgradedBackup)
	// The upgraded backup must carry the schema the live database reached, not
	// a stale main-file copy. Asserting a lower bound keeps the check valid as
	// new migrations are added on top.
	if version := managerReadOnlyVersion(t, upgradedBackup); version < 53 {
		t.Fatalf("upgraded backup schema version = %d, want at least 53", version)
	}
	if count := managerReadOnlyCount(t, upgradedBackup, "manager_manual_subscriptions"); count != 1 {
		t.Fatalf("upgraded backup holds %d manual subscriptions, want 1", count)
	}

	// Reopening the migrated database keeps every recorded value.
	if err := s.Close(); err != nil {
		t.Fatalf("close before second open: %v", err)
	}
	s = managerOpenStoreAt(t, path)
	requireManagerBackupStateEqual(t, "second open", captureManagerBackupState(t, s, "second open"), linkedState)

	// Restoring the upgraded backup elsewhere reproduces both histories and
	// keeps the unique link and revision guards.
	restorePath := filepath.Join(work, "restore-upgraded", "nexus.db")
	managerCopyFile(t, upgradedBackup, restorePath)
	restored := managerOpenStoreAt(t, restorePath)
	restoredState := captureManagerBackupState(t, restored, "restored")
	requireManagerBackupStateEqual(t, "restored", restoredState, linkedState)
	second, err := restored.PutManualSubscription(ctx, ManualSubscription{Name: "Outro plano sintético", Ownership: "unknown"}, clock.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("create second manual subscription after restore: %v", err)
	}
	if err := restored.LinkManualSubscription(ctx, second.ID, second.Revision, unpriced.ScopeKey, 0, clock.Add(3*time.Minute)); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("restored database accepted a second manual link to %s: %v", unpriced.ScopeKey, err)
	}
	afterFailure := captureManagerBackupState(t, restored, "after failed link")
	managerRequireAssignments(t, "assignments after failed link", afterFailure.Assignments, linkedState.Assignments)
	managerRequireAssignments(t, "assignment history after failed link", afterFailure.AssignmentHistory, linkedState.AssignmentHistory)
	// The refused link wrote no assignment, assignment history or manual
	// history row; the extra manual and manual history rows come from the
	// second declaration itself.
	if len(afterFailure.ManualHistory) != len(linkedState.ManualHistory)+1 {
		t.Fatalf("manual history rows = %d, want %d", len(afterFailure.ManualHistory), len(linkedState.ManualHistory)+1)
	}
	if len(afterFailure.Manuals) != len(linkedState.Manuals)+1 {
		t.Fatalf("second manual rows = %d, want %d", len(afterFailure.Manuals), len(linkedState.Manuals)+1)
	}
	edited := second
	edited.Name = "Outro plano sintético editado"
	if updated, err := restored.PutManualSubscription(ctx, edited, clock.Add(4*time.Minute)); err != nil || updated.Revision != second.Revision+1 {
		t.Fatalf("edit the second manual after restore: %+v %v", updated, err)
	}
	if _, err := restored.PutManualSubscription(ctx, second, clock.Add(5*time.Minute)); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("restored database accepted a stale manual revision: %v", err)
	}
	if revisions := managerManualRevisionsFor(captureManagerBackupState(t, restored, "after edit").ManualHistory, second.ID); !reflect.DeepEqual(revisions, []int64{1, 2}) {
		t.Fatalf("second manual revisions = %v, want [1 2]", revisions)
	}
	// The pre-0052 backup still restores to the same assignments and repeats
	// the one-time history capture without duplicating revisions.
	preRestore := filepath.Join(work, "restore-pre", "nexus.db")
	managerCopyFile(t, preBackup, preRestore)
	preRestored := managerOpenStoreAt(t, preRestore)
	if version, err := preRestored.SchemaVersion(); err != nil || version < 53 {
		t.Fatalf("pre-0052 restore schema version = %d, err = %v, want at least 53", version, err)
	}
	preState := captureManagerBackupState(t, preRestored, "pre-0052 restore")
	managerRequireAssignments(t, "pre-0052 restored assignments", preState.Assignments, seed)
	managerRequireAssignments(t, "pre-0052 restored history", preState.AssignmentHistory, seed)
	if len(preState.Manuals) != 0 || len(preState.ManualHistory) != 0 {
		t.Fatalf("pre-0052 restore created manual records: %+v", preState)
	}
	if duplicates := managerDuplicateRevisions(preState.AssignmentHistory); len(duplicates) != 0 {
		t.Fatalf("pre-0052 restore duplicated revisions: %v", duplicates)
	}
	if managerReadOnlyMigrationApplied(t, preBackup, 53) {
		t.Fatal("restore rewrote the pre-0052 backup")
	}
}

type managerBackupState struct {
	Assignments       []ManagerAssignment
	AssignmentHistory []ManagerAssignment
	Manuals           []ManualSubscription
	ManualHistory     []ManualSubscription
}

func captureManagerBackupState(t *testing.T, s *Store, label string) managerBackupState {
	t.Helper()
	ctx := context.Background()
	assignments, err := s.ListManagerAssignments(ctx)
	if err != nil {
		t.Fatalf("%s assignments: %v", label, err)
	}
	assignmentHistory, err := s.ListManagerHistory(ctx)
	if err != nil {
		t.Fatalf("%s assignment history: %v", label, err)
	}
	manuals, err := s.ListManualSubscriptions(ctx)
	if err != nil {
		t.Fatalf("%s manual subscriptions: %v", label, err)
	}
	manualHistory, err := s.ListManualSubscriptionHistory(ctx)
	if err != nil {
		t.Fatalf("%s manual history: %v", label, err)
	}
	return managerBackupState{
		Assignments:       assignments,
		AssignmentHistory: assignmentHistory,
		Manuals:           manuals,
		ManualHistory:     manualHistory,
	}
}

func requireManagerBackupStateEqual(t *testing.T, label string, got, want managerBackupState) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s state differs\ngot:  %#v\nwant: %#v", label, got, want)
	}
}

func managerManualRevisionsFor(rows []ManualSubscription, id string) []int64 {
	revisions := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.ID == id {
			revisions = append(revisions, row.Revision)
		}
	}
	sort.Slice(revisions, func(i, j int) bool { return revisions[i] < revisions[j] })
	return revisions
}

// TestManualSubscriptionConcurrentEditsKeepOneWinner proves two managers
// saving the same declared revision cannot both win: the loser keeps the
// previous record and the history holds exactly one row per stored revision.
func TestManualSubscriptionConcurrentEditsKeepOneWinner(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	amount := int64(1200)
	created, err := s.PutManualSubscription(ctx, ManualSubscription{
		Name:       "Plano sintético",
		Provider:   "codex",
		AssignedTo: "Pessoa Sintética",
		Team:       "Equipe Sintética",
		PlanLabel:  "Team",
		Ownership:  "company",
		Subscription: ManagerSubscription{
			MonthlyCostMinor: &amount,
			Currency:         "USD",
		},
	}, now)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	type editResult struct {
		name string
		err  error
	}
	results := make(chan editResult, 2)
	var wg sync.WaitGroup
	for _, name := range []string{"Primeira edição", "Segunda edição"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			edit := created
			edit.Name = name
			_, editErr := s.PutManualSubscription(ctx, edit, now.Add(time.Minute))
			results <- editResult{name: name, err: editErr}
		}(name)
	}
	wg.Wait()
	close(results)
	winner, conflicts := "", 0
	for result := range results {
		switch {
		case result.err == nil:
			winner = result.name
		case errors.Is(result.err, ErrManagerAssignmentConflict):
			conflicts++
		default:
			t.Fatalf("unexpected edit error: %v", result.err)
		}
	}
	if winner == "" || conflicts != 1 {
		t.Fatalf("concurrent edits: winner=%q conflicts=%d, want one winner and one conflict", winner, conflicts)
	}
	rows, err := s.ListManualSubscriptions(ctx)
	if err != nil || len(rows) != 1 || rows[0].Name != winner || rows[0].Revision != 2 {
		t.Fatalf("stored record after concurrent edit: %+v %v, want winner %q at revision 2", rows, err, winner)
	}
	history, err := s.ListManualSubscriptionHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if revisions := managerManualRevisionsFor(history, created.ID); !reflect.DeepEqual(revisions, []int64{1, 2}) {
		t.Fatalf("history revisions = %v, want [1 2] (the loser must not be stored)", revisions)
	}
}

// TestManualSubscriptionConcurrentLinksKeepOneOwner races two declarations for
// the same verified account. Exactly one link may commit; the other keeps its
// own record and the account receives a single price.
func TestManualSubscriptionConcurrentLinksKeepOneOwner(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	const scope = "codex/acc_synthetic/1"
	amount := int64(1200)
	account, err := s.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey:   scope,
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Team:       "Equipe Sintética",
	}, now)
	if err != nil {
		t.Fatalf("create account assignment: %v", err)
	}
	create := func(name string) ManualSubscription {
		t.Helper()
		manual, createErr := s.PutManualSubscription(ctx, ManualSubscription{
			Name:       name,
			Provider:   "codex",
			Ownership:  "company",
			AssignedTo: name,
			Subscription: ManagerSubscription{
				MonthlyCostMinor: &amount,
				Currency:         "USD",
			},
		}, now)
		if createErr != nil {
			t.Fatalf("create %s: %v", name, createErr)
		}
		return manual
	}
	first, second := create("Primeira declaração"), create("Segunda declaração")
	type linkResult struct {
		id  string
		err error
	}
	results := make(chan linkResult, 2)
	var wg sync.WaitGroup
	for _, manual := range []ManualSubscription{first, second} {
		wg.Add(1)
		go func(manual ManualSubscription) {
			defer wg.Done()
			results <- linkResult{
				id:  manual.ID,
				err: s.LinkManualSubscription(ctx, manual.ID, manual.Revision, scope, account.Revision, now.Add(time.Minute)),
			}
		}(manual)
	}
	wg.Wait()
	close(results)
	linked, conflicts := "", 0
	for result := range results {
		switch {
		case result.err == nil:
			linked = result.id
		case errors.Is(result.err, ErrManagerAssignmentConflict):
			conflicts++
		default:
			t.Fatalf("unexpected link error: %v", result.err)
		}
	}
	if linked == "" || conflicts != 1 {
		t.Fatalf("concurrent links: linked=%q conflicts=%d, want one link and one conflict", linked, conflicts)
	}
	assignments, err := s.ListManagerAssignments(ctx)
	if err != nil || len(assignments) != 1 || assignments[0].Revision != 2 {
		t.Fatalf("assignment after concurrent link: %+v %v, want revision 2", assignments, err)
	}
	if price := assignments[0].Subscription; price == nil || price.MonthlyCostMinor == nil || *price.MonthlyCostMinor != amount {
		t.Fatalf("assignment price = %+v, want %d minor units", price, amount)
	}
	manuals, err := s.ListManualSubscriptions(ctx)
	if err != nil || len(manuals) != 2 {
		t.Fatalf("manuals after concurrent link: %+v %v", manuals, err)
	}
	activeUnlinked := 0
	for _, manual := range manuals {
		if manual.ID == linked {
			if !manual.Archived || manual.LinkedScope != scope || manual.Revision != 2 {
				t.Fatalf("winner manual = %+v, want archived, linked and at revision 2", manual)
			}
			continue
		}
		if manual.Archived || manual.LinkedScope != "" || manual.Revision != 1 {
			t.Fatalf("loser manual = %+v, want untouched at revision 1", manual)
		}
		activeUnlinked++
	}
	if activeUnlinked != 1 {
		t.Fatalf("active unlinked manuals = %d, want 1", activeUnlinked)
	}
	history, err := s.ListManualSubscriptionHistory(ctx)
	if err != nil || len(history) != 3 {
		t.Fatalf("manual history rows = %d (err %v), want 3 (two declarations and one link)", len(history), err)
	}
}

// TestManualLinkFailureBetweenWritesKeepsBothRecords forces the second write of
// the link transaction to fail. The account and the declaration must both keep
// their previous state, and the retry after the injected failure must commit
// the whole link.
func TestManualLinkFailureBetweenWritesKeepsBothRecords(t *testing.T) {
	const scope = "codex/acc_failure/1"
	amount := int64(1200)
	createManual := func(t *testing.T, s *Store, ctx context.Context, now time.Time) ManualSubscription {
		t.Helper()
		manual, err := s.PutManualSubscription(ctx, ManualSubscription{
			Name:       "Plano sintético",
			Provider:   "codex",
			Ownership:  "company",
			AssignedTo: "Pessoa Sintética",
			Subscription: ManagerSubscription{
				MonthlyCostMinor: &amount,
				Currency:         "USD",
			},
		}, now)
		if err != nil {
			t.Fatalf("create manual: %v", err)
		}
		return manual
	}
	requireUnchanged := func(t *testing.T, s *Store, ctx context.Context, manual ManualSubscription, wantAssignmentRevision int64) {
		t.Helper()
		manuals, err := s.ListManualSubscriptions(ctx)
		if err != nil || len(manuals) != 1 || manuals[0].Archived || manuals[0].LinkedScope != "" || manuals[0].Revision != manual.Revision {
			t.Fatalf("manual changed by the failed link: %+v %v", manuals, err)
		}
		history, err := s.ListManualSubscriptionHistory(ctx)
		if err != nil || len(history) != 1 {
			t.Fatalf("manual history rows = %d (err %v), want the single declaration", len(history), err)
		}
		assignments, err := s.ListManagerAssignments(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if wantAssignmentRevision == 0 {
			if len(assignments) != 0 {
				t.Fatalf("failed link created an assignment: %+v", assignments)
			}
		} else {
			if len(assignments) != 1 || assignments[0].Revision != wantAssignmentRevision ||
				assignments[0].Subscription == nil || assignments[0].Subscription.MonthlyCostMinor != nil {
				t.Fatalf("failed link changed the account: %+v", assignments)
			}
		}
	}

	t.Run("assignment history write fails after assignment insert", func(t *testing.T) {
		s := openTestStore(t)
		ctx := context.Background()
		now := time.Now()
		manual := createManual(t, s, ctx, now)
		if _, err := s.DB().ExecContext(ctx, `CREATE TRIGGER synthetic_link_failure BEFORE INSERT ON manager_assignment_history
			WHEN NEW.scope_key = '`+scope+`'
			BEGIN SELECT RAISE(ABORT, 'synthetic failure between writes'); END`); err != nil {
			t.Fatalf("create failure trigger: %v", err)
		}
		if err := s.LinkManualSubscription(ctx, manual.ID, manual.Revision, scope, 0, now.Add(time.Minute)); err == nil || errors.Is(err, ErrManagerAssignmentConflict) {
			t.Fatalf("link with injected failure = %v, want a non-conflict error", err)
		}
		requireUnchanged(t, s, ctx, manual, 0)
		if history, err := s.ListManagerHistory(ctx); err != nil || len(history) != 0 {
			t.Fatalf("assignment history rows after rollback = %d (err %v), want 0", len(history), err)
		}
		if _, err := s.DB().ExecContext(ctx, `DROP TRIGGER synthetic_link_failure`); err != nil {
			t.Fatalf("drop failure trigger: %v", err)
		}
		if err := s.LinkManualSubscription(ctx, manual.ID, manual.Revision, scope, 0, now.Add(2*time.Minute)); err != nil {
			t.Fatalf("retry link after failed write: %v", err)
		}
		assignments, err := s.ListManagerAssignments(ctx)
		if err != nil || len(assignments) != 1 || assignments[0].Revision != 1 ||
			assignments[0].Subscription == nil || assignments[0].Subscription.MonthlyCostMinor == nil ||
			*assignments[0].Subscription.MonthlyCostMinor != amount {
			t.Fatalf("assignment after retry: %+v %v", assignments, err)
		}
	})

	t.Run("manual history write fails after assignment update", func(t *testing.T) {
		s := openTestStore(t)
		ctx := context.Background()
		now := time.Now()
		account, err := s.PutManagerAssignment(ctx, ManagerAssignment{
			ScopeKey:   scope,
			Ownership:  "company",
			AssignedTo: "Pessoa Sintética",
			Team:       "Equipe Sintética",
		}, now)
		if err != nil {
			t.Fatalf("create account assignment: %v", err)
		}
		manual := createManual(t, s, ctx, now)
		if _, err := s.DB().ExecContext(ctx, `CREATE TRIGGER synthetic_link_failure BEFORE INSERT ON manager_manual_subscription_history
			WHEN NEW.id = '`+manual.ID+`' AND NEW.revision > 1
			BEGIN SELECT RAISE(ABORT, 'synthetic failure between writes'); END`); err != nil {
			t.Fatalf("create failure trigger: %v", err)
		}
		if err := s.LinkManualSubscription(ctx, manual.ID, manual.Revision, scope, account.Revision, now.Add(time.Minute)); err == nil || errors.Is(err, ErrManagerAssignmentConflict) {
			t.Fatalf("link with injected failure = %v, want a non-conflict error", err)
		}
		requireUnchanged(t, s, ctx, manual, account.Revision)
		assignmentHistory, err := s.ListManagerHistory(ctx)
		if err != nil || len(assignmentHistory) != 1 {
			t.Fatalf("assignment history rows = %d (err %v), want the single creation", len(assignmentHistory), err)
		}
		if _, err := s.DB().ExecContext(ctx, `DROP TRIGGER synthetic_link_failure`); err != nil {
			t.Fatalf("drop failure trigger: %v", err)
		}
		if err := s.LinkManualSubscription(ctx, manual.ID, manual.Revision, scope, account.Revision, now.Add(2*time.Minute)); err != nil {
			t.Fatalf("retry link after failed write: %v", err)
		}
		assignments, err := s.ListManagerAssignments(ctx)
		if err != nil || len(assignments) != 1 || assignments[0].Revision != account.Revision+1 ||
			assignments[0].Subscription == nil || assignments[0].Subscription.MonthlyCostMinor == nil ||
			*assignments[0].Subscription.MonthlyCostMinor != amount {
			t.Fatalf("assignment after retry: %+v %v", assignments, err)
		}
	})
}

// TestManualSubscriptionCostMovesFromDeclarationToAccount is the USD 12 audit:
// an active declaration costs 12, archiving it yields 0, reactivating restores
// 12, and linking moves the same 12 onto the verified account without ever
// producing 24. The state is recomputed after reopening the database.
func TestManualSubscriptionCostMovesFromDeclarationToAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	ctx := context.Background()
	now := time.Now()
	amount := int64(1200)
	manual, err := s.PutManualSubscription(ctx, ManualSubscription{
		Name:       "Plano sintético",
		Provider:   "codex",
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Team:       "Equipe Sintética",
		Subscription: ManagerSubscription{
			MonthlyCostMinor: &amount,
			Currency:         "USD",
		},
	}, now)
	if err != nil || manual.Revision != 1 {
		t.Fatalf("create: %+v %v", manual, err)
	}
	if cost := managerDeclaredCost(t, s); cost != amount {
		t.Fatalf("active declared cost = %d, want %d", cost, amount)
	}
	archived := manual
	archived.Archived = true
	// PutManualSubscription returns the stored revision; reactivating with the
	// pre-archive revision would be a stale write.
	archived, err = s.PutManualSubscription(ctx, archived, now.Add(time.Minute))
	if err != nil || !archived.Archived || archived.Revision != manual.Revision+1 {
		t.Fatalf("archive: %+v %v", archived, err)
	}
	if cost := managerDeclaredCost(t, s); cost != 0 {
		t.Fatalf("archived declared cost = %d, want 0", cost)
	}
	restored := archived
	restored.Archived = false
	restored, err = s.PutManualSubscription(ctx, restored, now.Add(2*time.Minute))
	if err != nil || restored.Archived || restored.Revision != manual.Revision+2 {
		t.Fatalf("reactivate: %+v %v", restored, err)
	}
	history, err := s.ListManualSubscriptionHistory(ctx)
	if err != nil {
		t.Fatalf("manual history: %v", err)
	}
	if revisions := managerManualRevisionsFor(history, manual.ID); !reflect.DeepEqual(revisions, []int64{1, 2, 3}) {
		t.Fatalf("manual history revisions = %v, want [1 2 3] (create, archive, reactivate)", revisions)
	}
	account, err := s.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey:   "codex/acc_synthetic/1",
		Ownership:  "company",
		AssignedTo: "Pessoa Sintética",
		Team:       "Equipe Sintética",
	}, now.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("create account assignment: %v", err)
	}
	// A stale account revision must not link: both previous records stay.
	if err = s.LinkManualSubscription(ctx, restored.ID, restored.Revision, account.ScopeKey, account.Revision+7, now.Add(4*time.Minute)); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("stale account revision link = %v, want conflict", err)
	}
	if cost := managerDeclaredCost(t, s); cost != amount {
		t.Fatalf("cost after refused link = %d, want %d", cost, amount)
	}
	if err = s.LinkManualSubscription(ctx, restored.ID, restored.Revision, account.ScopeKey, account.Revision, now.Add(5*time.Minute)); err != nil {
		t.Fatalf("link: %v", err)
	}
	if cost := managerDeclaredCost(t, s); cost != amount {
		t.Fatalf("cost after link = %d, want %d (never %d)", cost, amount, amount*2)
	}
	manuals, err := s.ListManualSubscriptions(ctx)
	if err != nil || len(manuals) != 1 || !manuals[0].Archived || manuals[0].LinkedScope != account.ScopeKey {
		t.Fatalf("linked manual = %+v %v, want the single archived linked declaration", manuals, err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close before reload: %v", err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if cost := managerDeclaredCost(t, s); cost != amount {
		t.Fatalf("cost after reload = %d, want %d", cost, amount)
	}
	assignments, err := s.ListManagerAssignments(ctx)
	if err != nil || len(assignments) != 1 || assignments[0].Subscription == nil ||
		assignments[0].Subscription.MonthlyCostMinor == nil || *assignments[0].Subscription.MonthlyCostMinor != amount {
		t.Fatalf("priced account after reload = %+v %v", assignments, err)
	}
}

// managerDeclaredCost mirrors the Manager report rule: a priced assignment and
// an active unlinked declaration each contribute once. A linked declaration is
// archived by the link transaction, so it can never be counted twice.
func managerDeclaredCost(t *testing.T, s *Store) int64 {
	t.Helper()
	ctx := context.Background()
	assignments, err := s.ListManagerAssignments(ctx)
	if err != nil {
		t.Fatalf("list assignments: %v", err)
	}
	total := int64(0)
	for _, assignment := range assignments {
		if assignment.Subscription != nil && assignment.Subscription.MonthlyCostMinor != nil {
			total += *assignment.Subscription.MonthlyCostMinor
		}
	}
	manuals, err := s.ListManualSubscriptions(ctx)
	if err != nil {
		t.Fatalf("list manual subscriptions: %v", err)
	}
	for _, manual := range manuals {
		if manual.Archived || manual.LinkedScope != "" {
			continue
		}
		if manual.Subscription.MonthlyCostMinor != nil {
			total += *manual.Subscription.MonthlyCostMinor
		}
	}
	return total
}
