package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

const promotionRaceGoal = "Peça a alguém para analisar os testes e a outro para revisar a análise."

// promotionCall is the goroutine-safe form of promoteRequest: it never calls
// t.Fatal off the test goroutine.
func promotionCall(client *http.Client, csrf, method, url string, body any) (int, map[string]any, error) {
	raw := []byte(`{}`)
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		raw = encoded
	}
	request, err := http.NewRequest(method, url, bytes.NewReader(raw))
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	var payload map[string]any
	_ = json.NewDecoder(response.Body).Decode(&payload)
	return response.StatusCode, payload, nil
}

// promotionFixture starts one thread and returns its promote URL. The
// environment is fully isolated before any handler runs:
//   - NEXUS_DATA_DIR/AI_CLI_DATA_DIR point at a temp dir, so profile.List()
//     (which reads <DataDir>/profiles) returns zero profiles: DelegateSingleTurn
//     has no eligible registered resource and fails before any provider launch;
//   - NEXUS_CONFIG_DIR, NEXUS_REAL_HOME and the XDG/HOME dirs point at temp
//     dirs, so config.LoadConfig and profile discovery never read the host's
//     real config or credentials;
//   - PATH points at an empty temp dir and NEXUS_MAESTRO_BIN points at an
//     absolute path inside a temp dir that does not exist. findMaestroBins
//     returns nil for an explicit path that stats as absent and never falls
//     back to the PATH/common-path discovery, so no Maestro (or its
//     orquestrador-maestro shim) can be resolved or executed — not even from
//     /usr/local/bin.
//
// No provider binary is spawned and no external call is made by this fixture.
func promotionFixture(t *testing.T) (client *http.Client, srv *Server, csrf, promoteURL string) {
	t.Helper()
	promotionIsolation(t)
	client, srv, csrf, project := workspaceChatTestEnv(t)
	assertNoProviderCanLaunch(t)
	base := srv.URL()
	session := createChatSession(t, client, base, csrf, project.ID)
	return client, srv, csrf, base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/promote"
}

// promotionIsolation pins every path that could resolve an executable before
// the server is built. It returns the isolated home so a test can assert on it.
func promotionIsolation(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	emptyPath := t.TempDir()
	absentMaestro := filepath.Join(t.TempDir(), "absent", "maestro")
	t.Setenv("HOME", home)
	t.Setenv("NEXUS_REAL_HOME", home)
	t.Setenv("NEXUS_CONFIG_DIR", filepath.Join(home, "config"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg-config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "xdg-data"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "xdg-state"))
	t.Setenv("PATH", emptyPath)
	// An absolute, non-existent path is the only value that proves the
	// resolver refuses: an empty value means "unset" and re-enables the
	// PATH + /usr/local/bin + ~/.local/bin fallback chain.
	t.Setenv("NEXUS_MAESTRO_BIN", absentMaestro)
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_COMPOSER", "true")
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	return home
}

// assertNoProviderCanLaunch is the fixture's own safety proof: the team chain
// must have literally nothing to execute with. DelegateSingleTurn resolves a
// resource from profile.List() before it touches a launcher or a provider
// binary, so an empty profile inventory plus an empty PATH makes a real
// provider turn impossible — the chain fails honestly with "no eligible
// registered resource" instead of spawning a CLI.
func assertNoProviderCanLaunch(t *testing.T) {
	t.Helper()
	profiles, err := profile.List()
	if err != nil {
		t.Fatalf("list profiles: %v", err)
	}
	if len(profiles) != 0 {
		t.Fatalf("test env registered %d provider profile(s); refusing to run a test that could launch a real provider: %+v", len(profiles), profiles)
	}
	pathEntries := filepath.SplitList(os.Getenv("PATH"))
	for _, entry := range pathEntries {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		entries, err := os.ReadDir(entry)
		if err != nil {
			continue
		}
		if len(entries) > 0 {
			t.Fatalf("test PATH entry %q is not empty; no external binary may be resolvable", entry)
		}
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("NEXUS_REAL_HOME"), "profiles")); err == nil {
		t.Fatal("test home grew a profiles directory; the fixture must stay credential-free")
	}
	// The Maestro override must be an existing-path check that fails, not an
	// unset variable that re-opens the /usr/local/bin fallback.
	override := strings.TrimSpace(os.Getenv("NEXUS_MAESTRO_BIN"))
	if override == "" || !filepath.IsAbs(override) {
		t.Fatalf("NEXUS_MAESTRO_BIN = %q, want an absolute path so the resolver cannot fall back to PATH or /usr/local/bin", override)
	}
	if _, err := os.Stat(override); err == nil {
		t.Fatalf("NEXUS_MAESTRO_BIN points at an existing path %q; the fixture must not resolve an executable", override)
	}
	if resolved, err := exec.LookPath("maestro"); err == nil {
		t.Fatalf("maestro resolves to %q; the fixture must not expose an executable", resolved)
	}
	if resolved, err := exec.LookPath("orquestrador-maestro"); err == nil {
		t.Fatalf("orquestrador-maestro resolves to %q; the fixture must not expose an executable", resolved)
	}
}

func proposePromotion(t *testing.T, client *http.Client, csrf, promoteURL, key string) (id, goal string) {
	t.Helper()
	status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL, map[string]string{
		"goal":            promotionRaceGoal,
		"idempotency_key": key,
	})
	if status != http.StatusCreated {
		t.Fatalf("propose status=%d payload=%v, want 201", status, payload)
	}
	promotion, _ := payload["promotion"].(map[string]any)
	id, _ = promotion["id"].(string)
	goal, _ = promotion["goal"].(string)
	if id == "" {
		t.Fatal("promotion id missing")
	}
	return id, goal
}

