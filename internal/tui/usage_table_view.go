package tui

import (
	"fmt"
	"github.com/IAPro-Community/nexus/internal/localization"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/charmbracelet/bubbles/table"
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

	tab1Label := localization.T("tui.usage.tabAccounts", map[string]any{"Count": len(m.filteredAccounts)})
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
	health := usageHealthSummary(m.allAccounts)
	healthSep := ""
	if health != "" {
		healthSep = "   "
		style := subStyle
		if strings.Contains(health, "esgotada") {
			style = warnStyle
		}
		health = style.Render(health)
	}
	tabsLine := clipToWidth(fmt.Sprintf("%s  %s  %s%s%s", tab1, tab2, filterHint, healthSep, health), availWidth)

	tableRows := tableBodyHeight(m.height)
	var tableContent string
	if m.activeTab == TabAccounts {
		tableContent = m.renderAccountTable(availWidth, tableRows)
	} else {
		tableContent = m.sessionTable.View()
	}

	var previewLine string
	if m.activeTab == TabAccounts {
		idx := m.accountTable.Cursor()
		if idx >= 0 && idx < len(m.filteredAccounts) {
			row := m.filteredAccounts[idx]
			if row.IsUnconfigured {
				previewLine = fmt.Sprintf("▶ ⏎/a adicionar perfil %s (nexus add %s <nome>)", row.Provider, row.Provider)
			} else {
				flagNote := m.execMode.String()
				if m.execMode == ModeYOLO && m.continueSession {
					flagNote = "YOLO+continue"
				} else if m.execMode == ModePlan && m.continueSession {
					flagNote = "Plan+continue"
				} else if m.continueSession {
					flagNote = "Safe+continue"
				}
				extra := ""
				// The preview names the tightest observed window, whatever its
				// duration is: a provider with only a 90-minute pool must not
				// be described as a 5-hour one.
				if tightest, ok := tightestObservedWindow(row.Windows); ok {
					extra = " · " + windowHeaderToken(tightest.Kind) + " " + tightest.Value
				}
				previewLine = fmt.Sprintf("▶ ⏎ %s:%s (%s)%s", row.Provider, row.Profile, flagNote, extra)
				if fresh := freshnessLine(row.SnapshotStatus, row.Source, row.FetchedAt); fresh != "" {
					candidate := previewLine + subStyle.Render(" · "+fresh)
					if lipgloss.Width(candidate) <= availWidth {
						previewLine = candidate
					}
				}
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
			previewLine = fmt.Sprintf("▶ ⏎ retomar %s (%s) · %s", id, sess.Provider, m.execMode.String())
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
	} else if availWidth < 90 {
		helpText = localization.T("tui.usage.keysCompact")
	}
	help := subStyle.Render(truncateRunes(helpText, availWidth))
	previewLine = clipToWidth(previewLine, availWidth)

	// Never clip preview/help: if the frame overruns, shrink the table body.
	body := lipgloss.JoinVertical(lipgloss.Left, header, tabsLine, tableContent, previewLine, help)
	if m.height > 0 && lipgloss.Height(body) > m.height {
		shrink := lipgloss.Height(body) - m.height
		tableRows = max(1, tableRows-shrink)
		if m.activeTab == TabAccounts {
			tableContent = m.renderAccountTable(availWidth, tableRows)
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

func (m usageTableModel) renderAccountTable(width, bodyRows int) string {
	cols := usageColumnsFor(width, m.filteredAccounts)
	colIDs := columnIDs(usageColumnSpecsFor(width, m.filteredAccounts))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).
		BorderStyle(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240")).BorderBottom(true)
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("57")).Bold(true)

	headerCells := make([]string, 0, len(cols))
	for _, c := range cols {
		headerCells = append(headerCells, renderTableCell(c.Title, c.Width, headerStyle))
	}
	header := lipgloss.JoinHorizontal(lipgloss.Top, headerCells...)

	cursor := m.accountTable.Cursor()
	if cursor < 0 && len(m.filteredAccounts) > 0 {
		cursor = 0
	}
	start, end := accountViewport(len(m.filteredAccounts), cursor, bodyRows)
	// A row exists per model group, so one account can legitimately appear
	// multiple times. Repeat rows render a compact group-only identity so the
	// table does not read as duplicated accounts.
	seenAccounts := make(map[string]bool, start)
	for i := 0; i < start; i++ {
		r := m.filteredAccounts[i]
		seenAccounts[r.Provider+":"+r.Profile] = true
	}
	lines := make([]string, 0, 1+(end-start))
	lines = append(lines, header)
	for i := start; i < end; i++ {
		row := m.filteredAccounts[i]
		key := row.Provider + ":" + row.Profile
		compact := seenAccounts[key]
		seenAccounts[key] = true
		cells := renderAccountCells(row, cols, colIDs, i+1, compact)
		line := lipgloss.JoinHorizontal(lipgloss.Top, cells...)
		if i == cursor {
			line = selectedStyle.Width(width).MaxWidth(width).Render(line)
		}
		lines = append(lines, clipToWidth(line, width))
	}
	// Pad empty viewport rows so preview/help stay pinned to the bottom.
	for len(lines)-1 < bodyRows {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func accountViewport(total, cursor, bodyRows int) (start, end int) {
	if total <= 0 || bodyRows <= 0 {
		return 0, 0
	}
	if bodyRows >= total {
		return 0, total
	}
	start = cursor - bodyRows/2
	if start < 0 {
		start = 0
	}
	end = start + bodyRows
	if end > total {
		end = total
		start = end - bodyRows
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

// columnIDs exposes the stable column identity next to the fitted columns.
func columnIDs(specs []colSpec) []string {
	ids := make([]string, 0, len(specs))
	for _, s := range specs {
		ids = append(ids, s.id)
	}
	return ids
}

// renderAccountCells draws one account row. Cells are matched by stable column
// id, never by the localized title: comparing titles made the whole row render
// empty under any language other than Portuguese.
func renderAccountCells(row UsageTableRow, cols []table.Column, ids []string, index int, compactIdentity bool) []string {
	accountWidth := 24
	idAt := func(i int) string {
		if i < len(ids) {
			return ids[i]
		}
		return ""
	}
	for i, c := range cols {
		if idAt(i) == "account" {
			accountWidth = c.Width
		}
	}
	star := ""
	if row.IsDefault {
		star = "★"
	}
	cells := make([]string, 0, len(cols))
	for i, c := range cols {
		id := idAt(i)
		switch {
		case id == "num":
			cells = append(cells, renderTableCell(strconv.Itoa(index), c.Width, lipgloss.NewStyle().Foreground(lipgloss.Color("242"))))
		case id == "prov":
			cells = append(cells, renderTableCell(formatProviderBadge(row.Provider), c.Width, lipgloss.NewStyle()))
		case id == "account":
			if compactIdentity {
				label := shortGroupLabel(row.Group)
				if label == "" {
					label = localization.T("tui.usage.sameAccount")
				}
				cells = append(cells, renderTableCell("↳ "+label, c.Width, lipgloss.NewStyle().Foreground(lipgloss.Color("242"))))
			} else {
				cells = append(cells, renderTableCell(formatAccountIdentity(row, accountWidth, star), c.Width, lipgloss.NewStyle()))
			}
		case id == "status":
			statusDisplay := row.Status
			if !row.FetchedAt.IsZero() && time.Since(row.FetchedAt) > staleQuotaAge {
				statusDisplay = statusDisplay + " · " + compactAge(row.FetchedAt)
			}
			cells = append(cells, renderTableCell(statusDisplay, c.Width, usageStatusStyle(row.Status)))
		case strings.HasPrefix(id, "win:"):
			value := "—"
			if cell, ok := observedWindowCell(row, windowColumnKind(id)); ok {
				value = cell.Value
			}
			cells = append(cells, renderTableCell(formatQuotaCell(value, c.Width, row.Status), c.Width, usageQuotaStyle(row.Status, value)))
		default:
			cells = append(cells, renderTableCell("", c.Width, lipgloss.NewStyle()))
		}
	}
	return cells
}

func renderTableCell(value string, width int, style lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	plain := truncateMiddle(value, width)
	inner := lipgloss.NewStyle().Width(width).MaxWidth(width).Inline(true).Render(plain)
	return style.Padding(0, 1).Render(inner)
}

func formatQuotaCell(raw string, width int, status string) string {
	if raw == "" || raw == "—" {
		return "—"
	}
	if width <= 0 || lipgloss.Width(raw) <= width {
		return raw
	}
	// For rate-limited accounts, the reset time is the most actionable signal.
	// Prefer keeping percent + reset and drop the bar when the column is tight.
	isRateLimited := status == "RATE LTD" || status == "RATE LIMITED"
	if idx := strings.Index(raw, " · "); idx > 0 {
		if isRateLimited {
			textReset := strings.TrimSpace(raw[idx+3:])
			percent := strings.TrimSpace(raw[:idx])
			if idx2 := strings.Index(percent, "] "); idx2 > 0 {
				percent = strings.TrimSpace(percent[idx2+2:])
			}
			keep := percent + " · " + textReset
			if lipgloss.Width(keep) <= width {
				return keep
			}
		}
		compact := strings.TrimSpace(raw[:idx])
		if lipgloss.Width(compact) <= width {
			return compact
		}
	}
	return truncateMiddle(raw, width)
}

func usageStatusStyle(status string) lipgloss.Style {
	switch status {
	case "ESGOTADA", "RATE LTD", "SEM QUOTA", "RATE LIMITED":
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	case "OK", "COM QUOTA":
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	case "ESTIMADA":
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))
	case "SEM DADOS", "OFF":
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	default:
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	}
}

func usageQuotaStyle(status, value string) lipgloss.Style {
	if quotaLooksExhausted(value) {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	}
	switch status {
	case "ESGOTADA", "RATE LTD", "SEM QUOTA", "RATE LIMITED":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	case "OK", "COM QUOTA":
		pct, ok := parseQuotaPercent(value)
		if ok && pct <= 30 {
			return lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
		}
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	case "ESTIMADA":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	}
}

func quotaLooksExhausted(value string) bool {
	trimmed := strings.TrimSpace(value)
	return strings.Contains(value, "  0%") || strings.Contains(value, " 0%") || strings.HasPrefix(trimmed, "0%")
}

func (m *usageTableModel) ensureQuotaModalCached() {
	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		return
	}
	row := m.filteredAccounts[idx]
	key := row.Provider + ":" + row.Profile
	if _, ok := m.cachedQuotaView[key]; ok {
		return
	}
	acc := m.options.Accounts[key]
	qv := profile.GetQuotaView(row.Provider, row.Profile, acc.Plan, acc.Email)
	if m.cachedQuotaView == nil {
		m.cachedQuotaView = map[string]quotaViewCache{}
	}
	m.cachedQuotaView[key] = quotaViewCache{view: qv, acc: acc}
}

func (m usageTableModel) renderQuotaModal(width int) (string, int) {
	// Width is content before padding/border. Keep the painted box on-screen.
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

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	subStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	accentStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	magentaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("213"))
	groupStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))

	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		return modalStyle.Render(localization.T("tui.usage.noAccountSelected") + "\n\n" + localization.T("tui.usage.pressEscBack")), 0
	}
	row := m.filteredAccounts[idx]
	if row.IsUnconfigured {
		return modalStyle.Render(localization.T("tui.usage.providerNoProfiles", map[string]any{
			"Provider": row.Provider, "Add": "nexus add " + row.Provider,
		}) + "\n\n" + localization.T("tui.usage.pressEscBack")), 0
	}

	key := row.Provider + ":" + row.Profile
	cached, ok := m.cachedQuotaView[key]
	if !ok {
		acc := m.options.Accounts[key]
		cached = quotaViewCache{
			view: profile.GetQuotaView(row.Provider, row.Profile, acc.Plan, acc.Email),
			acc:  acc,
		}
	}
	acc := cached.acc
	qv := cached.view

	var sb strings.Builder
	sb.WriteString(titleStyle.Render(localization.T("tui.usage.modalTitle", map[string]any{
		"Provider": row.Provider, "Profile": row.Profile,
	})) + "\n\n")
	// Label widths differ per language ("Conta"/"Account"/"Cuenta"), so the
	// value column is computed from the rendered labels instead of a fixed
	// width that only lines up in Portuguese.
	fieldLabels := []string{
		"tui.usage.modalAccount", "tui.usage.modalStatus",
		"tui.usage.modalQuota", "tui.usage.modalReading",
	}
	labelWidth := 0
	for _, key := range fieldLabels {
		if w := lipgloss.Width(localization.T(key) + ":"); w > labelWidth {
			labelWidth = w
		}
	}
	modalField := func(labelKey, value string) {
		label := localization.T(labelKey) + ":"
		fmt.Fprintf(&sb, " %s%s %s\n", label, strings.Repeat(" ", labelWidth-lipgloss.Width(label)), value)
	}
	modalField("tui.usage.modalAccount", accentStyle.Render(acc.Email)+" ("+magentaStyle.Render(acc.Plan)+")")
	modalField("tui.usage.modalStatus", acc.Status)

	// Color follows the structured reasons, not the label text: the label is
	// localized and must never drive behavior.
	availColor := "42"
	if qv.AvailReasons.UnknownQuota {
		availColor = "214"
	} else if !qv.IsAvailable() {
		availColor = "196"
	}
	availStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(availColor))
	modalField("tui.usage.modalQuota", availStyle.Render(localization.T(qv.AvailabilityLabelKey())))
	modalField("tui.usage.modalReading", subStyle.Render(freshnessLine(qv.Status, qv.Source, qv.FetchedAt)))
	sb.WriteString("\n")

	sb.WriteString(accentStyle.Render(localization.T("tui.usage.modalModels")) + "\n")
	hasWindows := false
	for _, group := range qv.ModelGroups {
		if qv.HasMultipleGroups() && group.Name != "" {
			fmt.Fprintf(&sb, "\n  %s\n", groupStyle.Render(group.Name+":"))
		}
		for _, w := range group.Windows {
			hasWindows = true
			// The modal is the detailed surface: it names every observed
			// window and its duration, and states the absence of a
			// measurement instead of drawing a bar for it.
			cell := newWindowCell(w, qv.Status, time.Now())
			fmt.Fprintf(&sb, "  %s: %s\n", windowDetailLabel(cell.Kind), cell.Value)
			if line := formatResetLine(cell.ResetDesc); line != "" {
				sb.WriteString(subStyle.Render(fmt.Sprintf("                  %s\n", line)))
			}
		}
	}
	if !hasWindows {
		sb.WriteString(subStyle.Render(localization.T("tui.usage.noDataWaiting") + "\n"))
	}
	sb.WriteString("\n")
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	available := max(1, m.height-5)
	maxScroll := max(0, len(lines)-available)
	start := min(m.quotaScroll, maxScroll)
	end := min(len(lines), start+available)
	body := strings.Join(lines[start:end], "\n")
	body += "\n" + subStyle.Render(localization.T("tui.usage.quotaScrollHelp"))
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
