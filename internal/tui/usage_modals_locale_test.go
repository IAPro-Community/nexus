package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Both modals used to be hardcoded Portuguese, including the labels of a
// money/quota screen. The catalog keeps the Portuguese text and translates
// the rest; the alignment helper keeps the value column stable per language.
func TestQuotaAndAddProfileModalsFollowTheLocale(t *testing.T) {
	opts := UnifiedUsageOptions{
		Rows: []UsageTableRow{{
			Provider: "codex", Profile: "work", Account: "work@example.com",
			Status: "OK", Windows: []UsageWindowCell{{Kind: "5h", Value: "80%", Percent: windowPct(80)}, {Kind: "weekly", Value: "70%", Percent: windowPct(70)}},
		}},
	}

	cases := []struct {
		locale, title, accountLabel, statusLabel, quotaLabel, readingLabel, models string
		addTitle, addPrompt, addHint, addConfirm                                   string
	}{
		{
			"pt-BR", "Limites & Quota", "Conta", "Status", "Quota", "Leitura",
			"MODELOS & CAPACIDADE", "Configurar Provedor", "Informe o nome do novo perfil",
			"Enter vazio usa", "confirmar e autenticar",
		},
		{
			"en", "Limits & Quota", "Account", "Status", "Quota", "Reading",
			"MODELS & CAPACITY", "Configure Provider", "Enter the new profile name",
			"empty Enter uses", "confirm and authenticate",
		},
		{
			"es", "Límites y cuota", "Cuenta", "Estado", "Cuota", "Lectura",
			"MODELOS Y CAPACIDAD", "Configurar proveedor", "Indica el nombre del nuevo perfil",
			"Enter vacío usa", "confirmar y autenticar",
		},
	}

	for _, tc := range cases {
		t.Run(tc.locale, func(t *testing.T) {
			useLocale(t, tc.locale)

			m := newUnifiedUsageModel(opts)
			res, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			m = res.(usageTableModel)

			res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
			m = res.(usageTableModel)
			if m.modalMode != ModalQuotaDetails {
				t.Fatalf("expected quota modal, mode=%v", m.modalMode)
			}
			modal := m.View()
			for _, want := range []string{
				tc.title, tc.accountLabel + ":", tc.statusLabel + ":", tc.quotaLabel + ":",
				tc.readingLabel + ":", tc.models,
			} {
				if !strings.Contains(modal, want) {
					t.Fatalf("%s: quota modal missing %q:\n%s", tc.locale, want, modal)
				}
			}

			res, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			m = res.(usageTableModel)

			res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
			m = res.(usageTableModel)
			if m.modalMode != ModalAddProfile {
				t.Fatalf("%s: expected add-profile modal, mode=%v", tc.locale, m.modalMode)
			}
			add := m.View()
			for _, want := range []string{tc.addTitle, tc.addPrompt, tc.addHint, tc.addConfirm} {
				if !strings.Contains(add, want) {
					t.Fatalf("%s: add-profile modal missing %q:\n%s", tc.locale, want, add)
				}
			}
		})
	}
}
