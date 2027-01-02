// Package nexus wires the durable product state (SQLite) to the control plane:
// projects, persistent agents, runtime generations, lineage, layouts.
package nexus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/host"
	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/device"
	"github.com/IAPro-Community/nexus/internal/core/entitlement"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/capacitymonitor"
	"github.com/IAPro-Community/nexus/internal/nexus/intelligence"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	profilepkg "github.com/IAPro-Community/nexus/internal/profile"
)

// Launcher abstracts the runtime launch + stop lifecycle so that the Nexus
// service can be tested with a mock that does not spawn real processes.
type Launcher interface {
	Launch(ctx context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error)
	Stop(runtimeID string) error
}

// prodLauncher wraps the real launcher.Launcher to satisfy the Launcher interface.
type prodLauncher struct {
	l *launcher.Launcher
}

func (p *prodLauncher) Launch(ctx context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	return p.l.Launch(ctx, opts)
}

func (p *prodLauncher) Stop(runtimeID string) error {
	return p.l.Stop(runtimeID)
}

// Nexus is the product-level service bridging the durable store and the
// control plane runtime layer.
type Nexus struct {
	mu                  sync.RWMutex
	agentLifecycleMu    sync.Mutex
	agentLifecycleLocks map[string]*agentLifecycleLock
	st                  *store.Store
	// storeErr is why st is nil in the shared instance.
	storeErr                   error
	launcher                   Launcher
	drivers                    *driver.Registry
	runtimeReg                 *registry.Registry
	runner                     *runner.MissionRunner
	runnerMu                   sync.Mutex
	submitPrompt               func(runtimeID, prompt string) error
	maestroStatus              func() MaestroStatus
	workersMu                  sync.Mutex
	workers                    map[string]*missionWorker
	workersStopped             bool
	missionInterventionsMu     sync.Mutex
	manualMissionStepsMu       sync.Mutex
	manualMissionSteps         map[string]map[*manualMissionStep]struct{}
	manualMissionStepsStopped  bool
	manualMissionPausing       map[string]chan struct{}
	storeCloseOnce             sync.Once
	storeCloseErr              error
	schedulerMu                sync.Mutex
	schedulerStarted           bool
	schedulerStopped           bool
	scheduleCancel             context.CancelFunc
	scheduleDone               chan struct{}
	quotaMonitor               *QuotaMonitorService
	capacityMonitor            *capacitymonitor.Monitor
	capacityMonitorCancel      context.CancelFunc
	capacityMonitorDone        chan struct{}
	capacityMonitorLifecycleMu sync.Mutex
	localUsageOnce             sync.Once
	localUsageWake             chan struct{}
	attentionOnce              sync.Once
	attentionCenter            *runner.AttentionCenter
	projectIntelligenceMu      sync.Mutex
	projectIntelligenceRunning map[string]bool
	entitlementService         entitlement.Service
	entitlementSubjectID       string

	// Runtime change observers (set by the web layer to avoid circular imports).
	onRuntimeChanged func(agentID, oldRuntimeID, newRuntimeID, provider, profile, continuity string)
	onAgentState     func(agentID, state string)
	onContinuity     func(agentID, continuity string)

	// Optional test-only intelligence provider. When set, ConfiguredIntelligenceProvider
	// returns it instead of resolving from config — used to prove Create does not hang.
	intelligenceProviderForTest intelligence.IntelligenceProvider
}

type agentLifecycleLock struct {
	semaphore chan struct{}
	refs      int
}