func awaitPromotionTerminal(t *testing.T, client *http.Client, csrf, promoteURL, id string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		_, detail := promoteRequest(t, client, csrf, http.MethodGet, promoteURL+"/"+id, nil)
		if status, _ := detail["status"].(string); status != "" && status != "RUNNING" && status != "PREPARED" {
			return detail
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("promotion %s never reached a terminal state", id)
	return nil
}

// turnsURLFromPromote rewrites a promote URL into the thread turns URL.
func turnsURLFromPromote(promoteURL, sessionID string) string {
	return promoteURL[:len(promoteURL)-len("sessions/"+sessionID+"/promote")] + "sessions/" + sessionID + "/turns"
}

// synthesisTurnsFor counts the team_synthesis turns recorded for one
// promotion. It waits for the first turn (the chain writes the terminal status
// just before appending it) and then only reports a count that stopped
// growing, because a duplicate chain would append its own turn slightly later.
// Callers must be tests where the chain is expected to append at least one
// turn; a chain stopped by a cancel appends none and would wait for the full
// deadline here.
func synthesisTurnsFor(t *testing.T, client *http.Client, promoteURL, sessionID, promotionID string) int {
	t.Helper()
	turnsURL := turnsURLFromPromote(promoteURL, sessionID)
	count := func() int {
		seen := 0
		for _, turn := range fetchTurns(t, client, turnsURL) {
			if turn.Kind != "team_synthesis" {
				continue
			}
			var payload struct {
				PromotionID string `json:"promotion_id"`
			}
			_ = json.Unmarshal([]byte(turn.PayloadJSON), &payload)
			if payload.PromotionID == promotionID {
				seen++
			}
		}
		return seen
	}
	// Phase 1: wait for the first synthesis turn. A chain writes the terminal
	// status just before appending it, so a caller that already saw a terminal
	// status may still have to wait a moment.
	deadline := time.Now().Add(10 * time.Second)
	stable := 0
	for stable == 0 && time.Now().Before(deadline) {
		stable = count()
		if stable == 0 {
			time.Sleep(50 * time.Millisecond)
		}
	}
	// Phase 2: a duplicate chain would append its own turn slightly later, so
	// only a count that stopped growing is reported.
	for time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
		current := count()
		if current == stable {
			return stable
		}
		stable = current
	}
	return stable
}

// An approval is the human consent boundary and must start the team chain
// exactly once. Concurrent approvals (double click, retried request, two
// tabs) must elect a single winner: the winner moves PREPARED -> RUNNING and
// starts one background chain, every loser observes the durable record and
// answers idempotently without resetting the frozen steps or spawning a
// second chain. Regression for the read-modify-write race in the approve
// endpoint, which duplicated execution and provider cost.
func TestWorkspaceChatPromotionConcurrentApproveStartsOnce(t *testing.T) {
	client, _, csrf, promoteURL := promotionFixture(t)
	id, goal := proposePromotion(t, client, csrf, promoteURL, "concurrent-approve-1")

	const approvers = 8
	start := make(chan struct{})
	type outcome struct {
		status  int
		payload map[string]any
		err     error
	}
	results := make([]outcome, approvers)
	var wg sync.WaitGroup
	for i := range approvers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			status, payload, err := promotionCall(client, csrf, http.MethodPost, promoteURL+"/"+id+"/approve", map[string]string{"goal": goal})
			results[idx] = outcome{status: status, payload: payload, err: err}
		}(i)
	}
	close(start)
	wg.Wait()

	for i, res := range results {
		if res.err != nil {
			t.Fatalf("approver %d transport error: %v", i, res.err)
		}
		switch res.status {
		case http.StatusOK:
			if got, _ := res.payload["id"].(string); got != id {
				t.Fatalf("approver %d returned a different promotion: %v", i, res.payload)
			}
			switch res.payload["status"] {
			case "RUNNING", "COMPLETED", "PARTIAL", "FAILED", "CANCELED":
			default:
				t.Fatalf("approver %d returned status %v, want RUNNING or an honest terminal state", i, res.payload["status"])
			}
		case http.StatusConflict:
			// A safe conflict is an acceptable loser outcome as long as it
			// never claims the approval started the team.
			if got, _ := res.payload["status"].(string); got == "RUNNING" {
				t.Fatalf("approver %d returned 409 while claiming RUNNING: %v", i, res.payload)
			}
		default:
			t.Fatalf("approver %d status=%d payload=%v, want 200 (idempotent) or 409 (safe conflict)", i, res.status, res.payload)
		}
	}

	final := awaitPromotionTerminal(t, client, csrf, promoteURL, id)
	switch final["status"] {
	case "FAILED", "PARTIAL", "COMPLETED", "CANCELED":
	default:
		t.Fatalf("chain must reach a terminal status, got %v", final["status"])
	}
	steps, _ := final["steps"].([]any)
	if len(steps) == 0 {
		t.Fatal("steps missing from final record")
	}
	// A racing loser that rewrote the record as RUNNING with freshly reset
	// PENDING steps would leave those steps PENDING forever after the winner
	// finished.
	for i, raw := range steps {
		step, _ := raw.(map[string]any)
		switch step["status"] {
		case "DONE", "FAILED", "SKIPPED":
		default:
			t.Fatalf("step %d left in status %v after the chain finished; a loser must not reset the steps", i, step["status"])
		}
	}

	// Exactly one chain may run for one promotion, so exactly one synthesis
	// turn may reference it.
	sessionID, _ := final["session_id"].(string)
	if syntheses := synthesisTurnsFor(t, client, promoteURL, sessionID, id); syntheses != 1 {
		t.Fatalf("team_synthesis turns for promotion %s = %d, want exactly 1 (a duplicate chain duplicates execution and provider cost)", id, syntheses)
	}
}

