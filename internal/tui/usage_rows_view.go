package tui

import (
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/charmbracelet/lipgloss"
)

const (
	usageSideWidth    = 140 // list and panel side by side
	usageBarWidth     = 100 // bars allowed
	usageStackedWidth = 70  // below it each account takes two lines
	usagePanelBelow   = 26  // minimum height for the panel under the list

	windowLabelWidth   = 4
	windowPercentWidth = 6
	windowResetWidth   = 8
	maxBarWidth        = 10
	minBarWidth        = 4
)

// usageLine is one painted line and the entry it belongs to (-1 for headers).
type usageLine struct {
	entry int
	text  string
}

// listLayout distributes the width by priority: state, percentage, reset, bar
// and only then the e-mail.
type listLayout struct {
	width   int
	name    int
	state   int
	email   int
	bar     int
	kinds   []string
	stacked bool
}

func newListLayout(width int, bars bool, entries []UsageTableRow) listLayout {
	l := listLayout{width: width, name: 8, stacked: width < usageStackedWidth}
	groups := []UsageTableRow{}
	email := 0
	for _, entry := range entries {
		if entry.IsUnconfigured || entry.Collapsed {
			continue
		}
		if trustworthy(rowState(entry)) {
			groups = append(groups, entry.Groups...)
		}
		email = max(email, lipgloss.Width(entry.Account))
		for i := range entry.Groups {
			l.name = max(l.name, lipgloss.Width(entryName(entry, i)))
		}
	}
	_, states := countStates(entries)
	l.state = lipgloss.Width(localization.T("tui.usage.stateReading"))
	for state := range states {
		l.state = max(l.state, lipgloss.Width(stateLabel(state)))
	}
	l.name = min(l.name, 24)
	segment := windowLabelWidth + windowPercentWidth + windowResetWidth
	left := width - 2 - l.name - 1 - l.state - 1
	if l.stacked {
		left = width - 4
	}
	l.kinds = observedWindowKinds(groups)
	if fit := max(1, left/segment); len(l.kinds) > fit {
		l.kinds = l.kinds[:fit]
	}
	if len(l.kinds) == 0 {
		return l
	}
	left -= segment * len(l.kinds)
	if bar := left/len(l.kinds) - 1; bars && bar >= minBarWidth {
		l.bar = min(bar, maxBarWidth)
		left -= (l.bar + 1) * len(l.kinds)
	}
	if email = min(email, 32); !l.stacked && email > 0 && left > 14 {
		l.email = min(email, left-1)
	}
	return l
}

// painter drops color on the selected line, which has its own background.
type painter struct{ plain bool }

func (p painter) paint(text, color string, bold bool) string {
	if p.plain || color == "" {
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(bold).Render(text)
}

func fitCell(text string, width int) string {
	text = truncateMiddle(text, width)
	return text + strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
}

func stateLabel(state quota.AccountState) string {
	return localization.T("tui.usage.state." + string(state))
}

func stateColor(state quota.AccountState) string {
	switch state {
	case quota.StateReady:
		return "42"
	case quota.StateAttention, quota.StateStale:
		return "214"
	case quota.StateLimited, quota.StateExhausted, quota.StateLoginRequired:
		return "203"
	default:
		return "245"
	}
}

func percentColor(percent float64) string {
	switch {
	case percent <= 0:
		return "203"
	case percent < quota.NearLimitPercent:
		return "214"
	default:
		return "42"
	}
}

func entryName(entry UsageTableRow, group int) string {
	label := ""
	if len(entry.Groups) > 1 {
		label = shortGroupLabel(entry.Groups[group].Group)
	}
	if group > 0 {
		return "    ↳ " + label
	}
	name := "  " + entry.Profile
	if entry.IsDefault {
		name = "★ " + entry.Profile
	}
	if label != "" {
		name += " · " + label
	}
	return name
}

func (m usageTableModel) accountLines(layout listLayout, now time.Time) []usageLine {
	lines := []usageLine{}
	cursor := m.accountTable.Cursor()
	for i, entry := range m.filteredAccounts {
		if i == 0 || m.filteredAccounts[i-1].Provider != entry.Provider {
			header := i
			if !entry.Collapsed {
				header = -1
			}
			text := providerHeader(m.filteredAccounts[i:], painter{plain: entry.Collapsed && i == cursor})
			lines = append(lines, usageLine{header, m.markSelected(text, entry.Collapsed && i == cursor, layout.width)})
		}
		if entry.Collapsed {
			continue
		}
		for _, text := range entryLines(entry, layout, painter{plain: i == cursor}, m.refreshing[profileKey(entry.Provider, entry.Profile)], now) {
			lines = append(lines, usageLine{i, m.markSelected(text, i == cursor, layout.width)})
		}
	}
	return lines
}

// markSelected keeps a visible marker besides the background, so the cursor
// survives NO_COLOR.
func (m usageTableModel) markSelected(text string, selected bool, width int) string {
	if !selected {
		return clipToWidth("  "+text, width)
	}
	text = clipToWidth("› "+text, width)
	return lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("57")).Bold(true).Width(width).Render(text)
}

