package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/desktopcmd"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// handleResourcesList GET /api/v1/resources — returns available provider accounts
// and the scheduler recommendation for the current context.
func (h *NexusHandler) handleResourcesList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	accounts, err := h.resources.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	canControl := false
	if h.auth != nil {
		if session := h.auth.AuthenticateRequest(r); session != nil {
			canControl = session.CanControl()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts":    toWorkspaceResourceDTOs(accounts),
		"policy":      "BALANCED",
		"can_control": canControl,
	})
}

// handleResourcesRefresh POST /api/v1/resources/refresh — force live quota probes then list.
func (h *NexusHandler) handleResourcesRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Provider string `json:"provider"`
		Profile  string `json:"profile"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
	}
	targetProv := strings.TrimSpace(req.Provider)
	targetName := strings.TrimSpace(req.Profile)
	if targetProv == "" {
		targetProv = strings.TrimSpace(r.URL.Query().Get("provider"))
	}
	if targetName == "" {
		targetName = strings.TrimSpace(r.URL.Query().Get("profile"))
	}

	var probeDiagnostics []map[string]any
	if targetProv != "" && targetName != "" {
		outcomes := profile.RefreshUsageBatch(r.Context(), []model.Profile{{Provider: targetProv, Name: targetName}}, sdkproviders.BatchOptions{
			MaxConcurrency:  1,
			PerProbeTimeout: 8 * time.Second,
			GlobalTimeout:   10 * time.Second,
		})
		for _, out := range outcomes {
			if out.Code != "" {
				probeDiagnostics = append(probeDiagnostics, map[string]any{
					"provider": out.Account.Scope.ProviderID,
					"profile":  out.Account.Scope.ProfileID,
					"code":     string(out.Code),
					"message":  out.Snapshot.Error,
				})
			}
		}
	} else {
		profiles, err := profile.List()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		outcomes := profile.RefreshUsageBatch(r.Context(), profiles, sdkproviders.BatchOptions{
			MaxConcurrency:  4,
			PerProbeTimeout: 8 * time.Second,
			GlobalTimeout:   10 * time.Second,
		})
		for _, out := range outcomes {
			if out.Code != "" {
				probeDiagnostics = append(probeDiagnostics, map[string]any{
					"provider": out.Account.Scope.ProviderID,
					"profile":  out.Account.Scope.ProfileID,
					"code":     string(out.Code),
					"message":  out.Snapshot.Error,
				})
			}
		}
	}
	accounts, err := h.resources.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	canControl := false
	if h.auth != nil {
		if session := h.auth.AuthenticateRequest(r); session != nil {
			canControl = session.CanControl()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts":          toWorkspaceResourceDTOs(accounts),
		"policy":            "BALANCED",
		"can_control":       canControl,
		"refreshed":         true,
		"probe_diagnostics": probeDiagnostics,
	})
}

// handleResourceSelect POST /api/v1/resources/select — persist a manually
// selected, eligible resource for an Agent.
func (h *NexusHandler) handleResourceSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		Provider string `json:"provider"`
		Profile  string `json:"profile"`
		Policy   string `json:"policy"`
		AgentID  string `json:"agent_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if strings.TrimSpace(body.AgentID) == "" || strings.TrimSpace(body.Provider) == "" || strings.TrimSpace(body.Profile) == "" {
		writeError(w, http.StatusBadRequest, "agent_id, provider and profile are required")
		return
	}
	if body.Policy != "" && nexus.SchedulerPolicy(body.Policy) != nexus.PolicyManual {
		writeError(w, http.StatusBadRequest, "resource allocation requires MANUAL policy; use a recommendation endpoint for automatic selection")
		return
	}
	allocation, err := h.resources.Allocate(r.Context(), body.AgentID, body.Provider, body.Profile, nexus.PolicyManual)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, allocation)
}

// handleResourceRecommend POST /api/v1/resources/recommend — evaluate accounts against TaskRequirements
func (h *NexusHandler) handleResourceRecommend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Requirements nexus.TaskRequirements `json:"requirements"`
		Policy       string                 `json:"policy"`
		Workspace    string                 `json:"workspace"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	accounts, err := h.resources.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	policy := nexus.SchedulerPolicy(strings.ToUpper(req.Policy))
	if policy == "" {
		policy = nexus.PolicyBalanced
	}
	result, err := h.resources.Recommend(r.Context(), accounts, req.Requirements, policy)
	if err != nil {
		writeError(w, http.StatusRequestTimeout, err.Error())
		return
	}
	order, err := nexus.AccountEntryOrder(r.Context(), req.Workspace)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	nexus.ApplyEntryOrder(&result, order)
	writeJSON(w, http.StatusOK, struct {
		nexus.RecommendationResult
		EntryOrder []nexus.EntryOrderItem `json:"entry_order"`
	}{result, order})
}

// handleDesktopCommand POST /api/v1/desktop/commands
//
// Lets another local surface (the HUD) ask the Desktop window to open a
// specific flow. The command is delivered in-process to the Desktop app; when
// no Desktop window is attached the request fails instead of being queued.
func (h *NexusHandler) handleDesktopCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Action    string `json:"action"`
		Draft     string `json:"draft"`
		ProjectID string `json:"project_id"`
		RuntimeID string `json:"runtime_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	command, err := desktopcmd.Validate(desktopcmd.Command{
		Action:    req.Action,
		Draft:     req.Draft,
		ProjectID: req.ProjectID,
		RuntimeID: req.RuntimeID,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	accepted := desktopcmd.Dispatch(command)
	if !accepted && h.nexLocalControllerSession(r) != "" {
		// The Desktop may be attached to this Core from its own process.
		accepted, err = h.desktopBridge.Navigate(r.Context(), command)
		if err != nil {
			writeError(w, http.StatusGatewayTimeout, "desktop navigation outcome unknown")
			return
		}
	}
	if !accepted {
		writeError(w, http.StatusConflict, "desktop window unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "dispatched", "action": command.Action})
}