// Cancellation is a durable first-writer-wins boundary. A cancel that already
// returned CANCELED must never be overwritten back to RUNNING by a racing
// approval, and a cancel never downgrades an outcome the chain already
// reached. The chain in this fixture fails fast (no provider is registered),
// so the cancel legitimately arrives before or after the chain finishes; both
// interleavings are asserted explicitly instead of demanding one of them.
func TestWorkspaceChatPromotionCancelBeatsConcurrentApprove(t *testing.T) {
	client, _, csrf, promoteURL := promotionFixture(t)

	const rounds = 12
	for round := range rounds {
		id, goal := proposePromotion(t, client, csrf, promoteURL, fmt.Sprintf("cancel-approve-race-%d", round))

		start := make(chan struct{})
		var wg sync.WaitGroup
		var approveStatus, cancelStatus int
		var approvePayload, cancelPayload map[string]any
		var approveErr, cancelErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			approveStatus, approvePayload, approveErr = promotionCall(client, csrf, http.MethodPost, promoteURL+"/"+id+"/approve", map[string]string{"goal": goal})
		}()
		go func() {
			defer wg.Done()
			<-start
			cancelStatus, cancelPayload, cancelErr = promotionCall(client, csrf, http.MethodPost, promoteURL+"/"+id+"/cancel", nil)
		}()
		close(start)
		wg.Wait()

		if approveErr != nil || cancelErr != nil {
			t.Fatalf("round %d transport error: approve=%v cancel=%v", round, approveErr, cancelErr)
		}
		if cancelStatus != http.StatusOK {
			t.Fatalf("round %d cancel status=%d payload=%v, want 200", round, cancelStatus, cancelPayload)
		}
		cancelState, _ := cancelPayload["status"].(string)
		if !chatPromotionTerminal(cancelState) {
			t.Fatalf("round %d cancel answered with non-terminal status %v", round, cancelPayload["status"])
		}
		if approveStatus != http.StatusOK && approveStatus != http.StatusConflict {
			t.Fatalf("round %d approve status=%d payload=%v, want 200 or 409", round, approveStatus, approvePayload)
		}

		final := awaitPromotionTerminal(t, client, csrf, promoteURL, id)
		finalState, _ := final["status"].(string)
		// A cancel that won must stay the durable outcome: a racing approval
		// can never revive the record to RUNNING or claim a completed team.
		if finalState != cancelState {
			t.Fatalf("round %d final status=%v, want %q (the state the cancel confirmed): %v", round, final["status"], cancelState, final)
		}
		reapprove, reapprovePayload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+id+"/approve", map[string]string{"goal": goal})
		if cancelState == "CANCELED" {
			if reapprove != http.StatusConflict {
				t.Fatalf("round %d re-approve of a canceled promotion status=%d payload=%v, want 409", round, reapprove, reapprovePayload)
			}
			if got, _ := reapprovePayload["status"].(string); got == "RUNNING" {
				t.Fatalf("round %d canceled promotion restarted as RUNNING: %v", round, reapprovePayload)
			}
		} else {
			// The chain finished before the cancel landed: re-approval is
			// idempotent and must not reset or duplicate the finished team.
			if reapprove != http.StatusOK {
				t.Fatalf("round %d re-approve of a %s promotion status=%d payload=%v, want 200", round, cancelState, reapprove, reapprovePayload)
			}
			if got, _ := reapprovePayload["status"].(string); got != cancelState {
				t.Fatalf("round %d re-approve changed the durable outcome from %q to %v", round, cancelState, reapprovePayload["status"])
			}
		}
	}
}

// Canceling a promotion that already reached a terminal state is idempotent
// and must not rewrite the outcome: a completed team is not retroactively
// canceled.
func TestWorkspaceChatPromotionCancelDoesNotDowngradeTerminalState(t *testing.T) {
	client, _, csrf, promoteURL := promotionFixture(t)
	id, goal := proposePromotion(t, client, csrf, promoteURL, "cancel-terminal-1")

	if status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+id+"/approve", map[string]string{"goal": goal}); status != http.StatusOK {
		t.Fatalf("approve status=%d payload=%v, want 200", status, payload)
	}
	final := awaitPromotionTerminal(t, client, csrf, promoteURL, id)
	terminal, _ := final["status"].(string)
	if terminal == "" || terminal == "RUNNING" || terminal == "PREPARED" {
		t.Fatalf("chain did not reach a terminal state: %v", final["status"])
	}

	status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+id+"/cancel", nil)
	if status != http.StatusOK {
		t.Fatalf("cancel of terminal promotion status=%d payload=%v, want 200", status, payload)
	}
	if got, _ := payload["status"].(string); got != terminal {
		t.Fatalf("cancel downgraded terminal state %q to %q", terminal, got)
	}
}

// A storage failure during the approval transition must fail closed: 500, the
// durable record untouched, and no background chain started.
func TestWorkspaceChatPromotionApproveStorageFailureDoesNotStart(t *testing.T) {
	client, srv, csrf, promoteURL := promotionFixture(t)
	id, goal := proposePromotion(t, client, csrf, promoteURL, "approve-storage-failure-1")

	handler, ok := srv.chatRuns.(*NexusHandler)
	if !ok || handler == nil {
		t.Fatal("server has no nexus handler")
	}
	st, err := handler.nexus.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	key := workspaceChatPromotionKeyPrefix + id
	before, err := st.GetSetting(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(fmt.Sprintf(`CREATE TRIGGER block_promotion_write BEFORE UPDATE ON nexus_settings
		WHEN NEW.key = '%s' BEGIN SELECT RAISE(ABORT, 'synthetic promotion write failure'); END`, key)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = st.DB().Exec(`DROP TRIGGER IF EXISTS block_promotion_write`) })

	status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+id+"/approve", map[string]string{"goal": goal})
	if status != http.StatusInternalServerError {
		t.Fatalf("approve under a failing store status=%d payload=%v, want 500", status, payload)
	}
	after, err := st.GetSetting(key)
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("failed approval mutated the durable record:\n before=%s\n after=%s", before, after)
	}
	if _, attached := handler.workspaceChatCancels.Load("promotion:" + id); attached {
		t.Fatal("failed approval registered a cancellation handle; no chain may start")
	}
	var stored WorkspaceChatPromotion
	if err := json.Unmarshal([]byte(before), &stored); err != nil {
		t.Fatal(err)
	}
	for _, turn := range fetchTurns(t, client, turnsURLFromPromote(promoteURL, stored.SessionID)) {
		if turn.Kind == "team_synthesis" {
			t.Fatalf("failed approval appended a team_synthesis turn: %s", turn.Content)
		}
	}
}

func openPromotionRaceStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func seedPreparedPromotion(t *testing.T, st *store.Store) *WorkspaceChatPromotion {
	t.Helper()
	now := time.Now().UTC()
	record := &WorkspaceChatPromotion{
		ID:        "wprom_race_unit",
		SessionID: "wchat_race_unit",
		ProjectID: "prj_race_unit",
		Goal:      promotionRaceGoal,
		Steps: []WorkspaceChatPromotionStep{
			{ID: "step-a", Title: "A", Goal: "a", Status: "PENDING"},
			{ID: "step-b", Title: "B", Goal: "b", Status: "PENDING", Dependencies: []string{"step-a"}},
		},
		Status:    "PREPARED",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := writeChatPromotion(st, record); err != nil {
		t.Fatal(err)
	}
	return record
}

// The transition primitive is the deterministic core of the fix: N
// concurrent writers of one record elect exactly one transition, the durable
// status is the winner's, and a canceled record is never reactivated by a
// late approval.
func TestChatPromotionTransitionAppliesExactlyOnce(t *testing.T) {
	st := openPromotionRaceStore(t)
	record := seedPreparedPromotion(t, st)

	const writers = 16
	var mu sync.Mutex
	wins := 0
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, applied, err := transitionChatPromotion(st, record.ID, func(current *WorkspaceChatPromotion) (bool, error) {
				if current.Status != "PREPARED" {
					return false, nil
				}
				current.Status = "RUNNING"
				current.Error = ""
				for i := range current.Steps {
					current.Steps[i].Status = "PENDING"
					current.Steps[i].Output = ""
					current.Steps[i].Error = ""
				}
				return true, nil
			})
			if err != nil {
				t.Errorf("transition: %v", err)
				return
			}
			if applied {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()

	if wins != 1 {
		t.Fatalf("approval transitions applied = %d, want exactly 1 (losers must be no-ops)", wins)
	}
	current, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current == nil || current.Status != "RUNNING" {
		t.Fatalf("durable record = %+v, want RUNNING", current)
	}

	if _, applied, err := transitionChatPromotion(st, record.ID, func(rec *WorkspaceChatPromotion) (bool, error) {
		if rec.Status == "CANCELED" || rec.Status == "COMPLETED" {
			return false, nil
		}
		rec.Status = "CANCELED"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("cancel transition applied=%v err=%v, want true", applied, err)
	}
	if _, applied, err := transitionChatPromotion(st, record.ID, func(rec *WorkspaceChatPromotion) (bool, error) {
		if rec.Status != "PREPARED" {
			return false, nil
		}
		rec.Status = "RUNNING"
		return true, nil
	}); err != nil {
		t.Fatal(err)
	} else if applied {
		t.Fatal("a canceled record was reactivated to RUNNING by a late approval")
	}
	final, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "CANCELED" {
		t.Fatalf("final status = %q, want CANCELED", final.Status)
	}
}

// A transition on an unknown record reports "not applied" instead of
// inventing state or writing a fresh row.
func TestChatPromotionTransitionMissingRecordIsNoOp(t *testing.T) {
	st := openPromotionRaceStore(t)

	_, applied, err := transitionChatPromotion(st, "wprom_absent", func(rec *WorkspaceChatPromotion) (bool, error) {
		rec.Status = "RUNNING"
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if applied {
		t.Fatal("transition applied to a missing record")
	}
	if _, err := st.GetSetting(workspaceChatPromotionKeyPrefix + "wprom_absent"); err == nil {
		t.Fatal("transition created a row for a missing record")
	}
	record, err := readChatPromotion(st, "wprom_absent")
	if err != nil {
		t.Fatal(err)
	}
	if record != nil {
		t.Fatalf("missing record read back as %+v", record)
	}
}

// The background chain may only annotate step-level facts. Once a promotion is
// canceled (or otherwise terminal), a worker write must never rewrite the
// status: a cancel that landed mid-step must not be replaced by COMPLETED, and
// an interrupted step must not be reported DONE.
func TestChatTeamPersistNeverRevivesCanceledPromotion(t *testing.T) {
	st := openPromotionRaceStore(t)
	record := seedPreparedPromotion(t, st)

	// The human approval wins the transition and freezes the plan.
	if _, applied, err := transitionChatPromotion(st, record.ID, func(cur *WorkspaceChatPromotion) (bool, error) {
		if cur.Status != "PREPARED" {
			return false, nil
		}
		cur.Status = "RUNNING"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("approval transition applied=%v err=%v, want true", applied, err)
	}
	// A cancel lands while the first step is in flight.
	if _, applied, err := transitionChatPromotion(st, record.ID, func(cur *WorkspaceChatPromotion) (bool, error) {
		if chatPromotionTerminal(cur.Status) {
			return false, nil
		}
		cur.Status = "CANCELED"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("cancel transition applied=%v err=%v, want true", applied, err)
	}

	// The worker finishes its in-flight turn and tries to record a success and
	// a final COMPLETED synthesis. Both must be refused: the cancel is the
	// durable outcome.
	if _, applied, err := chatTeamPersist(st, record.ID, func(cur *WorkspaceChatPromotion) bool {
		cur.Status = "COMPLETED"
		if len(cur.Steps) > 0 {
			cur.Steps[0].Status = "DONE"
			cur.Steps[0].Output = "late success after cancel"
		}
		return true
	}); err != nil {
		t.Fatal(err)
	} else if applied {
		t.Fatal("worker rewrote a terminal promotion status after a cancel")
	}

	final, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "CANCELED" {
		t.Fatalf("status = %q, want CANCELED (worker must never revive a canceled chain)", final.Status)
	}
	if len(final.Steps) > 0 && final.Steps[0].Status == "DONE" {
		t.Fatalf("interrupted step reported DONE after cancel: %+v", final.Steps[0])
	}
}

// An interrupted step may still be annotated (FAILED + reason) on a canceled
// record: the worker keeps the honest per-step outcome without touching the
// durable status.
func TestChatTeamPersistAnnotatesInterruptedStepOnCanceledRecord(t *testing.T) {
	st := openPromotionRaceStore(t)
	record := seedPreparedPromotion(t, st)

	if _, applied, err := transitionChatPromotion(st, record.ID, func(cur *WorkspaceChatPromotion) (bool, error) {
		cur.Status = "CANCELED"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("cancel transition applied=%v err=%v", applied, err)
	}
	if _, applied, err := chatTeamPersist(st, record.ID, func(cur *WorkspaceChatPromotion) bool {
		for i := range cur.Steps {
			if cur.Steps[i].Status == "PENDING" {
				cur.Steps[i].Status = "FAILED"
				cur.Steps[i].Error = "cancelada durante o passo"
				return true
			}
		}
		return false
	}); err != nil {
		t.Fatal(err)
	} else if !applied {
		t.Fatal("worker could not annotate the interrupted step on a canceled record")
	}

	final, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "CANCELED" {
		t.Fatalf("status = %q, want CANCELED", final.Status)
	}
	if final.Steps[0].Status != "FAILED" || final.Steps[0].Error == "" {
		t.Fatalf("interrupted step = %+v, want FAILED with a reason", final.Steps[0])
	}
}

// Two independent store handles on the same database stand in for two Nexus
// processes: the transition is decided by the database, so a cancel in one
// process and an approval in the other can never both win, and the loser
// observes the winner's durable state instead of overwriting it.
func TestChatPromotionTransitionIsCrossProcessSafe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nexus.db")
	first, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.Close() })
	second, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = second.Close() })

	const rounds = 40
	approvalFirst := 0
	for round := range rounds {
		id := fmt.Sprintf("wprom_xproc_%d", round)
		now := time.Now().UTC()
		if err := writeChatPromotion(first, &WorkspaceChatPromotion{
			ID: id, SessionID: "s", ProjectID: "p", Goal: promotionRaceGoal,
			Steps:     []WorkspaceChatPromotionStep{{ID: "step-a", Title: "A", Goal: "a", Status: "PENDING"}},
			Status:    "PREPARED",
			CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}

		start := make(chan struct{})
		var wg sync.WaitGroup
		var approveApplied, cancelApplied bool
		var approveErr, cancelErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, approveApplied, approveErr = transitionChatPromotion(first, id, func(cur *WorkspaceChatPromotion) (bool, error) {
				if cur.Status != "PREPARED" {
					return false, nil
				}
				cur.Status = "RUNNING"
				return true, nil
			})
		}()
		go func() {
			defer wg.Done()
			<-start
			_, cancelApplied, cancelErr = cancelChatPromotion(second, id)
		}()
		close(start)
		wg.Wait()
		if approveErr != nil || cancelErr != nil {
			t.Fatalf("round %d: approve err=%v cancel err=%v", round, approveErr, cancelErr)
		}
		// The cancel applies to any non-terminal record, so it always wins the
		// round: a racing approval may or may not have applied first, but it
		// can never be the last writer.
		if !cancelApplied {
			t.Fatalf("round %d: cancel did not apply", round)
		}
		final, err := readChatPromotion(second, id)
		if err != nil {
			t.Fatal(err)
		}
		if final.Status != "CANCELED" {
			t.Fatalf("round %d: status = %q, want CANCELED", round, final.Status)
		}
		if final.Steps[0].Status != "PENDING" {
			t.Fatalf("round %d: cancel rewrote the step state: %+v", round, final.Steps[0])
		}
		if approveApplied {
			approvalFirst++
		}
		// A late approval from the other handle must never revive the record.
		if _, late, err := transitionChatPromotion(first, id, func(cur *WorkspaceChatPromotion) (bool, error) {
			if cur.Status != "PREPARED" {
				return false, nil
			}
			cur.Status = "RUNNING"
			return true, nil
		}); err != nil {
			t.Fatal(err)
		} else if late {
			t.Fatalf("round %d: a canceled record was reactivated by a late approval", round)
		}
		if after, err := readChatPromotion(first, id); err != nil {
			t.Fatal(err)
		} else if after.Status != "CANCELED" {
			t.Fatalf("round %d: late approval left status %q, want CANCELED", round, after.Status)
		}
	}
	// Every round ended CANCELED; approvalFirst only measures how often the
	// approval won its own CAS before the cancel decided the durable state.
	if approvalFirst > rounds {
		t.Fatalf("approval applied in %d rounds, want at most %d", approvalFirst, rounds)
	}
}

// A retried propose with the same idempotency key must never create or
// overwrite a second row. The first writer creates the proposal; every
// concurrent retry replays the durable record. Without an insert-if-absent
// primitive a late propose could rewrite a record an approval already owns.
func TestWorkspaceChatPromotionConcurrentProposeCreatesOneRecord(t *testing.T) {
	client, _, csrf, promoteURL := promotionFixture(t)

	const proposers = 8
	start := make(chan struct{})
	type outcome struct {
		status  int
		payload map[string]any
		err     error
	}
	results := make([]outcome, proposers)
	var wg sync.WaitGroup
	for i := range proposers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			status, payload, err := promotionCall(client, csrf, http.MethodPost, promoteURL, map[string]string{
				"goal":            promotionRaceGoal,
				"idempotency_key": "concurrent-propose-1",
			})
			results[idx] = outcome{status: status, payload: payload, err: err}
		}(i)
	}
	close(start)
	wg.Wait()

	ids := map[string]bool{}
	created := 0
	for i, res := range results {
		if res.err != nil {
			t.Fatalf("proposer %d transport error: %v", i, res.err)
		}
		switch res.status {
		case http.StatusCreated:
			created++
		case http.StatusOK:
			if res.payload["replayed"] != true {
				t.Fatalf("proposer %d got 200 without replay marker: %v", i, res.payload)
			}
		default:
			t.Fatalf("proposer %d status=%d payload=%v, want 201 or 200 replay", i, res.status, res.payload)
		}
		promotion, _ := res.payload["promotion"].(map[string]any)
		id, _ := promotion["id"].(string)
		if id == "" {
			t.Fatalf("proposer %d returned no promotion: %v", i, res.payload)
		}
		if got, _ := promotion["status"].(string); got != "PREPARED" {
			t.Fatalf("proposer %d status = %v, want PREPARED", i, promotion["status"])
		}
		ids[id] = true
	}
	if created != 1 {
		t.Fatalf("proposals created = %d, want exactly 1 for one idempotency key", created)
	}
	if len(ids) != 1 {
		t.Fatalf("concurrent propose returned %d distinct records, want 1", len(ids))
	}
}

// The insert-if-absent primitive that backs the propose race is decided by the
// database: two handles on the same file cannot both create the key, and the
// loser observes the winner's value instead of overwriting it.
func TestInsertSettingIfAbsentElectsOneCreator(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nexus.db")
	first, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.Close() })
	second, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = second.Close() })

	const key = "workspace_chat_promotion:insert_race"
	var wg sync.WaitGroup
	start := make(chan struct{})
	var mu sync.Mutex
	inserts := 0
	wg.Add(2)
	for i, st := range []*store.Store{first, second} {
		go func(idx int, st *store.Store) {
			defer wg.Done()
			<-start
			inserted, err := st.InsertSettingIfAbsent(key, fmt.Sprintf("writer-%d", idx))
			if err != nil {
				t.Errorf("insert from writer %d: %v", idx, err)
				return
			}
			if inserted {
				mu.Lock()
				inserts++
				mu.Unlock()
			}
		}(i, st)
	}
	close(start)
	wg.Wait()
	if inserts != 1 {
		t.Fatalf("inserts = %d, want exactly 1", inserts)
	}
	value, err := first.GetSetting(key)
	if err != nil {
		t.Fatal(err)
	}
	if value != "writer-0" && value != "writer-1" {
		t.Fatalf("stored value = %q, want the single winner's value", value)
	}
}

