package nexus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

type gatedMissionResumeRepo struct {
	*runner.MemoryRunRepository
	once    sync.Once
	entered chan struct{}
	release chan struct{}
}

type blockedMissionAdmissionExecutor struct {
	started chan struct{}
	once    sync.Once
}

type blockedMissionListRepo struct {
	*runner.MemoryRunRepository
	entered chan struct{}
	release chan struct{}
}

func (repo *blockedMissionListRepo) ListRuns(ctx context.Context) ([]*runner.MissionRun, error) {
	close(repo.entered)
	select {
	case <-repo.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return repo.MemoryRunRepository.ListRuns(ctx)
}

func (exec *blockedMissionAdmissionExecutor) Allocate(ctx context.Context, _ *runner.MissionRun, _ *runner.PackageRun) (runner.AllocationResult, error) {
	exec.once.Do(func() { close(exec.started) })
	<-ctx.Done()
	return runner.AllocationResult{}, ctx.Err()
}

func (*blockedMissionAdmissionExecutor) Compile(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.PromptArtifact, error) {
	return runner.PromptArtifact{VersionID: "feature-admission", Content: "test"}, nil
}

func (*blockedMissionAdmissionExecutor) Execute(context.Context, *runner.MissionRun, *runner.PackageRun, string) (runner.ExecutionResult, error) {
	return runner.ExecutionResult{RuntimeID: "feature-admission"}, nil
}

func (*blockedMissionAdmissionExecutor) Review(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.ReviewVerdict, error) {
	return runner.ReviewVerdict{Approved: true, ReviewerAgentID: "reviewer", ReviewedAt: time.Now().UTC()}, nil
}

func (repo *gatedMissionResumeRepo) AcquireLease(ctx context.Context, id, owner string, ttl time.Duration) (*runner.MissionRun, error) {
	repo.once.Do(func() {
		close(repo.entered)
		<-repo.release
	})
	return repo.MemoryRunRepository.AcquireLease(ctx, id, owner, ttl)
}

func assertMissionDisableWaits(t *testing.T, disableDone <-chan error, message string) {
	t.Helper()
	select {
	case err := <-disableDone:
		t.Fatalf("%s: %v", message, err)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestMissionAdmissionAndDisableSerializeAtRunStart(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}

	startEntered := make(chan struct{})
	finishStart := make(chan struct{})
	startDone := make(chan error, 1)
	go func() {
		startDone <- withMissionFeatureAdmission(context.Background(), func() error {
			close(startEntered)
			<-finishStart
			return nil
		})
	}()
	<-startEntered

	disableDone := make(chan error, 1)
	go func() { disableDone <- SetAdvancedFeature(FeatureMissions, false) }()
	assertMissionDisableWaits(t, disableDone, "disable crossed an in-flight run start")
	close(finishStart)
	if err := <-startDone; err != nil {
		t.Fatal(err)
	}
	if err := <-disableDone; err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureMissions) {
		t.Fatal("feature disable did not take effect after the run start boundary")
	}
}

func TestCrossProcessFeatureDisableWinsOverWaitingMissionAdmission(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}

	// Hold the OS lock as a second Nexus process would while it persists the
	// disabled setting. The admission callback must wait, then read that value.
	unlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	admissionStarted := make(chan struct{})
	admissionDone := make(chan error, 1)
	callbackRan := make(chan struct{}, 1)
	go func() {
		close(admissionStarted)
		admissionDone <- withMissionFeatureAdmission(context.Background(), func() error {
			callbackRan <- struct{}{}
			return nil
		})
	}()
	<-admissionStarted
	select {
	case err := <-admissionDone:
		unlock()
		if err != nil {
			t.Fatal(err)
		}
		t.Fatal("Mission admission crossed another process feature-settings lock")
	case <-time.After(50 * time.Millisecond):
	}
	saved, err := readFeatureSettings()
	if err != nil {
		unlock()
		t.Fatal(err)
	}
	saved[FeatureMissions] = false
	if err := writeFeatureSettings(saved); err != nil {
		unlock()
		t.Fatal(err)
	}
	unlock()
	if err := <-admissionDone; !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("waiting admission should see the other process disable: %v", err)
	}
	select {
	case <-callbackRan:
		t.Fatal("disabled Mission operation crossed its start boundary")
	default:
	}
}

