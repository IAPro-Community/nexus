package nexus

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	managerUsagePoints = 400
	// fleetMinimumDays is the history needed before advising how many
	// accounts to keep: a full weekly cycle.
	fleetMinimumDays = 7
	// fleetTargetUse leaves room for uneven use between accounts.
	fleetTargetUse = 0.9
)

// UsagePoint is one observed reading. Percent is how much was already used.
type UsagePoint struct {
	At      time.Time `json:"at"`
	Used    float64   `json:"used"`
	ResetAt time.Time `json:"reset_at"`
}

// UsageSeries is the observed use of one window of one account.
type UsageSeries struct {
	Provider      string       `json:"provider"`
	Profile       string       `json:"profile"`
	ScopeKey      string       `json:"scope_key"`
	Group         string       `json:"group"`
	Kind          string       `json:"kind"`
	WindowMinutes int          `json:"window_minutes,omitempty"`
	Points        []UsagePoint `json:"points"`
}

// FleetUsage answers how many accounts of a provider the observed work needs.
type FleetUsage struct {
	Provider     string `json:"provider"`
	Group        string `json:"group"`
	Kind         string `json:"kind"`
	Accounts     int    `json:"accounts"`
	ObservedDays int    `json:"observed_days"`
	RequiredDays int    `json:"required_days"`
	// PeakAccounts is the highest simultaneous use, in full accounts.
	PeakAccounts float64   `json:"peak_accounts"`
	PeakAt       time.Time `json:"peak_at"`
	// Recommended is nil until there is enough history.
	Recommended *int `json:"recommended,omitempty"`
}

// TokenUsage sums the local token counters of one day. Profile is empty when
// no Nexus run is known to own the session.
type TokenUsage struct {
	Day              string `json:"day"`
	Provider         string `json:"provider"`
	Model            string `json:"model"`
	Project          string `json:"project,omitempty"`
	Profile          string `json:"profile,omitempty"`
	Messages         int64  `json:"messages"`
	InputTokens      int64  `json:"input_tokens"`
	OutputTokens     int64  `json:"output_tokens"`
	CacheReadTokens  int64  `json:"cache_read_tokens"`
	CacheWriteTokens int64  `json:"cache_write_tokens"`
}

// ManagerUsage is the recorded evidence behind the Manager charts.
type ManagerUsage struct {
	GeneratedAt  time.Time     `json:"generated_at"`
	Since        time.Time     `json:"since"`
	Days         int           `json:"days"`
	HistorySince *time.Time    `json:"history_since,omitempty"`
	Series       []UsageSeries `json:"series"`
	Fleet        []FleetUsage  `json:"fleet"`
	TokensOn     bool          `json:"tokens_enabled"`
	Tokens       []TokenUsage  `json:"tokens"`
}

// ReadManagerUsage only reads what was already recorded: it never contacts a
// provider and never opens a transcript.
func ReadManagerUsage(ctx context.Context, st *store.Store, days int, projects bool, now time.Time) (ManagerUsage, error) {
	span := time.Duration(days) * 24 * time.Hour
	out := ManagerUsage{GeneratedAt: now.UTC(), Since: now.Add(-span).UTC(), Days: days}
	first, err := st.FirstCapacityPaceSample()
	if err != nil {
		return out, err
	}
	if !first.IsZero() {
		out.HistorySince = &first
	}
	samples, err := st.ListCapacityPacePeaks(now.Add(-span), span/managerUsagePoints)
	if err != nil {
		return out, err
	}
	out.Series = usageSeries(samples)
	out.Fleet = fleetUsage(out.Series)
	if out.TokensOn, err = st.LocalUsageEnabled(ctx); err != nil {
		return out, err
	}
	buckets, err := st.ListLocalUsage(ctx, now.Add(-span))
	if err != nil {
		return out, err
	}
	out.Tokens = tokenUsage(buckets, projects, now.Location())
	return out, nil
}

