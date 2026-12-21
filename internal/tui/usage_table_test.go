package tui

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/testutil"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestClassifyRefreshOutcome(t *testing.T) {
	startedAt := time.Now()
	tests := []struct {
		outcome sdkproviders.ProbeOutcome
		found   bool
		want    string
	}{
		{sdkproviders.ProbeOutcome{Snapshot: model.UsageSnapshot{Status: model.UsageLive, FetchedAt: startedAt}}, true, "updated"},
		{sdkproviders.ProbeOutcome{Snapshot: model.UsageSnapshot{Status: model.UsageLive, FetchedAt: startedAt.Add(-time.Hour)}}, true, "cached"},
		{sdkproviders.ProbeOutcome{Snapshot: model.UsageSnapshot{Status: model.UsageCached}}, true, "cached"},
		{sdkproviders.ProbeOutcome{Code: sdkproviders.ProbeRateLimited}, true, "limited"},
		{sdkproviders.ProbeOutcome{Code: sdkproviders.ProbeAuthExpired}, true, "auth"},
		{sdkproviders.ProbeOutcome{Code: sdkproviders.ProbeUnsupported}, true, "unsupported"},
		{sdkproviders.ProbeOutcome{Code: sdkproviders.ProbeTimeout}, true, "failed"},
		{sdkproviders.ProbeOutcome{}, false, "failed"},
	}
	for _, tc := range tests {
		if got := classifyRefreshOutcome(tc.outcome, tc.found, startedAt); got != tc.want {
			t.Errorf("outcome=%+v found=%t got=%s want=%s", tc.outcome, tc.found, got, tc.want)
		}
	}
}

func TestCodexAutoRefreshRejectsWeekOldQuota(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name string
		snap model.UsageSnapshot
		want bool
	}{
		{name: "no reading", snap: model.UsageSnapshot{Status: model.UsageUnknown}, want: true},
		{name: "fresh live reading", snap: model.UsageSnapshot{Status: model.UsageLive, FetchedAt: now.Add(-time.Minute)}, want: false},
		{name: "fresh cached reading", snap: model.UsageSnapshot{Status: model.UsageCached, FetchedAt: now.Add(-time.Minute)}, want: false},
		{name: "old but deceptively cached", snap: model.UsageSnapshot{Status: model.UsageCached, FetchedAt: now.Add(-25 * 24 * time.Hour)}, want: true},
		{name: "old estimated observation", snap: model.UsageSnapshot{Status: model.UsageEstimated, FetchedAt: now.Add(-20 * time.Minute)}, want: true},
		{name: "future clock skew", snap: model.UsageSnapshot{Status: model.UsageLive, FetchedAt: now.Add(3 * time.Minute)}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := codexNeedsAutoRefresh(tc.snap, now); got != tc.want {
				t.Fatalf("auto refresh = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCodexAutoRefreshThrottleKeepsAccountIdentity(t *testing.T) {
	now := time.Now()
	if claimCodexAutoRefresh("agy", "ignore", now) {
		t.Fatal("only Codex should use this scheduled probe")
	}
	if !claimCodexAutoRefresh("codex", "throttle-account-1", now) {
		t.Fatal("first Codex probe should be admitted")
	}
	if claimCodexAutoRefresh("codex", "throttle-account-1", now.Add(time.Minute)) {
		t.Fatal("same account should be throttled")
	}
	if !claimCodexAutoRefresh("codex", "throttle-account-2", now.Add(time.Minute)) {
		t.Fatal("different account must have an independent refresh slot")
	}
	if !claimCodexAutoRefresh("codex", "throttle-account-1", now.Add(codexAutoRefreshInterval)) {
		t.Fatal("probe should retry after the cooldown")
	}
}

func TestFilterUsageRowsFindsAcrossIdentityAndGroup(t *testing.T) {
	rows := []UsageTableRow{{Provider: "agy", Profile: "work", Account: "work@example.com", Group: "Gemini Models"}, {Provider: "codex", Profile: "personal", Group: "GPT Models"}}
	if got := filterUsageRows(rows, "gemini"); len(got) != 1 || got[0].Profile != "work" {
		t.Fatalf("group filter = %#v", got)
	}
	if got := filterUsageRows(rows, "personal"); len(got) != 1 || got[0].Provider != "codex" {
		t.Fatalf("profile filter = %#v", got)
	}
}

func TestFilterUsageRowsIncludesUnknownProviders(t *testing.T) {
	rows := []UsageTableRow{
		{Provider: "agy", Profile: "work", Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "80%", Percent: windowPct(80)}}, Status: "DISPONIVEL"},
		{Provider: "codex", Profile: "personal", Windows: []UsageWindowCell{{Kind: "5h", Value: "— desconhecido"}, {Kind: "weekly", Value: "— desconhecido"}}, Status: "UNKNOWN"},
	}
	if got := filterUsageRows(rows, "codex"); len(got) != 1 || got[0].Status != "UNKNOWN" {
		t.Fatalf("expected codex UNKNOWN row, got %#v", got)
	}
	// Empty filter returns all
	if got := filterUsageRows(rows, ""); len(got) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(got))
	}
}

func TestUnifiedUsageEscAndQQuit(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{{Provider: "codex", Profile: "work"}},
	}
	m := newUnifiedUsageModel(opts)

	// Test 'q' key
	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected quit cmd on 'q'")
	}
	fm := res.(usageTableModel)
	if !fm.quitting || fm.chosenResult == nil || fm.chosenResult.Action != ActionQuit {
		t.Fatalf("expected ActionQuit on 'q', got %#v", fm.chosenResult)
	}

	// Test 'esc' key
	m2 := newUnifiedUsageModel(opts)
	res2, cmd2 := m2.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd2 == nil {
		t.Fatal("expected quit cmd on 'esc'")
	}
	fm2 := res2.(usageTableModel)
	if !fm2.quitting || fm2.chosenResult == nil || fm2.chosenResult.Action != ActionQuit {
		t.Fatalf("expected ActionQuit on 'esc', got %#v", fm2.chosenResult)
	}
}

func TestUnifiedUsageUnconfiguredCLIsRendered(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work", Status: "DISPONIVEL"},
		},
		UnconfiguredCLIs: []InstalledProviderInfo{
			{ID: "claude", Name: "Claude Code", Version: "2.1.250", Installed: true, Profiles: 0},
			{ID: "cursor", Name: "Cursor CLI", Version: "2026.08", Installed: true, Profiles: 0},
			{ID: "opencode", Name: "OpenCode", Version: "1.18.30", Installed: true, Profiles: 0},
		},
	}
	m := newUnifiedUsageModel(opts)
	if len(m.allAccounts) != 4 {
		t.Fatalf("expected 4 rows (1 configured + 3 unconfigured), got %d", len(m.allAccounts))
	}

	found := map[string]bool{}
	for _, r := range m.allAccounts {
		switch r.Provider {
		case "claude", "opencode":
			found[r.Provider] = true
			if !r.IsUnconfigured || r.Status != "OFF" {
				t.Fatalf("expected %s to be unconfigured OFF, got %#v", r.Provider, r)
			}
		}
	}
	if !found["claude"] {
		t.Fatal("expected unconfigured Claude row in table")
	}
	if !found["opencode"] {
		t.Fatal("expected installed OpenCode row in nexus usage before profile registration")
	}
}

