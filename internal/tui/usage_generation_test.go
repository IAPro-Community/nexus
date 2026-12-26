package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/profile"
	tea "github.com/charmbracelet/bubbletea"
)

// generationTestRow builds a synthetically identified row. The label is the
// visible observation of the row's 5h window, used by the assertions to tell
// which read won the table.
func generationTestRow(accountID, identityVersion, label string, fetchedAt time.Time) UsageTableRow {
	return UsageTableRow{
		Provider: "codex", Profile: "work",
		AccountScope: model.AccountScope{ProviderID: "codex", ProfileID: "work", AccountID: accountID, IdentityVersion: identityVersion},
		FetchedAt:    fetchedAt, Windows: []UsageWindowCell{{Kind: "5h", Value: label, Status: string(model.UsageLive)}},
		SnapshotStatus: string(model.UsageLive), Source: string(model.SourceCLIOutput),
	}
}

// generationTestObservation returns the visible observation label of a row.
func generationTestObservation(row UsageTableRow) string {
	if cell, ok := observedWindowCell(row, "5h"); ok {
		return cell.Value
	}
	return ""
}

// windowPct is the fixture's measured capacity pointer: the table reads the
// percent, not the rendered text, so a fixture that asserts ordering must carry
// it.
func windowPct(value float64) *float64 { return &value }

func recreateTestRow(accountID, identityVersion, label string, fetchedAt time.Time) UsageTableRow {
	row := generationTestRow(accountID, identityVersion, label, fetchedAt)
	row.Provider = "codex"
	row.Profile = "work"
	return row
}

// TestUsageRecreatedProfileIgnoresLateResponse is the original regression: a
// single message, a batch result and an old full load carrying the identity of
// a removed generation must not replace the recreated identity.
func TestUsageRecreatedProfileIgnoresLateResponse(t *testing.T) {
	now := time.Now()
	current := recreateTestRow("new", "1", "new", now)
	old := recreateTestRow("old", "1", "old", now.Add(-time.Minute))
	for _, msg := range []tea.Msg{
		accountRefreshedMsg{provider: "codex", profile: "work", rows: []UsageTableRow{old}},
		accountsRefreshedMsg{results: []accountRefreshedMsg{{provider: "codex", profile: "work", rows: []UsageTableRow{old}}}},
		quotasLoadedMsg{rows: []UsageTableRow{old}, silent: true},
	} {
		m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{current}})
		updated, _ := m.Update(msg)
		rows := updated.(usageTableModel).allAccounts
		if len(rows) != 1 || rows[0].AccountScope.AccountID != "new" || generationTestObservation(rows[0]) != "new" {
			t.Errorf("late %T replaced recreated profile: %+v", msg, rows)
		}
	}
}

// TestUsageAcceptsNewIdentityAfterLogin keeps the counter-case alive: a
// legitimate login that produces a newer observation must be applied.
func TestUsageAcceptsNewIdentityAfterLogin(t *testing.T) {
	now := time.Now()
	old := recreateTestRow("old", "1", "old", now.Add(-time.Minute))
	current := recreateTestRow("new", "1", "new", now)
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{old}})
	updated, _ := m.Update(accountRefreshedMsg{provider: "codex", profile: "work", rows: []UsageTableRow{current}})
	rows := updated.(usageTableModel).allAccounts
	if len(rows) != 1 || rows[0].AccountScope.AccountID != "new" || generationTestObservation(rows[0]) != "new" {
		t.Fatalf("new identity after login not reflected: %+v", rows)
	}
}

