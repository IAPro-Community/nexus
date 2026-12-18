package web

import (
	"net/http"
	"sort"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type managerReportAccount struct {
	Provider     string                      `json:"provider"`
	Name         string                      `json:"name"`
	Person       string                      `json:"person"`
	Team         string                      `json:"team"`
	Plan         string                      `json:"plan"`
	Ownership    string                      `json:"ownership"`
	Target       *int                        `json:"target_percent"`
	AssignedAt   string                      `json:"assigned_at"`
	Windows      []store.ManagerReportWindow `json:"windows"`
	Subscription *store.ManagerSubscription  `json:"subscription,omitempty"`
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
	accounts, err := h.resources.List(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "report account registry unavailable")
		return
	}
	seen := make(map[string]bool)
	out := make([]managerReportAccount, 0)
	for _, account := range accounts {
		if !account.Authenticated || account.AccountWarning != "" || !account.Scope.Verifiable() ||
			account.Scope.ProviderID != account.Provider || account.Scope.ProfileID != account.Profile {
			continue
		}
		key := account.Scope.Key()
		a := byScope[key]
		if seen[key] {
			continue
		}
		seen[key] = true
		row := managerReportAccount{
			Provider: account.Provider, Name: account.DisplayName, Person: a.AssignedTo,
			Team: a.Team, Plan: a.PlanLabel, Ownership: a.Ownership, Target: a.TargetPercent,
			AssignedAt: a.AssignedAt, Subscription: a.Subscription, Windows: []store.ManagerReportWindow{},
		}
		if row.Name == "" {
			row.Name = account.Profile
		}
		if row.Plan == "" && account.QuotaView != nil {
			row.Plan = account.QuotaView.Plan
		}
		if since, e := time.Parse(time.RFC3339Nano, a.AssignedAt); e == nil && a.AssignedTo != "" {
			if since.Before(floor) {
				since = floor
			}
			row.Windows, err = st.ManagerReportWindows(ctx, account.Provider, key, since, now)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "report history unavailable")
				return
			}
		}
		out = append(out, row)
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
	writeJSON(w, http.StatusOK, map[string]any{"days": days, "generated_at": now, "accounts": out})
}