func TestUnifiedUsageModeTogglingAndFlags(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows:        []UsageTableRow{{Provider: "codex", Profile: "work"}},
		InitialMode: ModeSafe,
	}
	m := newUnifiedUsageModel(opts)

	// Press '2' or 'y' for YOLO
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = res.(usageTableModel)
	if m.execMode != ModeYOLO {
		t.Fatalf("expected YOLO mode, got %v", m.execMode)
	}

	// Press 'c' to toggle continue
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = res.(usageTableModel)
	if !m.continueSession {
		t.Fatal("expected continueSession to be true")
	}

	// Press Enter to select
	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected quit cmd on enter")
	}
	fm := res.(usageTableModel)
	if fm.chosenResult == nil {
		t.Fatal("expected non-nil chosenResult")
	}
	if fm.chosenResult.Action != ActionRunProfile {
		t.Fatalf("expected ActionRunProfile, got %v", fm.chosenResult.Action)
	}
	// Flags should include --yolo and --continue
	expectedFlags := []string{"--yolo", "--continue"}
	if len(fm.chosenResult.Args) != len(expectedFlags) {
		t.Fatalf("expected args %v, got %v", expectedFlags, fm.chosenResult.Args)
	}
	if fm.chosenResult.Args[0] != "--yolo" || fm.chosenResult.Args[1] != "--continue" {
		t.Fatalf("unexpected args: %v", fm.chosenResult.Args)
	}
}

func TestUnifiedUsageRestoresSelectionAfterEmptyFilter(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work"},
			{Provider: "agy", Profile: "personal"},
		},
	}
	m := newUnifiedUsageModel(opts)

	// Enter filter mode and produce no matching rows. bubbles/table sets its
	// cursor to -1 for an empty result set.
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = res.(usageTableModel)
	for _, r := range "does-not-exist" {
		res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = res.(usageTableModel)
	}

	// Replace the query with an empty value through the same update path used by
	// textinput after the user deletes its contents.
	m.filter.SetValue("")
	m.filter.Focus()
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = res.(usageTableModel)

	if m.accountTable.Cursor() < 0 {
		t.Fatalf("expected a valid cursor after filtered rows return, got %d", m.accountTable.Cursor())
	}
	// Enter both confirms the filter and chooses the highlighted row.
	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = res.(usageTableModel)
	if cmd == nil || m.chosenResult == nil {
		t.Fatalf("expected Enter to select the restored row, result=%#v cmd=%v", m.chosenResult, cmd)
	}
	if m.chosenResult.ProfileName != m.filteredAccounts[0].Profile {
		t.Fatalf("expected first restored row %q to be selected, got %#v", m.filteredAccounts[0].Profile, m.chosenResult)
	}
}

func TestUsageColumnsAdaptiveWidths(t *testing.T) {
	// The window columns follow the observed durations, so the fixture carries
	// the canonical 5h + weekly pair and the assertions check the identity
	// columns plus the width budget.
	rows := []UsageTableRow{{
		Provider: "agy", Profile: "work", Group: "Gemini",
		Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "80%", Percent: windowPct(80)}},
		Status:  "OK",
	}}
	for _, width := range []int{60, 80, 100, 108, 132, 160, 220} {
		cols := usageColumnsFor(width, rows)
		specs := usageColumnSpecsFor(width, rows)
		statusW := 0
		contaW := 0
		hasModel := false
		windowCols := 0
		for i, c := range cols {
			switch {
			case c.Title == "STATUS":
				statusW = c.Width
			case c.Title == "CONTA":
				contaW = c.Width
			case c.Title == "MODELO" || c.Title == "MODEL":
				hasModel = true
			case i < len(specs) && strings.HasPrefix(specs[i].id, "win:"):
				windowCols++
			}
		}
		if hasModel {
			t.Fatalf("width %d should not include MODELO column", width)
		}
		if statusW < 10 {
			t.Fatalf("width %d STATUS=%d want >=10 so SEM DADOS fits", width, statusW)
		}
		got := renderedTableWidth(cols)
		if got > width {
			t.Fatalf("width %d rendered table %d exceeds terminal (padding included)", width, got)
		}
		if width >= 160 && width-got > 3 {
			t.Fatalf("width %d rendered table %d leaves too much unused space", width, got)
		}
		switch {
		case width < 52:
			if windowCols != 0 {
				t.Fatalf("width %d should hide every window column, cols=%v", width, cols)
			}
		case width < 84:
			if windowCols != 1 {
				t.Fatalf("width %d should show exactly one window column, cols=%v", width, cols)
			}
		case width < 108:
			if windowCols != 2 {
				t.Fatalf("width %d should show 5H and the 7D column, cols=%v", width, cols)
			}
		default:
			if windowCols != 2 {
				t.Fatalf("width %d should show every observed duration, cols=%v", width, cols)
			}
		}
		if contaW > 72 && windowCols > 0 {
			t.Fatalf("width %d CONTA=%d should cap so leftover grows the window columns", width, contaW)
		}
	}
}

func TestSessionColumnsAdaptiveWidths(t *testing.T) {
	for _, width := range []int{60, 80, 100, 132} {
		cols := sessionColumns(width)
		if got := renderedTableWidth(cols); got > width {
			t.Fatalf("width %d session rendered %d exceeds terminal", width, got)
		}
		rows := toSessionTableRowsForWidth([]conversation.Conversation{{
			Provider: "agy", ID: "sess-abcdefgh", Title: "a very long conversation title for truncation",
			Workspace: "/tmp/workspace-long-name", LastModified: time.Now(),
		}}, width)
		if len(rows) != 1 {
			t.Fatalf("width %d rows=%d", width, len(rows))
		}
		if len(rows[0]) != len(cols) {
			t.Fatalf("width %d row cells=%d cols=%d", width, len(rows[0]), len(cols))
		}
	}
}

func TestUsageRowsSortedMostAvailableFirst(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "claude", Profile: "off", Status: "SEM DADOS", Windows: []UsageWindowCell{{Kind: "5h", Value: "—"}, {Kind: "weekly", Value: "—"}}},
			{Provider: "agy", Profile: "low", Status: "ESGOTADA", Windows: []UsageWindowCell{{Kind: "5h", Value: "[░░░░░░░░]  0%", Percent: windowPct(0)}, {Kind: "weekly", Value: "[█░░░░░░░] 10%", Percent: windowPct(10)}}},
			{Provider: "codex", Profile: "best", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "[███████░] 85%", Percent: windowPct(85)}, {Kind: "weekly", Value: "[████░░░░] 40%", Percent: windowPct(40)}}},
			{Provider: "gemini", Profile: "mid", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "[███░░░░░] 30%", Percent: windowPct(30)}, {Kind: "weekly", Value: "[████░░░░] 50%", Percent: windowPct(50)}}},
		},
		UnconfiguredCLIs: []InstalledProviderInfo{{ID: "cursor", Name: "Cursor CLI", Installed: true, Profiles: 0}},
	}
	m := newUnifiedUsageModel(opts)
	if len(m.filteredAccounts) != 5 {
		t.Fatalf("rows=%d", len(m.filteredAccounts))
	}
	want := []string{"best", "mid", "low", "off", "(sem perfil)"}
	for i, profile := range want {
		if m.filteredAccounts[i].Profile != profile {
			t.Fatalf("index %d got %s:%s want profile %s", i+1, m.filteredAccounts[i].Provider, m.filteredAccounts[i].Profile, profile)
		}
	}
}

