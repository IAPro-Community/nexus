//go:build linux

package codex

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

const (
	onlyA    = "aaaaaaaa-1111-4111-8111-111111111111"
	same     = "bbbbbbbb-2222-4222-8222-222222222222"
	longerB  = "cccccccc-3333-4333-8333-333333333333"
	diverged = "dddddddd-4444-4444-8444-444444444444"
)

func noCodexRunning(t *testing.T, homes ...string) {
	t.Helper()
	previous := runningCodexHomes
	runningCodexHomes = func() []string { return homes }
	t.Cleanup(func() { runningCodexHomes = previous })
}

func unifyFixture(t *testing.T) map[string]string {
	t.Helper()
	homes := newAccounts(t, "a", "b")
	noCodexRunning(t)
	at := func(n int64) time.Time { return time.Unix(n, 0) }
	writeFile(t, rolloutFile(homes["a"], onlyA), "1\n", at(100))
	writeFile(t, rolloutFile(homes["host"], same), "s\n", at(100))
	writeFile(t, rolloutFile(homes["a"], same), "s\n", at(100))
	writeFile(t, rolloutFile(homes["a"], longerB), "1\n", at(300))
	writeFile(t, rolloutFile(homes["b"], longerB), "1\n2\n", at(200))
	writeFile(t, rolloutFile(homes["a"], diverged), "1\na\n", at(100))
	writeFile(t, rolloutFile(homes["b"], diverged), "1\nb\n", at(200))
	writeFile(t, filepath.Join(homes["a"], "session_index.jsonl"), `{"id":"`+onlyA+`","thread_name":"Minha conversa","updated_at":"2026-01-02T00:00:00Z"}`+"\n", at(100))
	return homes
}

func TestUnifyJoinsHistoriesWithoutLosingAnything(t *testing.T) {
	homes := unifyFixture(t)
	plan, err := PlanUnify()
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Accounts) != 2 || plan.Accounts[0] != (UnifyAccount{Profile: "a", Added: 3, Identical: 1}) ||
		plan.Accounts[1] != (UnifyAccount{Profile: "b", Updated: 1}) || len(plan.Diverged) != 1 {
		t.Fatalf("plan: %+v", plan)
	}
	if usesSharedStore(homes["a"]) {
		t.Fatal("the preview changed something")
	}
	report, err := ApplyUnify()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Diverged) != 1 || len(report.Accounts) != 2 || report.Accounts[0].Added != 3 || report.Accounts[1].Updated != 1 {
		t.Fatalf("report: %+v", report)
	}
	store := homes["host"]
	for id, want := range map[string]string{onlyA: "1\n", same: "s\n", longerB: "1\n2\n", diverged: "1\nb\n"} {
		wantFile(t, rolloutFile(store, id), want)
		wantFile(t, rolloutFile(homes["a"], id), want)
		wantFile(t, rolloutFile(homes["b"], id), want)
	}
	kept := false
	for _, backup := range report.Backups {
		if raw, err := os.ReadFile(filepath.Join(backup, "2026", "01", "02", filepath.Base(rolloutFile("", diverged)))); err == nil && string(raw) == "1\na\n" {
			kept = true
		}
	}
	if !kept {
		t.Fatal("the other version of a diverging conversation was lost")
	}
	list, err := ListUnifiedResumeSessions(context.Background())
	if err != nil || len(list) != 4 {
		t.Fatalf("list: %+v %v", list, err)
	}
	for _, s := range list {
		if s.ID == onlyA && (s.Account != "a@example.test" || s.Title != "Minha conversa") {
			t.Fatalf("origin or title lost: %+v", s)
		}
	}
	again, err := ApplyUnify()
	if err != nil || len(again.Backups) != 0 || len(again.Accounts) != 0 {
		t.Fatalf("second run: %+v %v", again, err)
	}
}

func TestUndoUnifyGivesFoldersBackAsIndependentFiles(t *testing.T) {
	homes := unifyFixture(t)
	if _, err := ApplyUnify(); err != nil {
		t.Fatal(err)
	}
	if _, err := UndoUnify(); err != nil {
		t.Fatal(err)
	}
	if usesSharedStore(homes["a"]) || usesSharedStore(homes["b"]) {
		t.Fatal("still linked")
	}
	wantFile(t, rolloutFile(homes["a"], diverged), "1\na\n")
	wantFile(t, rolloutFile(homes["b"], longerB), "1\n2\n")
	mine, err1 := os.Stat(rolloutFile(homes["a"], onlyA))
	stored, err2 := os.Stat(rolloutFile(homes["host"], onlyA))
	if err1 != nil || err2 != nil || os.SameFile(mine, stored) {
		t.Fatalf("two accounts would write to one file: %v %v", err1, err2)
	}
	if _, joined := readSharedStoreState(); joined {
		t.Fatal("still marked as joined")
	}
}

