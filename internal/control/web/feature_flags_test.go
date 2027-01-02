package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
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

func TestDeleteFeatureSettingsResetsUnreadableChoicesToOff(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureFlow, true); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	paused := false
	handleEffectiveAdvancedFeaturesWithHooks(
		rec,
		httptest.NewRequest(http.MethodDelete, "/api/v1/system/features", nil),
		func(context.Context) (bool, error) { return false, nil },
		func(context.Context) error { paused = true; return nil },
		func(context.Context) error { return nil },
	)
	if rec.Code != http.StatusOK || nexus.AdvancedFeatureEnabled(nexus.FeatureFlow) {
		t.Fatalf("reset must replace unreadable settings with a safe off state: %d %s", rec.Code, rec.Body)
	}
	if !paused || nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
		t.Fatalf("reset must also pause Mission workers and leave Missions off: paused=%v enabled=%v", paused, nexus.AdvancedFeatureEnabled(nexus.FeatureMissions))
	}
}

func TestDeleteFeatureSettingsDoesNotPauseEnvironmentEnabledMissions(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	rec := httptest.NewRecorder()
	paused := false
	handleEffectiveAdvancedFeaturesWithHooks(
		rec,
		httptest.NewRequest(http.MethodDelete, "/api/v1/system/features", nil),
		func(context.Context) (bool, error) { return false, nil },
		func(context.Context) error { paused = true; return nil },
		func(context.Context) error { return nil },
	)
	if rec.Code != http.StatusOK || paused || !nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
		t.Fatalf("reset must preserve environment-forced Missions without pausing: status=%d paused=%v enabled=%v body=%s", rec.Code, paused, nexus.AdvancedFeatureEnabled(nexus.FeatureMissions), rec.Body)
	}
}

func TestEnablingMissionsIsIdempotentAndChecksEnvironmentLockFirst(t *testing.T) {
	t.Run("already enabled", func(t *testing.T) {
		t.Setenv("NEXUS_DATA_DIR", t.TempDir())
		t.Setenv("NEXUS_FEATURES_ENABLED", "")
		t.Setenv("NEXUS_FEATURE_MISSIONS", "")
		if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, true); err != nil {
			t.Fatal(err)
		}
		pendingChecks := 0
		rec := httptest.NewRecorder()
		handleEffectiveAdvancedFeaturesWithHooks(
			rec,
			httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true}`)),
			func(context.Context) (bool, error) { pendingChecks++; return true, nil },
			func(context.Context) error { return nil },
			func(context.Context) error { t.Fatal("idempotent enable must not recover again"); return nil },
		)
		if rec.Code != http.StatusOK || pendingChecks != 0 {
			t.Fatalf("already enabled Mission request should be a no-op: status=%d pendingChecks=%d body=%s", rec.Code, pendingChecks, rec.Body)
		}
	})

	t.Run("environment locked off", func(t *testing.T) {
		t.Setenv("NEXUS_DATA_DIR", t.TempDir())
		t.Setenv("NEXUS_FEATURES_ENABLED", "true")
		t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
		pendingChecks := 0
		rec := httptest.NewRecorder()
		handleEffectiveAdvancedFeaturesWithHooks(
			rec,
			httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true}`)),
			func(context.Context) (bool, error) { pendingChecks++; return true, nil },
			func(context.Context) error { return nil },
			func(context.Context) error { return nil },
		)
		if rec.Code != http.StatusConflict || pendingChecks != 0 || !strings.Contains(rec.Body.String(), "feature is set by the environment") {
			t.Fatalf("environment lock should be reported before confirmation: status=%d pendingChecks=%d body=%s", rec.Code, pendingChecks, rec.Body)
		}
	})
}

func TestResetFeatureSettingsReportsActiveMissionPauseFailure(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeaturesWithHooks(
		rec,
		httptest.NewRequest(http.MethodDelete, "/api/v1/system/features", nil),
		func(context.Context) (bool, error) { return false, nil },
		func(context.Context) error { return errors.New("worker did not stop") },
		func(context.Context) error { return nil },
	)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "MISSION_PAUSE_INCOMPLETE") {
		t.Fatalf("reset must show partial pause: %d %s", rec.Code, rec.Body)
	}
	if nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) || !nexus.AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatal("reset must keep Missions off and show the held state")
	}
}

