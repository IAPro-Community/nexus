package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/flags"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

type hudResponse struct {
	Enabled bool            `json:"enabled"`
	Rollout string          `json:"rollout"`
	State   *nexus.HUDState `json:"state,omitempty"`
}

// handleHUDState exposes one read-only projection over the existing Nexus
// domains. The handler never starts provider probes, schedulers, Agents, or
// Missions. When the rollout flag is disabled it returns a stable envelope so
// clients can hide the experimental surface without treating the state as an
// operational failure. The projection API defaults on for native HUD;
// the Web widget has an independent, user-controlled visibility preference.
func (h *NexusHandler) handleHUDState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !flags.Enabled(flags.HUD) {
		writeJSON(w, http.StatusOK, hudResponse{Enabled: false, Rollout: "experimental"})
		return
	}
	if h == nil || h.hud == nil {
		writeError(w, http.StatusServiceUnavailable, "HUD projection unavailable")
		return
	}
	state, err := h.hud.State(r.Context(), strings.TrimSpace(r.URL.Query().Get("project_id")))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	// Read the shared runtime registry on every HUD request, OUTSIDE the
	// cached capacity/cost projection. A new Codex/Claude/OpenCode approval
	// must not be delayed by a stale HUD snapshot or focused project filter.
	sessions := registry.DefaultRegistry().List()
	state.RuntimeAttention = nexus.BuildHUDRuntimeAttention(sessions, strings.TrimSpace(r.URL.Query().Get("project_id")))
	// Observe regardless of notification preference so changing the preference
	// does not lose an episode that is still inside its visibility window.
	watcher, now := nexus.DefaultAgentFinishWatcher(), time.Now()
	watcher.Observe(sessions, now)
	state.RuntimeFinished = filterHUDRuntimeFinished(
		watcher.Pending(strings.TrimSpace(r.URL.Query().Get("project_id")), now),
		notify.CategoryPreferenceEnabled(notify.CategoryCompletionRecovery),
		notify.CategoryPreferenceEnabled(notify.CategoryCriticalFailure),
	)
	recordNexHubFromRequest(r)
	writeJSON(w, http.StatusOK, hudResponse{
		Enabled: true,
		Rollout: "experimental",
		State:   &state,
	})
}

func filterHUDRuntimeFinished(
	items []nexus.HUDRuntimeAttention,
	completionEnabled bool,
	criticalEnabled bool,
) []nexus.HUDRuntimeAttention {
	filtered := make([]nexus.HUDRuntimeAttention, 0, len(items))
	for _, item := range items {
		if strings.EqualFold(item.Reason, nexus.FinishReasonError) {
			if criticalEnabled {
				filtered = append(filtered, item)
			}
			continue
		}
		if completionEnabled {
			filtered = append(filtered, item)
		}
	}
	return filtered
}