func TestRecoverMissionRunsReportsFeatureDisableAtWorkerAdmission(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	memoryRepo := runner.NewMemoryRunRepository()
	if err := memoryRepo.SaveRun(context.Background(), &runner.MissionRun{
		ID: "run-recovery-admission", ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StateReady,
	}); err != nil {
		t.Fatal(err)
	}
	repo := &blockedMissionListRepo{
		MemoryRunRepository: memoryRepo,
		entered:             make(chan struct{}),
		release:             make(chan struct{}),
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	unlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	recoveryDone := make(chan error, 1)
	go func() { recoveryDone <- n.RecoverMissionRuns(context.Background()) }()
	<-repo.entered
	saved, err := readFeatureSettings()
	if err != nil {
		unlock()
		t.Fatal(err)
	}
	saved[FeatureMissions] = false
	if err := writeFeatureSettings(saved); err != nil {
		unlock()
		t.Fatal(err)
	}
	close(repo.release)
	unlock()
	if err := <-recoveryDone; !errors.Is(err, ErrAdvancedFeatureDisabled) {
		t.Fatalf("recovery must report that worker admission was rejected after disable: %v", err)
	}
	if n.workers != nil {
		t.Fatal("recovery registered a worker after the feature was disabled")
	}
}

func TestMissionAdmissionSettingsReadFailureDoesNotPersistFeatureOffPause(t *testing.T) {
	// The settings are a folder: unreadable on every system. A data directory
	// that is a file would mean "no settings saved" on Windows instead.
	dataPath := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataPath, "features.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXUS_DATA_DIR", dataPath)
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if _, err := advancedFeatureEnabledWithError(FeatureMissions); err == nil {
		t.Fatal("the fixture must make the settings unreadable")
	}
	repo := runner.NewMemoryRunRepository()
	const runID = "run-settings-read-failure"
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StateExecuting,
	}); err != nil {
		t.Fatal(err)
	}
	exec := &blockedMissionAdmissionExecutor{started: make(chan struct{})}
	missionRunner := runner.NewMissionRunner(repo, exec)
	configureMissionAdmission(missionRunner)
	if _, _, err := missionRunner.ExecuteNextStep(context.Background(), runID); err == nil {
		t.Fatal("settings read failure must block the provider step")
	}
	current, err := repo.GetRun(context.Background(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != runner.StateExecuting {
		t.Fatalf("a storage error must not be recorded as a user feature-off pause: state=%s reason=%q", current.State, current.PausedReason)
	}
	select {
	case <-exec.started:
		t.Fatal("provider step ran after settings storage failed")
	default:
	}
}

func TestMissionAdmissionLockWaitHonorsRequestCancellation(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	unlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	callbackRan := false
	err = withMissionFeatureAdmission(ctx, func() error {
		callbackRan = true
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) || callbackRan {
		t.Fatalf("canceled Mission admission must not reach its durable callback: err=%v callback=%v", err, callbackRan)
	}
}

func TestDeferredFeaturePauseSkipsPersistenceAfterReenable(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	repo := runner.NewMemoryRunRepository()
	const runID = "run-deferred-pause-reenabled"
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StateExecuting,
	}); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	_, finishStep, err := n.beginManualMissionStep(context.Background(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetAdvancedFeature(FeatureMissions, false); err != nil {
		t.Fatal(err)
	}
	pauseDone := make(chan error, 1)
	_, pauseErr := n.beginManualMissionPause(context.Background(), runID, 10*time.Millisecond, func() {
		pauseDone <- n.persistMissionPauseAfterJoin(runID, missionFeatureDisabledReason, time.Now())
	})
	if pauseErr == nil {
		t.Fatal("test did not create the delayed pause path")
	}
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	finishStep(nil)
	select {
	case err := <-pauseDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("deferred pause callback did not finish")
	}
	current, err := repo.GetRun(context.Background(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != runner.StateExecuting {
		t.Fatalf("deferred safety pause overwrote the confirmed re-enable: state=%s reason=%q", current.State, current.PausedReason)
	}
}

func TestSynchronousFeaturePauseRechecksSettingAfterWorkerJoin(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	repo := runner.NewMemoryRunRepository()
	const runID = "run-feature-pause-reenabled-during-join"
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StateExecuting,
	}); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	stepCtx, finishStep, err := n.beginManualMissionStep(context.Background(), runID)
	if err != nil {
		t.Fatal(err)
	}
	pauseDone := make(chan error, 1)
	go func() {
		_, pauseErr := n.PauseMissionRun(context.Background(), runID, missionFeatureDisabledReason)
		pauseDone <- pauseErr
	}()
	select {
	case <-stepCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("pause did not cancel the active manual step")
	}
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	finishStep(nil)
	if err := <-pauseDone; err != nil {
		t.Fatal(err)
	}
	current, err := repo.GetRun(context.Background(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != runner.StateExecuting {
		t.Fatalf("synchronous safety pause overwrote cross-process re-enable: state=%s reason=%q", current.State, current.PausedReason)
	}
}

func TestResumeRestartsWorkerWhenRegisteredWorkerIsFinishing(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	repo := runner.NewMemoryRunRepository()
	const runID = "run-resume-finishing-worker"
	now := time.Now().UTC()
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StatePaused,
		Contract: runner.DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []runner.PackageRun{{ID: "pkg-run-1", PackageID: "pkg-1", State: runner.StateReady}},
	}); err != nil {
		t.Fatal(err)
	}
	exec := &blockedMissionAdmissionExecutor{started: make(chan struct{})}
	oldWorker := &missionWorker{id: "worker-finishing", cancel: func() {}, done: make(chan struct{})}
	n := &Nexus{
		runner:  runner.NewMissionRunner(repo, exec),
		workers: map[string]*missionWorker{runID: oldWorker},
	}
	if _, err := n.ResumeMissionRun(context.Background(), runID); err != nil {
		t.Fatal(err)
	}
	n.releaseMissionWorker(runID, oldWorker)
	select {
	case <-exec.started:
	case <-time.After(time.Second):
		t.Fatal("resume did not start a replacement after the registered worker exited")
	}
	n.workersMu.Lock()
	currentWorker := n.workers[runID]
	n.workersMu.Unlock()
	if currentWorker == nil || currentWorker == oldWorker {
		t.Fatal("resume left the durable run without a replacement worker")
	}
	if _, err := n.PauseMissionRun(context.Background(), runID, "test cleanup"); err != nil {
		t.Fatalf("test cleanup could not stop replacement worker: %v", err)
	}
}

func TestResumeDoesNotDescribeRejectedRunAsResumed(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	repo := runner.NewMemoryRunRepository()
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: "run-resume-rejected", ExecutionOwner: runner.ExecutionOwnerMaestro, State: runner.StatePaused,
		Contract: runner.DefaultAutonomyContract(),
	}); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	_, err := n.ResumeMissionRun(context.Background(), "run-resume-rejected")
	if err == nil || !errors.Is(err, runner.ErrExecutionOwnerNotLocal) || strings.Contains(err.Error(), "was resumed") {
		t.Fatalf("rejected resume must retain its actual reason: %v", err)
	}
}

