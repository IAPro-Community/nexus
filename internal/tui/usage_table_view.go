package tui

import (
	"fmt"
	"github.com/IAPro-Community/nexus/internal/localization"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/charmbracelet/lipgloss"
)

// View-only rendering for the existing usageTableModel.
// State transitions, terminal events, sorting and quota semantics remain unchanged.
func (m usageTableModel) View() string {
	if m.quitting {
		return ""
	}

	availWidth := m.width
	if availWidth < 40 {
		availWidth = 40
	}

	if m.modalMode == ModalQuotaDetails {
		view, _ := m.renderQuotaModal(availWidth)
		return view
	}
	if m.modalMode == ModalAddProfile {
		return m.renderAddProfileModal(availWidth)
	}
	if m.modalMode == ModalConfirmRemoveAccount {
		return m.renderRemoveAccountModal(availWidth)
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	accentStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	warnStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))
	planStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213"))

	cwd := m.options.Workspace
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	wsBasename := filepath.Base(cwd)

	safePill := subStyle.Render("1 Safe")
	yoloPill := subStyle.Render("2 YOLO")
	planPill := subStyle.Render("3 Plan")
	switch m.execMode {
	case ModeSafe:
		safePill = accentStyle.Render("●1 Safe")
	case ModeYOLO:
		yoloPill = warnStyle.Render("●2 YOLO")
	case ModePlan:
		planPill = planStyle.Render("●3 Plan")
	}
	contPill := subStyle.Render(localization.T("tui.usage.continueOffShort"))
	if m.continueSession {
		contPill = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42")).Render(localization.T("tui.usage.continueOnShort"))
	}

	headerLeft := fmt.Sprintf("%s %s  %s %s %s  %s",
		titleStyle.Render("Nexus"),
		subStyle.Render("v"+buildinfo.Version),
		safePill, yoloPill, planPill, contPill)
	headerRight := subStyle.Render("~/" + wsBasename)
	gap := availWidth - lipgloss.Width(headerLeft) - lipgloss.Width(headerRight)
	header := headerLeft + strings.Repeat(" ", max(1, gap)) + headerRight
	header = clipToWidth(header, availWidth)

	accountTotal, _ := countStates(m.filteredAccounts)
	tab1Label := localization.T("tui.usage.tabAccounts", map[string]any{"Count": accountTotal})
	tab2Label := localization.T("tui.usage.tabSessions", map[string]any{"Count": len(m.filteredSessions)})
	tab1 := subStyle.Render(tab1Label)
	tab2 := subStyle.Render(tab2Label)
	if m.activeTab == TabAccounts {
		tab1 = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("57")).Render(" " + tab1Label + " ")
	} else {
		tab2 = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("57")).Render(" " + tab2Label + " ")
	}
	filterHint := subStyle.Render(localization.T("tui.usage.filterHint"))
	if m.filter.Focused() {
		filterHint = m.filter.View()
	}
	health := fitSummary(usageHealthSummary(m.allAccounts), availWidth-lipgloss.Width(tab1+tab2+filterHint)-7)
	healthSep := ""
	if health != "" {
		healthSep = "   "
		style := subStyle
		if _, states := countStates(m.filteredAccounts); states[quota.StateExhausted]+states[quota.StateLimited]+states[quota.StateLoginRequired] > 0 {
			style = warnStyle
		}
		health = style.Render(health)
	}
	tabsLine := clipToWidth(fmt.Sprintf("%s  %s  %s%s%s", tab1, tab2, filterHint, healthSep, health), availWidth)

	tableRows := tableBodyHeight(m.height)
	var tableContent string
	if m.activeTab == TabAccounts {
		tableContent = m.renderAccounts(availWidth, tableRows+tableHeaderLines)
	} else {
		tableContent = m.sessionTable.View()
	}

	var previewLine string
	if m.activeTab == TabAccounts {
		idx := m.accountTable.Cursor()
		if idx >= 0 && idx < len(m.filteredAccounts) {
			row := m.filteredAccounts[idx]
			switch {
			case row.Collapsed:
				previewLine = localization.T("tui.usage.previewExpand", map[string]any{"Provider": row.Provider})
			case row.IsUnconfigured:
				previewLine = localization.T("tui.usage.previewAdd", map[string]any{"Provider": row.Provider})
			default:
				flagNote := m.execMode.String()
				if m.execMode == ModeYOLO && m.continueSession {
					flagNote = "YOLO+continue"
				} else if m.execMode == ModePlan && m.continueSession {
					flagNote = "Plan+continue"
				} else if m.continueSession {
					flagNote = "Safe+continue"
				}
				previewLine = localization.T("tui.usage.previewLaunch", map[string]any{"Key": row.Provider + ":" + row.Profile, "Mode": flagNote})
				if row.ResetsSoon {
					candidate := previewLine + accentStyle.Render(" · ↻ "+localization.T("tui.usage.resetsSoon"))
					if lipgloss.Width(candidate) <= availWidth {
						previewLine = candidate
					}
				}
			}
		}
	} else {
		idx := m.sessionTable.Cursor()
		if idx >= 0 && idx < len(m.filteredSessions) {
			sess := m.filteredSessions[idx]
			id := sess.ID
			if len(id) > 8 {
				id = id[:8]
			}
			previewLine = localization.T("tui.usage.previewResume", map[string]any{"ID": id, "Provider": sess.Provider, "Mode": m.execMode.String()})
		}
	}

	status := ""
	if m.loadingQuotas || m.loadingSessions || len(m.refreshing) > 0 {
		frames := []string{"⠋", "⠙", "⠹", "⠸"}
		spin := frames[m.spinFrame%len(frames)]
		parts := []string{}
		if m.loadingQuotas {
			parts = append(parts, localization.T("tui.usage.loadingQuotas"))
		}
		if m.loadingSessions {
			parts = append(parts, localization.T("tui.usage.loadingSessions"))
		}
		if n := len(m.refreshing); n > 0 {
			parts = append(parts, localization.T("tui.usage.loadingRefresh", map[string]any{"Count": n}))
		}
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true).Render(
			fmt.Sprintf("%s %s…", spin, strings.Join(parts, "+")),
		)
	} else if m.statusMsg != "" {
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true).Render(m.statusMsg)
	}
	if status != "" {
		previewLine = previewLine + "  " + status
	}

	helpText := localization.T("tui.usage.keysMain")
	if m.filter.Focused() {
		helpText = localization.T("tui.usage.keysFilter")
	} else if m.activeTab == TabAccounts && m.accountTable.Cursor() >= 0 && m.accountTable.Cursor() < len(m.filteredAccounts) && m.filteredAccounts[m.accountTable.Cursor()].IsUnconfigured {
		helpText = localization.T("tui.usage.keysUnconfigured")
	} else if lipgloss.Width(helpText) > availWidth {
		helpText = localization.T("tui.usage.keysCompact")
		if lipgloss.Width(helpText) > availWidth {
			helpText = localization.T("tui.usage.keysTiny")
		}
	}
	help := subStyle.Render(truncateRunes(helpText, availWidth))
	previewLine = clipToWidth(previewLine, availWidth)

	// Never clip preview/help: if the frame overruns, shrink the table body.
	body := lipgloss.JoinVertical(lipgloss.Left, header, tabsLine, tableContent, previewLine, help)
	if m.height > 0 && lipgloss.Height(body) > m.height {
		shrink := lipgloss.Height(body) - m.height
		tableRows = max(1, tableRows-shrink)
		if m.activeTab == TabAccounts {
			tableContent = m.renderAccounts(availWidth, tableRows+tableHeaderLines)
		}
		body = lipgloss.JoinVertical(lipgloss.Left, header, tabsLine, tableContent, previewLine, help)
	}
	return fitViewToTerminal(body, availWidth, m.height)
}