func TestEnablingMissionsWithDurableWorkNeedsConfirmation(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, false); err != nil {
		t.Fatal(err)
	}
	checks := 0
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeaturesWithPendingCheck(
		rec,
		httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true}`)),
		func(context.Context) (bool, error) {
			checks++
			return true, nil
		},
	)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "PENDING_MISSION_WORK") {
		t.Fatalf("pending schedules must block an unconfirmed enable, got %d %s", rec.Code, rec.Body)
	}
	if checks != 1 || nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
		t.Fatalf("the rejected request changed Missions or skipped its check: checks=%d", checks)
	}
}

func TestIdempotentMissionEnableRestartsScheduleLoop(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	startCalls := 0
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeaturesWithScheduleStarter(
		rec,
		httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true}`)),
		func(context.Context) (bool, error) { return false, nil },
		func(context.Context) error { return nil },
		func(context.Context) error { return nil },
		func() { startCalls++ },
	)
	if rec.Code != http.StatusOK || startCalls != 1 {
		t.Fatalf("idempotent enable should ensure the scheduler is running: status=%d starts=%d body=%s", rec.Code, startCalls, rec.Body)
	}
}

func TestDisablingMissionsClosesAdmissionBeforePausingAndReportsPartialFailure(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	called := false
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeaturesWithHooks(
		rec,
		httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":false}`)),
		func(context.Context) (bool, error) { return false, nil },
		func(context.Context) error {
			called = true
			if nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
				t.Fatal("admission remained open while pausing existing runs")
			}
			return errors.New("worker did not stop")
		},
		func(context.Context) error { return nil },
	)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "MISSION_PAUSE_INCOMPLETE") {
		t.Fatalf("partial pause must be visible: %d %s", rec.Code, rec.Body)
	}
	if !called || nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) || !nexus.AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatalf("mission safety state lost: called=%v enabled=%v held=%v", called, nexus.AdvancedFeatureEnabled(nexus.FeatureMissions), nexus.AdvancedFeatureSnapshot().MissionsHeld)
	}
}

func TestMissionPauseContinuesAfterSettingsRequestDisconnects(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			t.Setenv("NEXUS_DATA_DIR", t.TempDir())
			t.Setenv("NEXUS_FEATURES_ENABLED", "")
			t.Setenv("NEXUS_FEATURE_MISSIONS", "")
			if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, true); err != nil {
				t.Fatal(err)
			}
			body := strings.NewReader(`{"feature":"MISSIONS","enabled":false}`)
			if method == http.MethodDelete {
				body = strings.NewReader("")
			}
			req := httptest.NewRequest(method, "/api/v1/system/features", body)
			ctx, cancel := context.WithCancel(req.Context())
			cancel()
			req = req.WithContext(ctx)
			rec := httptest.NewRecorder()
			pauseCalled := false
			handleEffectiveAdvancedFeaturesWithHooks(
				rec,
				req,
				func(context.Context) (bool, error) { return false, nil },
				func(pauseCtx context.Context) error {
					pauseCalled = true
					if pauseCtx.Err() != nil {
						return pauseCtx.Err()
					}
					return nil
				},
				func(context.Context) error { return nil },
			)
			if !pauseCalled || rec.Code != http.StatusOK {
				t.Fatalf("disconnected request canceled the safety pause: called=%v status=%d body=%s", pauseCalled, rec.Code, rec.Body)
			}
		})
	}
}

func TestConfirmedMissionWorkRunsRecoveryOnlyAfterExplicitConfirmation(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, false); err != nil {
		t.Fatal(err)
	}
	checks := 0
	recovered := 0
	hasWork := func(context.Context) (bool, error) {
		checks++
		return true, nil
	}
	recover := func(context.Context) error { recovered++; return nil }
	request := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handleEffectiveAdvancedFeaturesWithHooks(
			rec,
			httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(body)),
			hasWork,
			func(context.Context) error { return nil },
			recover,
		)
		return rec
	}
	if rec := request(`{"feature":"MISSIONS","enabled":true}`); rec.Code != http.StatusConflict {
		t.Fatalf("unconfirmed durable work must block enable, got %d %s", rec.Code, rec.Body)
	}
	if recovered != 0 || nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
		t.Fatal("unconfirmed request changed feature state or recovered a run")
	}
	rec := request(`{"feature":"MISSIONS","enabled":true,"confirm_pending_work":true}`)
	if rec.Code != http.StatusOK || recovered != 1 || checks != 1 || !nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
		t.Fatalf("confirmed work was not enabled and recovered: status=%d recovered=%d checks=%d %s", rec.Code, recovered, checks, rec.Body)
	}
}