func providerHeader(entries []UsageTableRow, p painter) string {
	provider, fold := entries[0].Provider, "▾"
	group := []UsageTableRow{}
	for _, entry := range entries {
		if entry.Provider != provider {
			break
		}
		group = append(group, entry)
	}
	if entries[0].Collapsed {
		fold = "▸"
	}
	text := p.paint(fold+" "+strings.ToUpper(provider), "39", true)
	total, states := countStates(group)
	if total == 0 {
		return text
	}
	parts := []string{countText("groupAccounts", total)}
	if ready := states[quota.StateReady]; ready > 0 {
		parts = append(parts, countText("count.ready", ready))
	}
	if best, ok := bestAccount(group); ok && total > 1 {
		parts = append(parts, localization.T("tui.usage.groupBest", map[string]any{"Profile": best.Profile}))
	}
	return text + p.paint("  "+strings.Join(parts, " · "), "245", false)
}

// bestAccount ignores the chosen sort order: "best" always means availability.
func bestAccount(entries []UsageTableRow) (UsageTableRow, bool) {
	var best UsageTableRow
	found := false
	for _, entry := range entries {
		for _, account := range entry.members() {
			if account.IsUnconfigured || !rowState(account).Usable() {
				continue
			}
			if !found || accountBefore(account, best, sortByAvailability) {
				best, found = account, true
			}
		}
	}
	return best, found
}

func entryLines(entry UsageTableRow, l listLayout, p painter, refreshing bool, now time.Time) []string {
	if entry.IsUnconfigured {
		return []string{p.paint("  "+entry.Account+" · "+localization.T("tui.usage.addProfileHint"), "245", false)}
	}
	state := rowState(entry)
	label, color := stateLabel(state), stateColor(state)
	if refreshing {
		label, color = localization.T("tui.usage.stateReading"), "39"
	}
	lines := []string{}
	for i, group := range entry.Groups {
		name := p.paint(fitCell(entryName(entry, i), l.name), "", false)
		status := strings.Repeat(" ", l.state)
		if i == 0 {
			status = p.paint(fitCell(label, l.state), color, true)
		}
		var detail string
		if trustworthy(state) {
			detail = windowSegments(group, l, p, now)
		} else if i > 0 {
			break
		} else {
			detail = p.paint(stateDetail(entry), "245", false)
		}
		if l.stacked {
			if i == 0 {
				lines = append(lines, name+" "+status)
			} else {
				lines = append(lines, name)
			}
			lines = append(lines, "  "+detail)
			continue
		}
		email := ""
		if l.email > 0 {
			if i == 0 {
				email = p.paint(fitCell(entry.Account, l.email), "245", false) + " "
			} else {
				email = strings.Repeat(" ", l.email+1)
			}
		}
		if !trustworthy(state) {
			email = ""
		}
		lines = append(lines, name+" "+status+" "+email+detail)
	}
	return lines
}

// trustworthy reports whether the percentages still describe the account.
func trustworthy(state quota.AccountState) bool {
	switch state {
	case quota.StateStale, quota.StateLoginRequired, quota.StateNoData:
		return false
	default:
		return true
	}
}

func windowSegments(group UsageTableRow, l listLayout, p painter, now time.Time) string {
	parts := make([]string, 0, len(l.kinds))
	size := windowLabelWidth + windowPercentWidth + windowResetWidth
	if l.bar > 0 {
		size += l.bar + 1
	}
	for _, kind := range l.kinds {
		cell, ok := observedWindowCell(group, kind)
		if !ok {
			parts = append(parts, strings.Repeat(" ", size))
			continue
		}
		parts = append(parts, windowSegment(cell, group.SnapshotStatus, l.bar, size, p, now))
	}
	return strings.TrimRight(strings.Join(parts, ""), " ")
}

