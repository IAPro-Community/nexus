package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/entitlement"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/autonomyguard"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// missionExecutionSnapshot is immutable input for one approved MissionRun.
// The live WorkPlan may continue evolving without changing an active run.
type missionExecutionSnapshot struct {
	Plan             store.WorkPlan          `json:"plan"`
	Contract         runner.AutonomyContract `json:"contract"`
	Preflight        *FlowPreflightReport    `json:"preflight,omitempty"`
	ExecutionPreview *PlanExecutionPreview   `json:"execution_preview,omitempty"`
	SkillContracts   []FrozenSkillContract   `json:"skill_contracts,omitempty"`
	Goal             *GoalContract           `json:"goal,omitempty"`
}

type MissionAdmissionError struct {
	Stage  string
	Detail string
}

func (e *MissionAdmissionError) Error() string {
	if e == nil {
		return "mission admission blocked"
	}
	if strings.TrimSpace(e.Detail) != "" {
		return e.Detail
	}
	if strings.TrimSpace(e.Stage) != "" {
		return "mission admission blocked at " + e.Stage
	}
	return "mission admission blocked"
}

func missionAdmissionError(stage, detail string) error {
	return &MissionAdmissionError{Stage: strings.TrimSpace(stage), Detail: strings.TrimSpace(detail)}
}

// MissionPreparationError marks failures that happen before MissionRunner owns
// a run. They are safe for heuristic interactive fallback because no provider
// execution has crossed the Mission boundary yet, but they are not policy
// admission denials and therefore remain FAILED rather than REJECTED.
type MissionPreparationError struct {
	Stage  string
	Detail string
	cause  error
}

func (e *MissionPreparationError) Error() string {
	if e == nil {
		return "mission preparation failed"
	}
	if strings.TrimSpace(e.Detail) != "" {
		return e.Detail
	}
	if strings.TrimSpace(e.Stage) != "" {
		return "mission preparation failed at " + e.Stage
	}
	return "mission preparation failed"
}

