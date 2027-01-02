package nexus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type orderedMissionRunsRepository struct {
	*runner.MemoryRunRepository
	ordered []*runner.MissionRun
}

func (repo *orderedMissionRunsRepository) ListRuns(context.Context) ([]*runner.MissionRun, error) {
	return repo.ordered, nil
}

type delayedRejectingMissionLauncher struct{}

func (delayedRejectingMissionLauncher) Launch(context.Context, launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	return nil, errors.New("fixture launcher must not start a runtime")
}

func (delayedRejectingMissionLauncher) Stop(string) error {
	time.Sleep(100 * time.Millisecond)
	return errors.New("fixture stop rejected")
}

func TestHoldLeftoverMissionsKeepsAdmissionClosedWhenPauseFails(t *testing.T) {
	enabledWrites := []bool{}
	got := holdLeftoverMissionsSafely(context.Background(), missionLeftoverOps{
		hold: func() (bool, error) {
			enabledWrites = append(enabledWrites, false)
			return true, nil
		},
		releaseHold: func() (bool, error) {
			enabledWrites = append(enabledWrites, true)
			return true, nil
		},
		listRuns: func(context.Context) ([]*runner.MissionRun, error) {
			return []*runner.MissionRun{{ID: "run-1", State: runner.StateExecuting}}, nil
		},
		pauseRun: func(context.Context, string, string) error { return errors.New("lease held") },
		listSchedules: func() ([]store.MissionSchedule, error) {
			return []store.MissionSchedule{{ID: "schedule-1", Status: store.SchedulePending}}, nil
		},
	})
	if got || !reflect.DeepEqual(enabledWrites, []bool{false}) {
		t.Fatalf("unsafe recovery was allowed: safe=%v writes=%v", got, enabledWrites)
	}
}

func TestHoldLeftoverMissionsPreservesPendingSchedulesForConfirmation(t *testing.T) {
	enabledWrites := []bool{}
	listedSchedule := false
	got := holdLeftoverMissionsSafely(context.Background(), missionLeftoverOps{
		hold: func() (bool, error) {
			enabledWrites = append(enabledWrites, false)
			return true, nil
		},
		releaseHold: func() (bool, error) {
			enabledWrites = append(enabledWrites, true)
			return true, nil
		},
		listRuns: func(context.Context) ([]*runner.MissionRun, error) { return nil, nil },
		pauseRun: func(context.Context, string, string) error { return nil },
		listSchedules: func() ([]store.MissionSchedule, error) {
			listedSchedule = true
			return []store.MissionSchedule{{ID: "schedule-1", Status: store.SchedulePending}}, nil
		},
	})
	if got || !listedSchedule || !reflect.DeepEqual(enabledWrites, []bool{false}) {
		t.Fatalf("pending schedule should remain held for confirmation: safe=%v listed=%v writes=%v", got, listedSchedule, enabledWrites)
	}
}

func TestHoldLeftoverMissionsReopensAdmissionWhenNoWorkIsLeft(t *testing.T) {
	enabledWrites := []bool{}
	got := holdLeftoverMissionsSafely(context.Background(), missionLeftoverOps{
		hold: func() (bool, error) {
			enabledWrites = append(enabledWrites, false)
			return true, nil
		},
		releaseHold: func() (bool, error) {
			enabledWrites = append(enabledWrites, true)
			return true, nil
		},
		listRuns: func(context.Context) ([]*runner.MissionRun, error) { return nil, nil },
		pauseRun: func(context.Context, string, string) error { return nil },
		listSchedules: func() ([]store.MissionSchedule, error) {
			return []store.MissionSchedule{{ID: "schedule-1", Status: store.ScheduleFailed}}, nil
		},
	})
	if !got || !reflect.DeepEqual(enabledWrites, []bool{false, true}) {
		t.Fatalf("safe recovery was not restored: safe=%v writes=%v", got, enabledWrites)
	}
}

