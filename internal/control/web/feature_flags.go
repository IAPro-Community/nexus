package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// Optional product capabilities are on unless the user turned them off in
// Settings or whoever starts Nexus set the environment switch.
// Never use a UI/localStorage query parameter as authorization to run them.
const featureComposer = nexus.FeatureComposer
const featureFlow = nexus.FeatureFlow
const featureMissions = nexus.FeatureMissions
const featureParallelChallenge = nexus.FeatureParallelChallenge
const featureComparisonLab = nexus.FeatureComparisonLab
const featureVoiceActions = nexus.FeatureVoiceActions
const featureNexProactivity = nexus.FeatureNexProactivity
const featureDesignInspect = nexus.FeatureDesignInspect
const featureVisualDiff = nexus.FeatureVisualDiff

func optionalFeatureEnabled(feature string) bool {
	return nexus.AdvancedFeatureEnabled(feature)
}

func optionalFeatureUnavailable(w http.ResponseWriter, feature string) {
	writeError(w, http.StatusNotFound,
		"feature "+strings.ToLower(feature)+" is turned off; turn it on in Settings > Features")
}

// The existing execution history stays readable and cancelable when a feature
// is retired. Only NEW mutations require an opt-in. Do not block shutdown.
func optionalFeatureMutationBlocked(w http.ResponseWriter, r *http.Request, feature string) bool {
	if optionalFeatureEnabled(feature) || isReadOnlyMethod(r.Method) {
		return false
	}
	// Only exact shutdown routes may bypass the admission gate.
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if r.Method == http.MethodPost && feature == featureMissions {
		if len(parts) == 5 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "runs" &&
			(parts[4] == "cancel" || parts[4] == "pause") {
			return false
		}
		if len(parts) == 7 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "projects" &&
			parts[4] == "maestro" && parts[5] == "submissions" && parts[6] == "cancel" {
			return false
		}
	}
	optionalFeatureUnavailable(w, feature)
	return true
}

func requireOptionalFeature(feature string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !optionalFeatureEnabled(feature) {
			optionalFeatureUnavailable(w, feature)
			return
		}
		next(w, r)
	}
}

func requireOptionalMutation(feature string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if optionalFeatureMutationBlocked(w, r, feature) {
			return
		}
		next(w, r)
	}
}

func featureForProjectMutation(path string) string {
	switch {
	case strings.HasSuffix(path, "/composer-sessions"),
		strings.HasSuffix(path, "/maestro/compose-preview"):
		return featureComposer
	case strings.HasSuffix(path, "/plans"),
		strings.HasSuffix(path, "/maestro/route-preview"):
		return featureFlow
	case strings.HasSuffix(path, "/maestro/runs"),
		strings.HasSuffix(path, "/maestro/submissions"),
		strings.HasSuffix(path, "/maestro/submissions/cancel"):
		return featureMissions
	}
	return ""
}

// Browser core remains available; advanced operations require explicit opt-in.
func browserAdvancedFeatureGate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/inspect"):
			if !optionalFeatureEnabled(featureDesignInspect) {
				optionalFeatureUnavailable(w, featureDesignInspect)
				return
			}
		case strings.HasSuffix(r.URL.Path, "/visual-diff"):
			if !optionalFeatureEnabled(featureVisualDiff) {
				optionalFeatureUnavailable(w, featureVisualDiff)
				return
			}
		}
		next(w, r)
	}
}

// handleEffectiveAdvancedFeatures: GET reads every feature, PUT
// {"feature": "FLOW", "enabled": false} saves one choice. Both answer with the
// effective state.
func handleEffectiveAdvancedFeatures(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var choice struct {
			Feature string `json:"feature"`
			Enabled *bool  `json:"enabled"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&choice); err != nil || choice.Enabled == nil {
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}
		switch err := nexus.SetAdvancedFeature(choice.Feature, *choice.Enabled); {
		case errors.Is(err, nexus.ErrUnknownFeature):
			writeError(w, http.StatusBadRequest, "unknown feature")
			return
		case errors.Is(err, nexus.ErrFeatureLocked):
			writeError(w, http.StatusConflict, "feature is set by the environment")
			return
		case err != nil:
			writeError(w, http.StatusInternalServerError, "feature setting could not be saved")
			return
		}
		if choice.Feature == featureMissions && *choice.Enabled {
			nexus.Default().StartScheduleLoop()
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, nexus.AdvancedFeatureSnapshot())
}