// lockAgentLifecycle serializes start/stop/delete transitions for one Agent.
// References include both the current holder and waiters so idle lock entries
// can be removed without racing a concurrent acquire.
func (n *Nexus) lockAgentLifecycle(ctx context.Context, agentID string) (func(), error) {
	if strings.TrimSpace(agentID) == "" {
		return nil, fmt.Errorf("agent ID is required")
	}
	if ctx == nil {
		return nil, fmt.Errorf("agent lifecycle context is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	n.agentLifecycleMu.Lock()
	if n.agentLifecycleLocks == nil {
		n.agentLifecycleLocks = make(map[string]*agentLifecycleLock)
	}
	lock := n.agentLifecycleLocks[agentID]
	if lock == nil {
		lock = &agentLifecycleLock{semaphore: make(chan struct{}, 1)}
		n.agentLifecycleLocks[agentID] = lock
	}
	lock.refs++
	n.agentLifecycleMu.Unlock()

	select {
	case lock.semaphore <- struct{}{}:
		if err := ctx.Err(); err != nil {
			<-lock.semaphore
			n.releaseAgentLifecycleLock(agentID, lock)
			return nil, err
		}
		return func() {
			<-lock.semaphore
			n.releaseAgentLifecycleLock(agentID, lock)
		}, nil
	case <-ctx.Done():
		n.releaseAgentLifecycleLock(agentID, lock)
		return nil, ctx.Err()
	}
}

func (n *Nexus) releaseAgentLifecycleLock(agentID string, lock *agentLifecycleLock) {
	n.agentLifecycleMu.Lock()
	defer n.agentLifecycleMu.Unlock()
	lock.refs--
	if lock.refs == 0 && n.agentLifecycleLocks[agentID] == lock {
		delete(n.agentLifecycleLocks, agentID)
	}
}

// Runner returns the autonomous mission runner instance.
func (n *Nexus) Runner() *runner.MissionRunner {
	n.runnerMu.Lock()
	defer n.runnerMu.Unlock()
	if n.runner == nil {
		n.runner = runner.NewMissionRunner(newStoreRunRepository(n.st), newNexusPackageExecutor(n))
		configureMissionAdmission(n.runner)
	}
	return n.runner
}

func configureMissionAdmission(missionRunner *runner.MissionRunner) {
	missionRunner.SetAdmissionGate(func(context.Context) (bool, string, error) {
		enabled, err := advancedFeatureEnabledWithError(FeatureMissions)
		return enabled, missionFeatureDisabledReason, err
	})
}

// NewWithStoreAndExecutor constructs an isolated Nexus service around a
// caller-supplied durable store, which the service closes during shutdown. A
// supplied executor is useful for deterministic integration tests and embedded
// deployments; nil selects the production Nexus-backed executor when Runner is
// first requested.
func NewWithStoreAndExecutor(st *store.Store, executor runner.PackageExecutor) *Nexus {
	if st != nil {
		if preferences, err := st.GetCapacityPreferences(); err == nil {
			ApplyNativeNotificationPreferences(preferences)
		}
	}
	n := &Nexus{
		localUsageWake:             make(chan struct{}, 1),
		st:                         st,
		launcher:                   &prodLauncher{l: launcher.Default()},
		drivers:                    driver.DefaultRegistry(),
		runtimeReg:                 registry.DefaultRegistry(),
		workers:                    map[string]*missionWorker{},
		projectIntelligenceRunning: map[string]bool{},
		entitlementService:         entitlement.StaticService{Grants: entitlement.BetaGrants()},
	}
	if executor != nil {
		n.runner = runner.NewMissionRunner(newStoreRunRepository(st), executor)
		configureMissionAdmission(n.runner)
	}
	return n
}

// AttentionCenter returns the read-model query surface for mission attention items.
func (n *Nexus) AttentionCenter() *runner.AttentionCenter {
	n.attentionOnce.Do(func() {
		n.attentionCenter = runner.NewAttentionCenter(newStoreRunRepository(n.st))
	})
	return n.attentionCenter
}

// ResolveMissionIntervention validates and persists a human decision for a
// blocked mission, then resumes autonomous execution.
func (n *Nexus) ResolveMissionIntervention(ctx context.Context, runID, interventionID string, version int, optionID, resolvedBy string) (*runner.MissionRun, error) {
	run, _, err := n.ResolveMissionInterventionWithOutcome(ctx, runID, interventionID, version, optionID, resolvedBy)
	return run, err
}

func (n *Nexus) ResolveMissionInterventionWithOutcome(ctx context.Context, runID, interventionID string, version int, optionID, resolvedBy string) (*runner.MissionRun, bool, error) {
	// Runtime reconciliation and durable resolution form one local operation.
	// Serialize duplicate requests so a second retry-review call cannot stop a
	// reviewer launched immediately after the first request commits.
	n.missionInterventionsMu.Lock()
	defer n.missionInterventionsMu.Unlock()

	// The runtime stop check belongs inside the same durable lease as the
	// intervention transition. Otherwise another Core can own the run while
	// this process stops its provider and only then discovers ErrLeaseHeld.
	var run *runner.MissionRun
	var created bool
	var worker *missionWorker
	var alreadyRegistered bool
	err := withMissionFeatureAdmission(ctx, func() error {
		var resolveErr error
		run, created, resolveErr = n.Runner().ResolveInterventionWithOutcomeBeforeTransition(
			ctx, runID, interventionID, version, optionID, resolvedBy,
			func(transitionCtx context.Context, current *runner.MissionRun, option runner.InterventionOption) error {
				if option.Operation != runner.InterventionRetryReview &&
					option.Operation != runner.InterventionRedoStep &&
					option.Operation != runner.InterventionConfirmExternalOutcome &&
					option.Operation != runner.InterventionVerifyCompletedWithoutReplay {
					return nil
				}
				if err := n.confirmMissionRunRuntimesStoppedForRun(transitionCtx, current); err != nil {
					return fmt.Errorf("stop uncertain Mission runtime before intervention: %w", err)
				}
				return nil
			},
		)
		if resolveErr != nil {
			return resolveErr
		}
		worker, alreadyRegistered, resolveErr = n.startMissionWorkerAdmitted(runID)
		return resolveErr
	})
	if err != nil {
		return run, created, err
	}
	// Persist the user's choice and ensure a worker is registered under the same
	// cross-process admission boundary. A canceled worker hands off outside it.
	if created && alreadyRegistered {
		if _, err := n.handoffMissionWorker(ctx, runID, worker, 15*time.Second); err != nil {
			return run, created, fmt.Errorf("intervention resolved but Mission worker handoff failed: %w", err)
		}
	} else if alreadyRegistered {
		n.restartMissionWorkerAfterExit(runID, worker)
	}
	return run, created, nil
}

// SetRuntimeObservers registers callbacks for runtime lifecycle events.
// Used by the web layer to wire the AgentTerminalBroker without circular imports.
func (n *Nexus) SetRuntimeObservers(
	onChanged func(agentID, oldRuntimeID, newRuntimeID, provider, profile, continuity string),
	onState func(agentID, state string),
	onCont func(agentID, continuity string),
) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.onRuntimeChanged = onChanged
	n.onAgentState = onState
	n.onContinuity = onCont
}

func (n *Nexus) notifyRuntimeChanged(agentID, oldRuntimeID, newRuntimeID, provider, profile, continuity string) {
	n.mu.RLock()
	cb := n.onRuntimeChanged
	n.mu.RUnlock()
	if cb != nil {
		cb(agentID, oldRuntimeID, newRuntimeID, provider, profile, continuity)
	}
}

func (n *Nexus) notifyAgentState(agentID, state string) {
	n.mu.RLock()
	cb := n.onAgentState
	n.mu.RUnlock()
	if cb != nil {
		cb(agentID, state)
	}
}

func (n *Nexus) notifyContinuity(agentID, continuity string) {
	n.mu.RLock()
	cb := n.onContinuity
	n.mu.RUnlock()
	if cb != nil {
		cb(agentID, continuity)
	}
}

var (
	defaultNexus *Nexus
	nexusOnce    sync.Once
)

// Default returns the process-wide Nexus service (SQLite store under DataDir).
func Default() *Nexus {
	nexusOnce.Do(func() {
		st, err := OpenStore()
		if err != nil {
			// The web layer surfaces errors per-request; keep a nil store so
			// runtime features degrade gracefully instead of panicking.
			st = nil
			slog.Error("Nexus could not open its database: projects and history are unavailable, and nothing was deleted", "error", security.Redact(err.Error()))
		}
		defaultNexus = NewWithStoreAndExecutor(st, nil)
		defaultNexus.storeErr = err
		defaultNexus.quotaMonitor = NewQuotaMonitorService(DefaultQuotaDropMonitor(), events.DefaultBus())
		defaultNexus.wireQuotaContinuity(defaultNexus.quotaMonitor)
		defaultNexus.wireQuotaPatternContinuity()
		if st != nil {
			events.DefaultBus().SetRecorder(newEventMetadataRecorder(st))
			NewUsageHistory(st).Observe()
			// Missions are on by default, but what was left behind while they were
			// off must not start spending by itself.
			safeToRecoverMissions := defaultNexus.holdLeftoverMissions(context.Background())
			if AdvancedFeatureEnabled(FeatureMissions) && safeToRecoverMissions {
				if err := defaultNexus.RecoverMissionRuns(context.Background()); err != nil {
					slog.Warn("Mission startup recovery could not start every worker", "error", security.Redact(err.Error()))
				}
				defaultNexus.StartScheduleLoop()
			} else if !safeToRecoverMissions {
				slog.Warn("Mission recovery and scheduling are held until prior work is confirmed or checked safely")
			}
			// Purge expired events at startup (90d default).
			go defaultNexus.purgeExpiredEvents()
		}
	})
	return defaultNexus
}

// SetEntitlementService replaces the capability resolver. The beta product uses
// a local StaticService; future signed/server-backed grants plug into the same
// boundary without changing feature call sites.
func (n *Nexus) SetEntitlementService(service entitlement.Service) {
	if n == nil {
		return
	}
	n.mu.Lock()
	n.entitlementService = service
	n.mu.Unlock()
}

// RequireCapability is the server-side product gate. UI visibility is never
// treated as authorization. The installation identity is privacy-safe and is
// used only as the local entitlement subject until account identity exists.
func (n *Nexus) RequireCapability(ctx context.Context, capability entitlement.Capability) error {
	if n == nil {
		return fmt.Errorf("entitlement service unavailable")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	n.mu.RLock()
	service := n.entitlementService
	subject := n.entitlementSubjectID
	n.mu.RUnlock()
	if service == nil {
		service = entitlement.StaticService{Grants: entitlement.BetaGrants()}
	}
	if strings.TrimSpace(subject) == "" {
		dataDir, err := config.DataDir()
		if err != nil {
			return fmt.Errorf("resolve entitlement data dir: %w", err)
		}
		subject, err = device.LoadOrCreate(dataDir)
		if err != nil {
			return fmt.Errorf("resolve entitlement installation identity: %w", err)
		}
		n.mu.Lock()
		if n.entitlementSubjectID == "" {
			n.entitlementSubjectID = subject
		} else {
			subject = n.entitlementSubjectID
		}
		n.mu.Unlock()
	}
	grants, err := service.GrantsFor(ctx, subject)
	if err != nil {
		return fmt.Errorf("resolve entitlement: %w", err)
	}
	if !entitlement.Require(grants, capability) {
		return fmt.Errorf("capability %s is not granted", capability)
	}
	return nil
}

func (n *Nexus) runtimeRegistry() *registry.Registry {
	if n != nil && n.runtimeReg != nil {
		return n.runtimeReg
	}
	return registry.DefaultRegistry()
}

// RuntimeRegistry exposes the Nexus-owned runtime registry to transport
// adapters without forcing them back to the process-wide singleton.
func (n *Nexus) RuntimeRegistry() *registry.Registry { return n.runtimeRegistry() }

// controlDrivers returns the Nexus-owned provider control registry. The
// fallback preserves compatibility for tests and legacy constructors that
// still build a Nexus value directly.
func (n *Nexus) controlDrivers() *driver.Registry {
	if n != nil && n.drivers != nil {
		return n.drivers
	}
	return driver.DefaultRegistry()
}

// releaseDefault shuts down the process-wide singleton and resets the lazy
// initializer so a later Default call reopens the service.
func releaseDefault() {
	if defaultNexus != nil {
		defaultNexus.Shutdown()
		defaultNexus = nil
	}
	nexusOnce = sync.Once{}
}

// ReleaseDefault releases the process-wide Nexus service and its SQLite
// handle. A later Default call reopens the service with the current data
// directory. Short-lived CLI commands use it so the database file is not
// held open after the command returns, which Windows requires before the
// data directory can be removed.
func ReleaseDefault() {
	releaseDefault()
}

// ResetDefaultForTest releases the process-wide singleton between tests that
// replace the configured data directory. Production code should use Default.
func ResetDefaultForTest() {
	releaseDefault()
}

// purgeExpiredEvents removes activity events older than the retention period.
// It runs once at startup and is safe to call from a background goroutine.
func (nx *Nexus) purgeExpiredEvents() {
	if nx == nil {
		return
	}
	st, err := nx.OpenProject()
	if err != nil {
		return
	}
	policy, err := GetConductorPolicy(st)
	if err != nil || policy == nil || policy.RetentionDays == nil {
		return
	}
	purged, err := st.PurgeExpiredEventsSince(time.Now().UTC(), *policy.RetentionDays)
	if err == nil && purged > 0 {
		slog.Debug("nexus conductor: purged expired events", "count", purged)
	}
}

// StartQuotaMonitor starts the process-resident quota service exactly once.
func (n *Nexus) StartQuotaMonitor(ctx context.Context) {
	n.mu.Lock()
	if n.quotaMonitor == nil {
		n.quotaMonitor = NewQuotaMonitorService(DefaultQuotaDropMonitor(), events.DefaultBus())
	}
	service := n.quotaMonitor
	n.mu.Unlock()
	service.Start(ctx)
}

// StopQuotaMonitor stops the resident service without affecting runtimes.
func (n *Nexus) StopQuotaMonitor() {
	n.mu.RLock()
	service := n.quotaMonitor
	n.mu.RUnlock()
	if service != nil {
		service.Stop()
	}
}

// Shutdown gracefully stops all background services and releases resources.
// It waits for Mission workers before closing their shared durable store.
func (n *Nexus) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := n.ShutdownContext(ctx); err != nil {
		slog.Error("Nexus shutdown did not complete cleanly", "error", err)
	}
}

// ShutdownContext stops background services, joins Mission workers, then
// closes SQLite. If a worker does not stop before ctx expires, SQLite remains
// open so an in-flight operation cannot race a closed database handle.
func (n *Nexus) ShutdownContext(ctx context.Context) error {
	if n == nil {
		return nil
	}
	n.StopQuotaMonitor()
	if err := n.stopCapacityMonitor(ctx); err != nil {
		return fmt.Errorf("stop capacity monitor: %w", err)
	}

	// Cancel and join schedule processing before stopping workers or closing
	// SQLite. A claimed schedule must finish its release/bind cleanup first.
	if err := n.stopMissionScheduleLoop(ctx); err != nil {
		return fmt.Errorf("stop Mission scheduler: %w", err)
	}
	if err := n.StopManualMissionSteps(ctx); err != nil {
		return fmt.Errorf("stop manual Mission steps: %w", err)
	}

	if err := n.StopMissionWorkers(ctx); err != nil {
		return fmt.Errorf("stop mission workers: %w", err)
	}

	// Close the SQLite store last, after all goroutines that reference it
	// have stopped.
	if n.st != nil {
		n.storeCloseOnce.Do(func() { n.storeCloseErr = n.st.Close() })
		if n.storeCloseErr != nil {
			return fmt.Errorf("close Nexus store: %w", n.storeCloseErr)
		}
	}
	return nil
}

// OpenStore opens the SQLite store at <DataDir>/nexus.db using the canonical
// cross-platform data directory authority (P1 canonical DataDir).
func OpenStore() (*store.Store, error) {
	dir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	return store.Open(filepath.Join(dir, "nexus.db"))
}

// Store returns the underlying store (nil when unavailable).
func (n *Nexus) Store() *store.Store { return n.st }

// ErrDatabaseUnavailable means the database did not open. Nothing was deleted,
// so clients must not present it as an empty installation.
var ErrDatabaseUnavailable = errors.New("nexus database unavailable")

// OpenProject returns the store or an error when the DB is unavailable.
func (n *Nexus) OpenProject() (*store.Store, error) {
	if n.st == nil {
		if n.storeErr != nil {
			return nil, fmt.Errorf("%w: %w", ErrDatabaseUnavailable, n.storeErr)
		}
		return nil, ErrDatabaseUnavailable
	}
	return n.st, nil
}

// ResolveAgentByRuntimeID returns the agent ID that owns the given runtime, or
// an error if the runtime generation is not found.
func (n *Nexus) ResolveAgentByRuntimeID(runtimeID string) (string, error) {
	st, err := n.OpenProject()
	if err != nil {
		return "", err
	}
	gen, err := st.GenerationByRuntimeID(runtimeID)
	if err != nil {
		return "", fmt.Errorf("runtime %s not found: %w", runtimeID, err)
	}
	return gen.AgentID, nil
}

// AskAgentResult confirms that a prompt was submitted to the requested
// persistent Agent identity. AskAgent never creates another Agent.
type AskAgentResult struct {
	AgentID       string `json:"agent_id"`
	RuntimeID     string `json:"runtime_id"`
	ExecutionRole string `json:"execution_role,omitempty"`
	Started       bool   `json:"started"`
	Accepted      bool   `json:"accepted"`
}

func submitPromptToRuntime(runtimeID, prompt string) error {
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPromptNotSent, err)
	}
	defer client.Close()
	return client.SubmitPrompt(prompt)
}