func TestUsageTableRendersIndexColumn(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "best", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "80%", Percent: windowPct(80)}}},
			{Provider: "agy", Profile: "low", Status: "ESGOTADA", Windows: []UsageWindowCell{{Kind: "5h", Value: "0%", Percent: windowPct(0)}, {Kind: "weekly", Value: "0%", Percent: windowPct(0)}}},
		},
	}
	m := newUnifiedUsageModel(opts)
	res, _ := m.Update(tea.WindowSizeMsg{Width: 132, Height: 24})
	m = res.(usageTableModel)
	view := m.View()
	if !strings.Contains(view, "#") {
		t.Fatal("missing index header")
	}
	if !strings.Contains(view, "1") || !strings.Contains(view, "2") {
		t.Fatalf("missing row indices: %q", view)
	}
	cols := usageColumnsFor(132, m.filteredAccounts)
	if cols[0].Title != "#" {
		t.Fatalf("first column=%s", cols[0].Title)
	}
	rows := toUsageTableRowsForWidth(m.filteredAccounts, 132)
	if len(rows) != 2 {
		t.Fatalf("rows=%d", len(rows))
	}
	for i, row := range rows {
		if len(row) != len(cols) {
			t.Fatalf("row %d cells=%d cols=%d", i, len(row), len(cols))
		}
		if row[0] != strconv.Itoa(i+1) {
			t.Fatalf("row %d index cell=%q want %d", i, row[0], i+1)
		}
	}
}

func TestUsageTableCursorStableAcrossResort(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "agy", Profile: "low", Status: "ESGOTADA", Windows: []UsageWindowCell{{Kind: "5h", Value: "0%", Percent: windowPct(0)}, {Kind: "weekly", Value: "0%", Percent: windowPct(0)}}},
			{Provider: "codex", Profile: "best", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "80%", Percent: windowPct(80)}}},
		},
	}
	m := newUnifiedUsageModel(opts)
	// After init sort, "best" is first. Move cursor onto "low".
	lowIdx := -1
	for i, row := range m.filteredAccounts {
		if row.Profile == "low" {
			lowIdx = i
			break
		}
	}
	if lowIdx < 0 {
		t.Fatal("low row missing")
	}
	m.accountTable.SetCursor(lowIdx)

	// Simulate a poll that inverts remaining capacity and reloads.
	msg := quotasLoadedMsg{
		rows: []UsageTableRow{
			{Provider: "codex", Profile: "best", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "10%", Percent: windowPct(10)}, {Kind: "weekly", Value: "10%", Percent: windowPct(10)}}},
			{Provider: "agy", Profile: "low", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "95%", Percent: windowPct(95)}, {Kind: "weekly", Value: "90%", Percent: windowPct(90)}}},
		},
		silent: true,
	}
	res, _ := m.Update(msg)
	m = res.(usageTableModel)
	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		t.Fatalf("cursor=%d rows=%d", idx, len(m.filteredAccounts))
	}
	if m.filteredAccounts[idx].Profile != "low" {
		t.Fatalf("cursor landed on %s:%s want agy:low after resort", m.filteredAccounts[idx].Provider, m.filteredAccounts[idx].Profile)
	}
}

func TestUsageTableRowColumnParityAllWidths(t *testing.T) {
	rows := []UsageTableRow{{
		Provider: "agy", Profile: "work", Account: "a@b.com", Group: "Gemini",
		Windows: []UsageWindowCell{{Kind: "5h", Value: "[████░░░░] 85%", Percent: windowPct(85)}, {Kind: "weekly", Value: "[█░░░░░░░] 10%", Percent: windowPct(10)}}, Status: "OK",
	}}
	for _, width := range []int{60, 80, 100, 132} {
		cols := usageColumnsFor(width, rows)
		tableRows := toUsageTableRowsForWidth(rows, width)
		if len(tableRows) != 1 {
			t.Fatalf("width %d rows=%d", width, len(tableRows))
		}
		if len(tableRows[0]) != len(cols) {
			t.Fatalf("width %d cells=%d cols=%d", width, len(tableRows[0]), len(cols))
		}
		if tableRows[0][0] != "1" {
			t.Fatalf("width %d index=%q", width, tableRows[0][0])
		}
	}
}

func TestUsageTableRendersWithinTerminalWidth(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{{
			Provider: "agy", Profile: "kiveronegasistemas",
			Account: "kiver.onegasistemas@gmail.com", Group: "Gemini",
			Windows: []UsageWindowCell{{Kind: "5h", Value: "[████░░░░] 85% · 19:4", Percent: windowPct(85)}, {Kind: "weekly", Value: "[█░░░░░░░]  0% · 96%", Percent: windowPct(0)}}, Status: "OK",
		}},
	}
	for _, width := range []int{60, 80, 100, 132} {
		m := newUnifiedUsageModel(opts)
		res, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m = res.(usageTableModel)
		view := m.View()
		for i, line := range strings.Split(view, "\n") {
			if w := lipgloss.Width(line); w > width {
				t.Fatalf("width %d line %d is %d cols: %q", width, i, w, line)
			}
		}
		if !strings.Contains(view, "STATUS") {
			t.Fatalf("width %d clipped STATUS header", width)
		}
		if !strings.Contains(view, "#") {
			t.Fatalf("width %d clipped index header", width)
		}
		if width >= 108 && !strings.Contains(view, "7D") {
			t.Fatalf("width %d clipped the weekly window header", width)
		}
		if !strings.Contains(view, "q sair") {
			t.Fatalf("width %d lost help chrome: %q", width, view)
		}
	}
}

func TestUsageTableStatusKeepsColorWithoutOverflow(t *testing.T) {
	cell := renderTableCell("ESGOTADA", 10, usageStatusStyle("ESGOTADA"))
	if lipgloss.Width(cell) > 12 {
		t.Fatalf("STATUS cell visual width %d exceeds 10+padding", lipgloss.Width(cell))
	}
	quota := renderTableCell("[░░░░░░░░]  0%", 18, usageQuotaStyle("OK", "[░░░░░░░░]  0%"))
	if lipgloss.Width(quota) > 20 {
		t.Fatalf("quota cell visual width %d exceeds column+padding", lipgloss.Width(quota))
	}

	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "agy", Profile: "work", Account: "work@example.com", Windows: []UsageWindowCell{{Kind: "5h", Value: "[████████] 100% · 4h", Percent: windowPct(100)}, {Kind: "weekly", Value: "[░░░░░░░░]  0%", Percent: windowPct(0)}}, Status: "ESGOTADA"},
			{Provider: "codex", Profile: "ok", Account: "ok@example.com", Windows: []UsageWindowCell{{Kind: "5h", Value: "[██████░░]  80% · 2h", Percent: windowPct(80)}, {Kind: "weekly", Value: "[████░░░░]  40%", Percent: windowPct(40)}}, Status: "OK"},
		},
	}
	m := newUnifiedUsageModel(opts)
	res, _ := m.Update(tea.WindowSizeMsg{Width: 132, Height: 24})
	m = res.(usageTableModel)
	view := m.View()
	if !strings.Contains(view, "ESGOTADA") || !strings.Contains(view, "OK") {
		t.Fatalf("status labels missing: %q", view)
	}
	if !strings.Contains(view, "q sair") {
		t.Fatal("help line missing")
	}
	for i, line := range strings.Split(view, "\n") {
		if w := lipgloss.Width(line); w > 132 {
			t.Fatalf("line %d width %d exceeds 132: %q", i, w, line)
		}
	}
}