// TestUsageLateResponseKeepsNewSpinner proves a response from a read that
// started before the newest read neither clears the newer spinner nor replaces
// the displayed observation — for a single account, a batch and a full load.
func TestUsageLateResponseKeepsNewSpinner(t *testing.T) {
	now := time.Now()
	key := "codex:work"
	staleRead := now.Add(-time.Second)
	staleRows := []UsageTableRow{recreateTestRow("new", "1", "stale", now.Add(-time.Minute))}
	for _, msg := range []tea.Msg{
		accountRefreshedMsg{provider: "codex", profile: "work", rows: staleRows, requestedAt: staleRead},
		accountsRefreshedMsg{results: []accountRefreshedMsg{{provider: "codex", profile: "work", rows: staleRows, requestedAt: staleRead}}},
		quotasLoadedMsg{rows: staleRows, silent: true, requestedAt: staleRead},
	} {
		m := newUnifiedUsageModel(UnifiedUsageOptions{
			Rows:           []UsageTableRow{recreateTestRow("new", "1", "new", now)},
			ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "work"}},
		})
		m.refreshing = map[string]bool{key: true}
		m.latestReadAt[key] = now
		m.loadingQuotas = true
		m.latestLoadAt = now
		updated, _ := m.Update(msg)
		got := updated.(usageTableModel)
		if !got.refreshing[key] {
			t.Errorf("late %T cleared the newer per-account spinner", msg)
		}
		if !got.loadingQuotas {
			t.Errorf("late %T cleared the newer full-load spinner", msg)
		}
		if len(got.allAccounts) != 1 || generationTestObservation(got.allAccounts[0]) != "new" {
			t.Errorf("late %T replaced newer rows: %+v", msg, got.allAccounts)
		}
	}
}

// TestUsageSupersededReadKeepsDisplayedGeneration proves a read that observed
// the profile being removed and recreated mid-flight is dropped entirely.
func TestUsageSupersededReadKeepsDisplayedGeneration(t *testing.T) {
	now := time.Now()
	key := "codex:work"
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{recreateTestRow("new", "1", "new", now)}})
	m.refreshing = map[string]bool{key: true}
	m.latestReadAt[key] = now
	updated, _ := m.Update(accountRefreshedMsg{
		provider: "codex", profile: "work",
		superseded:  true,
		requestedAt: now.Add(-time.Second),
		rows:        []UsageTableRow{recreateTestRow("old", "1", "old", now.Add(-time.Minute))},
	})
	got := updated.(usageTableModel)
	if len(got.allAccounts) != 1 || got.allAccounts[0].AccountScope.AccountID != "new" || generationTestObservation(got.allAccounts[0]) != "new" {
		t.Fatalf("superseded read replaced the displayed generation: %+v", got.allAccounts)
	}
	if !got.refreshing[key] {
		t.Fatal("superseded read must not clear the newest spinner")
	}
}

// TestUsageLoginReadStartedAfterDisplayIsApplied proves acceptance is not a
// blanket rejection of a different identity: a read dispatched after the
// displayed rows were accepted applies even with an unknown observation time.
func TestUsageLoginReadStartedAfterDisplayIsApplied(t *testing.T) {
	now := time.Now()
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{recreateTestRow("account", "1", "old", now.Add(-time.Minute))}})
	key := "codex:work"
	m.rowsAcceptedAt[key] = now.Add(-time.Second)
	login := recreateTestRow("account", "2", "after-login", time.Time{})
	updated, _ := m.Update(accountRefreshedMsg{
		provider: "codex", profile: "work",
		rows:        []UsageTableRow{login},
		requestedAt: now,
	})
	got := updated.(usageTableModel)
	if len(got.allAccounts) != 1 || got.allAccounts[0].AccountScope.IdentityVersion != "2" || generationTestObservation(got.allAccounts[0]) != "after-login" {
		t.Fatalf("login read dispatched after display was rejected: %+v", got.allAccounts)
	}
}