func usageSeries(samples []store.CapacityPaceSample) []UsageSeries {
	type key struct{ provider, profile, scope, group, kind string }
	index := map[key]int{}
	series := []UsageSeries{}
	for _, s := range samples {
		k := key{s.Provider, s.Profile, s.AccountScope, s.QuotaGroup, s.WindowKind}
		i, ok := index[k]
		if !ok {
			i = len(series)
			index[k] = i
			series = append(series, UsageSeries{
				Provider: s.Provider, Profile: s.Profile, ScopeKey: s.AccountScope, Group: s.QuotaGroup,
				Kind: s.WindowKind, WindowMinutes: int(quota.WindowDuration(s.WindowKind) / time.Minute),
			})
		}
		series[i].Points = append(series[i].Points, UsagePoint{At: s.ObservedAt.UTC(), Used: s.UsedPercent, ResetAt: s.ResetAt.UTC()})
	}
	sort.Slice(series, func(i, j int) bool {
		a, b := series[i], series[j]
		if a.Provider != b.Provider {
			return a.Provider < b.Provider
		}
		if a.Profile != b.Profile {
			return a.Profile < b.Profile
		}
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		return a.WindowMinutes < b.WindowMinutes
	})
	return series
}

// fleetUsage adds up what every account had used at each observed instant. A
// reading stands until its window resets, because use only grows in a cycle.
func fleetUsage(series []UsageSeries) []FleetUsage {
	type key struct{ provider, group, kind string }
	type event struct {
		account int
		point   UsagePoint
	}
	events, order := map[key][]event{}, []key{}
	accounts := map[key]map[string]int{}
	for _, s := range series {
		k := key{s.Provider, s.Group, s.Kind}
		if accounts[k] == nil {
			accounts[k] = map[string]int{}
			order = append(order, k)
		}
		account := len(accounts[k])
		accounts[k][s.Profile+"\x00"+s.ScopeKey] = account
		for _, p := range s.Points {
			events[k] = append(events[k], event{account, p})
		}
	}
	out := []FleetUsage{}
	for _, k := range order {
		list := events[k]
		sort.Slice(list, func(i, j int) bool { return list[i].point.At.Before(list[j].point.At) })
		fleet := FleetUsage{Provider: k.provider, Group: k.group, Kind: k.kind, Accounts: len(accounts[k]), RequiredDays: fleetMinimumDays}
		current := make([]UsagePoint, len(accounts[k]))
		observed := map[string]bool{}
		for _, e := range list {
			current[e.account] = e.point
			observed[e.point.At.Format(time.DateOnly)] = true
			sum := 0.0
			for _, p := range current {
				if p.ResetAt.After(e.point.At) {
					sum += p.Used / 100
				}
			}
			if sum > fleet.PeakAccounts {
				fleet.PeakAccounts, fleet.PeakAt = sum, e.point.At
			}
		}
		fleet.ObservedDays = len(observed)
		if fleet.ObservedDays >= fleetMinimumDays {
			recommended := max(1, int(math.Ceil(fleet.PeakAccounts/fleetTargetUse-1e-9)))
			fleet.Recommended = &recommended
		}
		out = append(out, fleet)
	}
	return out
}

func tokenUsage(buckets []store.LocalUsageBucket, projects bool, zone *time.Location) []TokenUsage {
	type key struct{ day, provider, model, project, profile string }
	index, out := map[key]int{}, []TokenUsage{}
	for _, b := range buckets {
		k := key{b.Start.In(zone).Format(time.DateOnly), b.Provider, b.Model, "", b.Profile}
		if projects {
			k.project = b.Project
		}
		i, ok := index[k]
		if !ok {
			i = len(out)
			index[k] = i
			out = append(out, TokenUsage{Day: k.day, Provider: k.provider, Model: k.model, Project: k.project, Profile: k.profile})
		}
		out[i].Messages += b.Messages
		out[i].InputTokens += b.InputTokens
		out[i].OutputTokens += b.OutputTokens
		out[i].CacheReadTokens += b.CacheReadTokens
		out[i].CacheWriteTokens += b.CacheWriteTokens
	}
	return out
}