// ErrPromptNotSent marks a failure before a control connection was established.
// A request carrying this error can safely release its idempotency reservation.
var ErrPromptNotSent = errors.New("prompt was not submitted to runtime")

// ErrPromptSubmit marks a failure while writing to the runtime: part of the
// text may have arrived, so the request must not be repeated by itself.
var ErrPromptSubmit = errors.New("submit prompt to existing agent")

// AskAgentOptions controls how AskAgent submits a prompt to a live Agent.
type AskAgentOptions struct {
	StartIfNeeded bool
	// ExecutionRoleID is a transient turn override. When empty, the runtime
	// binding is used. It never mutates AgentSpec or AgentRevision.
	ExecutionRoleID string
	// CompileSpecialization wraps the prompt in the WorkPackage envelope.
	// It is correct for headless/Mission execution; an interactive runtime
	// already carries the persona in-session, and re-sending the envelope
	// each turn floods the provider TUI.
	CompileSpecialization bool
}

// AskAgent submits work to an existing persistent Agent. A stopped Agent may
// be started first when explicitly requested, but Agent identity is preserved.
// Specialization compilation remains on by default for headless callers.
func (n *Nexus) AskAgent(ctx context.Context, agentID, prompt string, startIfNeeded bool) (*AskAgentResult, error) {
	return n.AskAgentWithOptions(ctx, agentID, prompt, AskAgentOptions{
		StartIfNeeded:         startIfNeeded,
		CompileSpecialization: true,
	})
}