func TestQuotaModalEscRestoresTable(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{{Provider: "codex", Profile: "work", Account: "work@example.com", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "80%", Percent: windowPct(80)}, {Kind: "weekly", Value: "70%", Percent: windowPct(70)}}}},
	}
	m := newUnifiedUsageModel(opts)
	res, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = res.(usageTableModel)
	if m.accountTable.Cursor() < 0 {
		t.Fatal("resize must keep a selected account")
	}

	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = res.(usageTableModel)
	if cmd != nil {
		t.Fatal("opening quota modal must not quit")
	}
	if m.modalMode != ModalQuotaDetails {
		t.Fatalf("expected quota modal, mode=%v", m.modalMode)
	}
	modal := m.View()
	if !strings.Contains(modal, "Limites & Quota") {
		t.Fatalf("modal view missing title (height=%d width=%d cursor=%d): %q", m.height, m.width, m.accountTable.Cursor(), modal)
	}

	res, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = res.(usageTableModel)
	if cmd != nil {
		t.Fatal("esc in modal must return to the table, not quit")
	}
	if m.modalMode != ModalNone {
		t.Fatalf("expected modal closed, mode=%v", m.modalMode)
	}
	if m.accountTable.Cursor() < 0 {
		t.Fatal("closing modal must keep the selected account")
	}
	view := m.View()
	if strings.Contains(view, "Limites & Quota") {
		t.Fatal("table view still showing modal content after esc")
	}
	if !strings.Contains(view, "PROV") || !strings.Contains(view, "STATUS") {
		t.Fatalf("expected restored table headers, got %q", view)
	}
	if !strings.Contains(view, "q sair") {
		t.Fatal("help line must remain after closing the modal")
	}
	if lipgloss.Height(view) < 24 {
		t.Fatalf("view height %d < terminal 24; leftover modal lines would remain", lipgloss.Height(view))
	}
}

func TestTruncateRunes(t *testing.T) {
	if got := truncateRunes("abcdef", 4); got != "ab.." {
		t.Fatalf("got %q", got)
	}
	if got := truncateRunes("ab", 4); got != "ab" {
		t.Fatalf("got %q", got)
	}
}

func TestUsageStatusLabelsFitStatusColumn(t *testing.T) {
	labels := []string{"OK", "ESGOTADA", "SEM DADOS", "OFF", "ESTIMADA"}
	for _, width := range []int{80, 132, 160} {
		cols := usageColumnsFor(width, nil)
		statusW := 0
		for _, c := range cols {
			if c.Title == "STATUS" {
				statusW = c.Width
			}
		}
		for _, label := range labels {
			if len([]rune(label)) > statusW {
				t.Fatalf("label %q len=%d exceeds STATUS width %d at cols=%d", label, len([]rune(label)), statusW, width)
			}
			if strings.Contains(label, "…") || strings.Contains(label, "..") {
				t.Fatalf("status label must not be truncated form: %q", label)
			}
		}
	}
}

func TestTableBodyHeightFillsTerminal(t *testing.T) {
	// Screenshot-like terminal with 10 account rows must leave table tall enough.
	h := tableBodyHeight(30)
	if h < 10 {
		t.Fatalf("tableBodyHeight(30)=%d want >=10 to fill chrome-compact layout", h)
	}
	if h != 30-usageChromeLines-tableHeaderLines {
		t.Fatalf("tableBodyHeight(30)=%d want %d", h, 30-usageChromeLines-tableHeaderLines)
	}
}

func TestFormatGroupStatusHonestLabels(t *testing.T) {
	if got := formatGroupStatus(quota.ModelGroup{}, string(model.UsageUnknown)); got != "SEM DADOS" {
		t.Fatalf("unknown=%q", got)
	}
	zero := 0.0
	exhausted := quota.ModelGroup{Windows: []quota.Window{{Kind: "5h", Remaining: zero}}}
	if got := formatGroupStatus(exhausted, string(model.UsageLive)); got != "ESGOTADA" {
		t.Fatalf("exhausted=%q", got)
	}
}

func TestFreshnessLineNamesStatusSourceAndAge(t *testing.T) {
	got := freshnessLine(string(model.UsageLive), string(model.SourceOfficialAPI), time.Now())
	if got != "AO VIVO · API oficial · agora" {
		t.Fatalf("live=%q", got)
	}
	got = freshnessLine(string(model.UsageEstimated), string(model.SourceObservation), time.Now().Add(-7*time.Minute))
	if got != "ESTIMADA · rollout local · há 7m" {
		t.Fatalf("estimated=%q", got)
	}
	got = freshnessLine(string(model.UsageUnknown), string(model.SourceNone), time.Time{})
	if got != "SEM DADOS · sem fonte · nunca" {
		t.Fatalf("unknown=%q", got)
	}
}

func TestFormatResetLineStripsEnglishPrefixes(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Refreshes in 46h 13m", "Reset em 46h 13m"},
		{"refreshes in 46h 53m", "Reset em 46h 53m"},
		{"resets 08:37 on 15 Sep", "Reset em 08:37 15 Sep"},
		{"Quota available", "Quota disponível"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := formatResetLine(tc.in); got != tc.want {
			t.Fatalf("formatResetLine(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatQuotaWindowShowsNumbersWhenRateLimited(t *testing.T) {
	window := quota.Window{Kind: "5h", Remaining: 0, ResetDesc: "resets 21:55"}
	got := newWindowCell(window, string(model.UsageRateLimited), time.Now()).Value
	if !strings.Contains(got, "0%") || !strings.Contains(got, "21:55") {
		t.Fatalf("rate limited window must keep its measured values, got %q", got)
	}
	if strings.Contains(got, "rate ltd") {
		t.Fatalf("rate limited window must not hide numbers behind a label, got %q", got)
	}
}

func TestBuildUsageRowsCarriesSourceAndRawStatus(t *testing.T) {
	remaining := 56.0
	snap := model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  "kivergmail",
		Status:     model.UsageLive,
		Source:     model.SourceOfficialAPI,
		FetchedAt:  time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "weekly", Group: "claude_gpt", RemainingPercent: &remaining, ResetDescription: "resets 08:37 on 15 Sep"},
		},
	}
	qv := quota.BuildQuotaView(snap, "kiver.omegaedu@gmail.com", "ChatGPT Plus")
	rows := buildUsageRows("codex", "kivergmail", qv, model.AccountInfo{Email: "kiver.omegaedu@gmail.com"}, nil)
	if len(rows) != 1 {
		t.Fatalf("rows=%d", len(rows))
	}
	if rows[0].Source != string(model.SourceOfficialAPI) {
		t.Fatalf("source=%q", rows[0].Source)
	}
	if rows[0].SnapshotStatus != string(model.UsageLive) {
		t.Fatalf("snapshot status=%q", rows[0].SnapshotStatus)
	}
	if rows[0].FetchedAt.IsZero() {
		t.Fatal("FetchedAt must be carried to the row")
	}
}

func TestBuildUsageRowsWithoutGroupsIsSemDados(t *testing.T) {
	qv := quota.QuotaView{Provider: "codex", Profile: "novo", Status: string(model.UsageUnknown), Source: string(model.SourceNone)}
	rows := buildUsageRows("codex", "novo", qv, model.AccountInfo{Authenticated: true}, nil)
	if len(rows) != 1 || rows[0].Status != "SEM DADOS" {
		t.Fatalf("rows=%#v", rows)
	}
}

