package tui

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/charmbracelet/lipgloss"
)

// accountPanel explains the selected account: windows, pace, forecast, origin,
// age, failure and next step. The side panel, the panel under the list and the
// detail view all paint these lines.
func accountPanel(row UsageTableRow, width int, now time.Time) []string {
	p := painter{}
	if row.Collapsed {
		return []string{p.paint(strings.ToUpper(row.Provider), "15", true), localization.T("tui.usage.panelCollapsed")}
	}
	if row.IsUnconfigured {
		return wrapPanel(localization.T("tui.usage.providerNoProfiles", map[string]any{
			"Provider": row.Provider, "Add": "nexus add " + row.Provider,
		}), width)
	}
	state := rowState(row)
	title := p.paint(row.Provider+":"+row.Profile, "15", true)
	if row.IsDefault {
		title += p.paint(" ★", "214", true)
	}
	lines := []string{title}
	if identity := strings.Trim(row.Account+" · "+row.Plan, " ·"); identity != "" {
		lines = append(lines, p.paint(truncateMiddle(identity, width), "245", false))
	}
	lines = append(lines, p.paint(stateLabel(state), stateColor(state), true)+p.paint(nextStep(row), "245", false), "")
	windows := 0
	for _, group := range row.Groups {
		if len(row.Groups) > 1 {
			lines = append(lines, p.paint(shortGroupLabel(group.Group), "39", true))
		}
		cells := append([]UsageWindowCell(nil), group.Windows...)
		sort.SliceStable(cells, func(i, j int) bool { return windowSortRank(cells[i].Kind) < windowSortRank(cells[j].Kind) })
		for _, cell := range cells {
			lines = append(lines, panelWindow(cell, group.SnapshotStatus, width, now)...)
			windows++
		}
	}
	if windows == 0 {
		lines = append(lines, wrapPanel(strings.TrimSpace(localization.T("tui.usage.noDataWaiting")), width)...)
	}
	lines = append(lines, "", p.paint(truncateMiddle(sourceLabel(row.Source)+" · "+compactAge(row.FetchedAt), width), "245", false))
	if cause := causeLabel(row.DiagnosticCode); cause != "" {
		lines = append(lines, wrapPanel(localization.T("tui.usage.panelFailure", map[string]any{"Cause": cause}), width)...)
	}
	if message := strings.TrimSpace(row.DiagnosticMessage); message != "" && !trustworthy(state) {
		for _, line := range wrapPanel(message, width) {
			lines = append(lines, p.paint(line, "245", false))
		}
	}
	return lines
}

func nextStep(row UsageTableRow) string {
	action := row.Insight.NextAction
	if action == "" {
		return ""
	}
	if action == quota.ActionRefresh && strings.EqualFold(row.DiagnosticCode, "RENEWAL_FAILED") {
		action = quota.ActionLogin
	}
	return " · " + localization.T("tui.usage.next."+action)
}

func panelWindow(cell UsageWindowCell, snapshotStatus string, width int, now time.Time) []string {
	p := painter{}
	label := p.paint(windowDetailLabel(cell.Kind), "15", true)
	if windowState(cell, now) != windowMeasured || cell.Percent == nil {
		return wrapPanel(label+" · "+cell.stateText(now), width)
	}
	percent := *cell.Percent
	number := strconv.Itoa(int(percent+0.5)) + "%"
	if strings.EqualFold(snapshotStatus, "ESTIMATED") {
		number = "~" + number
	}
	head := label + " " + p.paint(quotaBar(percent, maxBarWidth), percentColor(percent), false) + " " +
		p.paint(localization.T("tui.usage.panelFree", map[string]any{"Percent": number}), percentColor(percent), true)
	details := []string{resetText(cell, now)}
	if pace := paceText(cell.Insight.Pace); pace != "" {
		details = append(details, pace)
	}
	if forecast := forecastText(cell.Insight.Forecast, now); forecast != "" && !cell.NotStarted {
		details = append(details, forecast)
	}
	lines := append(wrapPanel(head, width), indent(joinWrapped(details, width-2))...)
	if spark := sparkline(cell.Trend, width-2); spark != "" {
		lines = append(lines, "  "+p.paint(spark, "39", false))
	}
	return lines
}

func (cell UsageWindowCell) stateText(now time.Time) string {
	if state := windowState(cell, now); state != windowMeasured {
		return windowStateLabel(state)
	}
	return cell.Value
}

func resetText(cell UsageWindowCell, now time.Time) string {
	if cell.NotStarted {
		return localization.T("tui.usage.notStarted")
	}
	if cell.ResetTime == nil {
		if line := formatResetLine(cell.ResetDesc); line != "" {
			return line
		}
		return localization.T("tui.usage.resetUnknown")
	}
	layout := "15:04"
	if cell.ResetTime.Sub(now) > 24*time.Hour {
		layout = localization.T("tui.usage.dateLayout")
	}
	return localization.T("tui.usage.resetAt", map[string]any{
		"Time": cell.ResetTime.Local().Format(layout), "Left": shortUntil(cell.ResetTime.Sub(now)),
	})
}

func paceText(pace *float64) string {
	if pace == nil {
		return ""
	}
	points := int(math.Round(math.Abs(*pace)))
	switch {
	case points < 3:
		return localization.T("tui.usage.paceEven")
	case *pace > 0:
		return localization.T("tui.usage.paceFast", map[string]any{"Points": points})
	default:
		return localization.T("tui.usage.paceSlow", map[string]any{"Points": points})
	}
}

func forecastText(forecast quota.WindowForecast, now time.Time) string {
	switch forecast.Status {
	case quota.ForecastExhausts:
		if forecast.ExhaustsAt == nil {
			return ""
		}
		return localization.T("tui.usage.forecastExhausts", map[string]any{"Left": shortUntil(forecast.ExhaustsAt.Sub(now))})
	case quota.ForecastLasts:
		return localization.T("tui.usage.forecastLasts")
	case quota.ForecastInsufficient:
		return localization.T("tui.usage.forecastInsufficient")
	default:
		return ""
	}
}

var sparkSteps = []rune("▁▂▃▄▅▆▇█")

// sparkline draws remaining capacity on a fixed 0-100 scale. A single reading
// is not a trend.
func sparkline(values []float64, width int) string {
	if len(values) < 2 || width < 2 {
		return ""
	}
	if len(values) > width {
		values = values[len(values)-width:]
	}
	var out strings.Builder
	for _, value := range values {
		step := int(math.Round(value / 100 * float64(len(sparkSteps)-1)))
		out.WriteRune(sparkSteps[min(len(sparkSteps)-1, max(0, step))])
	}
	return out.String()
}

func wrapPanel(text string, width int) []string {
	lines := strings.Split(lipgloss.NewStyle().Width(max(10, width)).Render(text), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return lines
}

// joinWrapped breaks lines between facts instead of inside them.
func joinWrapped(items []string, width int) []string {
	lines, current := []string{}, ""
	for _, item := range items {
		switch {
		case current == "":
			current = item
		case lipgloss.Width(current)+3+lipgloss.Width(item) <= width:
			current += " · " + item
		default:
			lines = append(lines, wrapPanel(current, width)...)
			current = item
		}
	}
	return append(lines, wrapPanel(current, width)...)
}

func indent(lines []string) []string {
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	return lines
}