// TestUsageLateResponseForRenamedProfileIsDropped proves a response for a name
// that no longer exists in the table cannot resurrect it as a ghost row.
func TestUsageLateResponseForRenamedProfileIsDropped(t *testing.T) {
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{{Provider: "codex", Profile: "renamed", Status: "OK"}}})
	m.refreshing = map[string]bool{"codex:old": true}
	m.latestReadAt["codex:old"] = time.Now().Add(-time.Minute)
	ghost := []UsageTableRow{{Provider: "codex", Profile: "old", Windows: []UsageWindowCell{{Kind: "5h", Value: "ghost"}}}}
	for _, msg := range []tea.Msg{
		accountRefreshedMsg{provider: "codex", profile: "old", rows: ghost, requestedAt: time.Now()},
		accountsRefreshedMsg{results: []accountRefreshedMsg{{provider: "codex", profile: "old", rows: ghost, requestedAt: time.Now()}}},
		quotasLoadedMsg{rows: ghost, silent: true, requestedAt: time.Now()},
	} {
		updated, _ := m.Update(msg)
		got := updated.(usageTableModel)
		if len(got.allAccounts) != 1 || got.allAccounts[0].Profile != "renamed" {
			t.Fatalf("late %T resurrected a renamed profile: %+v", msg, got.allAccounts)
		}
	}
}

// TestUsagePartialBatchPreservesProfileWithoutResult proves a partial batch
// (one profile delivered, one missing) keeps the displayed observation of the
// profile without results instead of dropping its row.
func TestUsagePartialBatchPreservesProfileWithoutResult(t *testing.T) {
	now := time.Now()
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows: []UsageTableRow{
			generationTestRowFor("codex", "work", "a", "1", "work", now),
			generationTestRowFor("codex", "other", "b", "1", "other", now),
		},
		ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "work"}, {Provider: "codex", Name: "other"}},
	})
	fresh := generationTestRowFor("codex", "work", "a", "1", "work-fresh", now.Add(time.Second))
	updated, _ := m.Update(quotasLoadedMsg{
		rows:        []UsageTableRow{fresh},
		silent:      true,
		requestedAt: now.Add(2 * time.Second),
	})
	got := updated.(usageTableModel)
	var work, other *UsageTableRow
	for i := range got.allAccounts {
		switch got.allAccounts[i].Profile {
		case "work":
			work = &got.allAccounts[i]
		case "other":
			other = &got.allAccounts[i]
		}
	}
	if work == nil || generationTestObservation(*work) != "work-fresh" {
		t.Fatalf("partial batch lost the delivered profile: %+v", got.allAccounts)
	}
	if other == nil || generationTestObservation(*other) != "other" {
		t.Fatalf("partial batch dropped the profile without results: %+v", got.allAccounts)
	}
}

// TestUsageBatchAppliesOnlyCurrentGeneration proves a batch result carrying a
// superseded identity for one account applies the others and keeps the current
// one.
func TestUsageBatchAppliesOnlyCurrentGeneration(t *testing.T) {
	now := time.Now()
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows: []UsageTableRow{
			recreateTestRow("new", "1", "new", now),
			generationTestRowFor("agy", "personal", "p", "1", "personal", now),
		},
	})
	// A newer read for codex:work is in flight when the older batch lands.
	m.refreshing["codex:work"] = true
	m.latestReadAt["codex:work"] = now
	msg := accountsRefreshedMsg{results: []accountRefreshedMsg{
		{
			provider: "codex", profile: "work",
			superseded:  true,
			requestedAt: now.Add(-time.Second),
			rows:        []UsageTableRow{recreateTestRow("old", "1", "old", now.Add(-time.Minute))},
		},
		{
			provider: "agy", profile: "personal",
			requestedAt: now.Add(time.Second),
			rows:        []UsageTableRow{generationTestRowFor("agy", "personal", "p", "1", "personal-fresh", now.Add(time.Second))},
		},
	}}
	updated, _ := m.Update(msg)
	got := updated.(usageTableModel)
	var codex, agy *UsageTableRow
	for i := range got.allAccounts {
		switch got.allAccounts[i].Provider {
		case "codex":
			codex = &got.allAccounts[i]
		case "agy":
			agy = &got.allAccounts[i]
		}
	}
	if codex == nil || generationTestObservation(*codex) != "new" {
		t.Fatalf("superseded batch result was applied: %+v", got.allAccounts)
	}
	if agy == nil || generationTestObservation(*agy) != "personal-fresh" {
		t.Fatalf("valid batch result was dropped: %+v", got.allAccounts)
	}
	if !got.refreshing["codex:work"] {
		t.Fatal("superseded batch result must not clear the spinner of the newest read")
	}
}

