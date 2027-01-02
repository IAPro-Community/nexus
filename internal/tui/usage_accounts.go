package tui

import (
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// usageSort is the order of accounts inside each provider group.
type usageSort int

const (
	sortByAvailability usageSort = iota
	sortByReset
	sortByName
	usageSortCount
)

func (s usageSort) label() string {
	switch s {
	case sortByReset:
		return localization.T("tui.usage.sortReset")
	case sortByName:
		return localization.T("tui.usage.sortName")
	default:
		return localization.T("tui.usage.sortAvailability")
	}
}

// UsageHistorySource supplies recorded history to the usage screen. It is read
// off the event loop, together with the quota itself.
type UsageHistorySource interface {
	Forecasts(provider, profile string, now time.Time) map[string]quota.WindowForecast
	// Trend returns remaining percentages of the current cycle, oldest first,
	// keyed by quota.ForecastKey.
	Trend(provider, profile string, now time.Time) map[string][]float64
}

var usageHistory UsageHistorySource

// SetUsageHistory registers the history of the running command. It must be
// called before RunUnifiedUsage.
func SetUsageHistory(source UsageHistorySource) { usageHistory = source }

// rowState is the shared account state, derived from the row for callers that
// did not build it from a quota view.
func rowState(row UsageTableRow) quota.AccountState {
	if row.Insight.State != "" {
		return row.Insight.State
	}
	switch row.Status {
	case "SEM LOGIN", "LOGIN EXP.":
		return quota.StateLoginRequired
	}
	switch availability := rowAvailability(row); {
	case availability > 0:
		return quota.StateReady
	case availability == -3, availability == 0:
		return quota.StateExhausted
	case availability == -3.5:
		return quota.StateLimited
	default:
		return quota.StateNoData
	}
}

// arrangeAccounts turns quota rows (one per model group) into one entry per
// account, grouped by provider. Providers with a usable account come first, and
// so does the best account of each, so the initial selection can be used now.
func arrangeAccounts(rows []UsageTableRow, order usageSort, collapsed map[string]bool) []UsageTableRow {
	entries := map[string][]UsageTableRow{}
	index := map[string]int{}
	providers := []string{}
	for _, row := range rows {
		if _, seen := entries[row.Provider]; !seen {
			providers = append(providers, row.Provider)
			entries[row.Provider] = nil
		}
		key := profileKey(row.Provider, row.Profile)
		if at, seen := index[key]; seen {
			entry := &entries[row.Provider][at]
			entry.Groups = append(entry.Groups, row)
			continue
		}
		index[key] = len(entries[row.Provider])
		entry := row
		entry.Groups = []UsageTableRow{row}
		entries[row.Provider] = append(entries[row.Provider], entry)
	}
	for _, provider := range providers {
		list := entries[provider]
		sort.SliceStable(list, func(i, j int) bool { return accountBefore(list[i], list[j], order) })
	}
	sort.SliceStable(providers, func(i, j int) bool {
		a, b := entries[providers[i]][0], entries[providers[j]][0]
		if order != sortByName {
			if ra, rb := groupRank(a), groupRank(b); ra != rb {
				return ra < rb
			}
		}
		return providers[i] < providers[j]
	})
	out := make([]UsageTableRow, 0, len(rows))
	for _, provider := range providers {
		list := entries[provider]
		if collapsed[provider] {
			out = append(out, UsageTableRow{Provider: provider, Collapsed: true, Hidden: list})
			continue
		}
		out = append(out, list...)
	}
	return out
}

func groupRank(row UsageTableRow) int {
	if row.IsUnconfigured {
		return 100
	}
	if rowState(row).Usable() {
		return 0
	}
	return 1
}

func accountBefore(a, b UsageTableRow, order usageSort) bool {
	if order == sortByName {
		return strings.ToLower(a.Profile) < strings.ToLower(b.Profile)
	}
	if order == sortByReset {
		ra, rb := a.Insight.NextReset, b.Insight.NextReset
		if (ra == nil) != (rb == nil) {
			return ra != nil
		}
		if ra != nil && !ra.Equal(*rb) {
			return ra.Before(*rb)
		}
	}
	if ra, rb := rowState(a).Rank(), rowState(b).Rank(); ra != rb {
		return ra < rb
	}
	if ca, cb := rowAvailability(a), rowAvailability(b); ca != cb {
		return ca > cb
	}
	return a.Profile < b.Profile
}

// members returns the accounts an entry stands for.
func (row UsageTableRow) members() []UsageTableRow {
	if row.Collapsed {
		return row.Hidden
	}
	return []UsageTableRow{row}
}

// countStates counts accounts, never table rows or installed CLIs without a
// profile.
func countStates(entries []UsageTableRow) (total int, states map[quota.AccountState]int) {
	states = map[quota.AccountState]int{}
	for _, entry := range entries {
		for _, account := range entry.members() {
			if account.IsUnconfigured {
				continue
			}
			total++
			states[rowState(account)]++
		}
	}
	return total, states
}

var stateOrder = []quota.AccountState{
	quota.StateReady, quota.StateAttention, quota.StateStale, quota.StateLimited,
	quota.StateExhausted, quota.StateLoginRequired, quota.StateNoData,
}

// usageHealthSummary lists how many accounts are in each state, skipping zeros.
func usageHealthSummary(rows []UsageTableRow) string {
	total, states := countStates(arrangeAccounts(rows, sortByAvailability, nil))
	if total == 0 {
		return ""
	}
	parts := []string{}
	for _, state := range stateOrder {
		if n := states[state]; n > 0 {
			parts = append(parts, countText("count."+string(state), n))
		}
	}
	return strings.Join(parts, " · ")
}

// countText picks the singular form when the language has a different one.
func countText(key string, n int) string {
	key = "tui.usage." + key
	if n == 1 {
		if one := localization.T(key + ".one"); one != key+".one" {
			return one
		}
	}
	return localization.T(key, map[string]any{"Count": n})
}

// refreshSummary reports only what happened, failures first.
func refreshSummary(counts map[string]int, observedAt time.Time) string {
	parts := []string{}
	for _, result := range []string{"failed", "auth", "limited", "unsupported", "updated", "cached"} {
		if n := counts[result]; n > 0 {
			parts = append(parts, countText("refreshed."+result, n))
		}
	}
	if !observedAt.IsZero() {
		parts = append(parts, localization.T("tui.usage.observedAt", map[string]any{"Time": observedAt.Local().Format("15:04")}))
	}
	return strings.Join(parts, " · ")
}

// toggleGroup folds or unfolds the provider group under the cursor.
func (m *usageTableModel) toggleGroup() {
	idx := m.accountTable.Cursor()
	if idx < 0 || idx >= len(m.filteredAccounts) {
		return
	}
	provider := m.filteredAccounts[idx].Provider
	folded := map[string]bool{}
	for key, value := range m.collapsed {
		folded[key] = value
	}
	folded[provider] = !folded[provider]
	m.collapsed = folded
	m.refreshFilteredAccounts()
	for i, row := range m.filteredAccounts {
		if row.Provider == provider {
			m.accountTable.SetCursor(i)
			return
		}
	}
}
