package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func fleetWindow(kind, group string, remaining float64, reset time.Duration) model.UsageWindow {
	used := 100 - remaining
	window := model.UsageWindow{Kind: kind, Group: group, RemainingPercent: &remaining, UsedPercent: &used}
	if reset > 0 {
		at := time.Now().Add(reset)
		window.ResetTime = &at
	}
	return window
}

func fleetAccount(provider, name string, status model.UsageStatus, code string, age time.Duration, windows ...model.UsageWindow) []UsageTableRow {
	email := name + "@example.com"
	view := quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID: provider, ProfileID: name, Status: status, Source: model.SourceOfficialAPI,
		DiagnosticCode: code, FetchedAt: time.Now().Add(-age), Windows: windows,
	}, email, "max")
	return buildUsageRows(provider, name, view, model.AccountInfo{Authenticated: true, Email: email, Plan: "max"}, map[string]string{"claude": "claude"})
}

// fleet mirrors the reported screen: 18 accounts, 21 raw rows, 8 old readings.
func fleet() []UsageTableRow {
	rows := []UsageTableRow{}
	for _, name := range []string{"ia2", "ia3", "ia4", "ia5", "ia6", "ia7", "ia9", "pessoal"} {
		rows = append(rows, fleetAccount("claude", name, model.UsageEstimated, "RENEWAL_FAILED", 17*time.Hour,
			fleetWindow("5h", "", 100, 0), fleetWindow("weekly", "", 95, 72*time.Hour))...)
	}
	for i, name := range []string{"claude", "ia1", "ia8"} {
		rows = append(rows, fleetAccount("claude", name, model.UsageLive, "", time.Minute,
			fleetWindow("5h", "", 74+float64(i), 170*time.Minute), fleetWindow("weekly", "", 81, 137*time.Hour))...)
	}
	for _, name := range []string{"one", "two", "three", "four", "five"} {
		rows = append(rows, fleetAccount("codex", name, model.UsageLive, "", time.Minute, fleetWindow("weekly", "", 60, 90*time.Hour))...)
	}
	for _, name := range []string{"work", "home"} {
		rows = append(rows, fleetAccount("agy", name, model.UsageLive, "", time.Minute,
			fleetWindow("5h", "gemini", 100, 0), fleetWindow("weekly", "gemini", 70, 100*time.Hour),
			fleetWindow("claude_5h", "claude_gpt", 40, time.Hour), fleetWindow("claude_weekly", "claude_gpt", 30, 100*time.Hour))...)
	}
	return rows
}

func fleetModel(width, height int) usageTableModel {
	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows: fleet(), Workspace: "/tmp/ws",
		UnconfiguredCLIs: []InstalledProviderInfo{{ID: "cursor", Name: "Cursor CLI", Version: "2026.08.11", Installed: true}},
	})
	next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return next.(usageTableModel)
}

func inLocale(t *testing.T, locale string) {
	t.Helper()
	previous := localization.Current()
	localization.Set(locale)
	t.Cleanup(func() { localization.Set(previous) })
}

func TestUsageViewFitsEveryWidthAndKeepsReset(t *testing.T) {
	for _, locale := range []string{"pt-BR", "en", "es"} {
		inLocale(t, locale)
		for _, width := range []int{50, 69, 70, 80, 99, 100, 139, 143, 200} {
			m := fleetModel(width, 60)
			view := m.View()
			lines := strings.Split(view, "\n")
			if len(lines) != 60 {
				t.Fatalf("%s/%d: %d lines want 60", locale, width, len(lines))
			}
			for i, line := range lines {
				if got := lipgloss.Width(line); got > width {
					t.Fatalf("%s/%d: line %d has %d columns: %q", locale, width, i, got, line)
				}
			}
			for _, want := range []string{"74%", "81%", "5d17h", "ia3", stateLabel(quota.StateStale), stateLabel(quota.StateReady)} {
				if !strings.Contains(view, want) {
					t.Errorf("%s/%d: missing %q\n%s", locale, width, want, view)
				}
			}
			if strings.Contains(view, "tui.usage.") {
				t.Errorf("%s/%d: untranslated key\n%s", locale, width, view)
			}
		}
	}
}

func TestUsageViewCountsAccountsNotRows(t *testing.T) {
	inLocale(t, "pt-BR")
	m := fleetModel(200, 60)
	view := m.View()
	for _, want := range []string{"Contas 18", "10 prontas", "8 com leitura velha", "11 contas", "melhor: ia8"} {
		if !strings.Contains(view, want) {
			t.Errorf("missing %q\n%s", want, view)
		}
	}
	if got := strings.Count(view, "home · Gemini"); got != 1 {
		t.Errorf("agy account painted %d times", got)
	}
}

