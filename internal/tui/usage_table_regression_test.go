package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	tea "github.com/charmbracelet/bubbletea"
)

// printUsageTable is the `nexus usage` non-TTY output. The layout used to be
// built without the leading %, so fmt printed the format string verbatim and
// appended %!(EXTRA ...) for every argument, corrupting the whole table.
func TestPrintUsageTableNonTTYOutputIsClean(t *testing.T) {
	rows := []UsageTableRow{{
		Provider: "codex", Profile: "work", Account: "dev@example.com", Plan: "Pro",
		Windows:   []UsageWindowCell{{Kind: "window_90m", Value: "[███████░] 75%", Percent: windowPct(75)}},
		Status:    "OK",
		FetchedAt: time.Now(),
	}}
	unconfigured := []InstalledProviderInfo{{
		ID: "cursor", Name: "Cursor CLI", Version: "2026.08.11", Installed: true,
	}}

	out := capturePrinted(t, "en", func() { printUsageTable(rows, unconfigured) })

	for _, forbidden := range []string{"%!(EXTRA", "%!", "-10.10s", "-20.20s", "-30.30s"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("non-TTY output contains fmt artifact %q:\n%s", forbidden, out)
		}
	}
	for _, want := range []string{"codex", "work", "dev@example.com", "75%", "OK", "Cursor CLI 2026.08.11"} {
		if !strings.Contains(out, want) {
			t.Errorf("non-TTY output missing data %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "90") {
		t.Errorf("non-TTY output missing the 90-minute window column:\n%s", out)
	}
	// One line per data row plus the header line: the layout must not swallow
	// arguments into the header line.
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected title, header and data lines, got %d:\n%s", len(lines), out)
	}
}

// A refresh that observes a new duration (zero windows -> 90m) grows the
// column set. setAccountRows used to swap rows without the matching columns,
// and bubbles' renderRow indexes cols[i] per row cell, panicking on the
// extra cell.
func TestSetAccountRowsGrowsWindowColumnsWithoutPanic(t *testing.T) {
	remaining := 75.0
	view := quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID: "codex", ProfileID: "synthetic", Status: model.UsageLive,
		Source: model.SourceOfficialAPI, FetchedAt: time.Now(),
		Windows: []model.UsageWindow{{Kind: "window_90m", Group: "claude_gpt", RemainingPercent: &remaining}},
	}, "", "")
	fresh := BuildUsageRowsForTest("codex", "synthetic", view, model.AccountInfo{Authenticated: true, Health: model.HealthHealthy}, nil)

	m := newUnifiedUsageModel(UnifiedUsageOptions{
		Rows: []UsageTableRow{{
			Provider: "codex", Profile: "synthetic", Status: "SEM DADOS",
		}},
		ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "synthetic"}},
	})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("refresh from zero windows to 90m panicked: %v", r)
		}
	}()
	res, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	m = res.(usageTableModel)
	updated, _ := m.Update(quotasLoadedMsg{
		rows:        fresh,
		requestedAt: time.Now(),
	})
	m = updated.(usageTableModel)

	cols := usageColumnsFor(120, m.filteredAccounts)
	hasWindow := false
	for _, c := range cols {
		if strings.Contains(c.Title, "90") {
			hasWindow = true
		}
	}
	if !hasWindow {
		t.Fatalf("90m window column missing after refresh: %+v", cols)
	}
	rows := toUsageTableRowsForWidth(m.filteredAccounts, 120)
	if len(rows) == 0 {
		t.Fatal("no rendered rows after refresh")
	}
	for i, row := range rows {
		if len(row) != len(cols) {
			t.Fatalf("row %d cells=%d cols=%d", i, len(row), len(cols))
		}
	}
	out := m.View()
	if !strings.Contains(out, "75%") {
		t.Fatalf("rendered view missing 90m value:\n%s", out)
	}
}