func windowSegment(cell UsageWindowCell, snapshotStatus string, bar, size int, p painter, now time.Time) string {
	token := strings.ToLower(windowHeaderToken(cell.Kind))
	if minutes, ok := windowDurationMinutes(cell.Kind); ok {
		token = strconv.Itoa(minutes) + "m"
	}
	label := fitCell(token, windowLabelWidth-1) + " "
	if state := windowState(cell, now); state != windowMeasured || cell.Percent == nil {
		text := cell.Value
		if state != windowMeasured {
			text = windowStateLabel(state)
		}
		return p.paint(label+fitCell(text, size-windowLabelWidth-1)+" ", "245", false)
	}
	percent := *cell.Percent
	color := percentColor(percent)
	drawn := ""
	if bar > 0 {
		drawn = p.paint(quotaBar(percent, bar)+" ", color, false)
	}
	number := strconv.Itoa(int(percent+0.5)) + "%"
	if strings.EqualFold(snapshotStatus, "ESTIMATED") {
		number = "~" + number
	}
	return p.paint(label, "245", false) + drawn +
		p.paint(fitCell(number, windowPercentWidth), color, true) +
		p.paint(fitCell(shortReset(cell, now), windowResetWidth-1)+" ", "245", false)
}

// shortReset is the time left in at most seven columns.
func shortReset(cell UsageWindowCell, now time.Time) string {
	if cell.NotStarted {
		return localization.T("tui.usage.notStartedShort")
	}
	if cell.ResetTime != nil {
		return shortUntil(cell.ResetTime.Sub(now))
	}
	if reset := compactResetDescAt(cell.ResetDesc, now); reset != "?" {
		return strings.ReplaceAll(reset, " ", "")
	}
	return "—"
}

// shortUntil folds long waits into days: 137h 10m reads as 5d17h.
func shortUntil(left time.Duration) string {
	minutes := int(left.Round(time.Minute) / time.Minute)
	if minutes < 1 {
		return "<1m"
	}
	days, hours, mins := minutes/1440, minutes%1440/60, minutes%60
	switch {
	case days > 0 && hours > 0:
		return strconv.Itoa(days) + "d" + strconv.Itoa(hours) + "h"
	case days > 0:
		return strconv.Itoa(days) + "d"
	case hours > 0 && mins > 0:
		return strconv.Itoa(hours) + "h" + strconv.Itoa(mins/10) + strconv.Itoa(mins%10)
	case hours > 0:
		return strconv.Itoa(hours) + "h"
	default:
		return strconv.Itoa(mins) + "m"
	}
}

func quotaBar(remaining float64, width int) string {
	filled := min(width, max(0, int(remaining/100*float64(width)+0.5)))
	if filled == 0 && remaining > 0 {
		filled = 1
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

// stateDetail explains why there is no percentage and what to do about it.
func stateDetail(row UsageTableRow) string {
	parts := []string{}
	if !row.FetchedAt.IsZero() && rowState(row) == quota.StateStale {
		parts = append(parts, compactAge(row.FetchedAt))
	}
	if cause := causeLabel(row.DiagnosticCode); cause != "" {
		parts = append(parts, cause)
	}
	if hint := actionHint(row); hint != "" {
		parts = append(parts, hint)
	}
	return strings.Join(parts, " · ")
}

func causeLabel(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	switch code {
	case "RENEWAL_FAILED", "PROFILE_LOCKED", "RATE_LIMITED", "NETWORK_ERROR", "TIMEOUT",
		"BINARY_MISSING", "PARSE_FAILED", "UNSUPPORTED", "PROBE_FAILED":
		return localization.T("tui.usage.cause." + code)
	default:
		return ""
	}
}

func actionHint(row UsageTableRow) string {
	switch row.Insight.NextAction {
	case quota.ActionLogin:
		return localization.T("tui.usage.action.login")
	case quota.ActionRefresh:
		if strings.EqualFold(row.DiagnosticCode, "RENEWAL_FAILED") {
			return localization.T("tui.usage.action.login")
		}
		if strings.EqualFold(row.DiagnosticCode, "UNSUPPORTED") {
			return ""
		}
		return localization.T("tui.usage.action.refresh")
	default:
		return ""
	}
}

// viewportLines keeps the selected entry visible inside height lines.
func viewportLines(lines []usageLine, selected, height int) []string {
	first, last := 0, 0
	found := false
	for i, line := range lines {
		if line.entry == selected {
			if !found {
				first, found = i, true
			}
			last = i
		}
	}
	start := min(max(0, (first+last)/2-height/2), max(0, len(lines)-height))
	out := make([]string, 0, height)
	for i := start; i < len(lines) && len(out) < height; i++ {
		out = append(out, lines[i].text)
	}
	return out
}

// fitSummary drops whole parts from the end until the summary fits, so a
// narrow terminal never shows a count cut in half.
func fitSummary(summary string, width int) string {
	const separator = " · "
	for summary != "" && lipgloss.Width(summary) > width {
		cut := strings.LastIndex(summary, separator)
		if cut < 0 {
			return ""
		}
		summary = summary[:cut]
	}
	return summary
}