func TestUsageViewNeverRanksAnOldReadingFirst(t *testing.T) {
	m := fleetModel(120, 60)
	seenStale := false
	for _, row := range m.filteredAccounts {
		if row.Provider != "claude" {
			continue
		}
		if rowState(row) == quota.StateStale {
			seenStale = true
		} else if seenStale {
			t.Fatalf("%s comes after an old reading", row.Profile)
		}
	}
	if first := m.filteredAccounts[0]; !rowState(first).Usable() {
		t.Fatalf("initial selection %s is not usable", first.Profile)
	}
	if view := m.View(); strings.Contains(view, "~100%") {
		t.Fatalf("an expired 5h window is shown as full\n%s", view)
	}
}

func TestUsageViewExplainsFailureAndAction(t *testing.T) {
	inLocale(t, "pt-BR")
	view := fleetModel(100, 60).View()
	if !strings.Contains(view, "renovação do login falhou") || !strings.Contains(view, "[l] entrar") {
		t.Fatalf("cause or action missing\n%s", view)
	}
}

func TestUsageGroupFoldsAndOpens(t *testing.T) {
	m := fleetModel(120, 40)
	provider := m.filteredAccounts[0].Provider
	total, _ := countStates(m.filteredAccounts)
	press := func(key string) {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
		if key == "enter" {
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		}
		next, _ := m.Update(msg)
		m = next.(usageTableModel)
	}
	press(" ")
	if !m.selectionCollapsed() || m.filteredAccounts[m.accountTable.Cursor()].Provider != provider {
		t.Fatal("space must fold the group and keep it selected")
	}
	if folded, _ := countStates(m.filteredAccounts); folded != total {
		t.Fatalf("folding changed the count from %d to %d", total, folded)
	}
	if !strings.Contains(m.View(), "▸ "+strings.ToUpper(provider)) {
		t.Fatal("folded header is not painted")
	}
	press("l")
	press("enter")
	if m.quitting || m.selectionCollapsed() {
		t.Fatal("enter on a folded group must open it, never launch")
	}
}

func TestUsageOrderAndManagerKeys(t *testing.T) {
	m := fleetModel(120, 40)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	m = next.(usageTableModel)
	if m.sortOrder != sortByReset {
		t.Fatalf("order=%d", m.sortOrder)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("w")})
	if got := next.(usageTableModel).chosenResult; got == nil || got.Action != ActionOpenManager {
		t.Fatalf("result=%+v", got)
	}
}

func TestUsageCursorIsVisibleWithoutColor(t *testing.T) {
	m := fleetModel(80, 30)
	marked := 0
	for _, line := range strings.Split(m.View(), "\n") {
		if strings.HasPrefix(line, "› ") {
			marked++
		}
	}
	if marked == 0 {
		t.Fatal("the selected account has no text marker")
	}
}

func TestRefreshSummarySkipsZerosAndLeadsWithFailures(t *testing.T) {
	inLocale(t, "pt-BR")
	got := refreshSummary(map[string]int{"updated": 10, "failed": 8}, time.Time{})
	if got != "8 com falha · 10 atualizadas" {
		t.Fatalf("summary=%q", got)
	}
}

func TestAccountPanelShowsPaceForecastAndTrend(t *testing.T) {
	inLocale(t, "pt-BR")
	SetUsageHistory(fakeHistory{})
	t.Cleanup(func() { SetUsageHistory(nil) })
	rows := fleetAccount("claude", "ia8", model.UsageLive, "", 0, fleetWindow("5h", "", 40, 150*time.Minute))
	entry := arrangeAccounts(rows, sortByAvailability, nil)[0]
	for _, width := range []int{30, 60} {
		text := strings.Join(accountPanel(entry, width, time.Now()), "\n")
		flat := strings.Join(strings.Fields(text), " ")
		for _, want := range []string{"40% livre", "ritmo +10 pts", "acaba em 1h30", "▆▅▃"} {
			if !strings.Contains(flat, want) {
				t.Errorf("width %d: missing %q\n%s", width, want, text)
			}
		}
	}
}

type fakeHistory struct{}

func (fakeHistory) Forecasts(_, _ string, now time.Time) map[string]quota.WindowForecast {
	at := now.Add(90 * time.Minute)
	return map[string]quota.WindowForecast{"/5h": {Status: quota.ForecastExhausts, ExhaustsAt: &at}}
}

func (fakeHistory) Trend(string, string, time.Time) map[string][]float64 {
	return map[string][]float64{"/5h": {70, 50, 30}}
}

func TestShortUntil(t *testing.T) {
	cases := map[time.Duration]string{
		137*time.Hour + 10*time.Minute: "5d17h", 170 * time.Minute: "2h50", 45 * time.Minute: "45m",
		48 * time.Hour: "2d", 65 * time.Minute: "1h05", 10 * time.Second: "<1m",
	}
	for left, want := range cases {
		if got := shortUntil(left); got != want {
			t.Errorf("%s: %q want %q", left, got, want)
		}
	}
}

func TestFitSummaryNeverCutsACountInHalf(t *testing.T) {
	full := "15 ready · 1 low · 1 without login"
	for width, want := range map[int]string{80: full, 20: "15 ready · 1 low", 9: "15 ready", 3: ""} {
		if got := fitSummary(full, width); got != want {
			t.Errorf("width %d: %q, want %q", width, got, want)
		}
	}
}
