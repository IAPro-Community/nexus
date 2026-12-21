package tui

import (
	"github.com/IAPro-Community/nexus/internal/localization"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/charmbracelet/lipgloss"
)

// removeAccount deletes a configured profile and drops it from the open table.
func (m *usageTableModel) removeAccount(row UsageTableRow) {
	if err := profile.Delete(row.Provider, row.Profile); err != nil {
		m.statusMsg = localization.T("tui.usage.removeFailed", map[string]any{
			"Key": row.Provider + ":" + row.Profile, "Error": err.Error(),
		})
		return
	}

	key := row.Provider + ":" + row.Profile
	if m.removedProfiles == nil {
		m.removedProfiles = make(map[string]bool)
	}
	m.removedProfiles[key] = true
	delete(m.cachedQuotaView, key)
	delete(m.refreshing, key)
	delete(m.options.Accounts, key)
	delete(m.latestReadAt, key)
	delete(m.manualReads, key)
	delete(m.rowsAcceptedAt, key)

	accounts := make([]UsageTableRow, 0, len(m.allAccounts))
	for _, acc := range m.allAccounts {
		if !acc.IsUnconfigured && acc.Provider == row.Provider && acc.Profile == row.Profile {
			continue
		}
		accounts = append(accounts, acc)
	}
	m.allAccounts = accounts

	profiles := make([]model.Profile, 0, len(m.options.ProfilesToLoad))
	for _, p := range m.options.ProfilesToLoad {
		if p.Provider == row.Provider && p.Name == row.Profile {
			continue
		}
		profiles = append(profiles, p)
	}
	m.options.ProfilesToLoad = profiles

	m.refreshFilteredAccounts()
	m.statusMsg = localization.T("tui.usage.removeSuccess", map[string]any{"Key": row.Provider + ":" + row.Profile})
}

func (m usageTableModel) renderRemoveAccountModal(width int) string {
	boxWidth := width - 6
	if boxWidth < 36 {
		boxWidth = max(20, width-2)
	}
	if boxWidth > 64 {
		boxWidth = 64
	}
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("208")).
		Width(boxWidth).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	accentStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))

	account := m.removeAccountRow.Provider + ":" + m.removeAccountRow.Profile

	var sb strings.Builder
	sb.WriteString(titleStyle.Render(localization.T("tui.usage.removeTitle")+" "+accentStyle.Render(account)) + "\n\n")
	sb.WriteString(localization.T("tui.usage.removeWarning") + "\n\n")
	sb.WriteString(subStyle.Render(localization.T("tui.usage.confirmYesNo")))

	rendered := modalStyle.Render(sb.String())
	return fitViewToTerminal(rendered, width, m.height)
}
