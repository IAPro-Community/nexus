package tui

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// The account table shows the quota windows a provider really reported. The
// duration labels, the explicit states (unlimited, limited, expired,
// unmeasured) and the rule that only a measured percentage may render a bar
// mirror the shared Web projection (web/src/features/usage/usageModel.ts), so
// both surfaces describe the same evidence the same way.

// Presentation state of one observed window. The states stay distinct because
// they drive different decisions: an absent percentage is not a measured zero,
// and absence never proves an unlimited plan.
type usageWindowState int

const (
	windowMeasured usageWindowState = iota
	windowUnlimited
	windowLimited
	windowUnmeasured
	windowExpired
)

// UsageWindowCell is one quota window a provider reported for the row's model
// group. The table derives its window columns from these cells, so an observed
// 90-minute window renders as a 90-minute window instead of hiding behind a
// fixed 5h/weekly pair.
type UsageWindowCell struct {
	// Kind is the window identity the provider reported ("5h", "claude_weekly",
	// "window_90m", "unlimited", "unknown"). Aliases share one column.
	Kind string
	// Value is the cell text: a measured bar/percent with the reset when
	// known, or the explicit state (unlimited, limited, expired, unmeasured)
	// without a fabricated bar.
	Value string
	// Percent is the measured remaining capacity; nil when the provider did
	// not measure one. Zero is a measurement; nil is absence.
	Percent *float64
	// Status is the window-level status the read reported. The snapshot
	// status lives on the row.
	Status string
	// ResetDesc and ResetTime carry the window rollover for the detail modal.
	ResetDesc string
	ResetTime *time.Time
}

var windowDurationPattern = regexp.MustCompile(`^(?:window|minutes)_(\d+)m?$`)

// windowDurationMinutes mirrors the Web helper: only a provider-reported
// window_<n>m / minutes_<n> kind carries an explicit duration.
func windowDurationMinutes(kind string) (int, bool) {
	match := windowDurationPattern.FindStringSubmatch(strings.ToLower(strings.TrimSpace(kind)))
	if match == nil {
		return 0, false
	}
	minutes, err := strconv.Atoi(match[1])
	if err != nil || minutes <= 0 {
		return 0, false
	}
	return minutes, true
}

// canonicalWindowKind folds provider aliases onto one column identity: a 5h
// window and its Claude alias describe the same duration and must not split
// the table into two columns.
func canonicalWindowKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "5h", "claude_5h", "claude_five_hour":
		return "5h"
	case "weekly", "claude_weekly":
		return "weekly"
	case "", "unknown", "unknown_primary", "unknown_secondary":
		return "unknown"
	default:
		return strings.ToLower(strings.TrimSpace(kind))
	}
}

// canonicalWindowDuration returns the window duration in minutes for the known
// kinds, keeping the shared projection's mapping. ok is false when the kind
// carries no duration (unknown, unlimited or an unrecognized label).
func canonicalWindowDuration(kind string) (int, bool) {
	switch kind {
	case "5h":
		return 300, true
	case "daily":
		return 1440, true
	case "weekly":
		return 10080, true
	case "monthly":
		return 43200, true
	default:
		return windowDurationMinutes(kind)
	}
}

// windowHeaderToken is the short duration label shown as a column header:
// one token per observed kind, translated per locale.
func windowHeaderToken(kind string) string {
	switch kind {
	case "5h":
		return localization.T("tui.usage.windowShort5h")
	case "weekly":
		return localization.T("tui.usage.windowShortWeekly")
	case "daily":
		return localization.T("tui.usage.windowShortDaily")
	case "monthly":
		return localization.T("tui.usage.windowShortMonthly")
	case "unlimited":
		return localization.T("tui.usage.windowShortUnlimited")
	case "unknown":
		return localization.T("tui.usage.windowShortQuota")
	}
	if minutes, ok := windowDurationMinutes(kind); ok {
		return localization.T("tui.usage.windowShortMinutes", map[string]any{"Count": minutes})
	}
	return localization.T("tui.usage.windowShortQuota")
}