// TestUsageSupersededNewestReadClearsSpinner proves the spinner cannot hang: a
// result that observed the profile being removed and recreated is dropped, but
// it is still the answer of the newest read, so its spinner stops.
func TestUsageSupersededNewestReadClearsSpinner(t *testing.T) {
	now := time.Now()
	key := "codex:work"
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{recreateTestRow("new", "1", "new", now)}})
	m.refreshing[key] = true
	m.latestReadAt[key] = now.Add(-time.Second)
	updated, _ := m.Update(accountRefreshedMsg{
		provider: "codex", profile: "work",
		superseded:  true,
		requestedAt: now,
		rows:        []UsageTableRow{recreateTestRow("old", "1", "old", now)},
	})
	got := updated.(usageTableModel)
	if got.refreshing[key] {
		t.Fatal("the newest read finished; its spinner must stop even when the result is superseded")
	}
	if len(got.allAccounts) != 1 || generationTestObservation(got.allAccounts[0]) != "new" {
		t.Fatalf("superseded result replaced the displayed generation: %+v", got.allAccounts)
	}
}

func generationTestRowFor(provider, profile, accountID, identityVersion, label string, fetchedAt time.Time) UsageTableRow {
	row := generationTestRow(accountID, identityVersion, label, fetchedAt)
	row.Provider = provider
	row.Profile = profile
	return row
}

// --- Race 1: polling must not strand a manual refresh. ---

// generationPollModel builds a table whose cached-first load already finished,
// so quota polls keep rescheduling while the operator interacts with it.
func generationPollModel(t *testing.T, now time.Time) usageTableModel {
	t.Helper()
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows:           []UsageTableRow{generationTestRowFor("agy", "work", "acct", "1", "displayed", now.Add(-time.Minute))},
		ProfilesToLoad: []model.Profile{{Provider: "agy", Name: "work"}},
	})
	m.loadingQuotas = false
	return m
}

// TestUsageManualRefreshSurvivesPollDispatchedAfterIt reproduces the first
// race: a cache poll that starts while an on-demand refresh is in flight used
// to overwrite latestReadAt, so the manual answer looked stale, its spinner
// never stopped and the key could not be refreshed again.
func TestUsageManualRefreshSurvivesPollDispatchedAfterIt(t *testing.T) {
	now := time.Now()
	key := "agy:work"
	m := generationPollModel(t, now)

	res, refreshCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = res.(usageTableModel)
	if refreshCmd == nil || !m.refreshing[key] {
		t.Fatalf("manual refresh not dispatched: cmd=%v refreshing=%v", refreshCmd, m.refreshing)
	}
	manualAt := m.latestReadAt[key]

	// A cache poll starts while the live read is still in flight.
	res, pollCmd := m.Update(quotaPollTickMsg{})
	m = res.(usageTableModel)
	if pollCmd == nil {
		t.Fatal("poll must keep rescheduling itself")
	}
	if got := m.latestReadAt[key]; !got.Equal(manualAt) {
		t.Fatalf("poll overwrote the in-flight read time %v with %v", manualAt, got)
	}

	// The manual answer must still clear its own spinner and win the table.
	fresh := generationTestRowFor("agy", "work", "acct", "1", "manual", now)
	res, _ = m.Update(accountRefreshedMsg{
		provider: "agy", profile: "work",
		rows:        []UsageTableRow{fresh},
		acc:         model.AccountInfo{Email: "manual@example.test"},
		requestedAt: manualAt,
	})
	m = res.(usageTableModel)
	if m.refreshing[key] {
		t.Fatal("polling stranded the manual refresh: spinner never stopped")
	}
	if len(m.allAccounts) != 1 || generationTestObservation(m.allAccounts[0]) != "manual" {
		t.Fatalf("polling dropped the manual observation: %+v", m.allAccounts)
	}

	// The finished read must not block the next one.
	res, refreshCmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = res.(usageTableModel)
	if refreshCmd == nil || !m.refreshing[key] {
		t.Fatalf("a finished refresh must not block the next one: cmd=%v refreshing=%v", refreshCmd, m.refreshing)
	}
}

