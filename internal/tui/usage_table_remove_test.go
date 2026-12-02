package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func selectUsageRow(t *testing.T, m usageTableModel, provider, profile string) usageTableModel {
	t.Helper()
	for i, row := range m.filteredAccounts {
		if row.Provider == provider && row.Profile == profile {
			m.accountTable.SetCursor(i)
			return m
		}
	}
	t.Fatalf("row %s:%s not found in filtered accounts", provider, profile)
	return m
}

func pressUsageKey(t *testing.T, m usageTableModel, r rune) usageTableModel {
	t.Helper()
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	return res.(usageTableModel)
}

func TestUsageTableRemoveAccountRequiresConfirmation(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	profileDir := filepath.Join(dataDir, "profiles", "codex", "work")
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		t.Fatal(err)
	}

	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "codex", Profile: "work"},
			{Provider: "agy", Profile: "personal"},
		},
	}
	m := newUnifiedUsageModel(opts)

	m = selectUsageRow(t, m, "codex", "work")
	m = pressUsageKey(t, m, 'x')
	if m.modalMode != ModalConfirmRemoveAccount {
		t.Fatalf("expected remove confirmation modal, got %v", m.modalMode)
	}
	if !strings.Contains(m.View(), "Remover conta") {
		t.Fatalf("confirmation modal not rendered:\n%s", m.View())
	}

	m = pressUsageKey(t, m, 'n')
	if m.modalMode != ModalNone {
		t.Fatalf("expected modal closed after cancel, got %v", m.modalMode)
	}
	if _, err := os.Stat(profileDir); err != nil {
		t.Fatalf("profile removed despite cancel: %v", err)
	}

	m = selectUsageRow(t, m, "codex", "work")
	m = pressUsageKey(t, m, 'x')
	m = pressUsageKey(t, m, 'y')
	if _, err := os.Stat(profileDir); !os.IsNotExist(err) {
		t.Fatalf("expected profile directory removed, stat err=%v", err)
	}
	for _, row := range m.allAccounts {
		if row.Provider == "codex" && row.Profile == "work" {
			t.Fatalf("removed account still listed in table")
		}
	}
	if !strings.Contains(m.statusMsg, "removida") {
		t.Fatalf("expected success status, got %q", m.statusMsg)
	}
}

func TestUsageTableRemoveIgnoresUnconfiguredRow(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{
			{Provider: "cursor", Profile: "d", IsUnconfigured: true},
		},
	}
	m := newUnifiedUsageModel(opts)
	if len(m.filteredAccounts) == 0 {
		t.Fatal("expected unconfigured row in table")
	}
	m = pressUsageKey(t, m, 'x')
	if m.modalMode != ModalNone {
		t.Fatalf("unconfigured row must not open removal, got modal %v", m.modalMode)
	}
}
