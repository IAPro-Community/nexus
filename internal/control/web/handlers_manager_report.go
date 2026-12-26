package web

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type managerReportAccount struct {
	Provider     string                      `json:"provider"`
	Name         string                      `json:"name"`
	Connected    *bool                       `json:"connected,omitempty"`
	ObservedAt   string                      `json:"observed_at,omitempty"`
	Person       string                      `json:"person"`
	Team         string                      `json:"team"`
	Plan         string                      `json:"plan"`
	Ownership    string                      `json:"ownership"`
	Target       *int                        `json:"target_percent"`
	AssignedAt   string                      `json:"assigned_at"`
	Windows      []store.ManagerReportWindow `json:"windows"`
	Subscription *store.ManagerSubscription  `json:"subscription,omitempty"`
	// CostEvidence separates the ledger's evidence classes instead of turning
	// one number into a bill. Provider-reported values are the only measured
	// charges; API-equivalent estimates and inferred costs stay labeled.
	CostEvidence *managerCostEvidence `json:"cost_evidence,omitempty"`
	// Provider-reported monetary spend is unavailable in the usage window
	// telemetry. Keep that fact explicit instead of presenting a quota estimate
	// as a measured cost.
	MeasuredCostStatus string `json:"measured_cost_status"`
}

// managerCostEvidence is one account's cost evidence for the reporting window.
// The ledger is microUSD-denominated; the currency field says so instead of
// letting a reader assume the declared subscription currency.
type managerCostEvidence struct {
	Currency                 string   `json:"currency"`
	ObservationCount         int64    `json:"observation_count"`
	ProviderReportedMicroUSD int64    `json:"provider_reported_microusd"`
	APIEquivalentMicroUSD    int64    `json:"api_equivalent_microusd"`
	InferredMicroUSD         int64    `json:"inferred_microusd"`
	UnclassifiedMicroUSD     int64    `json:"unclassified_microusd"`
	ReportedObservations     int64    `json:"reported_observations"`
	EquivalentObservations   int64    `json:"equivalent_observations"`
	InferredObservations     int64    `json:"inferred_observations"`
	UnknownObservations      int64    `json:"unknown_observations"`
	Sources                  []string `json:"sources"`
}

func addManagerCostTotals(dst *store.CostAnalyticsTotals, src store.CostAnalyticsTotals) {
	dst.ObservationCount += src.ObservationCount
	dst.ProviderReportedMicroUSD += src.ProviderReportedMicroUSD
	dst.APIEquivalentMicroUSD += src.APIEquivalentMicroUSD
	dst.InferredMicroUSD += src.InferredMicroUSD
	dst.UnclassifiedMicroUSD += src.UnclassifiedMicroUSD
	dst.ReportedCostObservations += src.ReportedCostObservations
	dst.EquivalentCostObservations += src.EquivalentCostObservations
	dst.InferredCostObservations += src.InferredCostObservations
	dst.UnknownCostObservations += src.UnknownCostObservations
}

func managerCostEvidenceFrom(totals store.CostAnalyticsTotals, sources []string) *managerCostEvidence {
	return &managerCostEvidence{
		Currency:                 "USD",
		ObservationCount:         totals.ObservationCount,
		ProviderReportedMicroUSD: totals.ProviderReportedMicroUSD,
		APIEquivalentMicroUSD:    totals.APIEquivalentMicroUSD,
		InferredMicroUSD:         totals.InferredMicroUSD,
		UnclassifiedMicroUSD:     totals.UnclassifiedMicroUSD,
		ReportedObservations:     totals.ReportedCostObservations,
		EquivalentObservations:   totals.EquivalentCostObservations,
		InferredObservations:     totals.InferredCostObservations,
		UnknownObservations:      totals.UnknownCostObservations,
		Sources:                  sources,
	}
}

// measuredCostStatus names what the evidence actually proves. A row with no
// observation is "not_reported"; estimates never promote a row to "reported".
func measuredCostStatus(evidence *managerCostEvidence) string {
	switch {
	case evidence == nil || evidence.ObservationCount == 0:
		return "not_reported"
	case evidence.ReportedObservations > 0:
		return "reported"
	case evidence.EquivalentObservations > 0 || evidence.InferredObservations > 0:
		return "partial"
	default:
		return "not_reported"
	}
}