// A cancel and the background chain's final synthesis race for the same
// RUNNING record. Exactly one may win: either the human cancel decides the
// outcome or the chain finalizes before the cancel, but a completed chain is
// never retroactively canceled and a canceled chain never claims completion.
func TestChatPromotionCancelAndFinalizeElectOneWinner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nexus.db")
	first, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.Close() })
	second, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = second.Close() })

	const rounds = 40
	for round := range rounds {
		id := fmt.Sprintf("wprom_finalize_race_%d", round)
		now := time.Now().UTC()
		if err := writeChatPromotion(first, &WorkspaceChatPromotion{
			ID: id, SessionID: "s", ProjectID: "p", Goal: promotionRaceGoal,
			Steps:     []WorkspaceChatPromotionStep{{ID: "step-a", Title: "A", Goal: "a", Status: "DONE"}},
			Status:    "RUNNING",
			CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}

		start := make(chan struct{})
		var wg sync.WaitGroup
		var cancelApplied, finalizeApplied bool
		var cancelErr, finalizeErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, cancelApplied, cancelErr = cancelChatPromotion(second, id)
		}()
		go func() {
			defer wg.Done()
			<-start
			_, finalizeApplied, finalizeErr = chatTeamPersist(first, id, func(cur *WorkspaceChatPromotion) bool {
				if cur.Status != "RUNNING" {
					return false
				}
				cur.Status = "COMPLETED"
				cur.Synthesis = "síntese"
				return true
			})
		}()
		close(start)
		wg.Wait()
		if cancelErr != nil || finalizeErr != nil {
			t.Fatalf("round %d: cancel err=%v finalize err=%v", round, cancelErr, finalizeErr)
		}
		if cancelApplied == finalizeApplied {
			t.Fatalf("round %d: cancel applied=%v finalize applied=%v, want exactly one winner", round, cancelApplied, finalizeApplied)
		}
		final, err := readChatPromotion(first, id)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case cancelApplied && final.Status != "CANCELED":
			t.Fatalf("round %d: cancel won but status = %q", round, final.Status)
		case finalizeApplied && final.Status != "COMPLETED":
			t.Fatalf("round %d: finalize won but status = %q", round, final.Status)
		}
	}
}