func TestUnifyRefusesWhileCodexRuns(t *testing.T) {
	homes := unifyFixture(t)
	noCodexRunning(t, homes["a"])
	if report, err := ApplyUnify(); !errors.Is(err, ErrTUIBusy) || len(report.InUse) != 1 {
		t.Fatalf("%+v %v", report, err)
	}
	noCodexRunning(t)
	lease, ok, err := TryAcquireTUILease(homes["b"])
	if err != nil || !ok {
		t.Fatal(err)
	}
	defer func() { _ = lease.Release() }()
	if report, err := ApplyUnify(); !errors.Is(err, ErrTUIBusy) || len(report.InUse) != 1 || report.InUse[0] != "b" {
		t.Fatalf("%+v %v", report, err)
	}
	if usesSharedStore(homes["a"]) {
		t.Fatal("changed an account while another was open")
	}
}

func TestPrepareLinksNewAccountsOnlyAfterJoining(t *testing.T) {
	homes := unifyFixture(t)
	ctx := context.Background()
	prepare := func(name string) {
		t.Helper()
		if err := New().Prepare(ctx, model.Profile{Provider: "codex", Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	prepare("a")
	if usesSharedStore(homes["a"]) {
		t.Fatal("joined without being asked")
	}
	if _, err := ApplyUnify(); err != nil {
		t.Fatal(err)
	}
	data, _ := config.DataDir()
	fresh := filepath.Join(data, "profiles", "codex", "new", "home")
	prepare("new")
	if !usesSharedStore(fresh) {
		t.Fatal("a new account must start joined")
	}
	// Codex may swap the index link for a file of its own.
	index := filepath.Join(fresh, "session_index.jsonl")
	if err := os.Remove(index); err != nil {
		t.Fatal(err)
	}
	writeFile(t, index, `{"id":"`+same+`","thread_name":"Renomeada","updated_at":"2026-02-02T00:00:00Z"}`+"\n", time.Now())
	prepare("new")
	entries, err := readSessionIndexMap(filepath.Join(homes["host"], "session_index.jsonl"))
	if err != nil || entries[same].ThreadName != "Renomeada" || entries[onlyA].ThreadName != "Minha conversa" {
		t.Fatalf("index: %+v %v", entries, err)
	}
	if id, err := FindActiveSessionID(fresh, time.Unix(0, 0), ""); id != "" || err != nil {
		t.Fatalf("guessed %q from other accounts' files", id)
	}
}

// TestHoldLock is the helper process that holds a conversation open.
func TestHoldLock(t *testing.T) {
	path := os.Getenv("NEXUS_TEST_HOLD_LOCK")
	if path == "" {
		t.Skip("helper process")
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil || flockExclusive(f, false) != nil {
		os.Exit(1)
	}
	_, _ = os.Stdout.WriteString("held\n")
	_, _ = os.Stdin.Read(make([]byte, 1))
}

func TestSharedStoreAttributesQuotaToTheAccountHoldingTheConversation(t *testing.T) {
	homes := unifyFixture(t)
	if _, err := ApplyUnify(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHoldLock$")
	// Codex hides its environment: only the lease Nexus holds names the account.
	lease, ok, err := TryAcquireTUILease(homes["b"])
	if err != nil || !ok {
		t.Fatal(err)
	}
	defer func() { _ = lease.Release() }()
	cmd.Env = append(os.Environ(), "CODEX_HOME=/unrelated",
		"NEXUS_TEST_HOLD_LOCK="+filepath.Join(homes["host"], "thread-writer-locks", onlyA+".lock"))
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop := func() { _ = in.Close(); _ = cmd.Wait() }
	defer stop()
	if _, err := out.Read(make([]byte, 5)); err != nil {
		t.Fatal(err)
	}
	usage := func(name string) bool {
		_, ok := New().getUsageFromRollouts(context.Background(), model.Profile{Provider: "codex", Name: name})
		return ok
	}
	event := func(at time.Time) string {
		return `{"timestamp":"` + at.UTC().Format(time.RFC3339Nano) + `","type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":40,"window_minutes":300,"resets_at":4102444800}}}}` + "\n"
	}
	path := rolloutFile(homes["host"], onlyA)
	writeFile(t, path, event(time.Now().Add(-time.Minute)), time.Now())
	if usage("a") || usage("b") {
		t.Fatal("a reading from before the account was seen holding the conversation proves nothing")
	}
	writeFile(t, path, event(time.Now().Add(time.Second)), time.Now())
	if !usage("b") {
		t.Fatal("the holder's own reading was ignored")
	}
	if usage("a") {
		t.Fatal("the reading was given to the account that created the conversation")
	}
	if profile, open := SessionHolder(onlyA); !open || profile != "b" {
		t.Fatalf("holder = %q %v", profile, open)
	}
	stop()
	if usage("b") {
		t.Fatal("a closed conversation no longer says whose quota it was")
	}
}

// writeGoals creates a goals database like Codex's. Each goal is id, objective
// and update time; deferred ones must not continue by themselves.
func writeGoals(t *testing.T, home string, deferred string, goals ...[3]any) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(home, "goals_1.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`PRAGMA journal_mode = wal`)
	exec(`CREATE TABLE thread_goals (thread_id TEXT PRIMARY KEY NOT NULL, objective TEXT NOT NULL, updated_at_ms INTEGER NOT NULL)`)
	exec(`CREATE TABLE thread_goal_continuation_deferrals (thread_id TEXT PRIMARY KEY NOT NULL REFERENCES thread_goals(thread_id) ON DELETE CASCADE)`)
	for _, goal := range goals {
		exec(`INSERT INTO thread_goals VALUES (?, ?, ?)`, goal[:]...)
	}
	if deferred != "" {
		exec(`INSERT INTO thread_goal_continuation_deferrals VALUES (?)`, deferred)
	}
}

func readGoals(t *testing.T, path string) (goals map[string]string, deferred int) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query(`SELECT thread_id, objective FROM thread_goals`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	goals = map[string]string{}
	for rows.Next() {
		var id, objective string
		if err := rows.Scan(&id, &objective); err != nil {
			t.Fatal(err)
		}
		goals[id] = objective
	}
	if err := db.QueryRow(`SELECT count(*) FROM thread_goal_continuation_deferrals`).Scan(&deferred); err != nil {
		t.Fatal(err)
	}
	return goals, deferred
}

func TestUnifyBringsTheLatestGoals(t *testing.T) {
	homes := unifyFixture(t)
	store := filepath.Join(homes["host"], "goals_1.sqlite")
	writeGoals(t, homes["host"], "", [3]any{same, "store, newer", 300}, [3]any{longerB, "store, older", 100})
	writeGoals(t, homes["a"], onlyA, [3]any{onlyA, "only in a", 100}, [3]any{same, "a, older", 200}, [3]any{longerB, "a, newer", 200})
	// b already shares the common database, as accounts linked by hand do.
	if err := os.Symlink(store, filepath.Join(homes["b"], "goals_1.sqlite")); err != nil {
		t.Fatal(err)
	}
	plan, err := PlanUnify()
	if err != nil || plan.Accounts[0].Goals != 2 || plan.Accounts[1].Goals != 0 {
		t.Fatalf("plan: %+v %v", plan.Accounts, err)
	}
	if goals, _ := readGoals(t, store); len(goals) != 2 {
		t.Fatalf("the preview changed the goals: %v", goals)
	}
	report, err := ApplyUnify()
	if err != nil || report.Accounts[0].Goals != 2 {
		t.Fatalf("report: %+v %v", report, err)
	}
	goals, deferred := readGoals(t, store)
	if len(goals) != 3 || goals[onlyA] != "only in a" || goals[same] != "store, newer" || goals[longerB] != "a, newer" || deferred != 1 {
		t.Fatalf("goals: %v deferred %d", goals, deferred)
	}
	saved := false
	for _, backup := range report.Backups {
		if filepath.Base(backup) == "goals_1.sqlite" {
			previous, _ := readGoals(t, backup)
			saved = len(previous) == 2 && previous[longerB] == "store, older"
		}
	}
	if !saved {
		t.Fatalf("the replaced goal was lost: %v", report.Backups)
	}
	if own, _ := readGoals(t, filepath.Join(homes["a"], "goals_1.sqlite")); len(own) != 3 || own[longerB] != "a, newer" {
		t.Fatalf("the account's own database changed: %v", own)
	}

	// Relinking an account must not bring back a goal removed since then.
	db, err := sql.Open("sqlite", store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM thread_goals WHERE thread_id = ?`, onlyA); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err := os.Remove(filepath.Join(homes["a"], "session_index.jsonl")); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyUnify(); err != nil {
		t.Fatal(err)
	}
	if goals, _ := readGoals(t, store); goals[onlyA] != "" {
		t.Fatal("a removed goal came back")
	}
}

func TestUnifyCreatesTheGoalsDatabaseWhenTheStoreHasNone(t *testing.T) {
	homes := unifyFixture(t)
	writeGoals(t, homes["a"], "", [3]any{onlyA, "from a", 100})
	writeGoals(t, homes["b"], "", [3]any{longerB, "from b", 100})
	if _, err := ApplyUnify(); err != nil {
		t.Fatal(err)
	}
	goals, _ := readGoals(t, filepath.Join(homes["host"], "goals_1.sqlite"))
	if goals[onlyA] != "from a" || goals[longerB] != "from b" {
		t.Fatalf("goals: %v", goals)
	}
}