// AskAgentWithOptions submits work with explicit control over specialization
// compilation. Interactive Lead Agents with a live runtime never receive the
// WorkPackage envelope, even when CompileSpecialization is requested.
func (n *Nexus) AskAgentWithOptions(ctx context.Context, agentID, prompt string, opts AskAgentOptions) (*AskAgentResult, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return nil, err
	}
	agentCfg, cfgErr := currentAgentConfig(st, agent)
	if cfgErr != nil {
		return nil, cfgErr
	}

	runtimeID := ""
	started := false
	runtimeLive := false
	if gen, genErr := st.CurrentGeneration(agentID); genErr == nil && n.runtimeAlive(gen.RuntimeID) {
		runtimeID = gen.RuntimeID
		runtimeLive = true
	} else {
		if !opts.StartIfNeeded {
			return nil, fmt.Errorf("agent %s has no active runtime; use Start & Ask", agentID)
		}
		state, _ := n.EffectiveAgentState(agentID)
		var sess *registry.RuntimeSession
		if state == store.AgentRecoverable {
			sess, err = n.RecoverAgent(ctx, agentID)
		} else {
			provider, profile, resolveErr := n.ResolveStartParams(agentID, "", "")
			if resolveErr != nil {
				return nil, resolveErr
			}
			sess, err = n.StartAgent(ctx, agentID, provider, profile)
		}
		if err != nil {
			return nil, err
		}
		runtimeID = sess.RuntimeID
		started = true
		runtimeLive = true
	}

	executionRoleID := strings.TrimSpace(opts.ExecutionRoleID)
	executionRoleEffective := executionRoleID
	roleShouldAffectPrompt := executionRoleID != ""
	if executionRoleID == "" {
		if binding, bindErr := st.RuntimeExecutionRoleByRuntimeID(runtimeID); bindErr == nil {
			executionRoleID = binding.RoleID
			executionRoleEffective = binding.RoleID
			roleShouldAffectPrompt = true
		} else if bindErr == store.ErrNotFound {
			executionRoleEffective = "build"
		} else {
			return nil, fmt.Errorf("resolve runtime execution role: %w", bindErr)
		}
	}
	var executionRole *intelligence.ExecutionRoleContext
	if executionRoleID != "" {
		role, ok := ExecutionRoleForID(executionRoleID)
		if !ok {
			return nil, fmt.Errorf("unknown execution role %q", executionRoleID)
		}
		if roleShouldAffectPrompt && role.ID != "build" {
			executionRole = role.IntelligenceContext()
		}
	}

	compile := opts.CompileSpecialization
	// Interactive Lead sessions already host the persona in the live TUI;
	// never inject the full WorkPackage envelope into that path. A compact
	// execution-role overlay is still safe and intentional.
	if runtimeLive && strings.EqualFold(strings.TrimSpace(agent.Role), interactiveLeadRole) {
		compile = false
	}

	submit := n.submitPrompt
	if submit == nil {
		submit = submitPromptToRuntime
	}
	if compile && (agentCfg.AgentSpec.HasCustomBehavior() || executionRole != nil) {
		compiled, compileErr := intelligence.NewNexusEngine(nil).CompileExecutionContext(ctx, intelligence.ExecutionContextRequest{
			Agent:         agentCfg.AgentSpec,
			ExecutionRole: executionRole,
			Task:          intelligence.WorkPackageContext{Title: "Direct Agent request", Goal: prompt, Role: agentCfg.AgentSpec.Role},
		})
		if compileErr != nil {
			return nil, fmt.Errorf("compile agent specialization: %w", compileErr)
		}
		prompt = compiled.SystemInstructions + "\n\n" + compiled.TaskInstructions
	} else if executionRole != nil {
		prompt = renderExecutionRoleOverlay(executionRole, prompt)
	}
	if err := submit(runtimeID, prompt); err != nil {
		if errors.Is(err, ErrPromptNotSent) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrPromptSubmit, err)
	}
	return &AskAgentResult{AgentID: agentID, RuntimeID: runtimeID, ExecutionRole: executionRoleEffective, Started: started, Accepted: true}, nil
}

func renderExecutionRoleOverlay(role *intelligence.ExecutionRoleContext, prompt string) string {
	if role == nil || strings.TrimSpace(role.ID) == "" {
		return prompt
	}
	return fmt.Sprintf("[Nexus execution role]\nID: %s\nRole: %s\nAccess intent: %s\nScope: %s\nRequired capabilities: %s\nBoundary: this role does not expand task/runtime authorization.\n\n%s",
		role.ID,
		role.Role,
		role.AccessIntent,
		role.Scope,
		strings.Join(role.RequiredCapabilities, ", "),
		prompt,
	)
}

func traceProjectShellStage(stage string, started time.Time) {
	if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
		slog.Info("nexus_docs_capture_project_shell_stage=" + stage)
		slog.Info("nexus_docs_capture_diagnostic=project_shell_stage_elapsed stage=" + stage + " elapsed=" + time.Since(started).String())
	}
}

// ProjectShellOptions configures restorable project shell launches without
// creating an Agent or RuntimeGeneration.
type ProjectShellOptions struct {
	SlotID          string
	Title           string
	Cwd             string
	StartupCommand  string
	RestoreSnapshot bool
}

// StartProjectShell launches an ordinary shell rooted at the Project canonical
// path. It does not create an Agent, ConfigRevision, lineage or RuntimeGeneration.
func (n *Nexus) StartProjectShell(ctx context.Context, projectID string) (*registry.RuntimeSession, error) {
	sess, _, err := n.StartProjectShellWithOptions(ctx, projectID, ProjectShellOptions{})
	return sess, err
}

// StartProjectShellWithOptions launches a supervised project shell and
// optionally binds it to a persistent slot with snapshot restore, validated
// working directory recovery, and an opt-in startup command.
func (n *Nexus) StartProjectShellWithOptions(ctx context.Context, projectID string, opts ProjectShellOptions) (*registry.RuntimeSession, string, error) {
	started := time.Now()
	traceProjectShellStage("start", started)
	n.StartQuotaMonitor(ctx)
	traceProjectShellStage("quota-monitor-started", started)
	st, err := n.OpenProject()
	if err != nil {
		return nil, "", err
	}
	traceProjectShellStage("project-opened", started)
	project, err := st.GetProject(projectID)
	if err != nil {
		return nil, "", err
	}
	traceProjectShellStage("project-loaded", started)
	if strings.TrimSpace(project.CanonicalPath) == "" {
		return nil, "", fmt.Errorf("project canonical path is empty")
	}
	info, err := os.Stat(project.CanonicalPath)
	if err != nil {
		return nil, "", fmt.Errorf("project canonical directory %q does not exist: %w", project.CanonicalPath, err)
	}
	if !info.IsDir() {
		return nil, "", fmt.Errorf("project canonical path %q is not a directory", project.CanonicalPath)
	}
	traceProjectShellStage("workspace-validated", started)

	slotID := strings.TrimSpace(opts.SlotID)
	title := strings.TrimSpace(opts.Title)
	candidateCwd := strings.TrimSpace(opts.Cwd)
	if slotID != "" && opts.RestoreSnapshot {
		if dataDir, dirErr := config.DataDir(); dirErr == nil {
			if meta, _, loadErr := host.LoadTerminalSnapshot(dataDir, slotID); loadErr == nil {
				if candidateCwd == "" && strings.TrimSpace(meta.LastCwd) != "" {
					candidateCwd = strings.TrimSpace(meta.LastCwd)
				}
				if title == "" && strings.TrimSpace(meta.Title) != "" {
					title = strings.TrimSpace(meta.Title)
				}
			}
		}
	}
	resolvedCwd := resolveShellCwdInsideProject(project.CanonicalPath, candidateCwd)
	if title == "" {
		title = "Shell · " + project.Name
	}

	var labels map[string]string
	startupCmd := strings.TrimSpace(opts.StartupCommand)
	if slotID != "" || opts.RestoreSnapshot || startupCmd != "" {
		labels = make(map[string]string, 4)
		if slotID != "" {
			labels[registry.LabelShellSlot] = slotID
		}
		if opts.RestoreSnapshot {
			labels[registry.LabelRestoreSnapshot] = "1"
		}
		if startupCmd != "" {
			labels[registry.LabelStartupCommand] = startupCmd
			labels[registry.LabelRunStartupCommand] = "1"
		}
	}

	sess, err := n.launcher.Launch(ctx, launcher.LaunchOptions{
		Title:       title,
		ProviderID:  "shell",
		ProfileID:   "local",
		Workspace:   resolvedCwd,
		ProjectID:   project.ID,
		ProjectName: project.Name,
		Labels:      labels,
	})
	if err != nil {
		return nil, "", err
	}
	traceProjectShellStage("launch-complete", started)
	return sess, resolvedCwd, nil
}