func TestBuildUsageRowsWithoutLoginIsSemLogin(t *testing.T) {
	qv := quota.QuotaView{Provider: "codex", Profile: "novo", Status: string(model.UsageUnknown), Source: string(model.SourceNone)}
	rows := buildUsageRows("codex", "novo", qv, model.AccountInfo{Authenticated: false}, nil)
	if len(rows) != 1 || rows[0].Status != "SEM LOGIN" {
		t.Fatalf("rows=%#v", rows)
	}
}

func TestRefreshKeyMarksAccountInFlight(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{{Provider: "codex", Profile: "work", Status: "OK"}},
	}
	m := newUnifiedUsageModel(opts)
	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = res.(usageTableModel)
	if cmd == nil {
		t.Fatal("expected an async refresh command")
	}
	if !m.refreshing["codex:work"] {
		t.Fatalf("expected codex:work marked in flight, got %#v", m.refreshing)
	}
	if m.quitting {
		t.Fatal("refresh must not quit the TUI")
	}
	// A second press while in flight must not enqueue another probe.
	res2, cmd2 := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd2 != nil {
		t.Fatal("expected no second command while a refresh is in flight")
	}
	if len(res2.(usageTableModel).refreshing) != 1 {
		t.Fatal("expected a single in-flight refresh")
	}
}

func TestAccountRefreshedReplacesOnlyThatAccount(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work", Status: "SEM DADOS"},
			{Provider: "agy", Profile: "personal", Status: "OK"},
		},
		UnconfiguredCLIs: []InstalledProviderInfo{{ID: "claude", Name: "Claude Code", Installed: true, Profiles: 0}},
	}
	m := newUnifiedUsageModel(opts)
	m.refreshing = map[string]bool{"codex:work": true}

	res, _ := m.Update(accountRefreshedMsg{
		provider: "codex",
		profile:  "work",
		rows: []UsageTableRow{{
			Provider: "codex", Profile: "work", Status: "OK",
			SnapshotStatus: string(model.UsageLive), Source: string(model.SourceOfficialAPI),
			FetchedAt: time.Now(),
		}},
		acc: model.AccountInfo{Email: "work@example.com"},
	})
	m = res.(usageTableModel)

	if m.refreshing["codex:work"] {
		t.Fatal("in-flight marker must be cleared")
	}
	var codexStatus, agyStatus string
	claudeKept := false
	for _, row := range m.allAccounts {
		switch {
		case row.Provider == "codex" && row.Profile == "work":
			codexStatus = row.Status
		case row.Provider == "agy":
			agyStatus = row.Status
		case row.Provider == "claude":
			claudeKept = true
		}
	}
	if codexStatus != "OK" {
		t.Fatalf("codex status=%q want refreshed OK", codexStatus)
	}
	if agyStatus != "OK" {
		t.Fatalf("agy row must be untouched, got %q", agyStatus)
	}
	if !claudeKept {
		t.Fatal("unconfigured CLI rows must survive a single-account refresh")
	}
	if !strings.Contains(m.statusMsg, "AO VIVO") {
		t.Fatalf("status message should report the new freshness, got %q", m.statusMsg)
	}
}

func TestUsageTableRowsMatchColumnCount(t *testing.T) {
	rows := []UsageTableRow{
		{Provider: "codex", Profile: "a", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "80%", Percent: windowPct(80)}}},
		{Provider: "agy", Profile: "b", Status: "ESGOTADA", Windows: []UsageWindowCell{{Kind: "5h", Value: "0%", Percent: windowPct(0)}, {Kind: "weekly", Value: "0%", Percent: windowPct(0)}}},
	}
	for _, width := range []int{60, 80, 100, 132} {
		cols := usageColumnsFor(width, rows)
		tableRows := toUsageTableRowsForWidth(rows, width)
		if len(tableRows) != 2 {
			t.Fatalf("width %d rows=%d", width, len(tableRows))
		}
		for i, row := range tableRows {
			if len(row) != len(cols) {
				t.Fatalf("width %d row %d cells=%d cols=%d", width, i, len(row), len(cols))
			}
			if row[0] != strconv.Itoa(i+1) {
				t.Fatalf("width %d row %d index=%q want %d", width, i, row[0], i+1)
			}
		}
	}
}

func TestUsageTableCursorSurvivesResort(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "low", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "10%", Percent: windowPct(10)}, {Kind: "weekly", Value: "10%", Percent: windowPct(10)}}},
			{Provider: "agy", Profile: "high", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "90%", Percent: windowPct(90)}}},
		},
	}
	m := newUnifiedUsageModel(opts)
	// Cursor on codex:low (index 1 after initial most-available sort → high, low).
	lowIdx := -1
	for i, row := range m.filteredAccounts {
		if row.Provider == "codex" && row.Profile == "low" {
			lowIdx = i
			break
		}
	}
	if lowIdx < 0 {
		t.Fatal("codex:low missing")
	}
	m.accountTable.SetCursor(lowIdx)

	// Invert availability so sort moves codex:low to a different index.
	res, _ := m.Update(quotasLoadedMsg{
		silent: true,
		rows: []UsageTableRow{
			{Provider: "codex", Profile: "low", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "95%", Percent: windowPct(95)}, {Kind: "weekly", Value: "95%", Percent: windowPct(95)}}},
			{Provider: "agy", Profile: "high", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "5%", Percent: windowPct(5)}, {Kind: "weekly", Value: "5%", Percent: windowPct(5)}}},
		},
	})
	m = res.(usageTableModel)
	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		t.Fatalf("cursor=%d out of range", idx)
	}
	got := m.filteredAccounts[idx]
	if got.Provider != "codex" || got.Profile != "low" {
		t.Fatalf("cursor landed on %s:%s want codex:low", got.Provider, got.Profile)
	}
}

func TestUnifiedUsage_AddProfileModal_OpensOnKeyA(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work", Status: "OK"},
		},
	}
	m := newUnifiedUsageModel(opts)
	m.accountTable.SetCursor(0)

	// Press 'a'
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = res.(usageTableModel)

	if m.modalMode != ModalAddProfile {
		t.Fatalf("expected modalMode=ModalAddProfile, got %v", m.modalMode)
	}
	if m.addProfileProvider != "codex" {
		t.Fatalf("expected addProfileProvider=codex, got %s", m.addProfileProvider)
	}
	if !m.addProfileInput.Focused() {
		t.Fatal("expected addProfileInput to be focused")
	}
}

func TestUnifiedUsage_AddProfileModal_OpensOnUnconfiguredEnter(t *testing.T) {
	opts := UnifiedUsageOptions{
		UnconfiguredCLIs: []InstalledProviderInfo{
			{ID: "cursor", Name: "Cursor", Installed: true, Profiles: 0},
		},
	}
	m := newUnifiedUsageModel(opts)
	if len(m.filteredAccounts) != 1 {
		t.Fatalf("expected 1 unconfigured account, got %d", len(m.filteredAccounts))
	}
	m.accountTable.SetCursor(0)

	// Press Enter on the unconfigured row
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = res.(usageTableModel)

	if m.modalMode != ModalAddProfile {
		t.Fatalf("expected modalMode=ModalAddProfile, got %v", m.modalMode)
	}
	if m.addProfileProvider != "cursor" {
		t.Fatalf("expected addProfileProvider=cursor, got %s", m.addProfileProvider)
	}
}