// windowDetailLabel is the operator-facing window name used by the detail
// modal, mirroring the Web card labels.
func windowDetailLabel(kind string) string {
	switch kind {
	case "5h":
		return localization.T("tui.usage.windowDetail5h")
	case "weekly":
		return localization.T("tui.usage.windowDetailWeekly")
	case "daily":
		return localization.T("tui.usage.windowDetailDaily")
	case "monthly":
		return localization.T("tui.usage.windowDetailMonthly")
	case "unlimited":
		return localization.T("tui.usage.windowStateUnlimited")
	case "unknown":
		return localization.T("tui.usage.windowDetailUnknown")
	}
	if minutes, ok := windowDurationMinutes(kind); ok {
		return localization.T("tui.usage.windowDetailMinutes", map[string]any{"Count": minutes})
	}
	// A duration the projection cannot read is still an observed window; name
	// it with the translated generic label instead of the provider's raw kind,
	// which is internal vocabulary ("vendor_primary_pool") and must never reach
	// the operator.
	return localization.T("tui.usage.windowDetailUnknown")
}

// windowStateLabel is the explicit state text used when a window carries no
// measurement. It is never drawn as a bar.
func windowStateLabel(state usageWindowState) string {
	switch state {
	case windowUnlimited:
		return localization.T("tui.usage.windowStateUnlimited")
	case windowLimited:
		return localization.T("tui.usage.windowStateLimited")
	case windowExpired:
		return localization.T("tui.usage.windowStateExpired")
	default:
		return localization.T("tui.usage.windowStateUnmeasured")
	}
}

// newWindowCell projects one observed window. The state follows the shared
// rules: a passed reset retires the reading, only an explicit provider marker
// is unlimited, and a missing percentage is never a measured zero.
func newWindowCell(window quota.Window, snapshotStatus string, now time.Time) UsageWindowCell {
	cell := UsageWindowCell{
		Kind:      canonicalWindowKind(window.Kind),
		Percent:   windowPercent(window),
		Status:    firstNonEmpty(window.Status, snapshotStatus),
		ResetDesc: window.ResetDesc,
		ResetTime: window.ResetTime,
	}
	cell.Value = renderWindowValue(cell, snapshotStatus, now)
	return cell
}

