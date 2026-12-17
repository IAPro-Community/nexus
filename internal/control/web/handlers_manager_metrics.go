package web

import (
	"net/http"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/capacitymonitor"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type managerWindowMetric struct {
	ScopeKey        string                        `json:"scope_key"`
	Provider        string                        `json:"provider"`
	Profile         string                        `json:"profile"`
	Group           string                        `json:"group"`
	Kind            string                        `json:"kind"`
	ExpiresAt       time.Time                     `json:"expires_at"`
	ResetAt         *time.Time                    `json:"reset_at,omitempty"`
	Forecast        *capacitymonitor.PaceForecast `json:"forecast,omitempty"`
	MeanPeak        *float64                      `json:"mean_peak,omitempty"`
	Cycles          int                           `json:"cycles"`
	AssignmentSince string                        `json:"assignment_since,omitempty"`
}

// handleManagerMetrics only reads existing local capacity evidence. The
// client must match the current verified account and quota dimensions.
func (h *NexusHandler) handleManagerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	// Authorization precedes availability for the same reason as the
	// assignments handler: do not report internal resource state to a caller
	// that has not proven a controller session.
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	if session := h.auth.AuthenticateRequest(r); session == nil || !session.CanControl() {
		writeError(w, http.StatusForbidden, "manager permission required")
		return
	}
	if h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	st := h.nexus.Store()
	ctx := r.Context()
	now := time.Now().UTC()
	assignments, err := st.ListManagerAssignments(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "manager assignments unavailable")
		return
	}
	byScope := make(map[string]store.ManagerAssignment, len(assignments))
	for _, a := range assignments {
		byScope[a.ScopeKey] = a
	}
	observations, err := st.ListCapacityObservations()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "manager metrics unavailable")
		return
	}
	result := make([]managerWindowMetric, 0)
	for _, o := range observations {
		if o.AccountScope == "" || o.WindowKind == "" || !o.FreshAt(now) ||
			(o.Status != "LIVE" && o.Status != "CACHED" && o.Status != "OK") {
			continue
		}
		expiry := store.CapacityObservationExpiry(o.FetchedAt, &o.ExpiresAt, o.ResetAt)
		if !expiry.After(now) {
			continue
		}
		m := managerWindowMetric{
			ScopeKey: o.AccountScope, Provider: o.Provider, Profile: o.Profile,
			Group: o.QuotaGroup, Kind: o.WindowKind, ExpiresAt: expiry, ResetAt: o.ResetAt,
		}
		if o.ResetAt != nil {
			if samples, e := st.ListCapacityPaceSamplesForResource(o, now.Add(-24*time.Hour)); e == nil {
				m.Forecast = capacitymonitor.ForecastForObservation(samples, o, now)
			}
		}
		if a, ok := byScope[o.AccountScope]; ok && a.AssignedTo != "" {
			if since, e := time.Parse(time.RFC3339Nano, a.AssignedAt); e == nil {
				if floor := now.Add(-30 * 24 * time.Hour); since.Before(floor) {
					since = floor
				}
				m.AssignmentSince = a.AssignedAt
				m.MeanPeak, m.Cycles, _ = st.ManagerObservedPeak(ctx, o, since, now)
			}
		}
		result = append(result, m)
	}
	writeJSON(w, http.StatusOK, result)
}
