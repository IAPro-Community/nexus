package nexus

import (
	"context"
	"sort"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// reasonSameAccount marks a profile represented in the queue by another profile
// of the same provider account.
const reasonSameAccount = "same_account"

// EntryOrderItem is one account's place in the order `nexus <provider>` uses.
type EntryOrderItem struct {
	Provider         string   `json:"provider"`
	Profile          string   `json:"profile"`
	Position         int      `json:"position"` // 1..n; 0 = out of the queue
	OpenSessions     int      `json:"open_sessions"`
	RemainingPercent *float64 `json:"remaining_percent,omitempty"`
	ReasonCode       string   `json:"reason_code,omitempty"`
	Reason           string   `json:"reason,omitempty"`
}

// AccountSelection ranks a provider's accounts with the evidence and the rule a
// CLI launch from workspace uses. It never launches nor probes a provider. The
// result is non-nil whenever profiles could be read, even with nobody eligible.
func AccountSelection(ctx context.Context, provider, workspace string) (*scheduler.SelectionResult, []model.Profile, error) {
	all, err := profile.List()
	if err != nil {
		return nil, nil, err
	}
	var candidates []model.Profile
	accounts := make(map[string]model.AccountInfo)
	for _, p := range all {
		if p.Provider != provider || p.Disabled {
			continue
		}
		candidates = append(candidates, p)
		account := profile.GetAccountInfo(provider, p.Name)
		account.Usage = profile.PeekUsageSnapshot(provider, p.Name)
		accounts[p.Name] = account
	}
	cfg, _ := config.LoadConfig()
	selector := scheduler.NewSelector(cfg, quota.NewEngine(quota.DefaultTTL), cooldown.NewTracker())
	selector.SetSessionLoad(claude.WithBackgroundLoad(registry.DefaultRegistry().SessionLoad()))
	res, err := selector.SelectReserved(ctx, provider, candidates, accounts, func() (*scheduler.SelectionResult, error) {
		return selector.SelectBestProfile(ctx, provider, workspace, candidates, accounts, nil)
	})
	if res == nil {
		return nil, candidates, err
	}
	return res, candidates, nil
}

// EntryOrder lists the queued accounts first, in order, then the others with
// the reason they are out.
func EntryOrder(res *scheduler.SelectionResult, profiles []model.Profile) []EntryOrderItem {
	positions := map[string]int{}
	evals := map[string]scheduler.CandidateEvaluation{}
	if res != nil {
		for i, name := range res.Order {
			positions[name] = i + 1
		}
		for _, ev := range res.Evaluations {
			evals[ev.Profile.Name] = ev
		}
	}
	items := make([]EntryOrderItem, 0, len(profiles))
	for _, p := range profiles {
		item := EntryOrderItem{Provider: p.Provider, Profile: p.Name, Position: positions[p.Name]}
		ev, evaluated := evals[p.Name]
		item.OpenSessions, item.RemainingPercent = ev.OpenSessions, ev.RemainingPercent
		if item.Position == 0 {
			item.ReasonCode, item.Reason = string(ev.RejectReasonCode), ev.RejectReason
			if !evaluated && res != nil {
				item.ReasonCode = reasonSameAccount
			} else if item.ReasonCode == "" {
				item.ReasonCode = string(quota.ReasonUnavailable)
			}
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i].Position, items[j].Position
		return a != 0 && (b == 0 || a < b)
	})
	return items
}

// AccountEntryOrder is EntryOrder for every provider with a configured profile.
func AccountEntryOrder(ctx context.Context, workspace string) ([]EntryOrderItem, error) {
	all, err := profile.List()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	items := []EntryOrderItem{}
	for _, p := range all {
		if seen[p.Provider] || p.Disabled {
			continue
		}
		seen[p.Provider] = true
		res, candidates, err := AccountSelection(ctx, p.Provider, workspace)
		if err != nil {
			return nil, err
		}
		items = append(items, EntryOrder(res, candidates)...)
	}
	return items, nil
}

// ApplyEntryOrder makes the recommendation point at the account a launch would
// open: the recommended provider keeps being chosen by the resource ranking, the
// account within it by the entry order.
func ApplyEntryOrder(result *RecommendationResult, order []EntryOrderItem) {
	first := map[string]string{}
	queued := map[string]bool{}
	for _, item := range order {
		queued[item.Provider] = true
		if item.Position == 1 {
			first[item.Provider] = item.Profile
		}
	}
	ranked := result.Recommended
	result.Recommended = nil
	if ranked == nil {
		return
	}
	for _, candidate := range append([]ResourceCandidate{*ranked}, result.Candidates...) {
		provider := candidate.Account.Provider
		if !queued[provider] {
			if candidate.Eligible {
				chosen := candidate
				result.Recommended = &chosen
				return
			}
			continue
		}
		if name, ok := first[provider]; ok {
			for _, other := range result.Candidates {
				if other.Account.Provider == provider && other.Account.Profile == name {
					chosen := other
					chosen.Eligible, chosen.RejectionReason = true, ""
					result.Recommended = &chosen
					return
				}
			}
		}
	}
}
