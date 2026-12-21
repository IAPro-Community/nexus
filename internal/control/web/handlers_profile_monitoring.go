package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/profile"
)

const profileMonitoringPath = "/api/v1/profiles/monitoring"

func (h *NexusHandler) handleProfileMonitoring(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h == nil || h.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "profile monitoring unavailable")
		return
	}
	session := h.auth.AuthenticateRequest(r)
	if session == nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !session.CanControl() {
		writeError(w, http.StatusForbidden, "controller permission required")
		return
	}

	switch r.Method {
	case http.MethodGet:
		provider := strings.TrimSpace(r.URL.Query().Get("provider"))
		name := strings.TrimSpace(r.URL.Query().Get("profile"))
		if err := validateMonitoringProfile(provider, name); err != nil {
			writeError(w, http.StatusBadRequest, "invalid provider or profile")
			return
		}
		if !profile.Exists(provider, name) {
			writeError(w, http.StatusNotFound, "profile not found")
			return
		}
		state, err := profilepolicy.GetMonitoringPolicy(provider, name)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "monitoring policy unavailable")
			return
		}
		writeJSON(w, http.StatusOK, state)
	case http.MethodPut:
		var body struct {
			Provider         string `json:"provider"`
			Profile          string `json:"profile"`
			Enabled          *bool  `json:"enabled"`
			ExpectedRevision *int64 `json:"expected_revision"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF || body.Enabled == nil || body.ExpectedRevision == nil {
			writeError(w, http.StatusBadRequest, "invalid monitoring policy")
			return
		}
		provider := strings.TrimSpace(body.Provider)
		name := strings.TrimSpace(body.Profile)
		if err := validateMonitoringProfile(provider, name); err != nil || *body.ExpectedRevision < 0 {
			writeError(w, http.StatusBadRequest, "invalid provider, profile, or revision")
			return
		}
		if !profile.Exists(provider, name) {
			writeError(w, http.StatusNotFound, "profile not found")
			return
		}
		actor := "local-controller"
		if session.Remote {
			actor = "remote-controller"
			if session.DeviceID != "" {
				actor += ":" + session.DeviceID
			}
		}
		state, _, err := profilepolicy.UpdateMonitoringPolicy(provider, name, *body.Enabled, *body.ExpectedRevision, actor, time.Now().UTC())
		switch {
		case errors.Is(err, profilepolicy.ErrMonitoringPolicyConflict):
			writeJSON(w, http.StatusConflict, map[string]any{"error": "monitoring policy changed; reload the profile", "current": state})
		case errors.Is(err, profilepolicy.ErrProfileBusy):
			writeJSON(w, http.StatusConflict, map[string]any{"error": "profile has active work or a reserved launch; it was not interrupted", "current": state})
		case errors.Is(err, profilepolicy.ErrAdmissionUnavailable):
			writeError(w, http.StatusServiceUnavailable, "monitoring admission state is unavailable")
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not update monitoring policy")
		default:
			writeJSON(w, http.StatusOK, state)
		}
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func validateMonitoringProfile(provider, name string) error {
	if provider == "" || name == "" {
		return errors.New("provider and profile are required")
	}
	if err := profile.ValidateProvider(provider); err != nil {
		return err
	}
	return profile.ValidateName(name)
}