func TestRecoverConfirmedMissionRunsResumesOnlySafetyPauses(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "")
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		t.Fatal(err)
	}

	repo := runner.NewMemoryRunRepository()
	for _, run := range []*runner.MissionRun{
		{ID: "run-feature-off", State: runner.StatePaused, PausedReason: missionFeatureDisabledReason},
		{ID: "run-leftover", State: runner.StatePaused, PausedReason: leftoverMissionReason},
		{ID: "run-user-pause", State: runner.StatePaused, PausedReason: "Paused from Missions by user"},
	} {
		run.Contract = runner.DefaultAutonomyContract()
		if err := repo.SaveRun(context.Background(), run); err != nil {
			t.Fatal(err)
		}
	}

	n := &Nexus{
		runner:         runner.NewMissionRunner(repo, nil),
		workers:        map[string]*missionWorker{},
		workersStopped: true,
	}
	if err := n.RecoverConfirmedMissionRuns(context.Background()); !errors.Is(err, ErrMissionWorkersStopped) {
		t.Fatalf("recovery must report that resumed work could not get a worker: %v", err)
	}
	for _, check := range []struct {
		id    string
		state runner.State
	}{
		{id: "run-feature-off", state: runner.StateExecuting},
		{id: "run-leftover", state: runner.StateExecuting},
		{id: "run-user-pause", state: runner.StatePaused},
	} {
		got, err := repo.GetRun(context.Background(), check.id)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != check.state {
			t.Errorf("run %s state=%s, want %s", check.id, got.State, check.state)
		}
	}
}