func TestUnifiedUsage_AddProfileModal_SubmitsActionAdd(t *testing.T) {
	opts := UnifiedUsageOptions{
		UnconfiguredCLIs: []InstalledProviderInfo{
			{ID: "cursor", Name: "Cursor", Installed: true, Profiles: 0},
		},
	}
	m := newUnifiedUsageModel(opts)
	m.accountTable.SetCursor(0)

	// Open modal via 'a'
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = res.(usageTableModel)

	// Type 'work' into input
	for _, r := range "work" {
		res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = res.(usageTableModel)
	}

	// Press Enter to confirm
	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = res.(usageTableModel)

	if cmd == nil {
		t.Fatal("expected quit cmd on Enter")
	}
	if m.chosenResult == nil {
		t.Fatal("expected chosenResult to be set")
	}
	if m.chosenResult.Action != ActionAdd {
		t.Fatalf("expected ActionAdd, got %v", m.chosenResult.Action)
	}
	if m.chosenResult.Provider != "cursor" {
		t.Fatalf("expected Provider=cursor, got %s", m.chosenResult.Provider)
	}
	if m.chosenResult.ProfileName != "work" {
		t.Fatalf("expected ProfileName=work, got %s", m.chosenResult.ProfileName)
	}
}

func TestUnifiedUsage_AddProfileModal_CancelsOnEsc(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work", Status: "OK"},
		},
	}
	m := newUnifiedUsageModel(opts)
	m.accountTable.SetCursor(0)

	// Open modal via 'a'
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = res.(usageTableModel)
	if m.modalMode != ModalAddProfile {
		t.Fatal("expected modal to open")
	}

	// Press Esc
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = res.(usageTableModel)

	if m.modalMode != ModalNone {
		t.Fatalf("expected modalMode=ModalNone after Esc, got %v", m.modalMode)
	}
	if m.chosenResult != nil {
		t.Fatalf("expected nil chosenResult, got %#v", m.chosenResult)
	}
}

func TestRefreshAllKeyMarksAllProfilesInFlight(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work", Status: "OK"},
			{Provider: "agy", Profile: "personal", Status: "OK"},
		},
		ProfilesToLoad: []model.Profile{
			{Provider: "codex", Name: "work"},
			{Provider: "agy", Name: "personal"},
		},
	}
	m := newUnifiedUsageModel(opts)
	res, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	m = res.(usageTableModel)
	if cmd == nil {
		t.Fatal("expected an async refresh-all command")
	}
	if !m.refreshing["codex:work"] {
		t.Fatal("codex:work should be marked in flight")
	}
	if !m.refreshing["agy:personal"] {
		t.Fatal("agy:personal should be marked in flight")
	}
	if m.quitting {
		t.Fatal("refresh-all must not quit the TUI")
	}
}

func TestRefreshAllKeyNoopWithoutProfiles(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{{Provider: "codex", Profile: "work"}},
	}
	m := newUnifiedUsageModel(opts)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	if cmd != nil {
		t.Fatal("R with no ProfilesToLoad should return nil cmd")
	}
}

func TestAccountsRefreshedMergeResults(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work", Status: "SEM DADOS"},
			{Provider: "agy", Profile: "personal", Status: "OK"},
		},
	}
	m := newUnifiedUsageModel(opts)
	m.refreshing = map[string]bool{"codex:work": true, "agy:personal": true}
	msg := accountsRefreshedMsg{results: []accountRefreshedMsg{
		{provider: "codex", profile: "work",
			rows: []UsageTableRow{{Provider: "codex", Profile: "work", Status: "OK",
				SnapshotStatus: string(model.UsageLive), Source: string(model.SourceOfficialAPI), FetchedAt: time.Now()}},
			acc: model.AccountInfo{Email: "work@example.com"}},
		{provider: "agy", profile: "personal",
			rows: []UsageTableRow{{Provider: "agy", Profile: "personal", Status: "ESGOTADA",
				SnapshotStatus: string(model.UsageCached), Source: string(model.SourceCLIOutput), FetchedAt: time.Now()}},
			acc: model.AccountInfo{Email: "personal@example.com"}},
	}}
	res, _ := m.Update(msg)
	m = res.(usageTableModel)
	if m.refreshing["codex:work"] || m.refreshing["agy:personal"] {
		t.Fatal("all refreshing markers should be cleared")
	}
	if len(m.allAccounts) != 2 {
		t.Fatalf("expected 2 accounts, got %d", len(m.allAccounts))
	}
	if !strings.Contains(m.statusMsg, "1 atualizada(s) · 1 cache") {
		t.Fatalf("status message should distinguish live and cache, got %q", m.statusMsg)
	}
}

func TestAccountsRefreshedMixedOkAndStale(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work"},
			{Provider: "agy", Profile: "personal"},
		},
	}
	m := newUnifiedUsageModel(opts)
	msg := accountsRefreshedMsg{results: []accountRefreshedMsg{
		{provider: "codex", profile: "work",
			rows: []UsageTableRow{{Provider: "codex", Profile: "work",
				SnapshotStatus: string(model.UsageLive), Source: string(model.SourceOfficialAPI), FetchedAt: time.Now()}},
			acc: model.AccountInfo{}},
		{provider: "agy", profile: "personal",
			rows: []UsageTableRow{{Provider: "agy", Profile: "personal",
				SnapshotStatus: string(model.UsageUnknown), Source: string(model.SourceNone), FetchedAt: time.Time{}}},
			acc: model.AccountInfo{}},
	}}
	res, _ := m.Update(msg)
	m = res.(usageTableModel)
	if !strings.Contains(m.statusMsg, "1 atualizada(s)") || !strings.Contains(m.statusMsg, "1 falha(s)") {
		t.Fatalf("status should report 1 ok + 1 stale, got %q", m.statusMsg)
	}
}

func TestFormatQuotaCellRateLimitedPreservesReset(t *testing.T) {
	raw := "[█████████░] 96% \u00b7 12:12"
	got := formatQuotaCell(raw, 18, "RATE LTD")
	if !strings.Contains(got, "96%") || !strings.Contains(got, "12:12") {
		t.Fatalf("RATE LTD should preserve percent + reset, got %q", got)
	}
	if strings.Contains(got, "[") {
		t.Fatalf("RATE LTD should drop the bar, got %q", got)
	}
}

func TestFormatQuotaCellRateLimitedFullWidthKeepsBar(t *testing.T) {
	raw := "[█████████░] 96% \u00b7 12:12"
	got := formatQuotaCell(raw, 40, "RATE LTD")
	if got != raw {
		t.Fatalf("wide column should return raw unchanged, got %q", got)
	}
}

func TestFormatQuotaCellNonRateLimitedDropsResetFirst(t *testing.T) {
	raw := "[██████████] 100% \u00b7 4h 59m"
	got := formatQuotaCell(raw, 20, "OK")
	if strings.Contains(got, "\u00b7") {
		t.Fatalf("non-RATE-LTD should drop reset first, got %q", got)
	}
	if !strings.Contains(got, "100%") {
		t.Fatalf("should keep percent, got %q", got)
	}
}