// managerAccountCostEvidence reads one account's evidence for its own
// attribution boundary. Costs observed before the current assignment began are
// never attributed retroactively to the new person.
func managerAccountCostEvidence(st *store.Store, scope string, since time.Time) (*managerCostEvidence, error) {
	filter := store.CostObservationFilter{AccountScope: scope, Since: since}
	totals, err := st.SummarizeCostEvidence(filter)
	if err != nil {
		return nil, err
	}
	sources, err := st.CostSourcesFor(filter)
	if err != nil {
		return nil, err
	}
	return managerCostEvidenceFrom(totals, sources), nil
}

func (h *NexusHandler) handleManagerReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	if session := h.auth.AuthenticateRequest(r); session == nil || !session.CanManage() {
		writeError(w, http.StatusForbidden, "manager permission required")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if h.nexus == nil || h.nexus.Store() == nil || h.resources == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	days := 30
	switch r.URL.Query().Get("days") {
	case "7":
		days = 7
	case "", "30":
	case "90":
		days = 90
	default:
		writeError(w, http.StatusBadRequest, "unsupported reporting period")
		return
	}
	ctx := r.Context()
	now := time.Now().UTC()
	floor := now.AddDate(0, 0, -days)
	st := h.nexus.Store()
	assignments, err := st.ListManagerAssignments(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report unavailable")
		return
	}
	byScope := make(map[string]store.ManagerAssignment, len(assignments))
	for _, a := range assignments {
		byScope[a.ScopeKey] = a
	}
	accounts, err := h.listManagerResources(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "report account registry unavailable")
		return
	}
	seen := make(map[string]int)
	reportedScopes := make(map[string]bool)
	representatives := make(map[string]nexus.ProviderAccount)
	out := make([]managerReportAccount, 0)
	preAttributionTotals := store.CostAnalyticsTotals{}
	preAttributionSources := make(map[string]struct{})
	for _, account := range accounts {
		if !account.Scope.Verifiable() ||
			account.Scope.ProviderID != account.Provider || account.Scope.ProfileID != account.Profile {
			continue
		}
		key := account.Scope.Key()
		a := byScope[key]
		if index, ok := seen[key]; ok {
			if managerAccountNewer(account, representatives[key], now) {
				representatives[key] = account
				out[index].Provider = account.Provider
				connected := account.Authenticated
				out[index].Connected = &connected
				observedAt := managerReportObservationAt(account, now)
				out[index].ObservedAt = ""
				if !observedAt.IsZero() {
					out[index].ObservedAt = observedAt.Format(time.RFC3339Nano)
				}
				out[index].Name = account.DisplayName
				if out[index].Name == "" {
					out[index].Name = account.Profile
				}
				if out[index].Plan == "" && account.QuotaView != nil {
					out[index].Plan = account.QuotaView.Plan
				}
			}
			continue
		}
		connected := account.Authenticated
		observedAt := managerReportObservationAt(account, now)
		row := managerReportAccount{
			Provider: account.Provider, Name: account.DisplayName, Person: a.AssignedTo,
			Connected: &connected,
			Team:      a.Team, Plan: a.PlanLabel, Ownership: a.Ownership, Target: a.TargetPercent,
			AssignedAt: a.AssignedAt, Subscription: a.Subscription, Windows: []store.ManagerReportWindow{},
			MeasuredCostStatus: "not_reported",
		}
		if !observedAt.IsZero() {
			row.ObservedAt = observedAt.Format(time.RFC3339Nano)
		}
		if row.Name == "" {
			row.Name = account.Profile
		}
		if row.Plan == "" && account.QuotaView != nil {
			row.Plan = account.QuotaView.Plan
		}
		attributionSince := floor
		if since, e := time.Parse(time.RFC3339Nano, a.AssignedAt); e == nil && (a.AssignedTo != "" || a.Team != "") {
			if since.Before(floor) {
				since = floor
			}
			attributionSince = since
			if since.After(floor) {
				preFilter := store.CostObservationFilter{AccountScope: key, Since: floor, Until: since}
				preTotals, preErr := st.SummarizeCostEvidence(preFilter)
				if preErr != nil {
					writeError(w, http.StatusInternalServerError, "report cost evidence unavailable")
					return
				}
				addManagerCostTotals(&preAttributionTotals, preTotals)
				preSources, preErr := st.CostSourcesFor(preFilter)
				if preErr != nil {
					writeError(w, http.StatusInternalServerError, "report cost evidence unavailable")
					return
				}
				for _, source := range preSources {
					preAttributionSources[source] = struct{}{}
				}
			}
		}
		row.Windows, err = st.ManagerReportWindows(ctx, account.Provider, key, attributionSince, now)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "report history unavailable")
			return
		}
		// Cost evidence is read for the same boundary as the allocation: a new
		// assignee never inherits consumption from before their assignment.
		row.CostEvidence, err = managerAccountCostEvidence(st, key, attributionSince)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "report cost evidence unavailable")
			return
		}
		if row.CostEvidence.ObservationCount == 0 {
			row.CostEvidence = nil
		}
		row.MeasuredCostStatus = measuredCostStatus(row.CostEvidence)
		seen[key] = len(out)
		reportedScopes[key] = true
		representatives[key] = account
		out = append(out, row)
	}
	manual, err := st.ListManualSubscriptions(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report subscriptions unavailable")
		return
	}
	manualOut := manualReportAccounts(manual, byScope, reportedScopes)
	var preAttributionCost *managerCostEvidence
	if preAttributionTotals.ObservationCount > 0 {
		sources := make([]string, 0, len(preAttributionSources))
		for source := range preAttributionSources {
			sources = append(sources, source)
		}
		sort.Strings(sources)
		preAttributionCost = managerCostEvidenceFrom(preAttributionTotals, sources)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Person != out[j].Person {
			return out[i].Person < out[j].Person
		}
		if out[i].Provider != out[j].Provider {
			return out[i].Provider < out[j].Provider
		}
		return out[i].Name < out[j].Name
	})
	// Shared accounts that Nexus did not launch have no verified scope. They are
	// reported as an explicit unattributed bucket: never prorated across people.
	unattributedFilter := store.CostObservationFilter{UnattributedOnly: true, Since: floor}
	unattributedTotals, err := st.SummarizeCostEvidence(unattributedFilter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report cost evidence unavailable")
		return
	}
	unattributedSources, err := st.CostSourcesFor(unattributedFilter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report cost evidence unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"days": days, "generated_at": now, "accounts": out, "manual_accounts": manualOut,
		"unattributed_cost":    managerCostEvidenceFrom(unattributedTotals, unattributedSources),
		"pre_attribution_cost": preAttributionCost,
	})
}