// TestUsageManualRefreshSurvivesPollDispatchedBeforeIt keeps the other
// delivery order alive: the poll claims its read first, the operator asks for
// a live refresh, the cached answer lands, and only the manual answer stops
// the spinner.
func TestUsageManualRefreshSurvivesPollDispatchedBeforeIt(t *testing.T) {
	now := time.Now()
	key := "agy:work"
	m := generationPollModel(t, now)

	res, pollCmd := m.Update(quotaPollTickMsg{})
	m = res.(usageTableModel)
	if pollCmd == nil {
		t.Fatal("poll must keep rescheduling itself")
	}
	pollAt := m.latestReadAt[key]
	if pollAt.IsZero() {
		t.Fatal("poll must claim its read time")
	}

	res, refreshCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = res.(usageTableModel)
	if refreshCmd == nil || !m.refreshing[key] {
		t.Fatalf("manual refresh not dispatched: cmd=%v refreshing=%v", refreshCmd, m.refreshing)
	}
	manualAt := m.latestReadAt[key]
	if manualAt.Before(pollAt) {
		t.Fatalf("manual read %v must not be older than the poll %v", manualAt, pollAt)
	}

	// The cached answer of the older poll must neither clear the manual
	// spinner nor replace the displayed observation.
	cached := generationTestRowFor("agy", "work", "acct", "1", "poll-cache", now.Add(-time.Hour))
	res, _ = m.Update(quotasLoadedMsg{rows: []UsageTableRow{cached}, silent: true, requestedAt: pollAt})
	m = res.(usageTableModel)
	if !m.refreshing[key] {
		t.Fatal("the older poll result must not clear the manual spinner")
	}
	if generationTestObservation(m.allAccounts[0]) != "displayed" {
		t.Fatalf("the older poll result replaced the displayed observation: %+v", m.allAccounts)
	}

	fresh := generationTestRowFor("agy", "work", "acct", "1", "manual", now)
	res, _ = m.Update(accountRefreshedMsg{
		provider: "agy", profile: "work",
		rows:        []UsageTableRow{fresh},
		acc:         model.AccountInfo{Email: "manual@example.test"},
		requestedAt: manualAt,
	})
	m = res.(usageTableModel)
	if m.refreshing[key] {
		t.Fatal("the manual answer must stop its own spinner")
	}
	if len(m.allAccounts) != 1 || generationTestObservation(m.allAccounts[0]) != "manual" {
		t.Fatalf("the manual answer was dropped: %+v", m.allAccounts)
	}
}

// --- Race 2: an identity switch in flight must invalidate the read. ---

// generationTestProvider keeps the fixture provider id out of the shipped
// catalog: ProfileRoot is provider-agnostic, so a synthetic id never resolves
// a real host profile or credential, and the whole fixture lives in an
// isolated NEXUS_DATA_DIR.
const generationTestProvider = "usage-generation-tui"