// The fixture's Maestro override must be authoritative even when the host has
// a real /usr/local/bin or ~/.local/bin Maestro. An empty NEXUS_MAESTRO_BIN
// means "unset" and re-opens discovery, so the trap below would be executed.
// The fake binary records that it ran; the only acceptable outcome is that no
// executable is resolved and nothing runs.
func TestPromotionFixtureProvesMaestroCannotFallback(t *testing.T) {
	home := promotionIsolation(t)
	marker := filepath.Join(home, "maestro-executed.marker")
	trap := filepath.Join(home, ".local", "bin", "maestro")
	if err := os.MkdirAll(filepath.Dir(trap), 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nprintf executed >> " + marker + "\nexit 1\n"
	if err := os.WriteFile(trap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	status := nexus.NewMaestroClient().Status()
	if status.Available {
		t.Fatalf("Maestro reported available under an absent explicit override: %+v", status)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("the fallback candidate %s was executed; an absent explicit override must not fall back to PATH, /usr/local/bin or $HOME", trap)
	}
}

// A cancel that lands between the worker reading the record and writing DONE
// must not leave the step RUNNING forever on a CANCELED promotion. The worker
// may not claim success, but the interrupted step has to be finalized with an
// honest reason, and the promotion status must stay CANCELED.
//
// Two writers own this invariant and both are exercised through the real
// production functions: the cancel transition finalizes the in-flight step in
// the same compare-and-swap, and the worker writer refuses to resurrect it if a
// terminal record was written by another path (another process, a restored
// record) without touching the step.
func TestChatTeamPersistFinalizesInterruptedStepOnCanceledRecord(t *testing.T) {
	st := openPromotionRaceStore(t)
	record := seedPreparedPromotion(t, st)

	// The approval freezes the plan and the chain claims step 0.
	if _, applied, err := transitionChatPromotion(st, record.ID, func(cur *WorkspaceChatPromotion) (bool, error) {
		if cur.Status != "PREPARED" {
			return false, nil
		}
		cur.Status = "RUNNING"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("approval applied=%v err=%v, want true", applied, err)
	}
	if claimed, err := claimChatPromotionStep(st, record.ID, 0); err != nil || !claimed {
		t.Fatalf("claim applied=%v err=%v, want true", claimed, err)
	}

	// The human cancel wins while the turn is still in flight.
	canceled, applied, err := cancelChatPromotion(st, record.ID)
	if err != nil || !applied || canceled == nil {
		t.Fatalf("cancel applied=%v err=%v, want true", applied, err)
	}
	if canceled.Status != "CANCELED" {
		t.Fatalf("cancel status = %q, want CANCELED", canceled.Status)
	}
	if canceled.Steps[0].Status == "RUNNING" {
		t.Fatalf("cancel left the in-flight step RUNNING: %+v", canceled.Steps[0])
	}
	if canceled.Steps[0].Status != "FAILED" || canceled.Steps[0].Error == "" {
		t.Fatalf("in-flight step = %+v, want FAILED with a reason", canceled.Steps[0])
	}

	// The turn finished successfully and the worker tries to record DONE — the
	// exact window the review flagged.
	if _, _, err := chatTeamPersist(st, record.ID, func(cur *WorkspaceChatPromotion) bool {
		cur.Steps[0].Status = "DONE"
		cur.Steps[0].Output = "late success after cancel"
		cur.Steps[0].Error = ""
		return true
	}); err != nil {
		t.Fatal(err)
	}

	final, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "CANCELED" {
		t.Fatalf("status = %q, want CANCELED (a late DONE must not revive the promotion)", final.Status)
	}
	if final.Steps[0].Status != "FAILED" {
		t.Fatalf("interrupted step = %+v, want FAILED (never DONE, never RUNNING)", final.Steps[0])
	}
	if final.Steps[0].Output != "" {
		t.Fatalf("a canceled promotion kept a late success output: %+v", final.Steps[0])
	}
	if final.Steps[0].Error == "" {
		t.Fatalf("interrupted step lost its reason: %+v", final.Steps[0])
	}

	// Defense in depth: a terminal record written by another path without
	// finalizing the step (older writer, restored row) must not leave the step
	// RUNNING once this worker writes to it.
	otherID := "wprom_race_terminal"
	now := time.Now().UTC()
	if err := writeChatPromotion(st, &WorkspaceChatPromotion{
		ID:        otherID,
		SessionID: "wchat_race_unit",
		ProjectID: "prj_race_unit",
		Goal:      promotionRaceGoal,
		Steps:     []WorkspaceChatPromotionStep{{ID: "step-a", Title: "A", Goal: "a", Status: "PENDING"}},
		Status:    "PREPARED",
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, applied, err := transitionChatPromotion(st, otherID, func(cur *WorkspaceChatPromotion) (bool, error) {
		cur.Status = "RUNNING"
		cur.Steps[0].Status = "RUNNING"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("seed applied=%v err=%v, want true", applied, err)
	}
	if _, applied, err := transitionChatPromotion(st, otherID, func(cur *WorkspaceChatPromotion) (bool, error) {
		cur.Status = "COMPLETED"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("terminal write applied=%v err=%v, want true", applied, err)
	}
	if _, _, err := chatTeamPersist(st, otherID, func(cur *WorkspaceChatPromotion) bool {
		cur.Steps[0].Status = "DONE"
		cur.Steps[0].Output = "late success"
		return true
	}); err != nil {
		t.Fatal(err)
	}
	otherFinal, err := readChatPromotion(st, otherID)
	if err != nil {
		t.Fatal(err)
	}
	if otherFinal.Status != "COMPLETED" {
		t.Fatalf("terminal status = %q, want COMPLETED", otherFinal.Status)
	}
	if otherFinal.Steps[0].Status != "FAILED" || otherFinal.Steps[0].Error == "" {
		t.Fatalf("step left by a terminal write = %+v, want FAILED with a reason", otherFinal.Steps[0])
	}
}

// A repeat of an approval that already happened is a replay, not a new
// execution request: it must answer 200 with the durable record even when the
// Composer/Flow capability has since been turned off. Only a NEW transition
// may be refused while the feature is disabled.
func TestWorkspaceChatPromotionApproveReplaySurvivesDisabledFeatures(t *testing.T) {
	client, _, csrf, promoteURL := promotionFixture(t)

	runningID, goal := proposePromotion(t, client, csrf, promoteURL, "replay-disabled-1")
	if status, payload := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+runningID+"/approve", map[string]string{"goal": goal}); status != http.StatusOK {
		t.Fatalf("approve status=%d payload=%v, want 200", status, payload)
	}
	started := awaitPromotionTerminal(t, client, csrf, promoteURL, runningID)
	startedState, _ := started["status"].(string)

	// A fresh, never-approved proposal is the control: with the capability off
	// it must still be refused, so the replay allowance is not a bypass.
	pendingID, pendingGoal := proposePromotion(t, client, csrf, promoteURL, "replay-disabled-2")

	t.Setenv("NEXUS_FEATURE_FLOW", "false")

	replayStatus, replay := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+runningID+"/approve", map[string]string{"goal": goal})
	if replayStatus != http.StatusOK {
		t.Fatalf("replay of an already-approved promotion status=%d payload=%v, want 200 (idempotent replay must not be gated by the feature switch)", replayStatus, replay)
	}
	if got, _ := replay["status"].(string); got != startedState {
		t.Fatalf("replay changed the durable outcome from %q to %q", startedState, got)
	}
	if got, _ := replay["id"].(string); got != runningID {
		t.Fatalf("replay returned promotion %q, want %q", got, runningID)
	}

	blockedStatus, blocked := promoteRequest(t, client, csrf, http.MethodPost, promoteURL+"/"+pendingID+"/approve", map[string]string{"goal": pendingGoal})
	if blockedStatus != http.StatusConflict {
		t.Fatalf("new approval with Flow disabled status=%d payload=%v, want 409", blockedStatus, blocked)
	}
	if got, _ := blocked["status"].(string); got == "RUNNING" {
		t.Fatalf("refused approval reported RUNNING: %v", blocked)
	}
}

// Two background chains for the same promotion (a double approval that slipped
// past the consent gate, a retried worker, a second process) must not both be
// able to dispatch a step. claimChatPromotionStep is the production gate in
// front of DelegateSingleTurn and every false claim returns before the
// delegated turn, so one applied claim bounds the execution attempts to one.
//
// LIMITE DE PROVA: this asserts the production dispatch gate, not the provider
// call itself. No provider is registered and PATH/`NEXUS_MAESTRO_BIN` are
// isolated, so a delegated turn cannot reach a real CLI; the test proves "at
// most one dispatcher" through the gate rather than by counting a provider
// invocation.
func TestChatPromotionStepClaimAdmitsOneDispatcher(t *testing.T) {
	st := openPromotionRaceStore(t)
	record := seedPreparedPromotion(t, st)
	if _, applied, err := transitionChatPromotion(st, record.ID, func(cur *WorkspaceChatPromotion) (bool, error) {
		if cur.Status != "PREPARED" {
			return false, nil
		}
		cur.Status = "RUNNING"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("approval applied=%v err=%v, want true", applied, err)
	}

	const chains = 8
	var mu sync.Mutex
	claims := 0
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range chains {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			claimed, err := claimChatPromotionStep(st, record.ID, 0)
			if err != nil {
				t.Errorf("claim: %v", err)
				return
			}
			if claimed {
				mu.Lock()
				claims++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if claims != 1 {
		t.Fatalf("applied step claims = %d, want exactly 1 (each claim that applies may start one delegated turn)", claims)
	}

	// The sequential chain still walks every step exactly once: after the
	// owner records DONE, the next step is claimable, and a stale chain cannot
	// claim the finished step again.
	if _, applied, err := chatTeamPersist(st, record.ID, func(cur *WorkspaceChatPromotion) bool {
		if cur.Steps[0].Status != "RUNNING" {
			return false
		}
		cur.Steps[0].Status = "DONE"
		cur.Steps[0].Output = "resultado"
		return true
	}); err != nil || !applied {
		t.Fatalf("record DONE applied=%v err=%v, want true", applied, err)
	}
	if claimed, err := claimChatPromotionStep(st, record.ID, 0); err != nil || claimed {
		t.Fatalf("a finished step was claimed again: claimed=%v err=%v", claimed, err)
	}
	if claimed, err := claimChatPromotionStep(st, record.ID, 1); err != nil || !claimed {
		t.Fatalf("next step claim applied=%v err=%v, want true", claimed, err)
	}
	if claimed, err := claimChatPromotionStep(st, record.ID, 1); err != nil || claimed {
		t.Fatalf("the last step was claimed twice: claimed=%v err=%v", claimed, err)
	}
}

// A cancel that lands before the chain reaches its claim must leave nothing
// dispatchable: every claim attempt after the cancel is refused, so the chain
// cannot start a provider turn for a request the human withdrew.
func TestChatPromotionCancelBeforeClaimDispatchesNothing(t *testing.T) {
	st := openPromotionRaceStore(t)
	record := seedPreparedPromotion(t, st)
	if _, applied, err := transitionChatPromotion(st, record.ID, func(cur *WorkspaceChatPromotion) (bool, error) {
		if cur.Status != "PREPARED" {
			return false, nil
		}
		cur.Status = "RUNNING"
		return true, nil
	}); err != nil || !applied {
		t.Fatalf("approval applied=%v err=%v, want true", applied, err)
	}
	if _, applied, err := cancelChatPromotion(st, record.ID); err != nil || !applied {
		t.Fatalf("cancel applied=%v err=%v, want true", applied, err)
	}

	for next := range len(record.Steps) {
		if claimed, err := claimChatPromotionStep(st, record.ID, next); err != nil {
			t.Fatal(err)
		} else if claimed {
			t.Fatalf("step %d was claimed on a canceled promotion; no provider turn may start", next)
		}
	}
	final, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "CANCELED" {
		t.Fatalf("status = %q, want CANCELED", final.Status)
	}
	for i, step := range final.Steps {
		if step.Status != "PENDING" {
			t.Fatalf("step %d = %q after a cancel that preceded the claim, want PENDING (a refused claim must not mutate)", i, step.Status)
		}
	}
}

func TestChatPromotionSynthesisCommit(t *testing.T) {
	st := openPromotionRaceStore(t)
	project, err := st.CreateProject(store.Project{Name: "Chat", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	session, err := st.CreateWorkspaceChatSession(store.WorkspaceChatSession{ProjectID: project.ID, Title: "Fixture", Provider: "test"})
	if err != nil {
		t.Fatal(err)
	}
	for _, fail := range []bool{false, true} {
		record := &WorkspaceChatPromotion{ID: fmt.Sprintf("prom-%t", fail), Status: "RUNNING", SessionID: session.ID, ProjectID: project.ID, Steps: []WorkspaceChatPromotionStep{{Status: "DONE", Output: "result"}}}
		if err := writeChatPromotion(st, record); err != nil {
			t.Fatal(err)
		}
		if fail {
			if _, err := st.DB().Exec(`CREATE TRIGGER reject_synthesis BEFORE INSERT ON workspace_chat_turns WHEN NEW.kind='team_synthesis' BEGIN SELECT RAISE(ABORT,'write failed'); END`); err != nil {
				t.Fatal(err)
			}
		}
		finishChatTeam(st, record.ID, session.ID)
		finishChatTeam(st, record.ID, session.ID)
		stored, err := readChatPromotion(st, record.ID)
		if err != nil || stored == nil {
			t.Fatalf("read result: %v", err)
		}
		turns, err := st.ListWorkspaceChatTurns(session.ID, 10)
		if err != nil || len(turns) != 1 {
			t.Fatalf("want exactly one committed synthesis, got %d: %v", len(turns), err)
		}
		if fail {
			if stored.Status != "FAILED" || stored.Synthesis != "" || stored.Error == "" {
				t.Fatalf("false success: %+v", stored)
			}
		} else if stored.Status != "COMPLETED" || stored.Synthesis == "" || stored.Synthesis != turns[0].Content {
			t.Fatalf("missing synthesis: %+v", stored)
		}
	}
}