// resolveShellCwdInsideProject accepts candidateCwd only when it exists and
// stays equal to or inside projectRoot (preventing traversal outside the
// registered project directory). Otherwise it falls back to projectRoot.
func resolveShellCwdInsideProject(projectRoot, candidateCwd string) string {
	rootClean := filepath.Clean(strings.TrimSpace(projectRoot))
	cand := strings.TrimSpace(candidateCwd)
	if cand == "" {
		return rootClean
	}
	candClean := filepath.Clean(cand)
	if !filepath.IsAbs(candClean) {
		candClean = filepath.Join(rootClean, candClean)
	}
	rootEval, err := filepath.EvalSymlinks(rootClean)
	if err != nil {
		rootEval = rootClean
	}
	candEval, err := filepath.EvalSymlinks(candClean)
	if err != nil {
		return rootClean
	}
	rel, err := filepath.Rel(rootEval, candEval)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return rootClean
	}
	info, err := os.Stat(candEval)
	if err != nil || !info.IsDir() {
		return rootClean
	}
	return candEval
}

// StartAgent launches a supervised runtime for an agent, records a config
// revision and a runtime generation, and updates agent status. The runtime
// starts in the agent's project canonical path (P0-1). Empty provider is
// rejected (P0-6 — no silent fake fallback in production).
func (n *Nexus) StartAgent(ctx context.Context, agentID, provider, profile string) (*registry.RuntimeSession, error) {
	unlock, err := n.lockAgentLifecycle(ctx, agentID)
	if err != nil {
		return nil, err
	}
	defer unlock()

	n.StartQuotaMonitor(ctx)
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return nil, err
	}
	if provider == "" {
		return nil, fmt.Errorf("provider is required (no implicit fake fallback)")
	}
	if profile == "" {
		profile = "default"
	}

	// Resolve the project workspace for this agent (P0-1).
	proj, perr := st.GetProject(agent.ProjectID)
	if perr != nil {
		return nil, fmt.Errorf("resolve agent project: %w", perr)
	}

	var agentCfg AgentConfig
	currentRevisionID := agent.CurrentRevisionID
	if agent.CurrentRevisionID != "" {
		if rev, rerr := st.GetRevision(agent.CurrentRevisionID); rerr == nil {
			agentCfg, _ = ParseAgentConfig(rev.Config)
			agentCfg = NormalizeAgentSpec(agent, agentCfg)
		}
	}
	agentCfg = NormalizeAgentSpec(agent, agentCfg)
	configuredProvider := agentCfg.Provider
	configuredProfile := agentCfg.Profile
	agentCfg.Provider = provider
	agentCfg.Profile = profile
	if agentCfg.Profile == "" {
		agentCfg.Profile = "default"
	}
	accountScope := registeredAccountScope(provider, agentCfg.Profile)

	revisionID := currentRevisionID
	if revisionID == "" || configuredProvider != agentCfg.Provider || configuredProfile != agentCfg.Profile {
		rev, err := st.AddRevision(agentID, agentCfg.ConfigJSON())
		if err != nil {
			return nil, err
		}
		revisionID = rev.ID
	}

	var previousGen *store.RuntimeGeneration
	if prior, priorErr := st.CurrentGeneration(agentID); priorErr == nil {
		previousGen = &prior
		n.syncGenerationProviderSession(st, previousGen)
	}
	continuityLaunch, err := n.continuityForNextGeneration(ctx, agentCfg, previousGen)
	if err != nil {
		return nil, fmt.Errorf("resolve start continuity: %w", err)
	}
	executionWorkspace, err := n.resolveExecutionWorkspace(ctx, proj, agent, agentCfg)
	if err != nil {
		return nil, fmt.Errorf("resolve execution workspace: %w", err)
	}
	sess, err := n.launcher.Launch(ctx, launcher.LaunchOptions{
		AgentID:           agentID,
		RuntimeID:         "runtime_" + ids.NewRuntimeID(),
		ProjectID:         proj.ID,
		ProjectName:       proj.Name,
		ProviderID:        provider,
		ProfileID:         agentCfg.Profile,
		AccountScope:      accountScope,
		ProviderSessionID: continuityLaunch.ProviderSessionID,
		Args:              continuityLaunch.Args,
		Workspace:         executionWorkspace,
		Model:             agentCfg.Model,
		Environment:       agentCfg.Environment,
		Isolation:         agentCfg.Isolation,
		Options:           agentCfg.Options,
	})
	if err != nil {
		return nil, fmt.Errorf("start agent runtime: %w", err)
	}

	// Launcher already waits for the endpoint; re-ping so Start never returns a
	// session that looks live while the named pipe / socket is gone (Windows P0).
	if sess.Transport != "mock" {
		if err := protocol.WaitForEndpoint(ctx, sess.RuntimeID, 8*time.Second); err != nil || !n.runtimeHostReachable(sess.RuntimeID) {
			n.stopRuntime(sess.RuntimeID)
			if err == nil {
				err = fmt.Errorf("started runtime host did not accept attach")
			}
			return nil, fmt.Errorf("start agent runtime: %w", err)
		}
	}

	gen := store.RuntimeGeneration{
		AgentID:         agentID,
		RevisionID:      revisionID,
		RuntimeID:       sess.RuntimeID,
		Provider:        provider,
		Profile:         profile,
		ProviderSession: sess.ProviderSessionID,
		Continuity:      continuityLaunch.Status,
		StartedAt:       time.Now().UTC(),
		State:           "RUNNING",
	}
	if _, err := st.AddGeneration(gen); err != nil {
		// Launch compensation (P1): if generation commit fails, stop the
		// runtime to prevent orphaned provider processes.
		n.stopRuntime(sess.RuntimeID)
		return nil, fmt.Errorf("commit runtime generation: %w", err)
	}

	agent.Status = "WORKING"
	agent.CurrentRevisionID = revisionID
	agent.ContinuityStatus = continuityLaunch.Status
	now := time.Now().UTC()
	agent.LastStartedAt = &now
	if err := st.UpdateAgent(agent); err != nil {
		n.stopRuntime(sess.RuntimeID)
		return nil, fmt.Errorf("persist agent state after launch: %w", err)
	}

	// Notify terminal broker of new runtime (Gate 4).
	oldRuntimeID := ""
	if previousGen != nil {
		oldRuntimeID = previousGen.RuntimeID
	}
	n.notifyRuntimeChanged(agentID, oldRuntimeID, sess.RuntimeID, provider, profile, continuityLaunch.Status)
	n.notifyContinuity(agentID, continuityLaunch.Status)
	n.notifyAgentState(agentID, "WORKING")

	return sess, nil
}