// seedGenerationProfile materializes a synthetic profile root with a durable
// identity record. Rewriting the record is exactly what a login or a
// recreation does to the durable store, so the captures around a read see the
// same transitions the quota engine sees.
func seedGenerationProfile(t *testing.T, provider, name, accountID, identityVersion, identity string) {
	t.Helper()
	root, err := profile.Root(provider, name)
	if err != nil {
		t.Fatalf("profile root %s:%s: %v", provider, name, err)
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	record := fmt.Sprintf("{\"account_id\":%q,\"identity_version\":%q,\"identity\":%q}\n", accountID, identityVersion, identity)
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
}

func removeGenerationProfile(t *testing.T, provider, name string) {
	t.Helper()
	root, err := profile.Root(provider, name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
}

// TestProfileReadGenerationRejectsIdentityVersionChange proves a re-login
// (same account record, bumped identity version) invalidates a read captured
// before it, while a read started after the login is accepted.
func TestProfileReadGenerationRejectsIdentityVersionChange(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	const name = "work"
	seedGenerationProfile(t, generationTestProvider, name, "acct", "1", "one@example.test")
	start := captureProfileGeneration(generationTestProvider, name)
	if !start.ok || start.scope.AccountID != "acct" || start.scope.IdentityVersion != "1" {
		t.Fatalf("capture missed the seeded record: ok=%v scope=%+v", start.ok, start.scope)
	}

	// The operator logs in with another credential while the read runs.
	seedGenerationProfile(t, generationTestProvider, name, "acct", "2", "two@example.test")
	if !start.superseded(generationTestProvider, name) {
		t.Fatal("a read captured before the identity switch must be superseded")
	}

	after := captureProfileGeneration(generationTestProvider, name)
	if after.superseded(generationTestProvider, name) {
		t.Fatal("a read started after the login owns the new identity")
	}

	// A recreation replaces the account record and must stay fatal.
	seedGenerationProfile(t, generationTestProvider, name, "other", "1", "other@example.test")
	if !after.superseded(generationTestProvider, name) {
		t.Fatal("a recreated profile must invalidate the in-flight read")
	}
}

// TestProfileReadGenerationAcceptsLoginCompletedByTheRead keeps the
// counter-case alive: the first login of a profile happens through the read
// itself, so the record gains an identity without changing its version and the
// answer must be adopted, not discarded.
func TestProfileReadGenerationAcceptsLoginCompletedByTheRead(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	const name = "work"
	seedGenerationProfile(t, generationTestProvider, name, "acct", "1", "")
	start := captureProfileGeneration(generationTestProvider, name)
	if !start.ok || start.scope.AccountID != "acct" {
		t.Fatalf("capture missed the seeded record: ok=%v scope=%+v", start.ok, start.scope)
	}
	seedGenerationProfile(t, generationTestProvider, name, "acct", "1", "one@example.test")
	if start.superseded(generationTestProvider, name) {
		t.Fatal("the login completed by the read itself must not reject its answer")
	}
}

// TestProfileReadGenerationKeepsAdoptionRemovalAndStability guards the
// existing contract around the identity comparison: an unchanged generation is
// accepted, a removed profile is fatal, and a legacy root without an account
// record adopts the record the read itself initialized.
func TestProfileReadGenerationKeepsAdoptionRemovalAndStability(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	const name = "work"

	seedGenerationProfile(t, generationTestProvider, name, "acct", "1", "one@example.test")
	start := captureProfileGeneration(generationTestProvider, name)
	if start.superseded(generationTestProvider, name) {
		t.Fatal("an unchanged generation must not be superseded")
	}
	removeGenerationProfile(t, generationTestProvider, name)
	if !start.superseded(generationTestProvider, name) {
		t.Fatal("a removed profile must invalidate the in-flight read")
	}

	// Legacy root: the scope file exists but no account was recorded yet.
	seedGenerationProfile(t, generationTestProvider, name, "", "", "")
	start = captureProfileGeneration(generationTestProvider, name)
	if !start.ok || start.scope.AccountID == "" {
		t.Fatalf("capture did not anchor the legacy record: ok=%v scope=%+v", start.ok, start.scope)
	}
	seedGenerationProfile(t, generationTestProvider, name, start.scope.AccountID, "1", "one@example.test")
	if start.superseded(generationTestProvider, name) {
		t.Fatal("the record initialized by the read itself must be adopted")
	}
}

// TestUsageReLoginInFlightRejectsPreviousIdentity drives the race through the
// table: the refresh result is built from the real generation captures, so a
// read that started before the re-login must keep the displayed observation
// and must not leak the new account metadata into the options map.
func TestUsageReLoginInFlightRejectsPreviousIdentity(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	const name = "work"
	key := profileKey(generationTestProvider, name)
	seedGenerationProfile(t, generationTestProvider, name, "acct", "1", "one@example.test")
	start := captureProfileGeneration(generationTestProvider, name)
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows:           []UsageTableRow{generationTestRowFor(generationTestProvider, name, "acct", "1", "pre-login", time.Now())},
		ProfilesToLoad: []model.Profile{{Provider: generationTestProvider, Name: name}},
	})

	// The login lands while the read is still running.
	seedGenerationProfile(t, generationTestProvider, name, "acct", "2", "two@example.test")
	res, _ := m.Update(accountRefreshedMsg{
		provider:    generationTestProvider,
		profile:     name,
		superseded:  start.superseded(generationTestProvider, name),
		requestedAt: time.Now(),
		rows:        []UsageTableRow{generationTestRowFor(generationTestProvider, name, "acct", "2", "stale", time.Now())},
		acc:         model.AccountInfo{Email: "two@example.test"},
	})
	m = res.(usageTableModel)
	if len(m.allAccounts) != 1 || generationTestObservation(m.allAccounts[0]) != "pre-login" {
		t.Fatalf("read captured before the re-login replaced the observation: %+v", m.allAccounts)
	}
	if acc := m.options.Accounts[key]; acc.Email == "two@example.test" {
		t.Fatalf("read captured before the re-login leaked its metadata: %+v", acc)
	}

	// A read started after the login owns the new identity and applies.
	after := captureProfileGeneration(generationTestProvider, name)
	res, _ = m.Update(accountRefreshedMsg{
		provider:    generationTestProvider,
		profile:     name,
		superseded:  after.superseded(generationTestProvider, name),
		requestedAt: time.Now(),
		rows:        []UsageTableRow{generationTestRowFor(generationTestProvider, name, "acct", "2", "post-login", time.Now())},
		acc:         model.AccountInfo{Email: "two@example.test"},
	})
	m = res.(usageTableModel)
	if len(m.allAccounts) != 1 || generationTestObservation(m.allAccounts[0]) != "post-login" {
		t.Fatalf("read started after the login was rejected: %+v", m.allAccounts)
	}
	if acc := m.options.Accounts[key]; acc.Email != "two@example.test" {
		t.Fatalf("post-login metadata missing: %+v", acc)
	}
}

