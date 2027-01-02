package web

import (
	"net/http"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

type managerUsageResponse struct {
	nexus.ManagerUsage
	// Collection is the regular recording of quota readings. Only a full
	// controller may change it, never the network-only Manager.
	Collection struct {
		Enabled   bool `json:"enabled"`
		CanChange bool `json:"can_change"`
	} `json:"collection"`
	ProjectsHidden bool `json:"projects_hidden"`
}

// handleManagerUsage serves the recorded history behind the Manager charts.
// It never starts a collection. Project names stay on this machine's own
// controllers: they are left out for Manager-only and internal-network access.
func (h *NexusHandler) handleManagerUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	session := h.auth.AuthenticateRequest(r)
	if session == nil || !session.CanManage() {
		writeError(w, http.StatusForbidden, "manager permission required")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	days, ok := map[string]int{"": 30, "7": 7, "30": 30, "90": 90}[r.URL.Query().Get("days")]
	if !ok {
		writeError(w, http.StatusBadRequest, "days must be 7, 30 or 90")
		return
	}
	if h.nexus == nil || h.nexus.Store() == nil {
		writeError(w, http.StatusServiceUnavailable, "manager unavailable")
		return
	}
	st := h.nexus.Store()
	controller := session.CanControl() && !h.managerInternal
	usage, err := nexus.ReadManagerUsage(r.Context(), st, days, controller, time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "manager usage unavailable")
		return
	}
	prefs, err := st.GetCapacityPreferences()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "manager usage unavailable")
		return
	}
	out := managerUsageResponse{ManagerUsage: usage, ProjectsHidden: !controller}
	out.Collection.Enabled = prefs.Enabled && prefs.BackgroundEnabled
	out.Collection.CanChange = controller
	writeJSON(w, http.StatusOK, out)
}
