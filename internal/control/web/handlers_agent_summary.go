package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// Below this share of its tightest window an account is worth a line. It is
// the same limit as in the accounts screen (NEAR_LIMIT_PERCENT).
const lowAccountPercent = quota.NearLimitPercent

type finishedAgentView struct {
	Key         string    `json:"key"`
	RuntimeID   string    `json:"runtime_id"`
	RuntimeOpen bool      `json:"runtime_open"`
	ProviderID  string    `json:"provider_id"`
	ProjectID   string    `json:"project_id"`
	ProjectName string    `json:"project_name"`
	Title       string    `json:"title"`
	Failed      bool      `json:"failed"`
	FinishedAt  time.Time `json:"finished_at"`
}

type lowAccountView struct {
	Provider         string     `json:"provider"`
	Profile          string     `json:"profile"`
	RemainingPercent *float64   `json:"remaining_percent,omitempty"`
	ResetAt          *time.Time `json:"reset_at,omitempty"`
}

type missionTargetView struct {
	MissionID string `json:"mission_id"`
	ProjectID string `json:"project_id"`
}

type agentSummaryView struct {
	Waiting        []registry.RuntimeSession `json:"waiting"`
	Missions       int                       `json:"missions"`
	MissionTargets []missionTargetView       `json:"mission_targets"`
	Finished       []finishedAgentView       `json:"finished"`
	Account        *lowAccountView           `json:"account,omitempty"`
}

// handleAgentSummary answers what the phone shows above its agent list: who
// waits, who finished and which account runs low. Like the notices, it only
// knows agents opened in Nexus, including those typed into its terminals.
func (s *Server) handleAgentSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx := r.Context()
	view := agentSummaryView{
		Waiting: []registry.RuntimeSession{}, MissionTargets: []missionTargetView{}, Finished: []finishedAgentView{},
	}
	pending, ok := s.waitingForUser(ctx)
	if !ok {
		// An empty answer would say that nobody waits.
		writeError(w, http.StatusServiceUnavailable, "attention state unavailable")
		return
	}
	missionTargets := make(map[string]struct{})
	for _, item := range pending {
		if item.runtimeID == "" && strings.TrimSpace(item.missionID) != "" {
			key := strings.TrimSpace(item.projectID) + "\x00" + strings.TrimSpace(item.missionID)
			if _, exists := missionTargets[key]; !exists {
				missionTargets[key] = struct{}{}
				view.MissionTargets = append(view.MissionTargets, missionTargetView{
					MissionID: strings.TrimSpace(item.missionID), ProjectID: strings.TrimSpace(item.projectID),
				})
			}
		}
	}
	view.Missions = len(view.MissionTargets)
	if s.runtimeAttention != nil {
		waiting, err := s.runtimeAttention(ctx)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "attention state unavailable")
			return
		}
		for _, sess := range waiting {
			if runtimeNeedsUser(sess) {
				view.Waiting = append(view.Waiting, sanitizeSession(sess))
			}
		}
	}
	if s.runtimeEnded != nil {
		ended, err := s.runtimeEnded(ctx)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "attention state unavailable")
			return
		}
		for _, item := range ended {
			if !notify.CategoryPreferenceEnabled(finishedCategory(item.Reason)) {
				continue
			}
			view.Finished = append(view.Finished, finishedAgentView{
				Key: item.Key, RuntimeID: item.Session.RuntimeID, RuntimeOpen: item.RuntimeOpen,
				ProviderID: item.Session.AgentProvider(), ProjectID: item.Session.ProjectID,
				ProjectName: item.Session.ProjectName, Title: item.Session.Title,
				Failed: item.Reason == nexus.FinishReasonError, FinishedAt: item.FinishedAt,
			})
		}
	}
	if s.accountsInUse != nil {
		// A missing measurement never hides who waits.
		if accounts, err := s.accountsInUse(ctx); err == nil {
			view.Account = lowestAccount(accounts, time.Now())
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, view)
}

// accountsOf keeps the accounts that active agents work with: a low account
// nobody uses is not worth a line on the phone.
func accountsOf(sessions []registry.RuntimeSession, accounts []nexus.HUDProvider) []nexus.HUDProvider {
	key := func(provider, profile string) string {
		return strings.ToLower(strings.TrimSpace(provider)) + "\x00" + strings.ToLower(strings.TrimSpace(profile))
	}
	inUse := map[string]bool{}
	for _, sess := range sessions {
		if sess.ProfileID != "" && sess.IsActive() && sess.HostLive() {
			inUse[key(sess.ProviderID, sess.ProfileID)] = true
		}
	}
	kept := make([]nexus.HUDProvider, 0, len(inUse))
	for _, account := range accounts {
		if inUse[key(account.Provider, account.Profile)] {
			kept = append(kept, account)
		}
	}
	return kept
}

// lowestAccount picks the account closest to its limit, or none when all have
// room. A window that already reset, or one never measured, proves nothing.
func lowestAccount(accounts []nexus.HUDProvider, now time.Time) *lowAccountView {
	var lowest *lowAccountView
	lowestLeft := float64(lowAccountPercent)
	for _, account := range accounts {
		window := account.LimitingWindow
		if window != nil && window.ResetAt != nil && !window.ResetAt.After(now) {
			continue
		}
		view := &lowAccountView{Provider: account.Provider, Profile: account.Profile}
		left := float64(0)
		switch strings.ToUpper(account.Freshness) {
		case "LIVE", "CACHED", "ESTIMATED", "RATE_LIMITED":
			if window != nil && window.RemainingPercent != nil && !strings.EqualFold(window.Status, "UNKNOWN") {
				view.RemainingPercent, view.ResetAt = window.RemainingPercent, window.ResetAt
				left = *window.RemainingPercent
			}
		}
		if view.RemainingPercent == nil && !account.RateLimited {
			continue
		}
		if left < lowestLeft {
			lowest, lowestLeft = view, left
		}
	}
	return lowest
}
