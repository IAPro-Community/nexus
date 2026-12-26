package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOptionalFeatureEnvironment(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	if !optionalFeatureEnabled(featureFlow) {
		t.Fatal("features are on when nobody decided otherwise")
	}
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	if optionalFeatureEnabled(featureFlow) {
		t.Fatal("the global switch turns everything off")
	}
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	if !optionalFeatureEnabled(featureFlow) {
		t.Fatal("global plus individual opt-in must enable feature")
	}
	t.Setenv("NEXUS_FEATURE_FLOW", "1")
	if optionalFeatureEnabled(featureFlow) {
		t.Fatal("only explicit true is accepted")
	}
}

func TestOptionalMutationGatePreservesHistoryAndCancellation(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	reached := 0
	handler := requireOptionalMutation(featureMissions, func(w http.ResponseWriter, r *http.Request) {
		reached++
		w.WriteHeader(http.StatusNoContent)
	})
	check := func(method, path string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != want {
			t.Errorf("%s %s: got %d, want %d", method, path, rec.Code, want)
		}
	}
	check(http.MethodGet, "/api/v1/runs/legacy", http.StatusNoContent)
	check(http.MethodPost, "/api/v1/runs/legacy/resume", http.StatusNotFound)
	check(http.MethodPost, "/api/v1/runs/legacy/resume/cancel", http.StatusNotFound)
	check(http.MethodPost, "/api/v1/runs/legacy/cancel", http.StatusNoContent)
	check(http.MethodDelete, "/api/v1/runs/legacy", http.StatusNotFound)
	if reached != 2 {
		t.Fatalf("got %d allowed handlers, want 2", reached)
	}
}

func TestProjectOptionalRoutesAreScoped(t *testing.T) {
	paths := []string{
		"/api/v1/projects/p/agents",
		"/api/v1/projects/p/shell",
		"/api/v1/projects/p/maestro/compose-preview",
		"/api/v1/projects/p/plans",
		"/api/v1/projects/p/maestro/runs",
	}
	want := []string{"", "", featureComposer, featureFlow, featureMissions}
	for i, path := range paths {
		if got := featureForProjectMutation(path); got != want[i] {
			t.Errorf("%s: got %q, want %q", path, got, want[i])
		}
	}
}

func TestEffectiveAdvancedFeaturesEndpointIsNotCached(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "false")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeatures(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/features", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("feature snapshot status=%d cache=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	var payload struct {
		Global   bool            `json:"global"`
		Features map[string]bool `json:"features"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Global || payload.Features["MISSIONS"] {
		t.Fatal("global off must override individual opt-in")
	}
	rec = httptest.NewRecorder()
	handleEffectiveAdvancedFeatures(rec, httptest.NewRequest(http.MethodPost, "/api/v1/system/features", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("only GET and PUT exist, got %d", rec.Code)
	}
}

func TestFeatureChoiceIsSavedAndApplied(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	t.Setenv("NEXUS_FEATURE_COMPOSER", "true")
	put := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handleEffectiveAdvancedFeatures(rec, httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(body)))
		return rec
	}
	if rec := put(`{"feature":"FLOW","enabled":false}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"FLOW":false`) {
		t.Fatalf("turn off: %d %s", rec.Code, rec.Body)
	}
	if optionalFeatureEnabled(featureFlow) {
		t.Fatal("the choice must apply at once, without a restart")
	}
	for body, want := range map[string]int{
		`{"feature":"COMPOSER","enabled":false}`: http.StatusConflict,
		`{"feature":"OTHER","enabled":true}`:     http.StatusBadRequest,
		`{"feature":"FLOW"}`:                     http.StatusBadRequest,
	} {
		if rec := put(body); rec.Code != want {
			t.Errorf("%s: %d, want %d", body, rec.Code, want)
		}
	}
}

func TestCrossFeatureOperationsRejectDisabledDestination(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_COMPOSER", "true")
	t.Setenv("NEXUS_FEATURE_FLOW", "false")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	h := &NexusHandler{}
	rec := httptest.NewRecorder()
	h.handlePromptArtifact(rec, httptest.NewRequest(http.MethodPost, "/api/v1/prompt-artifacts/legacy/flow", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("materialize disabled Flow: %d", rec.Code)
	}
	t.Setenv("NEXUS_FEATURE_COMPOSER", "false")
	rec = httptest.NewRecorder()
	h.handleRunPlanningReview(rec, httptest.NewRequest(http.MethodPost, "/api/v1/runs/legacy/planning-review", nil), "legacy")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("create disabled Composer: %d", rec.Code)
	}
}