func (e *MissionPreparationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missionPreparationError(stage string, err error) error {
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	return &MissionPreparationError{Stage: strings.TrimSpace(stage), Detail: strings.TrimSpace(detail), cause: err}
}

type missionWorker struct {
	id     string
	cancel context.CancelFunc
	done   chan struct{}
	err    error
}

type manualMissionStep struct {
	cancel context.CancelCauseFunc
	done   chan struct{}
	err    error
}

const manualMissionStepStopTimeout = 15 * time.Second
const manualMissionPauseJoinTimeout = 2 * time.Minute

var errMissionRuntimeStopFailed = errors.New("mission provider runtime did not stop")
var errManualMissionStepInterrupted = errors.New("manual Mission step interrupted by a pause or cancellation")
var ErrMissionWorkersStopped = errors.New("mission workers are stopping or stopped")

// beginManualMissionStep registers one diagnostic step while the feature gate
// is locked. Turning Missions off then either denies this step or can cancel it
// before reporting the run paused.
func (n *Nexus) beginManualMissionStep(parent context.Context, runID string) (context.Context, func(error), error) {
	var stepCtx context.Context
	var step *manualMissionStep
	err := withMissionFeatureAdmission(parent, func() error {
		var cancel context.CancelCauseFunc
		stepCtx, cancel = context.WithCancelCause(parent)
		step = &manualMissionStep{cancel: cancel, done: make(chan struct{})}
		if n.hasMissionWorker(runID) {
			cancel(errManualMissionStepInterrupted)
			return fmt.Errorf("manual Mission step cannot start while an autonomous worker is active")
		}
		n.manualMissionStepsMu.Lock()
		if n.manualMissionStepsStopped {
			n.manualMissionStepsMu.Unlock()
			cancel(errManualMissionStepInterrupted)
			return ErrMissionWorkersStopped
		}
		if n.manualMissionPausing[runID] != nil {
			n.manualMissionStepsMu.Unlock()
			cancel(errManualMissionStepInterrupted)
			return fmt.Errorf("manual Mission step cannot start while run is pausing")
		}
		if len(n.manualMissionSteps[runID]) > 0 {
			n.manualMissionStepsMu.Unlock()
			cancel(errManualMissionStepInterrupted)
			return fmt.Errorf("a manual Mission step is already active for this run")
		}
		if n.manualMissionSteps == nil {
			n.manualMissionSteps = make(map[string]map[*manualMissionStep]struct{})
		}
		if n.manualMissionSteps[runID] == nil {
			n.manualMissionSteps[runID] = make(map[*manualMissionStep]struct{})
		}
		n.manualMissionSteps[runID][step] = struct{}{}
		n.manualMissionStepsMu.Unlock()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	finish := func(stepErr error) {
		step.cancel(nil)
		n.manualMissionStepsMu.Lock()
		step.err = stepErr
		delete(n.manualMissionSteps[runID], step)
		if len(n.manualMissionSteps[runID]) == 0 {
			delete(n.manualMissionSteps, runID)
		}
		close(step.done)
		n.manualMissionStepsMu.Unlock()
	}
	return stepCtx, finish, nil
}

// StopManualMissionSteps prevents new diagnostic steps, cancels every active
// step, and joins them before Nexus closes the shared durable store.
func (n *Nexus) StopManualMissionSteps(ctx context.Context) error {
	if n == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	n.manualMissionStepsMu.Lock()
	n.manualMissionStepsStopped = true
	steps := make([]*manualMissionStep, 0)
	for _, byRun := range n.manualMissionSteps {
		for step := range byRun {
			steps = append(steps, step)
		}
	}
	n.manualMissionStepsMu.Unlock()
	for _, step := range steps {
		step.cancel(errManualMissionStepInterrupted)
	}
	for _, step := range steps {
		select {
		case <-step.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (n *Nexus) hasMissionWorker(runID string) bool {
	n.workersMu.Lock()
	defer n.workersMu.Unlock()
	return n.workers[runID] != nil
}

// beginManualMissionPause prevents new manual steps, cancels existing steps
// and the registered worker, then joins them before the durable transition.
// Its release function keeps the per-run barrier in place through persistence.
func (n *Nexus) beginManualMissionPause(ctx context.Context, runID string, timeout time.Duration, afterJoin func()) (func(), error) {
	if timeout <= 0 {
		timeout = manualMissionStepStopTimeout
	}
	var steps []*manualMissionStep
	var pauseDone chan struct{}
	for {
		n.manualMissionStepsMu.Lock()
		if n.manualMissionPausing == nil {
			n.manualMissionPausing = make(map[string]chan struct{})
		}
		if existing := n.manualMissionPausing[runID]; existing != nil {
			n.manualMissionStepsMu.Unlock()
			joinTimeout := timeout
			if joinTimeout < manualMissionPauseJoinTimeout {
				joinTimeout = manualMissionPauseJoinTimeout
			}
			timer := time.NewTimer(joinTimeout)
			select {
			case <-existing:
				timer.Stop()
				continue
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
				return nil, fmt.Errorf("another pause did not finish within %s", joinTimeout)
			}
		}

		pauseDone = make(chan struct{})
		n.manualMissionPausing[runID] = pauseDone
		steps = make([]*manualMissionStep, 0, len(n.manualMissionSteps[runID]))
		for step := range n.manualMissionSteps[runID] {
			steps = append(steps, step)
		}
		n.manualMissionStepsMu.Unlock()
		break
	}
	release := func() {
		n.manualMissionStepsMu.Lock()
		if n.manualMissionPausing[runID] == pauseDone {
			delete(n.manualMissionPausing, runID)
			close(pauseDone)
		}
		n.manualMissionStepsMu.Unlock()
	}
	for _, step := range steps {
		step.cancel(errManualMissionStepInterrupted)
	}
	worker := n.requestMissionWorkerStop(runID)

	releaseAfterWorkFinish := func() {
		go func() {
			for _, step := range steps {
				<-step.done
			}
			if worker != nil {
				<-worker.done
			}
			if afterJoin != nil {
				afterJoin()
			}
			release()
		}()
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for _, step := range steps {
		select {
		case <-step.done:
		case <-ctx.Done():
			releaseAfterWorkFinish()
			return nil, ctx.Err()
		case <-timer.C:
			releaseAfterWorkFinish()
			return nil, fmt.Errorf("manual Mission step did not stop within %s", timeout)
		}
	}
	if worker != nil {
		select {
		case <-worker.done:
		case <-ctx.Done():
			releaseAfterWorkFinish()
			return nil, ctx.Err()
		case <-timer.C:
			releaseAfterWorkFinish()
			return nil, fmt.Errorf("mission worker did not stop within %s", timeout)
		}
	}
	var stopErrors []error
	for _, step := range steps {
		if errors.Is(step.err, errMissionRuntimeStopFailed) {
			stopErrors = append(stopErrors, step.err)
		}
	}
	if worker != nil && errors.Is(worker.err, errMissionRuntimeStopFailed) {
		stopErrors = append(stopErrors, worker.err)
	}
	if len(stopErrors) > 0 {
		release()
		return nil, errors.Join(stopErrors...)
	}
	return release, nil
}

func planToRunnerSpec(plan *store.WorkPlan, snapshotID string) (runner.PlanSpec, error) {
	if plan == nil || plan.ID == "" || plan.ProjectID == "" {
		return runner.PlanSpec{}, fmt.Errorf("valid work plan is required")
	}
	spec := runner.PlanSpec{ID: plan.ID, ProjectID: plan.ProjectID, Revision: plan.CurrentRevision, ExecutionSnapshotID: snapshotID, ExecutionOwner: runner.NormalizeExecutionOwner(plan.ExecutionOwner)}
	if decision, err := ReadDelegationDecisionFacts(plan.StructuredFacts); err == nil {
		spec.LeadAgentID = decision.LeadAgentID
	}
	seen := map[string]bool{}
	for _, phase := range plan.Phases {
		for _, pkg := range phase.Packages {
			if strings.TrimSpace(pkg.ID) == "" {
				return runner.PlanSpec{}, fmt.Errorf("work package id is required in phase %s", phase.ID)
			}
			if seen[pkg.ID] {
				return runner.PlanSpec{}, fmt.Errorf("duplicate work package id %s", pkg.ID)
			}
			seen[pkg.ID] = true
			spec.Packages = append(spec.Packages, runner.PackageSpec{
				ID: pkg.ID, PhaseID: phase.ID, PhaseType: pkg.PhaseType, Title: pkg.Title, Goal: pkg.Goal, Priority: pkg.Priority,
				Dependencies: append([]string(nil), pkg.Dependencies...), ParallelGroup: pkg.ParallelGroup,
				Role: pkg.Role, ReviewRequired: pkg.ReviewRequired, TaskRequirements: pkg.TaskRequirements, AgentAllocation: pkg.AgentAllocation,
				AssignmentStrategy: pkg.AssignmentStrategy, ResourcePolicy: pkg.ResourcePolicy, Provider: pkg.Provider, Profile: pkg.Profile, DesiredProvider: pkg.DesiredProvider, DesiredProfile: pkg.DesiredProfile,
				SkillIDs: append([]string(nil), packageSkillIDs(pkg)...), MaestroSkills: append([]string(nil), pkg.MaestroSkills...), RelevantPaths: append([]string(nil), pkg.RelevantPaths...),
				AcceptanceCriteria: append([]string(nil), pkg.AcceptanceCriteria...), VerificationRequirements: append([]string(nil), pkg.VerificationRequirements...), EntryCriteria: append([]string(nil), pkg.EntryCriteria...), ExitCriteria: append([]string(nil), pkg.ExitCriteria...), RequiredEvidence: append([]string(nil), pkg.RequiredEvidence...), HandoffJSON: pkg.HandoffJSON, RoutingDecisionJSON: pkg.RoutingDecisionJSON,
			})
		}
	}
	if len(spec.Packages) == 0 {
		return runner.PlanSpec{}, fmt.Errorf("work plan %s has no packages", plan.ID)
	}
	return spec, nil
}

func freezePlanForExecution(n *Nexus, plan store.WorkPlan) (store.WorkPlan, []FrozenSkillContract, error) {
	if err := validateFlowExecutionContract(plan); err != nil {
		return store.WorkPlan{}, nil, err
	}
	contracts, err := resolveFrozenSkillContractsForPlan(n, &plan)
	if err != nil {
		return store.WorkPlan{}, nil, err
	}
	contractIDs := make(map[string]struct{}, len(contracts))
	for _, contract := range contracts {
		contractIDs[contract.ID] = struct{}{}
	}
	for pi := range plan.Phases {
		for wi := range plan.Phases[pi].Packages {
			pkg := &plan.Phases[pi].Packages[wi]
			requested := canonicalSkillIDs(packageSkillIDs(*pkg))
			for _, id := range requested {
				if _, ok := contractIDs[id]; !ok {
					return store.WorkPlan{}, nil, fmt.Errorf("freeze skills for package %s: skill %q has no immutable contract", pkg.ID, id)
				}
			}
			pkg.SkillIDs = append([]string(nil), requested...)
			// The immutable execution snapshot carries one validated Skill set in
			// the canonical and legacy Skill fields. Process gates remain separate
			// metadata and are never reinterpreted as Skills.
			pkg.MaestroSkills = append([]string(nil), requested...)
		}
	}
	return plan, contracts, nil
}

func validateFlowExecutionContract(plan store.WorkPlan) error {
	if err := ValidateFlowDAG(FlowFromWorkPlan(plan)); err != nil {
		return fmt.Errorf("invalid Flow DAG: %w", err)
	}
	for _, phase := range plan.Phases {
		for _, pkg := range phase.Packages {
			strategy := strings.ToUpper(strings.TrimSpace(pkg.AssignmentStrategy))
			switch strategy {
			case "": // legacy WorkPlan compatibility
			case string(FlowAssignmentExisting):
				if strings.TrimSpace(pkg.AgentAllocation) == "" {
					return fmt.Errorf("flow step %s uses EXISTING assignment without agent ID", pkg.ID)
				}
			case string(FlowAssignmentCreate):
				if strings.TrimSpace(pkg.AgentAllocation) != "" {
					return fmt.Errorf("flow step %s uses CREATE assignment with an existing agent ID", pkg.ID)
				}
			case string(FlowAssignmentAuto):
				if strings.TrimSpace(pkg.AgentAllocation) != "" {
					return fmt.Errorf("flow step %s uses AUTO assignment with a fixed agent ID", pkg.ID)
				}
			default:
				return fmt.Errorf("flow step %s has unsupported assignment strategy %q", pkg.ID, pkg.AssignmentStrategy)
			}
			policy := strings.ToUpper(strings.TrimSpace(pkg.ResourcePolicy))
			switch policy {
			case "", string(PolicyBalanced), string(PolicyPreserveQuota), string(PolicyPreferProvider), string(PolicyManual):
			default:
				return fmt.Errorf("flow step %s has unsupported resource policy %q", pkg.ID, pkg.ResourcePolicy)
			}
			if policy == string(PolicyManual) && strings.TrimSpace(pkg.Provider) == "" && strings.TrimSpace(pkg.Profile) == "" {
				return fmt.Errorf("flow step %s MANUAL resource policy requires provider and/or profile restriction", pkg.ID)
			}
		}
	}
	return nil
}

// StartMissionRun binds an immutable plan revision/snapshot and starts the
// durable state machine. autonomous=true starts a background worker immediately.
func (n *Nexus) StartMissionRun(ctx context.Context, planID, defaultAgentID string, contract runner.AutonomyContract, autonomous bool) (*runner.MissionRun, error) {
	if err := RequireAdvancedFeature(FeatureMissions); err != nil {
		return nil, err
	}
	if err := n.RequireCapability(ctx, entitlement.CapMissionsRun); err != nil {
		return nil, missionAdmissionError("entitlement", fmt.Sprintf("mission entitlement denied: %v", err))
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, missionPreparationError("store", err)
	}
	plan, err := st.GetWorkPlan(planID)
	if err != nil {
		return nil, missionPreparationError("plan", err)
	}
	if blockers := composerHandoffExecutionBlockers(plan.StructuredFacts); len(blockers) > 0 {
		return nil, missionAdmissionError("composer_handoff", strings.Join(blockers, "; "))
	}
	if err := ensureDelegationApproved(plan); err != nil {
		return nil, missionAdmissionError("delegation", err.Error())
	}
	project, err := st.GetProject(plan.ProjectID)
	if err != nil {
		return nil, missionPreparationError("project", fmt.Errorf("resolve mission project: %w", err))
	}
	contract = normalizeAutonomyContract(contract, project.CanonicalPath)
	revision, err := st.GetPlanRevision(plan.ID, plan.CurrentRevision)
	if err != nil {
		return nil, missionPreparationError("revision", fmt.Errorf("resolve immutable plan revision %d: %w", plan.CurrentRevision, err))
	}

	preflight, err := n.PreflightFlow(ctx, planID)
	if err != nil {
		return nil, missionPreparationError("preflight", fmt.Errorf("run preflight before mission: %w", err))
	}
	if !preflight.Ready {
		return nil, missionAdmissionError("preflight", fmt.Sprintf("mission blocked by preflight: %s", missionAdmissionBlockers(preflight)))
	}
	if autonomous {
		preflight, err = n.PreflightFlowStrict(ctx, planID, true)
		if err != nil {
			return nil, missionPreparationError("strict_admission", fmt.Errorf("run strict admission before mission: %w", err))
		}
		if !preflight.Ready {
			return nil, missionAdmissionError("strict_admission", fmt.Sprintf("mission blocked by strict admission: %s", missionAdmissionBlockers(preflight)))
		}
	}

	frozenPlan, skillContracts, err := freezePlanForExecution(n, *plan)
	if err != nil {
		return nil, missionPreparationError("execution_contract", err)
	}
	bindLeadAgent(&frozenPlan, defaultAgentID)
	goalContract, err := ReadGoalContractFact(frozenPlan.StructuredFacts)
	if err != nil {
		return nil, missionPreparationError("goal_contract", err)
	}
	envelope, err := json.Marshal(missionExecutionSnapshot{Plan: frozenPlan, Contract: contract, Preflight: preflight, SkillContracts: skillContracts, Goal: goalContract})
	if err != nil {
		return nil, missionPreparationError("snapshot", fmt.Errorf("encode mission execution snapshot: %w", err))
	}
	snapshot, err := st.CreateExecutionSnapshot(plan.ID, revision.ID, string(envelope))
	if err != nil {
		return nil, missionPreparationError("snapshot", fmt.Errorf("create immutable execution snapshot: %w", err))
	}
	spec, err := planToRunnerSpec(&frozenPlan, snapshot.ID)
	if err != nil {
		return nil, missionPreparationError("runner_spec", err)
	}
	spec.Autonomous = autonomous
	var run *runner.MissionRun
	workerStartAttempted := false
	err = withMissionFeatureAdmission(ctx, func() error {
		if startErr := requireNoActiveMissionRun(st, plan.ID); startErr != nil {
			return startErr
		}
		var startErr error
		run, startErr = n.Runner().StartMissionRun(ctx, spec, project.CanonicalPath, contract, defaultAgentID)
		if startErr != nil || !autonomous {
			return startErr
		}
		workerStartAttempted = true
		_, _, startErr = n.startMissionWorkerAdmitted(run.ID)
		return startErr
	})
	if err != nil {
		if run != nil && workerStartAttempted {
			return run, fmt.Errorf("mission run %s was persisted but its worker could not start: %w", run.ID, err)
		}
		return run, err
	}
	return run, nil
}

func missionAdmissionBlockers(report *FlowPreflightReport) string {
	if report == nil {
		return "admission report unavailable"
	}
	blockers := make([]string, 0)
	for _, check := range report.Checks {
		if !strings.EqualFold(strings.TrimSpace(check.Status), "FAIL") {
			continue
		}
		key := strings.TrimSpace(check.Key)
		summary := strings.TrimSpace(check.Summary)
		switch {
		case key != "" && summary != "":
			blockers = append(blockers, key+": "+summary)
		case summary != "":
			blockers = append(blockers, summary)
		case key != "":
			blockers = append(blockers, key)
		}
	}
	if len(blockers) == 0 {
		return "admission reported not ready without a specific failed check"
	}
	return strings.Join(blockers, "; ")
}

type MissionAdmissionOptions struct {
	CostConfirmationToken string
	ExecutionPreviewToken string
}

func (n *Nexus) StartMissionRunApproved(ctx context.Context, planID string, approvedRevision int, defaultAgentID string, contract runner.AutonomyContract, autonomous bool) (*runner.MissionRun, error) {
	return n.StartMissionRunApprovedWithOptions(
		ctx,
		planID,
		approvedRevision,
		defaultAgentID,
		contract,
		autonomous,
		MissionAdmissionOptions{},
	)
}

func (n *Nexus) StartMissionRunApprovedWithOptions(ctx context.Context, planID string, approvedRevision int, defaultAgentID string, contract runner.AutonomyContract, autonomous bool, options MissionAdmissionOptions) (*runner.MissionRun, error) {
	if err := RequireAdvancedFeature(FeatureMissions); err != nil {
		return nil, err
	}
	if err := n.RequireCapability(ctx, entitlement.CapMissionsRun); err != nil {
		return nil, missionAdmissionError("entitlement", fmt.Sprintf("mission entitlement denied: %v", err))
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, missionPreparationError("store", err)
	}
	plan, err := st.GetWorkPlan(planID)
	if err != nil {
		return nil, missionPreparationError("plan", err)
	}
	if blockers := composerHandoffExecutionBlockers(plan.StructuredFacts); len(blockers) > 0 {
		return nil, missionAdmissionError("composer_handoff", strings.Join(blockers, "; "))
	}
	if err := ensureDelegationApproved(plan); err != nil {
		return nil, missionAdmissionError("delegation", err.Error())
	}
	if plan.CurrentRevision != approvedRevision {
		return nil, missionAdmissionError("revision", fmt.Sprintf("approved plan revision %d is stale; current is %d", approvedRevision, plan.CurrentRevision))
	}
	accounts, resourceErr := n.ListResourcesContext(ctx)
	preview, err := n.previewPlanExecutionWithContract(ctx, st, plan, accounts, resourceErr, contract, autonomous)
	if err != nil {
		return nil, missionPreparationError("execution_preview", fmt.Errorf("refresh execution preview before approved mission: %w", err))
	}
	if err := validateApprovedExecutionPreview(preview, planID, approvedRevision); err != nil {
		return nil, missionAdmissionError("execution_preview", err.Error())
	}
	if token := strings.TrimSpace(options.ExecutionPreviewToken); token != "" && token != preview.ApprovalToken {
		return nil, missionAdmissionError("execution_preview", "execution preview changed after approval; run Execution Preview again before GO")
	}
	preflight, err := n.PreflightFlowStrict(ctx, planID, autonomous)
	if err != nil {
		return nil, missionPreparationError("strict_admission", fmt.Errorf("run preflight before approved mission: %w", err))
	}
	if !preflight.Ready {
		return nil, missionAdmissionError("preflight", fmt.Sprintf("approved mission blocked by preflight: %s", missionAdmissionBlockers(preflight)))
	}
	if err := validateCostBudgetAdmission(ctx, st, plan, options.CostConfirmationToken); err != nil {
		return nil, missionAdmissionError("cost_budget", err.Error())
	}
	return n.startMissionRunAtRevisionWithAdmission(ctx, plan, approvedRevision, defaultAgentID, contract, autonomous, true, preflight, preview)
}

func validateApprovedExecutionPreview(preview *PlanExecutionPreview, planID string, approvedRevision int) error {
	if preview == nil {
		return fmt.Errorf("approved mission requires a fresh execution preview")
	}
	if preview.PlanID != planID {
		return fmt.Errorf("execution preview belongs to plan %s, expected %s", preview.PlanID, planID)
	}
	if preview.Revision != approvedRevision {
		return fmt.Errorf("execution preview revision %d is stale; approved revision is %d", preview.Revision, approvedRevision)
	}
	if !preview.Ready {
		reason := strings.Join(preview.Blockers, "; ")
		if strings.TrimSpace(reason) == "" {
			reason = "no eligible execution route"
		}
		return fmt.Errorf("approved mission blocked by execution preview: %s", reason)
	}
	return nil
}

func validateCostBudgetAdmission(ctx context.Context, st *store.Store, plan *store.WorkPlan, confirmationToken string) error {
	if st == nil || plan == nil {
		return fmt.Errorf("cost budget admission requires store and plan")
	}
	prefs, err := st.GetCostPreferences()
	if err != nil {
		return fmt.Errorf("read cost budget policy: %w", err)
	}
	if !prefs.Enabled || (prefs.HardLimitMicroUSD == 0 && prefs.EmergencyLimitMicroUSD == 0) {
		return nil
	}
	summary, err := NewCostApplicationService(st).Summary(ctx, plan.ProjectID, 0)
	if err != nil {
		return fmt.Errorf("cost budget admission unavailable: %w", err)
	}
	expected := costBudgetConfirmationToken(plan.ID, plan.CurrentRevision, summary)
	provided := strings.TrimSpace(confirmationToken)
	if !summary.Budget.RequiresConfirmation {
		// A previously-issued token is revision/evidence-bound. If cost evidence
		// changed after preview (even toward a safer measured state), require the
		// caller to discard the stale acknowledgement and re-enter with the fresh
		// admission state. This keeps GO tied to the preview the user actually saw.
		if provided != "" {
			return fmt.Errorf("cost budget confirmation is stale; run Execution Preview again for the current cost state")
		}
		return nil
	}
	if expected == "" || provided != expected {
		return fmt.Errorf(
			"cost budget confirmation required: %s run Execution Preview again and explicitly confirm the current cost state",
			summary.Budget.Message,
		)
	}
	return nil
}

func (n *Nexus) startMissionRunAtRevisionWithAdmission(ctx context.Context, plan *store.WorkPlan, revision int, defaultAgentID string, contract runner.AutonomyContract, autonomous, exclusive bool, preflight *FlowPreflightReport, preview *PlanExecutionPreview) (*runner.MissionRun, error) {
	if err := RequireAdvancedFeature(FeatureMissions); err != nil {
		return nil, err
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, missionPreparationError("store", err)
	}
	project, err := st.GetProject(plan.ProjectID)
	if err != nil {
		return nil, missionPreparationError("project", err)
	}
	frozenRevision, rev, err := loadWorkPlanRevision(st, plan.ID, revision)
	if err != nil {
		return nil, missionPreparationError("revision", err)
	}
	frozenPlan, skillContracts, err := freezePlanForExecution(n, *frozenRevision)
	if err != nil {
		return nil, missionPreparationError("execution_contract", err)
	}
	frozen := &frozenPlan
	bindLeadAgent(frozen, defaultAgentID)
	contract = normalizeAutonomyContract(contract, project.CanonicalPath)
	goalContract, err := ReadGoalContractFact(frozen.StructuredFacts)
	if err != nil {
		return nil, missionPreparationError("goal_contract", err)
	}
	env, err := json.Marshal(missionExecutionSnapshot{Plan: *frozen, Contract: contract, Preflight: preflight, ExecutionPreview: preview, SkillContracts: skillContracts, Goal: goalContract})
	if err != nil {
		return nil, missionPreparationError("snapshot", err)
	}
	snapshot, err := st.CreateExecutionSnapshot(plan.ID, rev.ID, string(env))
	if err != nil {
		return nil, missionPreparationError("snapshot", err)
	}
	spec, err := planToRunnerSpec(frozen, snapshot.ID)
	if err != nil {
		return nil, missionPreparationError("runner_spec", err)
	}
	spec.Autonomous = autonomous
	var run *runner.MissionRun
	workerStartAttempted := false
	err = withMissionFeatureAdmission(ctx, func() error {
		if exclusive {
			if startErr := requireNoActiveMissionRun(st, plan.ID); startErr != nil {
				return startErr
			}
		}
		var startErr error
		run, startErr = n.Runner().StartMissionRun(ctx, spec, project.CanonicalPath, contract, defaultAgentID)
		if startErr != nil || !autonomous {
			return startErr
		}
		workerStartAttempted = true
		_, _, startErr = n.startMissionWorkerAdmitted(run.ID)
		return startErr
	})
	if err != nil {
		// Runner ownership may already have crossed a durable persistence
		// boundary. Leave this untyped so callers never replay automatically.
		if run != nil && workerStartAttempted {
			return run, fmt.Errorf("mission run %s was persisted but its worker could not start: %w", run.ID, err)
		}
		return run, err
	}
	return run, nil
}

func bindLeadAgent(plan *store.WorkPlan, leadAgentID string) {
	if plan == nil || strings.TrimSpace(leadAgentID) == "" {
		return
	}
	decision, err := ReadDelegationDecisionFacts(plan.StructuredFacts)
	if err != nil {
		return
	}
	decision = WithLeadAgent(decision, leadAgentID)
	if facts, factErr := PersistDelegationDecisionFacts(plan.StructuredFacts, decision); factErr == nil {
		plan.StructuredFacts = facts
	}
}

func normalizeAutonomyContract(contract runner.AutonomyContract, workspace string) runner.AutonomyContract {
	defaults := runner.DefaultAutonomyContract()
	if contract.MaxRetries <= 0 {
		contract.MaxRetries = defaults.MaxRetries
	}
	if contract.MaxTotalIterations <= 0 {
		contract.MaxTotalIterations = defaults.MaxTotalIterations
	}
	if contract.PackageTimeoutSeconds <= 0 {
		contract.PackageTimeoutSeconds = defaults.PackageTimeoutSeconds
	}
	if len(contract.VerificationCommands) == 0 && contract.RequireVerification {
		contract.VerificationCommands = detectVerificationCommands(workspace)
	}
	if len(contract.GlobalVerificationCommands) == 0 && contract.RequireVerification {
		contract.GlobalVerificationCommands = append([]string(nil), contract.VerificationCommands...)
	}
	return contract
}

// detectVerificationCommands picks only commands backed by files/scripts that
// actually exist in the project. No Go-only verification is assumed.
func detectVerificationCommands(workspace string) []string {
	workspace = strings.TrimSpace(workspace)
	if workspace == "" {
		return nil
	}
	var commands []string
	if fileExists(filepath.Join(workspace, "go.mod")) {
		commands = append(commands, "go test ./...")
	}
	if fileExists(filepath.Join(workspace, "package.json")) {
		commands = append(commands, packageVerificationCommands(workspace)...)
	}
	if fileExists(filepath.Join(workspace, "pyproject.toml")) || fileExists(filepath.Join(workspace, "pytest.ini")) || fileExists(filepath.Join(workspace, "requirements.txt")) {
		commands = append(commands, "python -m pytest")
	}
	if fileExists(filepath.Join(workspace, "Cargo.toml")) {
		commands = append(commands, "cargo test")
	}
	return uniqueStrings(commands)
}

func packageVerificationCommands(workspace string) []string {
	data, err := os.ReadFile(filepath.Join(workspace, "package.json"))
	if err != nil {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return nil
	}
	manager := "npm"
	if fileExists(filepath.Join(workspace, "yarn.lock")) {
		manager = "yarn"
	} else if fileExists(filepath.Join(workspace, "pnpm-lock.yaml")) {
		manager = "pnpm"
	} else if fileExists(filepath.Join(workspace, "bun.lock")) || fileExists(filepath.Join(workspace, "bun.lockb")) {
		manager = "bun"
	}
	var out []string
	for _, name := range []string{"typecheck", "lint", "test", "build"} {
		if _, ok := pkg.Scripts[name]; !ok {
			continue
		}
		switch manager {
		case "yarn", "bun":
			out = append(out, manager+" "+name)
		default:
			out = append(out, manager+" run "+name)
		}
	}
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, item := range in {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func (n *Nexus) loadMissionSnapshot(run *runner.MissionRun) (*missionExecutionSnapshot, error) {
	if run == nil || strings.TrimSpace(run.ExecutionSnapshotID) == "" {
		return nil, fmt.Errorf("mission run has no immutable execution snapshot")
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	snapshot, err := st.GetExecutionSnapshot(run.ExecutionSnapshotID)
	if err != nil {
		return nil, fmt.Errorf("load execution snapshot %s: %w", run.ExecutionSnapshotID, err)
	}
	var envelope missionExecutionSnapshot
	if err := json.Unmarshal([]byte(snapshot.StateJSON), &envelope); err != nil {
		return nil, fmt.Errorf("decode execution snapshot %s: %w", snapshot.ID, err)
	}
	if envelope.Plan.ID != run.PlanID || envelope.Plan.CurrentRevision != run.PlanRevision {
		return nil, fmt.Errorf("execution snapshot does not match mission run plan revision")
	}
	return &envelope, nil
}

// StartMissionWorker starts at most one autonomous worker per run in this process.
func (n *Nexus) StartMissionWorker(runID string) {
	_ = n.startMissionWorker(runID)
}

// WaitMissionWorker keeps short-lived callers (notably the CLI) alive while
// the canonical autonomous worker owns the Mission. It never runs a second
// MissionRunner loop. Web/server callers do not need this because their host
// process remains alive and RecoverMissionRuns restores durable work on restart.
func (n *Nexus) WaitMissionWorker(ctx context.Context, runID string) (*runner.MissionRun, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return nil, fmt.Errorf("mission run id is required")
	}

	n.workersMu.Lock()
	worker := n.workers[runID]
	n.workersMu.Unlock()
	if worker == nil {
		run, err := n.Runner().GetRun(ctx, runID)
		if err != nil {
			return nil, err
		}
		return run, settledMissionError(run)
	}

	select {
	case <-ctx.Done():
		run, _ := n.Runner().GetRun(context.Background(), runID)
		return run, ctx.Err()
	case <-worker.done:
	}

	run, err := n.Runner().GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if worker.err != nil {
		return run, worker.err
	}
	return run, settledMissionError(run)
}

func settledMissionError(run *runner.MissionRun) error {
	if run == nil {
		return fmt.Errorf("mission worker settled without durable run state")
	}
	switch run.State {
	case runner.StateCompletedVerified:
		return nil
	case runner.StateFailed,
		runner.StateFailedNoProgress,
		runner.StateFailedBudgetExceeded,
		runner.StateFailedVerification,
		runner.StateBlockedNeedsUser,
		runner.StatePaused,
		runner.StateCanceledByUser,
		runner.StateEscalated:
		reason := strings.TrimSpace(run.PausedReason)
		if run.NeedsHuman != nil && !run.NeedsHuman.Resolved && strings.TrimSpace(run.NeedsHuman.Summary) != "" {
			reason = strings.TrimSpace(run.NeedsHuman.Summary)
		}
		if reason == "" {
			return fmt.Errorf("mission stopped in state %s", run.State)
		}
		return fmt.Errorf("mission stopped in state %s: %s", run.State, reason)
	default:
		return fmt.Errorf("mission %s has no active worker while state=%s", run.ID, run.State)
	}
}

func (n *Nexus) startMissionWorker(runID string) *missionWorker {
	return n.startMissionWorkerWithHandoffTimeout(runID, false, 15*time.Second)
}

func (n *Nexus) startMissionWorkerWithHandoffTimeout(runID string, replace bool, handoffTimeout time.Duration) *missionWorker {
	worker, err := n.startMissionWorkerWithHandoffTimeoutResult(context.Background(), runID, replace, handoffTimeout)
	if err != nil {
		slog.Warn("Mission worker admission failed", "run", runID, "error", security.Redact(err.Error()))
	}
	return worker
}

func (n *Nexus) startMissionWorkerWithHandoffTimeoutResult(ctx context.Context, runID string, replace bool, handoffTimeout time.Duration) (*missionWorker, error) {
	var worker *missionWorker
	var alreadyRegistered bool
	if err := withMissionFeatureAdmission(ctx, func() error {
		var startErr error
		worker, alreadyRegistered, startErr = n.startMissionWorkerAdmitted(runID)
		return startErr
	}); err != nil {
		return nil, err
	}
	if !replace || worker == nil || !alreadyRegistered {
		return worker, nil
	}
	return n.handoffMissionWorker(ctx, runID, worker, handoffTimeout)
}

func (n *Nexus) handoffMissionWorker(ctx context.Context, runID string, worker *missionWorker, handoffTimeout time.Duration) (*missionWorker, error) {
	if worker == nil {
		return nil, nil
	}
	worker.cancel()
	if handoffTimeout <= 0 {
		handoffTimeout = 15 * time.Second
	}
	timer := time.NewTimer(handoffTimeout)
	defer timer.Stop()
	select {
	case <-worker.done:
		return n.startMissionWorkerWithHandoffTimeoutResult(context.Background(), runID, false, handoffTimeout)
	case <-ctx.Done():
		go func() {
			<-worker.done
			n.startMissionWorker(runID)
		}()
		return worker, ctx.Err()
	case <-timer.C:
		// Keep the durable resume request observable and retry the handoff once
		// the canceled worker actually exits. No feature lock is held here.
		go func() {
			<-worker.done
			n.startMissionWorker(runID)
		}()
		return worker, nil
	}
}

func (n *Nexus) restartMissionWorkerAfterExit(runID string, worker *missionWorker) {
	if worker == nil {
		return
	}
	go func() {
		<-worker.done
		run, err := n.Runner().GetRun(context.Background(), runID)
		if err != nil || run == nil || runner.IsTerminalState(run.State) || run.State == runner.StatePaused || run.State == runner.StateBlockedNeedsUser {
			return
		}
		n.startMissionWorker(runID)
	}()
}

// startMissionWorkerAdmitted registers one worker while the caller holds the
// feature admission lock through the durable transition that requested it.
func (n *Nexus) startMissionWorkerAdmitted(runID string) (*missionWorker, bool, error) {
	if strings.TrimSpace(runID) == "" {
		return nil, false, nil
	}
	// Worker registration and pause admission share this lock. A pause that
	// has closed admission either sees the registered worker and cancels it,
	// or this request waits until the durable pause has finished.
	n.manualMissionStepsMu.Lock()
	if pauseDone := n.manualMissionPausing[runID]; pauseDone != nil {
		n.manualMissionStepsMu.Unlock()
		go func() {
			<-pauseDone
			n.startMissionWorker(runID)
		}()
		return nil, false, nil
	}
	var activeStep *manualMissionStep
	for step := range n.manualMissionSteps[runID] {
		activeStep = step
	}
	if activeStep != nil {
		n.manualMissionStepsMu.Unlock()
		go func() {
			<-activeStep.done
			n.startMissionWorker(runID)
		}()
		return nil, false, nil
	}
	n.workersMu.Lock()
	if n.workersStopped {
		n.workersMu.Unlock()
		n.manualMissionStepsMu.Unlock()
		return nil, false, ErrMissionWorkersStopped
	}
	if n.workers == nil {
		n.workers = map[string]*missionWorker{}
	}
	existing := n.workers[runID]
	if existing == nil {
		ctx, cancel := context.WithCancel(context.Background())
		worker := &missionWorker{id: "worker_" + runnerID(), cancel: cancel, done: make(chan struct{})}
		n.workers[runID] = worker
		n.workersMu.Unlock()
		n.manualMissionStepsMu.Unlock()
		n.runMissionWorker(runID, ctx, worker)
		return worker, false, nil
	}
	n.workersMu.Unlock()
	n.manualMissionStepsMu.Unlock()
	return existing, true, nil
}

func runnerID() string {
	return ids.NewRuntimeID()
}

func (n *Nexus) runMissionWorker(runID string, ctx context.Context, worker *missionWorker) {
	go func() {
		defer func() {
			if _, err := n.Runner().GetRun(context.Background(), runID); err == nil {
				runs, listErr := n.Runner().ListRuns(context.Background())
				if listErr == nil {
					if _, cleanupErr := n.reconcileEphemeralMissionAgents(runs, runID); cleanupErr != nil {
						slog.Warn("mission ephemeral Agent cleanup deferred", "error", cleanupErr)
					}
				} else {
					slog.Warn("mission ephemeral Agent cleanup deferred", "error", listErr)
				}
			} else {
				slog.Warn("mission ephemeral Agent cleanup deferred", "error", err)
			}
			n.releaseMissionWorker(runID, worker)
		}()
		leaseWait := 100 * time.Millisecond
		for {
			_, worker.err = n.Runner().RunToTerminal(ctx, runID)
			if errors.Is(worker.err, runner.ErrAdmissionUnavailable) {
				timer := time.NewTimer(time.Second)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
					continue
				}
			}
			if !errors.Is(worker.err, runner.ErrLeaseHeld) {
				return
			}

			timer := time.NewTimer(leaseWait)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				worker.err = ctx.Err()
				return
			case <-timer.C:
			}
			if leaseWait < 2*time.Second {
				leaseWait *= 2
				if leaseWait > 2*time.Second {
					leaseWait = 2 * time.Second
				}
			}
		}
	}()
}

// reconcileEphemeralMissionAgents deletes only stopped ephemeral workers that
// no nonterminal MissionRun still references. The exitingRunID exception lets
// the worker reconcile while still holding its worker slot.
func (n *Nexus) reconcileEphemeralMissionAgents(runs []*runner.MissionRun, exitingRunID string) (int, error) {
	if n == nil || n.st == nil {
		return 0, fmt.Errorf("nexus store unavailable")
	}
	n.workersMu.Lock()
	defer n.workersMu.Unlock()
	for activeRunID := range n.workers {
		if activeRunID != exitingRunID {
			return 0, nil
		}
	}

	activeAgents := make(map[string]struct{})
	for _, run := range runs {
		if run == nil || runner.IsTerminalState(run.State) {
			continue
		}
		for _, pkg := range run.PackageRuns {
			if agentID := strings.TrimSpace(pkg.AssignedAgent); agentID != "" {
				activeAgents[agentID] = struct{}{}
			}
			if agentID := strings.TrimSpace(pkg.ResumeAgentID); agentID != "" {
				activeAgents[agentID] = struct{}{}
			}
		}
	}

	projects, err := n.st.ListProjects()
	if err != nil {
		return 0, fmt.Errorf("list projects for ephemeral Agent cleanup: %w", err)
	}
	removed := 0
	for _, project := range projects {
		workers, listErr := n.st.ListAgentsFiltered(project.ID, string(runner.ExecutionIdentityEphemeralWorker))
		if listErr != nil {
			return removed, fmt.Errorf("list ephemeral Agents for project %s: %w", project.ID, listErr)
		}
		for _, agent := range workers {
			if _, active := activeAgents[agent.ID]; active {
				continue
			}
			status := strings.ToUpper(strings.TrimSpace(agent.Status))
			if status != store.AgentStopped && status != store.AgentFailed {
				continue
			}
			if deleteErr := n.st.DeleteAgent(agent.ID, project.ID); deleteErr != nil {
				return removed, fmt.Errorf("delete terminal ephemeral Agent %s: %w", agent.ID, deleteErr)
			}
			removed++
		}
	}
	return removed, nil
}

func (n *Nexus) releaseMissionWorker(runID string, worker *missionWorker) {
	n.workersMu.Lock()
	if current := n.workers[runID]; current == worker {
		delete(n.workers, runID)
	}
	n.workersMu.Unlock()
	close(worker.done)
}

func (n *Nexus) requestMissionWorkerStop(runID string) *missionWorker {
	n.workersMu.Lock()
	worker := n.workers[runID]
	if worker != nil {
		worker.cancel()
	}
	n.workersMu.Unlock()
	return worker
}

// StopMissionWorkers prevents new in-process Mission workers from starting,
// cancels current workers, and waits for each one to release its durable lease.
// The caller must keep the store open until this method returns nil.
func (n *Nexus) StopMissionWorkers(ctx context.Context) error {
	if n == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	n.workersMu.Lock()
	n.workersStopped = true
	workers := make([]*missionWorker, 0, len(n.workers))
	for _, worker := range n.workers {
		workers = append(workers, worker)
	}
	n.workersMu.Unlock()

	for _, worker := range workers {
		worker.cancel()
	}
	for _, worker := range workers {
		select {
		case <-worker.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// RecoverMissionRuns resumes durable non-terminal runs after Nexus restart.
func (n *Nexus) RecoverMissionRuns(ctx context.Context) error {
	_, err := n.recoverMissionRuns(ctx)
	return err
}

// RecoverConfirmedMissionRuns resumes only pauses that Nexus created to guard
// durable work when Missions was disabled or first enabled. User-created
// pauses remain explicit user decisions after enabling the feature.
func (n *Nexus) RecoverConfirmedMissionRuns(ctx context.Context) error {
	if !AdvancedFeatureEnabled(FeatureMissions) {
		return nil
	}
	runs, err := n.Runner().ListRuns(ctx)
	if err != nil {
		return err
	}
	var resumeErrors []error
	for _, run := range runs {
		if run == nil || run.State != runner.StatePaused ||
			(run.PausedReason != missionFeatureDisabledReason && run.PausedReason != leftoverMissionReason) {
			continue
		}
		if _, err := n.ResumeMissionRun(ctx, run.ID); err != nil {
			resumeErrors = append(resumeErrors, fmt.Errorf("resume confirmed Mission run %s: %w", run.ID, err))
		}
	}
	if _, err := n.recoverMissionRuns(ctx); err != nil {
		resumeErrors = append(resumeErrors, err)
	}
	return errors.Join(resumeErrors...)
}

func (n *Nexus) recoverMissionRuns(ctx context.Context) ([]*missionWorker, error) {
	if !AdvancedFeatureEnabled(FeatureMissions) {
		return nil, nil
	}
	runs, err := n.Runner().ListRuns(ctx)
	if err != nil {
		return nil, err
	}
	workers := make([]*missionWorker, 0, len(runs))
	var startErrors []error
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].StartedAt.Before(runs[j].StartedAt) })
	for _, run := range runs {
		if run == nil || runner.IsTerminalState(run.State) || run.State == runner.StatePaused || run.State == runner.StateBlockedNeedsUser {
			continue
		}
		worker, startErr := n.startMissionWorkerWithHandoffTimeoutResult(ctx, run.ID, false, 15*time.Second)
		if startErr != nil {
			startErrors = append(startErrors, fmt.Errorf("start recovered Mission worker %s: %w", run.ID, startErr))
			continue
		}
		if worker != nil {
			workers = append(workers, worker)
		}
	}
	return workers, errors.Join(startErrors...)
}

func waitMissionWorker(ctx context.Context, worker *missionWorker) error {
	if worker == nil {
		return fmt.Errorf("mission worker was not started")
	}
	select {
	case <-worker.done:
		return worker.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (n *Nexus) PauseMissionRun(ctx context.Context, runID, reason string) (*runner.MissionRun, error) {
	requestedAt := time.Now()
	releaseManualPause, err := n.beginManualMissionPause(ctx, runID, manualMissionStepStopTimeout, func() {
		if pauseErr := n.persistMissionPauseAfterJoin(runID, reason, requestedAt); pauseErr != nil {
			slog.Warn("deferred Mission pause did not persist", "run", runID, "error", security.Redact(pauseErr.Error()))
		}
	})
	if err != nil {
		return nil, fmt.Errorf("stop manual Mission step before pause: %w", err)
	}
	defer releaseManualPause()
	// Once a pause request has joined execution, finish the stop confirmation
	// and durable state transition even if the HTTP client disconnects. Returning
	// before persisting PAUSED would leave an EXECUTING run with no worker.
	pauseCtx, cancelPause := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelPause()
	beforePause := func(transitionCtx context.Context, run *runner.MissionRun) error {
		return n.confirmMissionPaused(transitionCtx, run, reason, requestedAt)
	}
	if reason == missionFeatureDisabledReason || reason == leftoverMissionReason {
		var run *runner.MissionRun
		err := withMissionFeatureSetting(pauseCtx, func(enabled bool) error {
			if enabled {
				var readErr error
				run, readErr = n.Runner().GetRun(pauseCtx, runID)
				return readErr
			}
			var pauseErr error
			run, pauseErr = n.pauseMissionRunStateWithBeforeTransition(pauseCtx, runID, reason, beforePause)
			return pauseErr
		})
		return run, err
	}
	return n.pauseMissionRunStateWithBeforeTransition(pauseCtx, runID, reason, beforePause)
}

func (n *Nexus) persistMissionPauseAfterJoin(runID, reason string, requestedAt time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	persist := func() error {
		beforePause := func(transitionCtx context.Context, run *runner.MissionRun) error {
			return n.confirmMissionPaused(transitionCtx, run, reason, requestedAt)
		}
		paused, err := n.pauseMissionRunStateWithBeforeTransition(ctx, runID, reason, beforePause)
		if err != nil {
			return err
		}
		if paused != nil && paused.State == runner.StatePaused && paused.PausedReason == reason {
			n.publishMissionPause(paused, reason)
		}
		return nil
	}
	if reason != missionFeatureDisabledReason && reason != leftoverMissionReason {
		return persist()
	}
	return withMissionFeatureSetting(ctx, func(enabled bool) error {
		if enabled {
			return nil
		}
		return persist()
	})
}

// confirmMissionPaused proves that the provider stopped and, when this pause is
// what interrupted a step, says so instead of blaming the provider.
func (n *Nexus) confirmMissionPaused(ctx context.Context, run *runner.MissionRun, reason string, requestedAt time.Time) error {
	if err := n.confirmMissionRunRuntimesStoppedForRun(ctx, run); err != nil {
		return err
	}
	if run.NeedsHuman != nil && !run.NeedsHuman.Timestamp.Before(requestedAt) {
		runner.ExplainPausedStep(run, reason)
	}
	return nil
}

func (n *Nexus) pauseMissionRunStateWithBeforeTransition(ctx context.Context, runID, reason string, before runner.BeforeRunTransition) (*runner.MissionRun, error) {
	if reason == missionFeatureDisabledReason || reason == leftoverMissionReason {
		return n.Runner().PauseRunForSafetyWithBeforeTransition(ctx, runID, reason, before)
	}
	return n.Runner().PauseRunWithBeforeTransition(ctx, runID, reason, before)
}

func (n *Nexus) confirmMissionRunRuntimesStopped(ctx context.Context, runID string) error {
	run, err := n.Runner().GetRun(ctx, runID)
	if err != nil {
		return err
	}
	return n.confirmMissionRunRuntimesStoppedForRun(ctx, run)
}

func (n *Nexus) confirmMissionRunRuntimesStoppedForRun(ctx context.Context, run *runner.MissionRun) error {
	if err := requireLocalMissionControlOwner(run); err != nil {
		return err
	}
	// Preflight uncertain dispatches before stopping any known runtime. A run
	// can contain both exact identities and a lost post-launch checkpoint; do not
	// partially stop the known side before discovering a possibly live unknown
	// side. Matching is used only as a safety block, never as a stop target.
	sessions := n.runtimeRegistry().List()
	var stopErrors []error
	for _, pkg := range run.PackageRuns {
		if strings.TrimSpace(pkg.AssignedRuntime) == "" &&
			(pkg.DispatchState == runner.DispatchIntent || pkg.DispatchState == runner.DispatchUnknownExternalOutcome) {
			if err := uncertainMissionRuntimeError("dispatch", pkg, sessions); err != nil {
				stopErrors = append(stopErrors, err)
			}
		}
		if strings.TrimSpace(pkg.ReviewRuntimeID) == "" &&
			(pkg.ReviewDispatchState == runner.DispatchIntent || pkg.ReviewDispatchState == runner.DispatchUnknownExternalOutcome) {
			if err := uncertainMissionRuntimeError("review", pkg, sessions); err != nil {
				stopErrors = append(stopErrors, err)
			}
		}
	}
	if err := errors.Join(stopErrors...); err != nil {
		return err
	}
	stopErrors = nil
	seen := make(map[string]struct{})
	for _, pkg := range run.PackageRuns {
		candidates := []string{pkg.AssignedRuntime, pkg.ReviewRuntimeID}
		for _, candidate := range candidates {
			runtimeID := strings.TrimSpace(candidate)
			if runtimeID == "" {
				continue
			}
			if _, ok := seen[runtimeID]; ok {
				continue
			}
			seen[runtimeID] = struct{}{}
			session, ok := n.runtimeRegistry().Get(runtimeID)
			if !ok {
				// Runtime cleanup only purges a row after both the SessionHost and
				// provider process are gone. A missing exact runtime identity is
				// therefore safe; guessing a newer generation by Agent ID is not.
				continue
			}
			if !session.ProviderLive() && (session.Transport == "mock" || !session.HostLive()) {
				continue
			}
			if err := ctx.Err(); err != nil {
				stopErrors = append(stopErrors, fmt.Errorf("stop Mission runtime %s: %w", runtimeID, err))
				continue
			}
			if err := n.stopRuntime(runtimeID); err != nil {
				stopErrors = append(stopErrors, fmt.Errorf("stop Mission runtime %s: %w", runtimeID, err))
			}
		}
	}
	return errors.Join(stopErrors...)
}

func uncertainMissionRuntimeError(kind string, pkg runner.PackageRun, sessions []registry.RuntimeSession) error {
	if strings.TrimSpace(pkg.AssignedAgent) == "" && strings.TrimSpace(pkg.Workspace) == "" {
		return fmt.Errorf("mission package %s has an uncertain %s without a runtime identity or Agent/workspace recovery key", pkg.PackageID, kind)
	}
	for _, session := range sessions {
		if !missionRuntimeMatchesPackage(session, pkg) || !missionRuntimeSessionLive(session) {
			continue
		}
		return fmt.Errorf("mission package %s has an uncertain %s that may still be running as runtime %s; refusing to infer or stop it", pkg.PackageID, kind, session.RuntimeID)
	}
	return nil
}

func missionRuntimeMatchesPackage(session registry.RuntimeSession, pkg runner.PackageRun) bool {
	if strings.TrimSpace(pkg.AssignedAgent) != "" && session.AgentID == pkg.AssignedAgent {
		return true
	}
	packageWorkspace := normalizedMissionRuntimeWorkspace(pkg.Workspace)
	sessionWorkspace := normalizedMissionRuntimeWorkspace(session.Workspace)
	if packageWorkspace == "" || sessionWorkspace == "" {
		return false
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(packageWorkspace, sessionWorkspace)
	}
	return packageWorkspace == sessionWorkspace
}

func normalizedMissionRuntimeWorkspace(workspace string) string {
	workspace = strings.TrimSpace(workspace)
	if workspace == "" {
		return ""
	}
	if absolute, err := filepath.Abs(workspace); err == nil {
		workspace = absolute
	}
	return filepath.Clean(workspace)
}

func missionRuntimeSessionLive(session registry.RuntimeSession) bool {
	return session.ProviderLive() || (session.Transport != "mock" && session.HostLive())
}

func (n *Nexus) ResumeMissionRun(ctx context.Context, runID string) (*runner.MissionRun, error) {
	var run *runner.MissionRun
	var worker *missionWorker
	var alreadyRegistered bool
	var resumePersisted bool
	err := withMissionFeatureAdmission(ctx, func() error {
		var resumeErr error
		run, resumeErr = n.Runner().ResumeRun(ctx, runID)
		if resumeErr != nil {
			return resumeErr
		}
		resumePersisted = true
		var workerErr error
		worker, alreadyRegistered, workerErr = n.startMissionWorkerAdmitted(runID)
		return workerErr
	})
	if err != nil {
		if resumePersisted && run != nil {
			return run, fmt.Errorf("mission run %s was resumed but its worker could not start: %w", run.ID, err)
		}
		return run, err
	}
	if alreadyRegistered {
		n.restartMissionWorkerAfterExit(runID, worker)
	}
	return run, nil
}

// requireLocalMissionControlOwner refuses manual takeover and return for runs
// whose durable execution owner is not the local Nexus runtime. The check must
// happen before any worker or Agent lifecycle mutation.
func requireLocalMissionControlOwner(run *runner.MissionRun) error {
	if run == nil {
		return fmt.Errorf("mission run is required")
	}
	owner, err := runner.CanonicalExecutionOwner(run.ExecutionOwner)
	if err != nil {
		return fmt.Errorf("%w: run %s", err, run.ID)
	}
	if owner != runner.ExecutionOwnerNexus {
		return fmt.Errorf("%w: run %s is owned by %s", runner.ErrExecutionOwnerNotLocal, run.ID, owner)
	}
	return nil
}

// TakeControlMissionRun pauses autonomous execution and starts an interactive
// supervised runtime for the package's persistent implementer Agent on the same
// isolated worktree. Mission state remains PAUSED until ReturnMissionRun.
func (n *Nexus) TakeControlMissionRun(ctx context.Context, runID, reason string) (*runner.MissionRun, error) {
	if err := RequireAdvancedFeature(FeatureMissions); err != nil {
		return nil, err
	}
	current, err := n.Runner().GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if err := requireLocalMissionControlOwner(current); err != nil {
		return nil, err
	}
	if current.NeedsHuman != nil && !current.NeedsHuman.Resolved {
		return current, fmt.Errorf("mission run %s has unresolved intervention %s; resolve it before taking control", runID, current.NeedsHuman.ID)
	}
	run, err := n.PauseMissionRun(ctx, runID, reason)
	if err != nil {
		return nil, err
	}
	if run == nil || run.State != runner.StatePaused {
		state := "unknown"
		if run != nil {
			state = string(run.State)
		}
		return run, fmt.Errorf("cannot take interactive control while Mission run is %s", state)
	}
	agentID := runner.ManualControlAgentID(run)
	if agentID == "" {
		return run, nil
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return nil, fmt.Errorf("resolve takeover agent: %w", err)
	}
	cfg, err := currentAgentConfig(st, agent)
	if err != nil {
		return nil, fmt.Errorf("resolve takeover agent config: %w", err)
	}
	if cfg.Provider == "" || cfg.Profile == "" {
		return nil, fmt.Errorf("takeover agent %s has no provider/profile allocation", agentID)
	}
	if _, err := n.StartAgent(ctx, agentID, cfg.Provider, cfg.Profile); err != nil {
		return nil, fmt.Errorf("start interactive takeover runtime: %w", err)
	}
	return n.Runner().GetRun(ctx, runID)
}

// ReturnMissionRun stops the interactive takeover runtime before resuming the
// autonomous worker. This prevents the headless executor from racing a live
// human-controlled provider process on the same Agent/worktree.
func (n *Nexus) ReturnMissionRun(ctx context.Context, runID string) (*runner.MissionRun, error) {
	if err := RequireAdvancedFeature(FeatureMissions); err != nil {
		return nil, err
	}
	run, err := n.Runner().GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if err := requireLocalMissionControlOwner(run); err != nil {
		return nil, err
	}
	if run.NeedsHuman != nil && !run.NeedsHuman.Resolved {
		return run, fmt.Errorf("mission run %s has unresolved intervention %s; resolve it before returning to autonomous execution", runID, run.NeedsHuman.ID)
	}
	agentID := runner.ManualControlAgentID(run)
	if agentID != "" {
		if err := n.StopAgent(ctx, agentID); err != nil {
			return nil, fmt.Errorf("stop interactive takeover runtime: %w", err)
		}
	}
	if len(run.Contract.AllowedFilePatterns) > 0 {
		snapshot, snapErr := n.loadMissionSnapshot(run)
		if snapErr != nil {
			return nil, snapErr
		}
		_ = snapshot // Contract is already bound to run; loading proves immutable snapshot still exists.
		pkgWorkspace := run.Workspace
		for i := range run.PackageRuns {
			if run.PackageRuns[i].AssignedAgent == agentID && run.PackageRuns[i].Workspace != "" {
				pkgWorkspace = run.PackageRuns[i].Workspace
				break
			}
		}
		changed, guardErr := autonomyguard.GitChangedPaths(ctx, pkgWorkspace)
		if guardErr != nil {
			return nil, fmt.Errorf("validate manual takeover changes: %w", guardErr)
		}
		if guardErr := autonomyguard.ValidateAllowedChanges(changed, run.Contract.AllowedFilePatterns); guardErr != nil {
			return nil, fmt.Errorf("manual takeover violates autonomy contract: %w", guardErr)
		}
	}
	return n.ResumeMissionRun(ctx, runID)
}

func (n *Nexus) CancelMissionRun(ctx context.Context, runID, reason string) (*runner.MissionRun, error) {
	// Cancellation may need to wait for a provider call to unwind. Give the
	// worker more time than pause/restart paths, then persist the terminal state
	// with a fresh bounded context after the worker has stopped.
	releaseManualPause, err := n.beginManualMissionPause(context.Background(), runID, 30*time.Second, func() {
		if cancelErr := n.persistMissionCancellationAfterJoin(runID, reason); cancelErr != nil {
			slog.Warn("deferred Mission cancellation did not persist", "run", runID, "error", security.Redact(cancelErr.Error()))
		}
	})
	if err != nil {
		return nil, err
	}
	defer releaseManualPause()
	// Persist the terminal run state after the provider worker has stopped even
	// when the request context expired while waiting for that stop. Reusing the
	// expired context here can leave a canceled worker with a nonterminal run.
	parent := context.Background()
	if ctx != nil {
		parent = context.WithoutCancel(ctx)
	}
	persistCtx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	beforeCancel := func(transitionCtx context.Context, run *runner.MissionRun) error {
		return n.confirmMissionRunRuntimesStoppedForRun(transitionCtx, run)
	}
	return n.Runner().CancelRunWithBeforeTransition(persistCtx, runID, reason, beforeCancel)
}

func (n *Nexus) persistMissionCancellationAfterJoin(runID, reason string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	beforeCancel := func(transitionCtx context.Context, run *runner.MissionRun) error {
		return n.confirmMissionRunRuntimesStoppedForRun(transitionCtx, run)
	}
	_, err := n.Runner().CancelRunWithBeforeTransition(ctx, runID, reason, beforeCancel)
	return err
}