func TestUsageQuotaStyleAmberForLowQuota(t *testing.T) {
	// Verify the parse path: 15% → amber branch (≤30), 100% → green branch, 0% → red (exhausted)
	pct15, ok15 := parseQuotaPercent("[████░░░░░░] 15% \u00b7 12:12")
	if !ok15 || pct15 != 15 {
		t.Fatalf("parseQuotaPercent for 15%%: %.0f, %v", pct15, ok15)
	}
	if pct15 > 30 {
		t.Fatal("15% should trigger amber (<=30) branch")
	}
	pct100, ok100 := parseQuotaPercent("[██████████] 100% \u00b7 12:12")
	if !ok100 || pct100 != 100 {
		t.Fatalf("parseQuotaPercent for 100%%: %.0f, %v", pct100, ok100)
	}
	if pct100 <= 30 {
		t.Fatal("100% should NOT trigger amber branch")
	}
	// Exhausted: quotaLooksExhausted must fire for 0%
	if !quotaLooksExhausted("[\u2591\u2591\u2591\u2591\u2591\u2591\u2591\u2591\u2591\u2591] 0%") {
		t.Fatal("0% should be detected as exhausted")
	}
	// Non-exhausted: 15% is NOT exhausted
	if quotaLooksExhausted("[████░░░░░░] 15% \u00b7 12:12") {
		t.Fatal("15% should NOT be detected as exhausted")
	}
}

func TestStaleQuotaAgeConstantValue(t *testing.T) {
	if staleQuotaAge != 45*time.Minute {
		t.Fatalf("staleQuotaAge = %v, want 45m", staleQuotaAge)
	}
}

func TestRenderAccountCellsStalenessSuffix(t *testing.T) {
	row := UsageTableRow{
		Provider: "codex", Profile: "work", Status: "OK",
		SnapshotStatus: string(model.UsageLive), FetchedAt: time.Now().Add(-2 * time.Hour),
	}
	rows := []UsageTableRow{row}
	cols := usageColumnsFor(120, rows)
	cells := renderAccountCells(row, cols, columnIDs(usageColumnSpecsFor(120, rows)), 1, false)
	statusCell := cells[len(cells)-1]
	if !strings.Contains(statusCell, "h\u00e1") {
		t.Fatalf("stale STATUS should contain age suffix, got %q", statusCell)
	}
}

func TestRenderAccountCellsFreshNoSuffix(t *testing.T) {
	row := UsageTableRow{
		Provider: "codex", Profile: "work", Status: "OK",
		SnapshotStatus: string(model.UsageLive), FetchedAt: time.Now().Add(-5 * time.Minute),
	}
	rows := []UsageTableRow{row}
	cols := usageColumnsFor(120, rows)
	cells := renderAccountCells(row, cols, columnIDs(usageColumnSpecsFor(120, rows)), 1, false)
	statusCell := cells[len(cells)-1]
	if strings.Contains(statusCell, "h\u00e1") {
		t.Fatalf("fresh STATUS should not have age suffix, got %q", statusCell)
	}
}

func TestUsageTableTriggersBackgroundRefreshOnInitialCachedLoad(t *testing.T) {
	options := UnifiedUsageOptions{
		Rows:           []UsageTableRow{{Provider: "codex", Profile: "kivergmail", Status: "SEM DADOS"}},
		ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "kivergmail"}},
	}
	tbl := newUnifiedUsageModel(options)
	updated, cmd := tbl.Update(quotasLoadedMsg{
		rows:     options.Rows,
		accounts: map[string]model.AccountInfo{},
		silent:   false,
	})
	next := updated.(usageTableModel)
	if cmd == nil {
		t.Fatal("initial cached list must schedule an asynchronous live refresh")
	}
	if !strings.Contains(next.statusMsg, "segundo plano") {
		t.Fatalf("missing refresh in-progress label: %q", next.statusMsg)
	}

	updated, cmd = next.Update(quotasLoadedMsg{
		rows:     options.Rows,
		accounts: map[string]model.AccountInfo{},
		silent:   true,
	})
	if cmd != nil {
		t.Fatal("silent cache polling must not launch repeated app-servers")
	}
	_ = updated
}

func TestUsageTableReprobesCodexAfterLockCanBeReleased(t *testing.T) {
	tbl := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows:           []UsageTableRow{{Provider: "codex", Profile: "personal", Status: "SEM DADOS"}},
		ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "personal"}},
	})
	loaded, cmd := tbl.Update(quotasLoadedMsg{
		rows:   []UsageTableRow{{Provider: "codex", Profile: "personal", Status: "SEM DADOS"}},
		silent: false,
	})
	if cmd == nil {
		t.Fatal("initial load should start a nonblocking provider probe")
	}
	m := loaded.(usageTableModel)
	if m.lastCodexProbe.IsZero() {
		t.Fatal("initial probe timestamp must be captured")
	}
	first := m.lastCodexProbe
	m.loadingQuotas = false
	next, tickCmd := m.Update(quotaPollTickMsg{})
	if tickCmd == nil {
		t.Fatal("quota poll must keep scheduling itself")
	}
	m = next.(usageTableModel)
	if !m.lastCodexProbe.Equal(first) {
		t.Fatal("polling before the cooldown must not start new Codex app-server probes")
	}
	m.lastCodexProbe = time.Now().Add(-6 * time.Minute)
	next, tickCmd = m.Update(quotaPollTickMsg{})
	if tickCmd == nil {
		t.Fatal("stale poll must schedule Codex re-probing")
	}
	m = next.(usageTableModel)
	if time.Since(m.lastCodexProbe) > time.Minute {
		t.Fatal("refresh scheduling timestamp did not advance")
	}
}

func TestUsageHealthSummaryBuckets(t *testing.T) {
	rows := []UsageTableRow{
		{Provider: "codex", Profile: "a", Windows: []UsageWindowCell{{Kind: "5h", Value: "80%", Percent: windowPct(80)}, {Kind: "weekly", Value: "80%", Percent: windowPct(80)}}, Status: "OK"},
		{Provider: "agy", Profile: "b", Windows: []UsageWindowCell{{Kind: "5h", Value: "0%", Percent: windowPct(0)}, {Kind: "weekly", Value: "0%", Percent: windowPct(0)}}, Status: "ESGOTADA"},
		{Provider: "gemini", Profile: "c", Windows: []UsageWindowCell{{Kind: "5h", Value: "—"}, {Kind: "weekly", Value: "—"}}, Status: "SEM DADOS"},
		{Provider: "cursor", Profile: "d", Status: "—", IsUnconfigured: true},
	}
	got := usageHealthSummary(rows)
	if !strings.Contains(got, "1/3 lançáveis") {
		t.Fatalf("expected 1/3 launchable (unconfigured excluded), got %q", got)
	}
	if !strings.Contains(got, "1 esgotada(s)") || !strings.Contains(got, "1 sem dados") {
		t.Fatalf("expected exhausted and no-data buckets, got %q", got)
	}
	if unconfiguredOnly := usageHealthSummary(rows[3:]); unconfiguredOnly != "" {
		t.Fatalf("expected empty summary for unconfigured-only, got %q", unconfiguredOnly)
	}
}