func clipToWidth(s string, width int) string {
	if width <= 0 || lipgloss.Width(s) <= width {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(width).Inline(true).Render(s)
}

func fitViewToTerminal(content string, width, height int) string {
	lines := strings.Split(content, "\n")
	if width > 0 {
		for i, line := range lines {
			if lipgloss.Width(line) > width {
				lines[i] = clipToWidth(line, width)
			}
		}
	}
	if height > 0 && len(lines) > height {
		// Prefer keeping the last two chrome lines (preview + help) when possible.
		if height >= 2 && len(lines) >= 2 {
			kept := make([]string, 0, height)
			bodyBudget := height - 2
			if bodyBudget > len(lines)-2 {
				bodyBudget = len(lines) - 2
			}
			kept = append(kept, lines[:bodyBudget]...)
			kept = append(kept, lines[len(lines)-2], lines[len(lines)-1])
			lines = kept
		} else {
			lines = lines[:height]
		}
	}
	content = strings.Join(lines, "\n")
	if height > 0 {
		if extra := height - len(lines); extra > 0 {
			content += strings.Repeat("\n", extra)
		}
	}
	return content
}

// renderAccounts paints exactly height lines: the list, plus the panel of the
// selected account beside or below it when the terminal has room.
func (m usageTableModel) renderAccounts(width, height int) string {
	now := time.Now()
	height = max(1, height)
	cursor := m.accountTable.Cursor()
	hasSelection := cursor >= 0 && cursor < len(m.filteredAccounts)
	side := width >= usageSideWidth && hasSelection
	listWidth, listHeight, panelWidth := width, height, 0
	var panel []string
	if side {
		panelWidth = min(60, width*36/100)
		listWidth = width - panelWidth - 3
	}
	list := m.accountLines(newListLayout(listWidth, width >= usageBarWidth, m.filteredAccounts), now)
	if side {
		panel = accountPanel(m.filteredAccounts[cursor], panelWidth, now)
	} else if hasSelection && width >= usageBarWidth && m.height >= usagePanelBelow {
		// The list has priority: the panel takes what is left, up to a third.
		if room := max(height/3, height-len(list)-1); room >= 4 {
			panel = accountPanel(m.filteredAccounts[cursor], width-2, now)
			panel = panel[:min(len(panel), room)]
			listHeight = height - len(panel) - 1
		}
	}
	lines := viewportLines(list, cursor, listHeight)
	for len(lines) < listHeight {
		lines = append(lines, "")
	}
	divider := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	if side {
		for i := range lines {
			text := ""
			if i < len(panel) {
				text = clipToWidth(panel[i], panelWidth)
			}
			lines[i] += strings.Repeat(" ", max(0, listWidth-lipgloss.Width(lines[i]))) + divider.Render(" │ ") + text
		}
		return strings.Join(lines, "\n")
	}
	if len(panel) > 0 {
		lines = append(lines, divider.Render(strings.Repeat("─", width)))
		for _, line := range panel {
			lines = append(lines, clipToWidth("  "+line, width))
		}
	}
	return strings.Join(lines, "\n")
}

// renderQuotaModal shows the full account panel with scroll, for terminals
// where the side panel does not fit.
func (m usageTableModel) renderQuotaModal(width int) (string, int) {
	boxWidth := width - 6
	if boxWidth < 24 {
		boxWidth = max(10, width-2)
	}
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("39")).
		Width(boxWidth).
		MaxWidth(width).
		Padding(1, 1)
	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		return modalStyle.Render(localization.T("tui.usage.noAccountSelected") + "\n\n" + localization.T("tui.usage.pressEscBack")), 0
	}
	row := m.filteredAccounts[idx]
	lines := accountPanel(row, max(10, boxWidth-2), time.Now())
	if !row.IsUnconfigured {
		lines[0] = lipgloss.NewStyle().Bold(true).Render(localization.T("tui.usage.modalTitle", map[string]any{"Provider": row.Provider, "Profile": row.Profile}))
	}
	available := max(1, m.height-5)
	maxScroll := max(0, len(lines)-available)
	start := min(m.quotaScroll, maxScroll)
	end := min(len(lines), start+available)
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Render(localization.T("tui.usage.quotaScrollHelp"))
	body := strings.Join(lines[start:end], "\n") + "\n" + help
	return fitViewToTerminal(modalStyle.Render(body), width, m.height), maxScroll
}

func (m usageTableModel) renderAddProfileModal(width int) string {
	boxWidth := width - 6
	if boxWidth < 36 {
		boxWidth = max(20, width-2)
	}
	if boxWidth > 64 {
		boxWidth = 64
	}
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("39")).
		Width(boxWidth).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	accentStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))

	var sb strings.Builder
	sb.WriteString(titleStyle.Render(localization.T("tui.usage.addTitle")+" "+accentStyle.Render(m.addProfileProvider)) + "\n\n")
	sb.WriteString(localization.T("tui.usage.addPrompt", map[string]any{"Provider": accentStyle.Render(m.addProfileProvider)}) + "\n")
	sb.WriteString(subStyle.Render(localization.T("tui.usage.addDefaultHint")) + "\n\n")
	sb.WriteString(m.addProfileInput.View() + "\n\n")
	sb.WriteString(subStyle.Render(localization.T("tui.usage.addConfirm")))

	rendered := modalStyle.Render(sb.String())
	return fitViewToTerminal(rendered, width, m.height)
}