// registeredAccountScope resolves the persisted authenticated identity before
// a runtime is created. Failure is intentionally fail-closed: an unverified
// runtime can still launch, but it cannot consume account-owned quota data.
func registeredAccountScope(provider, profile string) model.AccountScope {
	p, err := profilepkg.Get(provider, profile)
	if err != nil {
		return model.AccountScope{}
	}
	return p.AccountScope
}

// StopAgent performs a verified stop: sets STOPPING, sends graceful stop,
// waits for process termination (PID identity check), then persists STOPPED.
// Failures leave the agent in STOPPING/FAILED with explanation (P0-3).
func (n *Nexus) StopAgent(ctx context.Context, agentID string) error {
	unlock, err := n.lockAgentLifecycle(ctx, agentID)
	if err != nil {
		return err
	}
	defer unlock()

	if err := n.stopAgentLocked(ctx, agentID); err != nil {
		return err
	}
	// A manual account handoff starts a process that no generation records.
	// "Stopped" is said only when nothing of this agent is alive.
	for _, sess := range n.runtimeRegistry().List() {
		if sess.AgentID != agentID || !n.runtimeAlive(sess.RuntimeID) {
			continue
		}
		if err := n.stopRuntime(sess.RuntimeID); err != nil {
			return fmt.Errorf("stop agent %s: %w", agentID, err)
		}
	}
	return nil
}

// stopAgentLocked performs a verified stop while the caller owns the Agent's
// lifecycle lock. SafeApply uses it to keep stop/reconfigure/relaunch atomic.
func (n *Nexus) stopAgentLocked(ctx context.Context, agentID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return err
	}

	// Phase 1: transition to STOPPING immediately.
	agent.Status = store.AgentStopping
	if err := st.UpdateAgent(agent); err != nil {
		// Persisted state must not silently diverge from the real process:
		// log the divergence and keep going (the process is being torn down
		// regardless, and the registry state remains the authority).
		slog.Warn("agent stop: state persist failed", "agent_id", agentID, "error", err)
	}
	n.notifyAgentState(agentID, "STOPPING")

	gen, gerr := st.CurrentGeneration(agentID)
	if gerr != nil && !errors.Is(gerr, store.ErrNotFound) {
		return fmt.Errorf("stop agent %s: read its current runtime: %w", agentID, gerr)
	}
	if gerr != nil || gen.RuntimeID == "" {
		// No runtime generation — agent is already stopped.
		agent.Status = store.AgentStopped
		if err := st.UpdateAgent(agent); err != nil {
			// Persisted state must not silently diverge from the real process.
			slog.Warn("agent stop: state persist failed", "agent_id", agentID, "error", err)
		}
		n.notifyAgentState(agentID, "STOPPED")
		return nil
	}

	// Phase 2: send graceful stop and wait for process termination.
	if !n.runtimeAlive(gen.RuntimeID) {
		// Runtime already dead — proceed to finalize.
		agent.Status = store.AgentStopped
		if err := st.UpdateAgent(agent); err != nil {
			// Persisted state must not silently diverge from the real process.
			slog.Warn("agent stop: state persist failed", "agent_id", agentID, "error", err)
		}
		stopped := time.Now().UTC()
		_ = st.StopGeneration(gen.ID, stopped)
		n.notifyAgentState(agentID, "STOPPED")
		return nil
	}

	n.stopRuntime(gen.RuntimeID)

	// Phase 3: verify process termination (barrier).
	deadline := time.After(5 * time.Second)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-deadline:
			// Launcher.Stop is the sole process-termination authority and already
			// performs generation-validated force-stop after its grace period.
			// Never add a second raw-PID kill path here: if shutdown still has
			// not converged, fail closed and preserve the evidence for recovery.
			_ = os.Remove(protocol.EndpointPath(gen.RuntimeID))
			_ = n.runtimeRegistry().UpdateState(gen.RuntimeID, registry.StateFailed)
			agent.Status = store.AgentFailed
			agent.ContinuityStatus = "STOP_TIMEOUT"
			if err := st.UpdateAgent(agent); err != nil {
				// Persisted state must not silently diverge from the real process.
				slog.Warn("agent stop: state persist failed", "agent_id", agentID, "error", err)
			}
			n.notifyAgentState(agentID, "FAILED")
			return fmt.Errorf("stop timeout for runtime %s (agent marked FAILED)", gen.RuntimeID)
		case <-ticker.C:
			if !n.runtimeAlive(gen.RuntimeID) {
				// Phase 4: process confirmed dead — persist STOPPED.
				stopped := time.Now().UTC()
				_ = st.StopGeneration(gen.ID, stopped)
				agent.Status = store.AgentStopped
				if err := st.UpdateAgent(agent); err != nil {
					// Persisted state must not silently diverge from the real process.
					slog.Warn("agent stop: state persist failed", "agent_id", agentID, "error", err)
				}
				n.notifyAgentState(agentID, "STOPPED")
				return nil
			}
		}
	}
}

func (n *Nexus) stopRuntime(runtimeID string) error {
	stopErr := n.launcher.Stop(runtimeID)
	sess, ok := n.runtimeRegistry().Get(runtimeID)
	if !ok || (!sess.ProviderLive() && (sess.Transport == "mock" || !sess.HostLive())) {
		return nil
	}
	if stopErr != nil && !strings.Contains(stopErr.Error(), "force-stopped runtime") {
		return fmt.Errorf("runtime %s is still alive after stop request: %w", runtimeID, stopErr)
	}
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		sess, ok := n.runtimeRegistry().Get(runtimeID)
		if !ok || (!sess.ProviderLive() && (sess.Transport == "mock" || !sess.HostLive())) {
			return nil
		}
		select {
		case <-ticker.C:
		case <-timer.C:
			if stopErr != nil {
				return fmt.Errorf("runtime %s is still alive after stop request: %w", runtimeID, stopErr)
			}
			return fmt.Errorf("runtime %s is still alive after stop request", runtimeID)
		}
	}
}

// runtimeAlive reports whether a runtime is currently usable: the process is
// alive (with host-generation protection against PID recycle) AND the control
// host still accepts a ping. A zombie PID or a dead host counts as not alive
// so Recover/Delete/Start can proceed. Mock transports (unit tests) skip the
// host ping because they never open a SessionHost endpoint.
func (n *Nexus) runtimeAlive(runtimeID string) bool {
	if runtimeID == "" {
		return false
	}
	sess, ok := n.runtimeRegistry().Get(runtimeID)
	if !ok {
		return false
	}
	// Registry state is authoritative for lifecycle. A stale/failed/stopped
	// generation must never be revived merely because an old host PID or pipe
	// still happens to exist.
	if !sess.IsActive() {
		return false
	}
	// HostGeneration belongs to the SessionHost, not the provider child.
	// Reuse the registry's canonical host-identity check so a surviving child
	// process cannot make a dead/recycled host generation look healthy.
	if !sess.HostLive() {
		return false
	}
	if sess.Transport == "mock" {
		return true
	}
	return n.runtimeHostReachable(runtimeID)
}

// runtimeHostReachable probes the SessionHost control endpoint with a short ping.
func (n *Nexus) runtimeHostReachable(runtimeID string) bool {
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		return false
	}
	defer client.Close()
	_ = client.RawConn().SetDeadline(time.Now().Add(800 * time.Millisecond))
	if err := client.Ping(); err != nil {
		return false
	}
	return true
}