func TestMissionResumeAndDisableSerializeAtRunStart(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	repo := &gatedMissionResumeRepo{
		MemoryRunRepository: runner.NewMemoryRunRepository(),
		entered:             make(chan struct{}),
		release:             make(chan struct{}),
	}
	const runID = "run-resume-disable-race"
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StatePaused,
	}); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	resumeDone := make(chan error, 1)
	go func() {
		_, err := n.ResumeMissionRun(context.Background(), runID)
		resumeDone <- err
	}()
	<-repo.entered

	disableDone := make(chan error, 1)
	go func() { disableDone <- SetAdvancedFeature(FeatureMissions, false) }()
	assertMissionDisableWaits(t, disableDone, "disable crossed the durable resume boundary")
	close(repo.release)
	if err := <-resumeDone; err != nil {
		t.Fatal(err)
	}
	if err := <-disableDone; err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureMissions) {
		t.Fatal("feature disable did not take effect after resume")
	}
}

func TestMissionInterventionResumeAndDisableSerializeAtRunStart(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	repo := &gatedMissionResumeRepo{
		MemoryRunRepository: runner.NewMemoryRunRepository(),
		entered:             make(chan struct{}),
		release:             make(chan struct{}),
	}
	const runID = "run-intervention-disable-race"
	contract := runner.DefaultAutonomyContract()
	now := time.Now().UTC()
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StateBlockedNeedsUser,
		Contract: contract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []runner.PackageRun{{
			ID: "pkg-1", PackageID: "pkg-1", State: runner.StateFailed,
			DispatchState: runner.DispatchFailedBeforeDispatch,
		}},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intervention-disable-race", Version: 1, MissionID: runID, TaskID: "pkg-1", Timestamp: now,
			Options: []runner.InterventionOption{{
				ID: "replan-package", Operation: runner.InterventionReplanPackage, PackageID: "pkg-1",
			}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	exec := &blockedMissionAdmissionExecutor{started: make(chan struct{})}
	n := &Nexus{runner: runner.NewMissionRunner(repo, exec), workers: map[string]*missionWorker{}}
	resolveDone := make(chan error, 1)
	go func() {
		_, _, err := n.ResolveMissionInterventionWithOutcome(context.Background(), runID, "intervention-disable-race", 1, "replan-package", "user")
		resolveDone <- err
	}()
	<-repo.entered

	disableDone := make(chan error, 1)
	go func() { disableDone <- SetAdvancedFeature(FeatureMissions, false) }()
	assertMissionDisableWaits(t, disableDone, "disable crossed intervention resolution")
	close(repo.release)
	if err := <-resolveDone; err != nil {
		t.Fatal(err)
	}
	if err := <-disableDone; err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureMissions) {
		t.Fatal("feature disable did not take effect after intervention resolution")
	}
	n.workersMu.Lock()
	worker := n.workers[runID]
	n.workersMu.Unlock()
	if worker == nil {
		t.Fatal("intervention did not register the resumed Mission worker before disable")
	}
	select {
	case <-exec.started:
	case <-time.After(time.Second):
		t.Fatal("registered intervention worker did not reach the gated executor")
	}
	if _, err := n.PauseMissionRun(context.Background(), runID, missionFeatureDisabledReason); err != nil {
		t.Fatalf("test cleanup could not pause the resumed worker: %v", err)
	}
}