func TestPauseActiveMissionRunsPublishesProjectIdentity(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
	runID := "run-pause-event-" + ids.NewRuntimeID()
	repo := runner.NewMemoryRunRepository()
	run := &runner.MissionRun{
		ID: runID, ProjectID: "project-pause-event", State: runner.StateExecuting,
		Contract: runner.DefaultAutonomyContract(), StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	if err := n.PauseActiveMissionRuns(context.Background()); err != nil {
		t.Fatal(err)
	}

	for _, event := range events.DefaultBus().GetHistory("", 500) {
		if event.CorrelationID != runID || event.Type != events.EventMissionPaused {
			continue
		}
		if event.Data["project_id"] != run.ProjectID {
			t.Fatalf("pause event lost project identity: %+v", event.Data)
		}
		return
	}
	t.Fatal("feature-off pause event was not published")
}

func TestPauseActiveMissionRunsRechecksRuntimeForBlockedRun(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
	repo := runner.NewMemoryRunRepository()
	missionRunner := runner.NewMissionRunner(repo, nil)
	packageRun := runner.PackageRun{
		ID: "pkgrun-blocked-runtime", PackageID: "pkg", State: runner.StateExecuting,
		AssignedRuntime: "runtime-still-live", DispatchID: "dispatch-blocked",
		DispatchState: runner.DispatchFailed, ReplayProhibited: true,
	}
	run := &runner.MissionRun{
		ID: "run-blocked-runtime", ProjectID: "project-blocked-runtime", State: runner.StateBlockedNeedsUser,
		Contract: runner.DefaultAutonomyContract(), StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		PackageRuns: []runner.PackageRun{packageRun},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intv-blocked-runtime", ReasonCode: "PROVIDER_FAILURE_REPLAY_UNPROVEN", Version: 1,
			MissionID: "run-blocked-runtime", TaskID: "pkg", Timestamp: time.Now().UTC(),
			Options: []runner.InterventionOption{{ID: "verify-completed", Operation: runner.InterventionVerifyCompletedWithoutReplay, PackageID: "pkg"}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	runtimeRegistry := registry.NewRegistry("")
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: packageRun.AssignedRuntime, ProviderID: "mock", ProfileID: "test",
		PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: missionRunner, launcher: rejectingStopLauncher{}, runtimeReg: runtimeRegistry}
	if err := n.PauseActiveMissionRuns(context.Background()); err == nil || !strings.Contains(err.Error(), "still alive") {
		t.Fatalf("blocked run with a live provider must fail closed, got %v", err)
	}
}

type countingMissionStopLauncher struct {
	stops   []string
	stopErr error
	onStop  func(string)
}

func (l *countingMissionStopLauncher) Launch(context.Context, launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	return nil, errors.New("unexpected runtime launch")
}

func (l *countingMissionStopLauncher) Stop(runtimeID string) error {
	l.stops = append(l.stops, runtimeID)
	if l.onStop != nil {
		l.onStop(runtimeID)
	}
	return l.stopErr
}

func TestConfirmMissionRunRuntimesStoppedDoesNotInferUnrelatedGeneration(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	st, err := store.Open(filepath.Join(t.TempDir(), "mission-runtime-recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "Mission runtime recovery", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Implementer", Role: "implementer"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddGeneration(store.RuntimeGeneration{
		AgentID: agent.ID, RuntimeID: "runtime-opened-by-user", Provider: "mock", Profile: "test", StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	repo := runner.NewMemoryRunRepository()
	dispatchStartedAt := time.Now().UTC().Add(-30 * time.Minute)
	run := &runner.MissionRun{
		ID: "run-after-crash", State: runner.StateBlockedNeedsUser, Contract: runner.DefaultAutonomyContract(),
		PackageRuns: []runner.PackageRun{{
			ID: "package-after-crash", PackageID: "package", State: runner.StateExecuting, AssignedAgent: agent.ID,
			Workspace: project.CanonicalPath, DispatchState: runner.DispatchIntent, DispatchStartedAt: &dispatchStartedAt,
		}, {
			ID: "known-package-run", PackageID: "known-package", State: runner.StateExecuting,
			DispatchID: "dispatch-known", DispatchState: runner.DispatchCompleted, AssignedRuntime: "runtime-known",
		}},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intervention-after-crash", Version: 1, TaskID: "package",
			Options: []runner.InterventionOption{{
				ID: "confirm-external-completion", Operation: runner.InterventionConfirmExternalOutcome, PackageID: "package",
			}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	runtimeRegistry := registry.NewRegistry("")
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "runtime-opened-by-user", ProviderID: "mock", ProfileID: "test",
		PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	launcher := &countingMissionStopLauncher{onStop: func(runtimeID string) { _ = runtimeRegistry.Delete(runtimeID) }}
	n := &Nexus{st: st, runner: runner.NewMissionRunner(repo, nil), launcher: launcher, runtimeReg: runtimeRegistry}
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "runtime-matching-uncertain-dispatch", AgentID: agent.ID, ProviderID: "mock", ProfileID: "test",
		PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "runtime-known", ProviderID: "mock", ProfileID: "test",
		PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	if err := n.confirmMissionRunRuntimesStopped(context.Background(), run.ID); err == nil || !strings.Contains(err.Error(), "may still be running") {
		t.Fatalf("uncertain dispatch with a matching live runtime must fail closed, got %v", err)
	}
	if len(launcher.stops) != 0 {
		t.Fatalf("preflight must block before stopping a known sibling runtime: %v", launcher.stops)
	}
	if err := runtimeRegistry.Delete("runtime-matching-uncertain-dispatch"); err != nil {
		t.Fatal(err)
	}
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "runtime-matching-workspace", AgentID: "another-agent", Workspace: project.CanonicalPath,
		ProviderID: "mock", ProfileID: "test", PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	if err := n.confirmMissionRunRuntimesStopped(context.Background(), run.ID); err == nil || !strings.Contains(err.Error(), "may still be running") {
		t.Fatalf("uncertain dispatch with a matching live workspace must fail closed, got %v", err)
	}
	if len(launcher.stops) != 0 {
		t.Fatalf("workspace-matched candidate must block all stops before runtime IDs are trusted: %v", launcher.stops)
	}
	if err := runtimeRegistry.Delete("runtime-matching-workspace"); err != nil {
		t.Fatal(err)
	}
	resolved, created, err := n.Runner().ResolveInterventionWithOutcomeBeforeTransition(
		context.Background(), run.ID, "intervention-after-crash", 1, "confirm-external-completion", "test-user",
		func(ctx context.Context, current *runner.MissionRun, _ runner.InterventionOption) error {
			return n.confirmMissionRunRuntimesStoppedForRun(ctx, current)
		},
	)
	if err != nil || !created || resolved == nil || resolved.PackageRuns[0].DispatchState != runner.DispatchCompleted {
		t.Fatalf("explicit external outcome should resolve after no matching runtime remains: run=%+v created=%v err=%v", resolved, created, err)
	}
	if !reflect.DeepEqual(launcher.stops, []string{"runtime-known"}) {
		t.Fatalf("confirmation should stop only the persisted exact runtime and preserve unrelated generations: %v", launcher.stops)
	}
}

func TestMissionRuntimeWorkspaceMatchingPreservesCaseOnLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("POSIX case-sensitive path matching is Linux-specific")
	}
	root := t.TempDir()
	pkg := runner.PackageRun{Workspace: filepath.Join(root, "Workspace")}
	session := registry.RuntimeSession{Workspace: filepath.Join(root, "workspace")}
	if missionRuntimeMatchesPackage(session, pkg) {
		t.Fatal("case-distinct Linux workspaces must not be treated as the same runtime identity")
	}
}

func TestConfirmMissionRunRuntimesStoppedPreflightsUncertainReviewByAgentAndWorkspace(t *testing.T) {
	runtimeRegistry := registry.NewRegistry("")
	launcher := &countingMissionStopLauncher{}
	n := &Nexus{runtimeReg: runtimeRegistry, launcher: launcher}
	workspace := t.TempDir()
	run := &runner.MissionRun{
		ID: "run-uncertain-review", ExecutionOwner: runner.ExecutionOwnerNexus,
		PackageRuns: []runner.PackageRun{{
			ID: "review-package-run", PackageID: "review-package", State: runner.StateReviewing,
			AssignedAgent: "review-agent", Workspace: workspace,
			ReviewDispatchState: runner.DispatchIntent,
		}},
	}
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "review-agent-current", AgentID: "review-agent", Workspace: t.TempDir(),
		ProviderID: "mock", PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	if err := n.confirmMissionRunRuntimesStoppedForRun(context.Background(), run); err == nil {
		t.Fatal("a matching live reviewer Agent must block unknown-review recovery")
	}
	if len(launcher.stops) != 0 {
		t.Fatalf("an unknown reviewer identity must never become a stop target: %v", launcher.stops)
	}
	if err := runtimeRegistry.Delete("review-agent-current"); err != nil {
		t.Fatal(err)
	}
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "review-workspace-current", AgentID: "another-agent", Workspace: workspace,
		ProviderID: "mock", PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	if err := n.confirmMissionRunRuntimesStoppedForRun(context.Background(), run); err == nil {
		t.Fatal("a matching live reviewer workspace must block unknown-review recovery")
	}
	if len(launcher.stops) != 0 {
		t.Fatalf("an unknown reviewer identity must never become a stop target: %v", launcher.stops)
	}
	if err := runtimeRegistry.Delete("review-workspace-current"); err != nil {
		t.Fatal(err)
	}
	if err := n.confirmMissionRunRuntimesStoppedForRun(context.Background(), run); err != nil {
		t.Fatalf("review with no matching live runtime should be reconcilable: %v", err)
	}
}

func TestConfirmMissionRunRuntimesStoppedPreflightsUnknownDispatchAndReview(t *testing.T) {
	tests := []struct {
		name    string
		kind    string
		matchBy string
		withKey bool
	}{
		{name: "dispatch matches Agent", kind: "dispatch", matchBy: "agent", withKey: true},
		{name: "dispatch matches workspace", kind: "dispatch", matchBy: "workspace", withKey: true},
		{name: "review matches Agent", kind: "review", matchBy: "agent", withKey: true},
		{name: "review matches workspace", kind: "review", matchBy: "workspace", withKey: true},
		{name: "dispatch without recovery key fails closed", kind: "dispatch"},
		{name: "review without recovery key fails closed", kind: "review"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runtimeRegistry := registry.NewRegistry("")
			launcher := &countingMissionStopLauncher{}
			n := &Nexus{runtimeReg: runtimeRegistry, launcher: launcher}
			workspace := t.TempDir()
			pkg := runner.PackageRun{
				ID: "uncertain-package-run", PackageID: "uncertain-package",
				State: runner.StateExecuting, DispatchState: runner.DispatchNone,
			}
			if tt.withKey {
				pkg.AssignedAgent = "assigned-agent"
				pkg.Workspace = workspace
			}
			if tt.kind == "dispatch" {
				pkg.DispatchState = runner.DispatchUnknownExternalOutcome
			} else {
				pkg.State = runner.StateReviewing
				pkg.ReviewDispatchState = runner.DispatchUnknownExternalOutcome
			}
			run := &runner.MissionRun{
				ID: "run-unknown-outcome", ExecutionOwner: runner.ExecutionOwnerNexus,
				PackageRuns: []runner.PackageRun{
					pkg,
					{ID: "known-package-run", PackageID: "known-package", State: runner.StateExecuting,
						DispatchState: runner.DispatchCompleted, AssignedRuntime: "runtime-known"},
				},
			}
			if err := runtimeRegistry.Register(registry.RuntimeSession{
				RuntimeID: "runtime-known", ProviderID: "mock", ProfileID: "test",
				PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
			}); err != nil {
				t.Fatal(err)
			}
			if tt.withKey {
				session := registry.RuntimeSession{
					RuntimeID: "runtime-current", ProviderID: "mock", ProfileID: "test",
					PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
				}
				if tt.matchBy == "agent" {
					session.AgentID = "assigned-agent"
					session.Workspace = t.TempDir()
				} else {
					session.AgentID = "another-agent"
					session.Workspace = workspace
				}
				if err := runtimeRegistry.Register(session); err != nil {
					t.Fatal(err)
				}
			}

			if err := n.confirmMissionRunRuntimesStoppedForRun(context.Background(), run); err == nil {
				t.Fatal("unknown external outcome must block when a matching live runtime may exist or recovery keys are absent")
			}
			if len(launcher.stops) != 0 {
				t.Fatalf("uncertain identity preflight must block before any exact sibling is stopped: %v", launcher.stops)
			}
		})
	}
}

func TestPauseActiveMissionRunsSkipsExternallyOwnedRun(t *testing.T) {
	repo := runner.NewMemoryRunRepository()
	run := &runner.MissionRun{
		ID: "run-owned-by-maestro", ProjectID: "project-external-owner",
		ExecutionOwner: runner.ExecutionOwnerMaestro, State: runner.StateExecuting,
		Contract: runner.DefaultAutonomyContract(), StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	n := &Nexus{runner: runner.NewMissionRunner(repo, nil)}
	if err := n.PauseActiveMissionRuns(context.Background()); err != nil {
		t.Fatalf("feature-off pause should not fail on a run owned by Maestro: %v", err)
	}
	current, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != runner.StateExecuting {
		t.Fatalf("Nexus mutated externally owned run: state=%s", current.State)
	}
}

func TestPauseActiveMissionRunsCollectsConcurrentPauseAndOwnerErrors(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
	runtimeRegistry := registry.NewRegistry("")
	if err := runtimeRegistry.Register(registry.RuntimeSession{
		RuntimeID: "runtime-owner-error-race", ProviderID: "mock", ProfileID: "test",
		PID: os.Getpid(), State: registry.StateRunning, Transport: "mock",
	}); err != nil {
		t.Fatal(err)
	}
	memoryRepo := runner.NewMemoryRunRepository()
	active := &runner.MissionRun{
		ID: "run-pause-failure", State: runner.StateExecuting, Contract: runner.DefaultAutonomyContract(),
		PackageRuns: []runner.PackageRun{{ID: "package", PackageID: "package", AssignedRuntime: "runtime-owner-error-race"}},
	}
	unknownOwner := &runner.MissionRun{
		ID: "run-unknown-owner", State: runner.StateExecuting, ExecutionOwner: "future-owner",
		Contract: runner.DefaultAutonomyContract(),
	}
	for _, run := range []*runner.MissionRun{active, unknownOwner} {
		if err := memoryRepo.SaveRun(context.Background(), run); err != nil {
			t.Fatal(err)
		}
	}
	repo := &orderedMissionRunsRepository{MemoryRunRepository: memoryRepo, ordered: []*runner.MissionRun{active, unknownOwner}}
	n := &Nexus{
		runner: runner.NewMissionRunner(repo, nil), launcher: delayedRejectingMissionLauncher{}, runtimeReg: runtimeRegistry,
	}
	if err := n.PauseActiveMissionRuns(context.Background()); err == nil || !strings.Contains(err.Error(), "cannot determine owner") || !strings.Contains(err.Error(), "still alive") {
		t.Fatalf("both concurrent failures must be reported, got %v", err)
	}
}