// stopStaleRuntime best-effort stops a registry entry whose process or host is
// no longer usable, so a subsequent Recover/Start can launch a new generation.
func (n *Nexus) stopStaleRuntime(runtimeID string) {
	if runtimeID == "" {
		return
	}
	_ = n.launcher.Stop(runtimeID)
	_ = n.runtimeRegistry().Delete(runtimeID)
}

// EffectiveAgentState derives the honest, live agent state: an agent whose
// runtime process is gone is RECOVERABLE (the Agent persists, the Runtime does
// not — §29). It never guesses; it reflects store status + live registry.
func (n *Nexus) EffectiveAgentState(agentID string) (string, error) {
	st, err := n.OpenProject()
	if err != nil {
		return "", err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return "", err
	}
	gen, gerr := st.CurrentGeneration(agentID)
	if gerr != nil {
		return agent.Status, nil // no runtime generation yet
	}
	if n.runtimeAlive(gen.RuntimeID) {
		return agent.Status, nil
	}
	switch agent.Status {
	case store.AgentWorking, store.AgentStarting, store.AgentHandoff, store.AgentRecovering:
		return store.AgentRecoverable, nil
	default:
		return agent.Status, nil
	}
}

// RecoverAgent restarts a persistent agent whose runtime died (machine reboot,
// host crash). It either performs provider-native resume (honest continuity:
// NATIVE_RESUME_UNVERIFIED, since provider-level verification needs a
// CONTROL_API adapter) or starts a NEW SESSION (CONTEXT_RECOVERED_NEW_SESSION)
// when no provider session is known. Without a prior generation, recovery is
// refused — the caller must use StartAgent (P1).
// syncGenerationProviderSession copies a provider session ID discovered by
// SessionHost in runtimes.json back into runtime_generations so recovery after
// a reboot or cleanup can still resume the real conversation.
func (n *Nexus) syncGenerationProviderSession(st *store.Store, gen *store.RuntimeGeneration) {
	if st == nil || gen == nil || strings.TrimSpace(gen.RuntimeID) == "" {
		return
	}
	sess, ok := n.runtimeRegistry().Get(gen.RuntimeID)
	if !ok {
		return
	}
	discovered := strings.TrimSpace(sess.ProviderSessionID)
	if discovered == "" || discovered == strings.TrimSpace(gen.ProviderSession) {
		return
	}
	gen.ProviderSession = discovered
	_ = st.UpdateGenerationProviderSession(gen.RuntimeID, discovered)
}

func (n *Nexus) RecoverAgent(ctx context.Context, agentID string) (*registry.RuntimeSession, error) {
	unlock, err := n.lockAgentLifecycle(ctx, agentID)
	if err != nil {
		return nil, err
	}
	defer unlock()

	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return nil, err
	}

	gen, gerr := st.CurrentGeneration(agentID)
	if gerr == nil && gen.RuntimeID != "" {
		n.syncGenerationProviderSession(st, &gen)
		if n.runtimeAlive(gen.RuntimeID) {
			// Idempotent recover: return the live session so clients can rebind
			// the terminal without stop+start or an opaque 409.
			if sess, ok := n.runtimeRegistry().Get(gen.RuntimeID); ok {
				cp := sess
				return &cp, nil
			}
		}
		// Registry may still list a zombie/unreachable runtime — clear it so
		// Launch can register a new generation.
		if _, ok := n.runtimeRegistry().Get(gen.RuntimeID); ok {
			n.stopStaleRuntime(gen.RuntimeID)
		}
	}

	// Without a prior generation, recovery is impossible (P1).
	if gerr != nil {
		return nil, fmt.Errorf("no recoverable runtime generation found (use StartAgent)")
	}

	provider := gen.Provider
	profile := gen.Profile

	// If the agent was explicitly STOPPED, do not auto-recover (P0-5).
	if agent.Status == store.AgentStopped {
		return nil, fmt.Errorf("agent is STOPPED (use StartAgent to restart)")
	}

	agent.Status = store.AgentRecovering
	_ = st.UpdateAgent(agent)
	n.notifyAgentState(agentID, "RECOVERING")

	// Resolve project canonical workspace (§14, §29). Never fallback to server CWD.
	proj, perr := st.GetProject(agent.ProjectID)
	if perr != nil {
		return nil, fmt.Errorf("resolve agent project: %w", perr)
	}

	// Reuse the current config revision — do NOT create a new revision
	// unless the config actually changed (P1 correct ConfigRevision semantics).
	rev, rerr := st.GetRevision(agent.CurrentRevisionID)
	var agentCfg AgentConfig
	if rerr != nil || rev.ID == "" {
		// Fallback: create a revision only if none exists.
		agentCfg = AgentConfig{
			Provider: provider,
			Profile:  profile,
		}
		rev, err = st.AddRevision(agentID, agentCfg.ConfigJSON())
		if err != nil {
			return nil, err
		}
	} else {
		agentCfg, _ = ParseAgentConfig(rev.Config)
	}

	if agentCfg.Provider == "" {
		agentCfg.Provider = provider
	}
	if agentCfg.Profile == "" {
		agentCfg.Profile = profile
	}
	continuityLaunch, cerr := n.continuityForNextGeneration(ctx, agentCfg, &gen)
	if cerr != nil {
		if strings.EqualFold(agentCfg.ContinuityPolicy, "native") {
			agent.Status = store.AgentRecoverable
			_ = st.UpdateAgent(agent)
			return nil, fmt.Errorf("recover agent continuity: %w", cerr)
		}
		continuityLaunch = continuityLaunchFallback()
	}
	args := continuityLaunch.Args
	continuity := continuityLaunch.Status
	providerSessionID := continuityLaunch.ProviderSessionID

	executionWorkspace, werr := n.resolveExecutionWorkspace(ctx, proj, agent, agentCfg)
	if werr != nil {
		agent.Status = store.AgentRecoverable
		_ = st.UpdateAgent(agent)
		return nil, fmt.Errorf("resolve execution workspace: %w", werr)
	}
	sess, err := n.launcher.Launch(ctx, launcher.LaunchOptions{
		AgentID:           agentID,
		ProjectID:         proj.ID,
		ProjectName:       proj.Name,
		ProviderID:        provider,
		ProfileID:         profile,
		ProviderSessionID: providerSessionID,
		Args:              args,
		Workspace:         executionWorkspace,
		Model:             agentCfg.Model,
		Environment:       agentCfg.Environment,
		Isolation:         agentCfg.Isolation,
		Options:           agentCfg.Options,
	})
	if err != nil {
		agent.Status = store.AgentRecoverable
		_ = st.UpdateAgent(agent)
		return nil, fmt.Errorf("recover agent runtime: %w", err)
	}

	// Do not mark WORKING until the host accepts attach/ping (skip for mock transports).
	if sess.Transport != "mock" {
		if err := protocol.WaitForEndpoint(ctx, sess.RuntimeID, 8*time.Second); err != nil || !n.runtimeHostReachable(sess.RuntimeID) {
			n.stopRuntime(sess.RuntimeID)
			agent.Status = store.AgentRecoverable
			_ = st.UpdateAgent(agent)
			n.notifyAgentState(agentID, "RECOVERABLE")
			if err == nil {
				err = fmt.Errorf("recovered runtime host did not accept attach")
			}
			return nil, fmt.Errorf("recover agent runtime: %w", err)
		}
	}

	gen2 := store.RuntimeGeneration{
		AgentID:         agentID,
		RevisionID:      rev.ID,
		RuntimeID:       sess.RuntimeID,
		Provider:        provider,
		Profile:         profile,
		ProviderSession: sess.ProviderSessionID,
		Continuity:      continuity,
		StartedAt:       time.Now().UTC(),
		State:           "RUNNING",
	}
	if _, err := st.AddGeneration(gen2); err != nil {
		// Launch compensation: stop the orphaned runtime.
		n.stopRuntime(sess.RuntimeID)
		return nil, err
	}

	agent.Status = store.AgentWorking
	agent.CurrentRevisionID = rev.ID
	agent.ContinuityStatus = continuity
	now := time.Now().UTC()
	agent.LastStartedAt = &now
	_ = st.UpdateAgent(agent)

	// Notify terminal broker of recovered runtime (Gate 4).
	n.notifyRuntimeChanged(agentID, gen.RuntimeID, sess.RuntimeID, provider, profile, continuity)
	n.notifyAgentState(agentID, "WORKING")
	n.notifyContinuity(agentID, continuity)

	return sess, nil
}