// --- Race 3: rejected rows must not carry account metadata with them. ---

// TestUsageRejectedLoadKeepsAccountMetadata proves a full load whose rows are
// rejected cannot update options.Accounts either: rows and metadata must be
// accepted atomically by the same criterion.
func TestUsageRejectedLoadKeepsAccountMetadata(t *testing.T) {
	now := time.Now()
	key := "codex:work"
	stale := recreateTestRow("acct", "1", "stale", now.Add(-2*time.Hour))
	oldIdentity := recreateTestRow("other", "1", "old-identity", now.Add(-2*time.Hour))
	for _, tc := range []struct {
		name string
		msg  quotasLoadedMsg
	}{
		{
			name: "read older than the newest dispatch",
			msg: quotasLoadedMsg{
				rows:        []UsageTableRow{stale},
				accounts:    map[string]model.AccountInfo{key: {Email: "stale@example.test", Plan: "free"}},
				silent:      true,
				requestedAt: now.Add(-time.Second),
			},
		},
		{
			name: "observation of a previous identity",
			msg: quotasLoadedMsg{
				rows:     []UsageTableRow{oldIdentity},
				accounts: map[string]model.AccountInfo{key: {Email: "old@example.test", Plan: "free"}},
				silent:   true,
			},
		},
		{
			name: "superseded key",
			msg: quotasLoadedMsg{
				rows:       []UsageTableRow{stale},
				accounts:   map[string]model.AccountInfo{key: {Email: "stale@example.test", Plan: "free"}},
				silent:     true,
				superseded: map[string]bool{key: true},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newUnifiedUsageModel(UnifiedUsageOptions{
				Rows:     []UsageTableRow{recreateTestRow("acct", "1", "displayed", now.Add(-time.Minute))},
				Accounts: map[string]model.AccountInfo{key: {Email: "current@example.test", Plan: "pro"}},
			})
			m.latestReadAt[key] = now
			updated, _ := m.Update(tc.msg)
			got := updated.(usageTableModel)
			if len(got.allAccounts) != 1 || generationTestObservation(got.allAccounts[0]) != "displayed" {
				t.Fatalf("rejected load replaced rows: %+v", got.allAccounts)
			}
			if acc := got.options.Accounts[key]; acc.Email != "current@example.test" || acc.Plan != "pro" {
				t.Fatalf("rejected load leaked account metadata: %+v", acc)
			}
		})
	}
}