func TestRenderAccountCellsCompactRepeatsUseGroupOnly(t *testing.T) {
	row := UsageTableRow{
		Provider: "agy", Profile: "work", Account: "user@example.com",
		Group: "Claude & GPT Models", Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "90%", Percent: windowPct(90)}, {Kind: "weekly", Value: "90%", Percent: windowPct(90)}},
	}
	rows := []UsageTableRow{row}
	cols := usageColumnsFor(120, rows)
	ids := columnIDs(usageColumnSpecsFor(120, rows))
	full := renderAccountCells(row, cols, ids, 1, false)
	repeat := renderAccountCells(row, cols, ids, 2, true)

	fullIdentity := full[2]
	repeatIdentity := repeat[2]
	if !strings.Contains(fullIdentity, "user@example.com") {
		t.Fatalf("first row should carry the full identity, got %q", fullIdentity)
	}
	if strings.Contains(repeatIdentity, "user@example.com") {
		t.Fatalf("repeat row should not repeat the email, got %q", repeatIdentity)
	}
	if !strings.Contains(repeatIdentity, "↳") {
		t.Fatalf("repeat row should be marked as same account, got %q", repeatIdentity)
	}
}

func TestBuildUsageRowsMarksExpiredAuthAsLoginExpired(t *testing.T) {
	view := quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID:     "codex",
		ProfileID:      "codex",
		Status:         model.UsageError,
		Source:         model.SourceOfficialAPI,
		FetchedAt:      time.Now(),
		DiagnosticCode: "AUTH_REQUIRED",
		Error:          "sessão expirada",
	}, "kiver@omegasistemas.net.br", "ChatGPT Plus")

	rows := buildUsageRows("codex", "codex", view, model.AccountInfo{
		Authenticated: true,
		Email:         "kiver@omegasistemas.net.br",
		Plan:          "ChatGPT Plus",
		Health:        model.HealthHealthy,
	}, nil)

	if len(rows) != 1 {
		t.Fatalf("rows=%d want 1", len(rows))
	}
	if rows[0].Status != "LOGIN EXP." {
		t.Fatalf("status=%q want LOGIN EXP.", rows[0].Status)
	}
}

func TestUsageWindowValidityAndExhaustion(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	group := quota.ModelGroup{Windows: []quota.Window{{Kind: "5h", Remaining: 0}, {Kind: "weekly", Remaining: 80}}}
	if got := formatGroupStatus(group, string(model.UsageLive)); got != "ESGOTADA" {
		t.Fatalf("exhausted window: %q", got)
	}
	expired := quota.Window{Kind: "5h", Remaining: 85, ResetTime: &past}
	if got := newWindowCell(expired, string(model.UsageLive), time.Now()).Value; got != localization.T("tui.usage.windowStateExpired") {
		t.Fatalf("expired window displayed as capacity: %q", got)
	}
	daily := quota.Window{Kind: "daily", Remaining: 70}
	cell := newWindowCell(daily, string(model.UsageLive), time.Now())
	if cell.Kind != "daily" {
		t.Fatalf("daily quota must keep its own duration, got %q", cell.Kind)
	}
	if got := windowHeaderToken(cell.Kind); got == localization.T("tui.usage.windowShort5h") {
		t.Fatalf("daily quota must not be labeled 5h: %q", got)
	}
}

func TestUsageSharedFixtureGroupStatus(t *testing.T) {
	fixture := testutil.NewUsageFixture(t)
	fixture.SetNow(time.Now())
	for _, tc := range []struct {
		id   string
		want map[string]string
	}{
		{"zero_and_weekly_80", map[string]string{"primary_pool": "ESGOTADA"}},
		{"independent_group_usable", map[string]string{"primary_pool": "ESGOTADA", "independent_pool": "OK"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			snapshot, err := fixture.ScenarioSnapshot(tc.id)
			if err != nil {
				t.Fatal(err)
			}
			view := quota.BuildQuotaView(snapshot, "", "")
			if len(view.ModelGroups) != len(tc.want) {
				t.Fatalf("groups=%d, want %d", len(view.ModelGroups), len(tc.want))
			}
			for _, group := range view.ModelGroups {
				if got, want := formatGroupStatus(group, string(snapshot.Status)), tc.want[group.Key]; got != want {
					t.Errorf("group %q status=%q, want %q", group.Key, got, want)
				}
			}
		})
	}
}

func TestRemovedProfileIgnoresLateResponses(t *testing.T) {
	m := usageTableModel{removedProfiles: map[string]bool{"codex:gone": true}}
	row := UsageTableRow{Provider: "codex", Profile: "gone"}
	for _, msg := range []tea.Msg{
		accountRefreshedMsg{provider: "codex", profile: "gone", rows: []UsageTableRow{row}},
		accountsRefreshedMsg{results: []accountRefreshedMsg{{provider: "codex", profile: "gone", rows: []UsageTableRow{row}}}},
		quotasLoadedMsg{rows: []UsageTableRow{row}, silent: true},
	} {
		updated, _ := m.Update(msg)
		m = updated.(usageTableModel)
		if len(m.allAccounts) != 0 {
			t.Fatalf("removed profile restored by %T", msg)
		}
	}
}

func TestQuotaModalScrollShowsLastWindowAndStopsAtEnd(t *testing.T) {
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{{Provider: "codex", Profile: "work", Status: "OK"}}})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 12})
	m = updated.(usageTableModel)
	m.modalMode = ModalQuotaDetails
	// The detail modal is the surface under test: it names each observed
	// window by its localized duration label, not by the short column token.
	windows := make([]quota.Window, 0, 12)
	for i := range 12 {
		windows = append(windows, quota.Window{Kind: fmt.Sprintf("window_%02dm", i), Remaining: 50})
	}
	m.cachedQuotaView["codex:work"] = quotaViewCache{view: quota.QuotaView{ModelGroups: []quota.ModelGroup{{Windows: windows}}}}
	for range 100 {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = updated.(usageTableModel)
	}
	wantLast := localization.T("tui.usage.windowDetailMinutes", map[string]any{"Count": 11})
	if !strings.Contains(m.View(), wantLast) {
		t.Fatalf("last observed window (%q) must be visible after scrolling to the end", wantLast)
	}
	old := m.quotaScroll
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = updated.(usageTableModel)
	if m.quotaScroll != old-1 {
		t.Fatalf("up must move after reaching end: %d -> %d", old, m.quotaScroll)
	}
}

func TestUsageRejectsOlderObservationForSameAccount(t *testing.T) {
	now := time.Now()
	current := UsageTableRow{Provider: "codex", Profile: "work", Account: "account@example.test", AccountScope: model.AccountScope{ProviderID: "codex", ProfileID: "work", AccountID: "a", IdentityVersion: "1"}, FetchedAt: now, Windows: []UsageWindowCell{{Kind: "5h", Value: "new"}}}
	older := current
	older.FetchedAt = now.Add(-time.Minute)
	older.Windows = []UsageWindowCell{{Kind: "5h", Value: "old"}}
	for _, message := range []tea.Msg{
		quotasLoadedMsg{rows: []UsageTableRow{older}, silent: true},
		accountRefreshedMsg{provider: "codex", profile: "work", rows: []UsageTableRow{older}},
		accountsRefreshedMsg{results: []accountRefreshedMsg{{provider: "codex", profile: "work", rows: []UsageTableRow{older}}}},
	} {
		m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{current}})
		updated, _ := m.Update(message)
		got := updated.(usageTableModel)
		if len(got.allAccounts) != 1 || generationTestObservation(got.allAccounts[0]) != "new" {
			t.Fatalf("older %T replaced data: %+v", message, got.allAccounts)
		}
	}
	changed := older
	changed.AccountScope.AccountID = "different"
	if olderAccountObservation([]UsageTableRow{current}, []UsageTableRow{changed}) {
		t.Fatal("must not keep quota from another identity")
	}
}