// DeleteAgent safely removes an agent. If the agent has a live runtime, the
// deletion is refused to prevent orphaned provider processes. Zombie / host-
// unreachable runtimes are stopped first, then deleted.
func (n *Nexus) DeleteAgent(agentID, projectID string) error {
	unlock, err := n.lockAgentLifecycle(context.Background(), agentID)
	if err != nil {
		return err
	}
	defer unlock()

	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	agent, err := st.GetAgent(agentID, projectID)
	if err != nil {
		return err
	}
	// Check for a live runtime generation.
	gen, gerr := st.CurrentGeneration(agentID)
	if gerr == nil && gen.RuntimeID != "" {
		n.syncGenerationProviderSession(st, &gen)
		if n.runtimeAlive(gen.RuntimeID) {
			return fmt.Errorf("cannot delete agent %q: runtime %s is live (stop the agent first)", agent.Name, gen.RuntimeID)
		}
		if _, ok := n.runtimeRegistry().Get(gen.RuntimeID); ok {
			n.stopStaleRuntime(gen.RuntimeID)
		}
	}
	return st.DeleteAgent(agentID, projectID)
}

// ProjectDeleteMode controls how DeleteProjectWithOptions handles agents whose
// runtimes are currently alive inside the project.
type ProjectDeleteMode string

const (
	ProjectDeleteRefuseLive ProjectDeleteMode = ""
	ProjectDeleteDetachOnly ProjectDeleteMode = "detach"
	ProjectDeleteStopAgents ProjectDeleteMode = "stop_agents"
)

// ProjectDeleteOptions parameterizes project deletion behavior.
type ProjectDeleteOptions struct {
	Mode ProjectDeleteMode `json:"mode,omitempty"`
}

// ProjectLiveAgentInfo describes an active agent blocking plain project deletion.
type ProjectLiveAgentInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Provider  string `json:"provider,omitempty"`
	Profile   string `json:"profile,omitempty"`
	RuntimeID string `json:"runtime_id"`
	Status    string `json:"status,omitempty"`
}

// ProjectDeleteBlockedError reports which live agents prevented plain deletion.
type ProjectDeleteBlockedError struct {
	ProjectID  string
	LiveAgents []ProjectLiveAgentInfo
}

func (e *ProjectDeleteBlockedError) Error() string {
	if e == nil || len(e.LiveAgents) == 0 {
		return "cannot delete project: active agents detected"
	}
	first := e.LiveAgents[0]
	return fmt.Sprintf("cannot delete project: agent %q has live runtime %s (stop all agents first)", first.Name, first.RuntimeID)
}

// ProjectDeleteResult reports the exact disposition of project deletion and any
// linked active agents.
type ProjectDeleteResult struct {
	Status         string   `json:"status"`
	ProjectID      string   `json:"project_id"`
	Mode           string   `json:"mode"`
	StoppedAgents  []string `json:"stopped_agents,omitempty"`
	DetachedAgents []string `json:"detached_agents,omitempty"`
}

func projectAgentLabel(info ProjectLiveAgentInfo) string {
	switch {
	case info.Provider != "" && info.Profile != "":
		return fmt.Sprintf("%s (%s:%s)", info.Name, info.Provider, info.Profile)
	case info.Provider != "":
		return fmt.Sprintf("%s (%s)", info.Name, info.Provider)
	default:
		return info.Name
	}
}

// DeleteProject safely removes a project. If any agent in the project has a
// live runtime, the deletion is refused.
func (n *Nexus) DeleteProject(projectID string) error {
	_, err := n.DeleteProjectWithOptions(context.Background(), projectID, ProjectDeleteOptions{
		Mode: ProjectDeleteRefuseLive,
	})
	return err
}

// DeleteProjectWithOptions removes a project and either refuses, detaches, or
// stops any agents with live runtimes according to opts.Mode.
func (n *Nexus) DeleteProjectWithOptions(ctx context.Context, projectID string, opts ProjectDeleteOptions) (ProjectDeleteResult, error) {
	if err := ctx.Err(); err != nil {
		return ProjectDeleteResult{}, err
	}
	st, err := n.OpenProject()
	if err != nil {
		return ProjectDeleteResult{}, err
	}
	agents, err := st.ListAgents(projectID)
	if err != nil {
		return ProjectDeleteResult{}, err
	}
	// Specialists started by the chat are hidden from the agent list, but they
	// can be changing the project's files just the same.
	delegates, err := st.ListAgentsFiltered(projectID, string(runner.ExecutionIdentityEphemeralWorker))
	if err != nil {
		return ProjectDeleteResult{}, err
	}
	agents = append(agents, delegates...)

	var liveAgents []ProjectLiveAgentInfo
	for _, a := range agents {
		gen, gerr := st.CurrentGeneration(a.ID)
		if gerr == nil && gen.RuntimeID != "" && n.runtimeAlive(gen.RuntimeID) {
			liveAgents = append(liveAgents, ProjectLiveAgentInfo{
				ID:        a.ID,
				Name:      a.Name,
				Provider:  gen.Provider,
				Profile:   gen.Profile,
				RuntimeID: gen.RuntimeID,
				Status:    a.Status,
			})
		}
	}

	if len(liveAgents) == 0 {
		if err := st.DeleteProject(projectID); err != nil {
			return ProjectDeleteResult{}, err
		}
		return ProjectDeleteResult{
			Status:    "deleted",
			ProjectID: projectID,
			Mode:      "clean",
		}, nil
	}

	switch opts.Mode {
	case ProjectDeleteRefuseLive:
		return ProjectDeleteResult{}, &ProjectDeleteBlockedError{
			ProjectID:  projectID,
			LiveAgents: liveAgents,
		}
	case ProjectDeleteDetachOnly:
		detached := make([]string, 0, len(liveAgents))
		for _, la := range liveAgents {
			detached = append(detached, projectAgentLabel(la))
		}
		if err := st.DeleteProject(projectID); err != nil {
			return ProjectDeleteResult{}, err
		}
		return ProjectDeleteResult{
			Status:         "deleted",
			ProjectID:      projectID,
			Mode:           string(ProjectDeleteDetachOnly),
			DetachedAgents: detached,
		}, nil
	case ProjectDeleteStopAgents:
		stopped := make([]string, 0, len(liveAgents))
		for _, la := range liveAgents {
			if err := n.StopAgent(ctx, la.ID); err != nil {
				return ProjectDeleteResult{}, fmt.Errorf("stop active agent %q: %w", la.Name, err)
			}
			stopped = append(stopped, projectAgentLabel(la))
		}
		if err := st.DeleteProject(projectID); err != nil {
			return ProjectDeleteResult{}, err
		}
		return ProjectDeleteResult{
			Status:        "deleted",
			ProjectID:     projectID,
			Mode:          string(ProjectDeleteStopAgents),
			StoppedAgents: stopped,
		}, nil
	default:
		return ProjectDeleteResult{}, fmt.Errorf("unsupported project delete mode %q", opts.Mode)
	}
}