// TestUsageAcceptedLoadAppliesRowsAndMetadataTogether keeps the counter-case
// alive: an accepted load moves the displayed observation and the account
// metadata in the same step.
func TestUsageAcceptedLoadAppliesRowsAndMetadataTogether(t *testing.T) {
	now := time.Now()
	key := "codex:work"
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows:     []UsageTableRow{recreateTestRow("acct", "1", "displayed", now.Add(-time.Minute))},
		Accounts: map[string]model.AccountInfo{key: {Email: "current@example.test"}},
	})
	fresh := recreateTestRow("acct", "1", "fresh", now)
	updated, _ := m.Update(quotasLoadedMsg{
		rows:        []UsageTableRow{fresh},
		accounts:    map[string]model.AccountInfo{key: {Email: "fresh@example.test", Plan: "pro"}},
		silent:      true,
		requestedAt: now.Add(time.Second),
	})
	got := updated.(usageTableModel)
	if len(got.allAccounts) != 1 || generationTestObservation(got.allAccounts[0]) != "fresh" {
		t.Fatalf("accepted load dropped its rows: %+v", got.allAccounts)
	}
	if acc := got.options.Accounts[key]; acc.Email != "fresh@example.test" || acc.Plan != "pro" {
		t.Fatalf("accepted load dropped its metadata: %+v", acc)
	}
}

// TestUsagePartialLoadKeepsRejectedMetadata proves a partial batch applies
// rows and metadata only for the profile that was really delivered and
// accepted; the superseded profile keeps both.
func TestUsagePartialLoadKeepsRejectedMetadata(t *testing.T) {
	now := time.Now()
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows: []UsageTableRow{
			generationTestRowFor("codex", "work", "acct", "1", "work", now),
			generationTestRowFor("agy", "personal", "acct2", "1", "personal", now),
		},
		Accounts: map[string]model.AccountInfo{
			"codex:work":   {Email: "work@example.test"},
			"agy:personal": {Email: "personal@example.test"},
		},
		ProfilesToLoad: []model.Profile{
			{Provider: "codex", Name: "work"},
			{Provider: "agy", Name: "personal"},
		},
	})
	workFresh := generationTestRowFor("codex", "work", "acct", "1", "work-fresh", now.Add(time.Second))
	updated, _ := m.Update(quotasLoadedMsg{
		rows:        []UsageTableRow{workFresh},
		accounts:    map[string]model.AccountInfo{"codex:work": {Email: "work-fresh@example.test"}, "agy:personal": {Email: "ghost@example.test"}},
		silent:      true,
		requestedAt: now.Add(2 * time.Second),
		superseded:  map[string]bool{"agy:personal": true},
	})
	got := updated.(usageTableModel)
	var work, personal *UsageTableRow
	for i := range got.allAccounts {
		switch got.allAccounts[i].Provider {
		case "codex":
			work = &got.allAccounts[i]
		case "agy":
			personal = &got.allAccounts[i]
		}
	}
	if work == nil || generationTestObservation(*work) != "work-fresh" {
		t.Fatalf("accepted profile lost its rows: %+v", got.allAccounts)
	}
	if acc := got.options.Accounts["codex:work"]; acc.Email != "work-fresh@example.test" {
		t.Fatalf("accepted profile lost its metadata: %+v", acc)
	}
	if personal == nil || generationTestObservation(*personal) != "personal" {
		t.Fatalf("superseded profile lost its rows: %+v", got.allAccounts)
	}
	if acc := got.options.Accounts["agy:personal"]; acc.Email != "personal@example.test" {
		t.Fatalf("superseded profile leaked its metadata: %+v", acc)
	}
}