func TestFeaturesAreOnUntilTurnedOff(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	if !AdvancedFeatureEnabled(FeatureFlow) || AdvancedFeatureSnapshot().Sources[FeatureFlow] != FeatureFromDefault {
		t.Fatal("features start on")
	}
	if err := SetAdvancedFeature(FeatureFlow, false); err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureFlow) || AdvancedFeatureSnapshot().Sources[FeatureFlow] != FeatureFromSettings {
		t.Fatal("the saved choice must win over the default")
	}
	t.Setenv("NEXUS_FEATURE_FLOW", "true")
	if !AdvancedFeatureEnabled(FeatureFlow) {
		t.Fatal("the environment wins over the saved choice")
	}
	if err := SetAdvancedFeature(FeatureFlow, false); !errors.Is(err, ErrFeatureLocked) {
		t.Fatalf("a choice without effect must be refused: %v", err)
	}
	if err := SetAdvancedFeature("UNKNOWN", true); !errors.Is(err, ErrUnknownFeature) {
		t.Fatalf("unknown feature accepted: %v", err)
	}
	t.Setenv("NEXUS_FEATURE_FLOW", "")
	if err := os.WriteFile(filepath.Join(dir, featureSettingsFile), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureEnabled(FeatureFlow) || AdvancedFeatureEnabled(FeatureMissions) {
		t.Fatal("unreadable choices must not turn anything on")
	}
	if !AdvancedFeatureSnapshot().SettingsError {
		t.Fatal("the unreadable preference file must be reported")
	}
	if err := ResetAdvancedFeatureSettings(); err != nil {
		t.Fatal(err)
	}
	snapshot := AdvancedFeatureSnapshot()
	if snapshot.SettingsError {
		t.Fatal("the reset must replace the unreadable file")
	}
	for feature, enabled := range snapshot.Features {
		if enabled {
			t.Fatalf("reset must leave %s off until the user enables it", feature)
		}
	}
}