func windowPercent(window quota.Window) *float64 {
	// The shared projection marks a window without a measured percentage by
	// collapsing its kind to exactly "unknown" and leaving Remaining at its
	// zero value. That zero is absence, never a measured zero; the check uses
	// the raw kind so it agrees with the shared Web projection, which treats
	// only that canonical marker as "no measurement".
	if strings.EqualFold(strings.TrimSpace(window.Kind), "unknown") {
		return nil
	}
	// Any other kind with a number in range is measured, exactly as the shared
	// Web projection decides; the status never overrides an observed number.
	percent := window.Remaining
	if percent < 0 || percent > 100 {
		// Outside the 0-100 scale the reading is not a usable capacity.
		return nil
	}
	return &percent
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// windowState classifies a window for presentation and ranking.
func windowState(cell UsageWindowCell, now time.Time) usageWindowState {
	if cell.ResetTime != nil && !cell.ResetTime.After(now) {
		return windowExpired
	}
	kind := strings.ToLower(strings.TrimSpace(cell.Kind))
	if kind == "unlimited" || strings.EqualFold(strings.TrimSpace(cell.Status), "UNLIMITED") {
		return windowUnlimited
	}
	switch strings.ToUpper(strings.TrimSpace(cell.Status)) {
	case string(model.UsageRateLimited):
		if cell.Percent != nil {
			// The official limited read carries exact numbers.
			return windowMeasured
		}
		return windowLimited
	case string(model.UsageEstimated), string(model.UsageLive), string(model.UsageCached):
		if cell.Percent != nil {
			return windowMeasured
		}
		return windowUnmeasured
	default:
		// No current evidence: absence stays explicit and unbarred.
		return windowUnmeasured
	}
}

// renderWindowValue renders the cell text. Only a measured window draws a bar;
// every other state is stated explicitly so absence never looks like data.
func renderWindowValue(cell UsageWindowCell, snapshotStatus string, now time.Time) string {
	switch state := windowState(cell, now); state {
	case windowExpired, windowUnlimited, windowLimited, windowUnmeasured:
		return windowStateLabel(state)
	}
	reset := compactResetDescAt(cell.ResetDesc, now)
	if cell.Percent == nil {
		// Defensive: the measured branch requires a percentage.
		return windowStateLabel(windowUnmeasured)
	}
	remaining := *cell.Percent
	if strings.EqualFold(strings.TrimSpace(firstNonEmpty(cell.Status, snapshotStatus)), string(model.UsageEstimated)) {
		// An estimate keeps its tilde and no bar: a projection is not evidence.
		return fmt.Sprintf("~%2.0f%% · %s", remaining, reset)
	}
	return fmt.Sprintf("%s %2.0f%% · %s", miniQuotaBar(remaining, 10), remaining, reset)
}

// measuredWindowPercent returns the best-evidence remaining percentage of a
// row: the tightest measured window, mirroring group capacity stacking.
func measuredWindowPercent(windows []UsageWindowCell) (float64, bool) {
	best := 0.0
	found := false
	for _, cell := range windows {
		if cell.Percent == nil {
			continue
		}
		remaining := *cell.Percent
		if !found || remaining < best {
			best, found = remaining, true
		}
	}
	return best, found
}

// observedWindowKinds returns the distinct window kinds reported across rows,
// ordered by duration (shortest first) with evidence-less kinds last, so the
// column layout matches what the data actually shows.
func observedWindowKinds(rows []UsageTableRow) []string {
	var kinds []string
	seen := make(map[string]bool)
	for _, row := range rows {
		for _, cell := range row.Windows {
			kind := canonicalWindowKind(cell.Kind)
			if seen[kind] {
				continue
			}
			seen[kind] = true
			kinds = append(kinds, kind)
		}
	}
	sort.SliceStable(kinds, func(i, j int) bool {
		return windowSortRank(kinds[i]) < windowSortRank(kinds[j])
	})
	return kinds
}

func windowSortRank(kind string) int {
	if minutes, ok := canonicalWindowDuration(kind); ok {
		return minutes
	}
	if kind == "unlimited" {
		return 50000
	}
	return 60000
}

// visibleWindowKinds caps the window columns by terminal width: the table is
// the summary surface, the detail modal always shows every observed window.
func visibleWindowKinds(width int, kinds []string) []string {
	max := 0
	switch {
	case width < 52:
		return nil
	case width < 84:
		max = 1
	case width < 108:
		max = 2
	default:
		max = 3
	}
	if max > len(kinds) {
		max = len(kinds)
	}
	return kinds[:max]
}

// observedWindowCell returns the row's cell for kind, when the row observed it.
func observedWindowCell(row UsageTableRow, kind string) (UsageWindowCell, bool) {
	for _, cell := range row.Windows {
		if canonicalWindowKind(cell.Kind) == kind {
			return cell, true
		}
	}
	return UsageWindowCell{}, false
}

// windowColumnKind extracts the observed kind encoded in a column id.
func windowColumnKind(id string) string {
	return strings.TrimPrefix(id, "win:")
}

// tightestObservedWindow returns the window with the least measured capacity:
// the actionable one for the preview line. Explicit non-measured states are
// preferred over nothing because they still describe the account.
func tightestObservedWindow(windows []UsageWindowCell) (UsageWindowCell, bool) {
	if len(windows) == 0 {
		return UsageWindowCell{}, false
	}
	now := time.Now()
	var chosen UsageWindowCell
	found := false
	best := 0.0
	for _, cell := range windows {
		if windowState(cell, now) != windowMeasured || cell.Percent == nil {
			continue
		}
		remaining := *cell.Percent
		if !found || remaining < best {
			chosen, best, found = cell, remaining, true
		}
	}
	if found {
		return chosen, true
	}
	// No measurement: report the first explicit state instead of silence.
	return windows[0], true
}

// PlaceholderWindows describes the canonical window pair while a load is in
// flight. The cells carry no measurement and show a loading mark instead of a
// bar, so the layout does not shift once the read lands.
func PlaceholderWindows() []UsageWindowCell {
	return []UsageWindowCell{
		{Kind: "5h", Value: "…"},
		{Kind: "weekly", Value: "…"},
	}
}