// managerAccountNewer chooses the display representative for aliases of one
// verified account. The latest quota observation wins; LastChecked breaks
// ties when a provider read is missing.
func managerAccountNewer(candidate, current nexus.ProviderAccount, now time.Time) bool {
	candidateAt := managerReportObservationAt(candidate, now)
	currentAt := managerReportObservationAt(current, now)
	if !candidateAt.Equal(currentAt) {
		return candidateAt.After(currentAt)
	}
	if !candidate.LastChecked.Equal(current.LastChecked) {
		return candidate.LastChecked.After(current.LastChecked)
	}
	return candidate.Profile < current.Profile
}

func managerReportObservationAt(account nexus.ProviderAccount, now time.Time) time.Time {
	if account.QuotaView == nil || account.QuotaView.FetchedAt.IsZero() {
		return time.Time{}
	}
	status := strings.ToUpper(strings.TrimSpace(account.QuotaView.Status))
	if status != "LIVE" && status != "CACHED" && status != "OK" && status != "RATE_LIMITED" {
		return time.Time{}
	}
	age := now.Sub(account.QuotaView.FetchedAt)
	if age < -time.Minute || age > quota.DefaultTTL {
		return time.Time{}
	}
	return account.QuotaView.FetchedAt
}

func manualReportAccounts(manual []store.ManualSubscription, byScope map[string]store.ManagerAssignment, seen map[string]bool) []managerReportAccount {
	manualOut := make([]managerReportAccount, 0)
	for _, item := range manual {
		if item.LinkedScope == "" && item.Archived {
			continue
		}
		if item.LinkedScope != "" && seen[item.LinkedScope] {
			continue
		}
		row := managerReportAccount{
			Provider: item.Provider, Name: item.Name, Person: item.AssignedTo,
			Team: item.Team, Plan: item.PlanLabel, Ownership: item.Ownership,
			Subscription: &item.Subscription, Windows: []store.ManagerReportWindow{},
			MeasuredCostStatus: "not_reported",
		}
		if item.LinkedScope != "" {
			if assignment, ok := byScope[item.LinkedScope]; ok {
				row.Person, row.Team, row.Plan, row.Ownership = assignment.AssignedTo, assignment.Team, assignment.PlanLabel, assignment.Ownership
				row.Target, row.AssignedAt, row.Subscription = assignment.TargetPercent, assignment.AssignedAt, assignment.Subscription
			} else {
				// The current declaration is absent. Do not resurrect an old price.
				row.Subscription = nil
			}
		}
		manualOut = append(manualOut, row)
	}
	return manualOut
}