func TestMissionHoldRequiresConfirmationAndCanBeCleared(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	missionMemoryHold.Store(false)
	t.Cleanup(func() { missionMemoryHold.Store(false) })

	if held, err := holdMissionsForConfirmation(); err != nil || !held {
		t.Fatalf("default Missions state should be atomically held: held=%v err=%v", held, err)
	}
	snapshot := AdvancedFeatureSnapshot()
	if snapshot.Features[FeatureMissions] || !snapshot.MissionsHeld {
		t.Fatalf("startup hold must be off and visible: %+v", snapshot)
	}
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}
	snapshot = AdvancedFeatureSnapshot()
	if !snapshot.Features[FeatureMissions] || snapshot.MissionsHeld {
		t.Fatalf("explicit enable must clear the startup hold: %+v", snapshot)
	}
}

func TestMissionHoldRechecksSettingsAfterWaitingForCrossProcessLock(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	unlock, err := lockFeatureSettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	heldDone := make(chan struct {
		held bool
		err  error
	}, 1)
	go func() {
		held, holdErr := holdMissionsForConfirmation()
		heldDone <- struct {
			held bool
			err  error
		}{held: held, err: holdErr}
	}()
	select {
	case <-heldDone:
		unlock()
		t.Fatal("first-run hold crossed a settings write already holding the OS lock")
	case <-time.After(50 * time.Millisecond):
	}
	if err := writeFeatureSettings(map[string]bool{FeatureMissions: true}); err != nil {
		unlock()
		t.Fatal(err)
	}
	unlock()
	result := <-heldDone
	if result.err != nil || result.held {
		t.Fatalf("first-run hold must not overwrite an explicit enable: held=%v err=%v", result.held, result.err)
	}
	if !AdvancedFeatureEnabled(FeatureMissions) || AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatal("explicit concurrent Mission setting was overwritten by startup hold")
	}
}

func TestMissionHoldFailsClosedWhenSettingsStorageCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "data-file")
	if err := os.WriteFile(dataPath, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXUS_DATA_DIR", dataPath)
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	missionMemoryHold.Store(false)
	t.Cleanup(func() { missionMemoryHold.Store(false) })

	if held, err := holdMissionsForConfirmation(); err == nil || held {
		t.Fatal("expected settings read to fail")
	}
	snapshot := AdvancedFeatureSnapshot()
	if snapshot.Features[FeatureMissions] || !snapshot.MissionsHeld {
		t.Fatalf("failed persistence must still fail closed in memory: %+v", snapshot)
	}
}

func TestMissionHoldMemoryFallbackClearsAfterDurableClear(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	missionMemoryHold.Store(true)
	if err := SetMissionsHeldForConfirmation(false); err != nil {
		t.Fatal(err)
	}
	if AdvancedFeatureSnapshot().MissionsHeld {
		t.Fatal("successful durable hold clear must clear the process-local fallback")
	}
}

func TestMissionStartupHoldReleaseDoesNotOverwriteExplicitDisable(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if held, err := holdMissionsForConfirmation(); err != nil || !held {
		t.Fatalf("startup hold: held=%v err=%v", held, err)
	}
	if err := SetAdvancedFeature(FeatureMissions, false); err != nil {
		t.Fatal(err)
	}
	released, err := releaseMissionsStartupHold()
	if err != nil || released {
		t.Fatalf("startup release should not overwrite explicit disable: released=%v err=%v", released, err)
	}
	if AdvancedFeatureEnabled(FeatureMissions) {
		t.Fatal("explicit Mission disable was overwritten by delayed startup release")
	}
}