func TestFailedMissionRecoveryClosesAdmissionAndRepausesPartialResumes(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, false); err != nil {
		t.Fatal(err)
	}
	pauseCalls := 0
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeaturesWithHooks(
		rec,
		httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true,"confirm_pending_work":true}`)),
		func(context.Context) (bool, error) { return true, nil },
		func(context.Context) error {
			pauseCalls++
			if nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) {
				t.Fatal("recovery failure must close admission before re-pausing resumed runs")
			}
			return nil
		},
		func(context.Context) error { return errors.New("second run lease is held") },
	)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "MISSION_RECOVERY_FAILED") {
		t.Fatalf("recovery failure must remain visible: %d %s", rec.Code, rec.Body)
	}
	if pauseCalls != 1 || nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) || !nexus.AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatalf("partial recovery was not safely rolled back: pauseCalls=%d enabled=%v held=%v", pauseCalls, nexus.AdvancedFeatureEnabled(nexus.FeatureMissions), nexus.AdvancedFeatureSnapshot().MissionsHeld)
	}
}

func TestFailedMissionRecoveryReportsIfRollbackPauseIsIncomplete(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, false); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handleEffectiveAdvancedFeaturesWithHooks(
		rec,
		httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true,"confirm_pending_work":true}`)),
		func(context.Context) (bool, error) { return true, nil },
		func(context.Context) error { return errors.New("another process still owns the provider lease") },
		func(context.Context) error { return errors.New("second run lease is held") },
	)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "MISSION_PAUSE_INCOMPLETE") {
		t.Fatalf("incomplete rollback pause must be distinguishable: %d %s", rec.Code, rec.Body)
	}
	if nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) || !nexus.AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatal("failed rollback pause must keep admission closed and the confirmation hold visible")
	}
}

func TestMissionFeatureTransitionsSerializePauseAndConfirmedRecovery(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := nexus.SetAdvancedFeature(nexus.FeatureMissions, true); err != nil {
		t.Fatal(err)
	}

	pauseEntered := make(chan struct{})
	releasePause := make(chan struct{})
	pauseResult := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		handleEffectiveAdvancedFeaturesWithHooks(
			rec,
			httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":false}`)),
			func(context.Context) (bool, error) { return false, nil },
			func(context.Context) error {
				close(pauseEntered)
				<-releasePause
				return errors.New("pause could not be confirmed")
			},
			func(context.Context) error { return nil },
		)
		pauseResult <- rec
	}()
	<-pauseEntered

	recoveryStarted := make(chan struct{})
	enableResult := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		handleEffectiveAdvancedFeaturesWithHooks(
			rec,
			httptest.NewRequest(http.MethodPut, "/api/v1/system/features", strings.NewReader(`{"feature":"MISSIONS","enabled":true,"confirm_pending_work":true}`)),
			func(context.Context) (bool, error) { return true, nil },
			func(context.Context) error { return nil },
			func(context.Context) error { close(recoveryStarted); return nil },
		)
		enableResult <- rec
	}()

	select {
	case <-recoveryStarted:
		t.Fatal("confirmed recovery overtook the still-running pause transition")
	case <-time.After(50 * time.Millisecond):
	}
	close(releasePause)
	if rec := <-pauseResult; rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("failed pause should remain visible: %d %s", rec.Code, rec.Body)
	}
	if rec := <-enableResult; rec.Code != http.StatusOK {
		t.Fatalf("confirmed enable should run after the pause transition: %d %s", rec.Code, rec.Body)
	}
	select {
	case <-recoveryStarted:
	case <-time.After(time.Second):
		t.Fatal("confirmed recovery did not start after the prior transition completed")
	}
	if !nexus.AdvancedFeatureEnabled(nexus.FeatureMissions) || nexus.AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatal("the later confirmed enable must own the final state")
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
