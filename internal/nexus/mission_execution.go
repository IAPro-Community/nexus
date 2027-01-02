package nexus

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/classifier"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/nexus/autonomyguard"
	"github.com/IAPro-Community/nexus/internal/nexus/intelligence"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	profilepkg "github.com/IAPro-Community/nexus/internal/profile"
)

type agentPromptExecution struct {
	RuntimeID string
	Output    string
	Failure   model.Failure
	// Model and DurationMS surface which model answered and how long the
	// provider took — recorded facts from the launch, not estimates.
	Model      string
	DurationMS int64
}

type agentPromptPolicy struct {
	Contract     runner.AutonomyContract
	Review       bool
	MissionRunID string
	PackageID    string
	// ObservationSessionID tags the cost observation with the calling
	// surface's session id (workspace chat, composer) so per-turn cost can be
	// attributed back to the conversation that caused it.
	ObservationSessionID string
	// OnRuntimeLaunched fires as soon as the provider process exists, before
	// any output is captured. Surfaces use it to expose the runtime for
	// streaming/cancellation while the turn is still running.
	OnRuntimeLaunched func(runtimeID string) error
	// VerifyIsolation answers whether the provider has a current verified OS
	// sandbox enforcement record. Nil means "no OS-sandbox promotion".
	VerifyIsolation isolationVerifier
	// AnswerFile, when set, receives only the last message of a CLI that can
	// write it aside, instead of the log of its terminal.
	AnswerFile string
}

// providerDispatchNotAttemptedError marks failures that occurred before the
// launcher boundary. MissionRunner may safely remediate these because no
// provider process was asked to execute the prompt. Errors returned by
// Launcher.Launch itself remain ambiguous and must fail closed.
type providerDispatchNotAttemptedError struct {
	err error
}

func (e *providerDispatchNotAttemptedError) Error() string { return e.err.Error() }
func (e *providerDispatchNotAttemptedError) Unwrap() error { return e.err }

// executeAgentPrompt runs one autonomous, headless provider turn under a real
// persistent Agent identity and real RuntimeGeneration. It deliberately starts
// a fresh provider process; durable continuity for autonomous work is the code
// worktree + immutable prompt/evidence, not a fabricated cross-provider resume.
func (n *Nexus) executeAgentPrompt(ctx context.Context, agentID, workspace, prompt string, policy agentPromptPolicy) (execution *agentPromptExecution, err error) {
	launchAttempted := false
	defer func() {
		if err != nil && !launchAttempted {
			err = &providerDispatchNotAttemptedError{err: err}
		}
	}()

	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("agent prompt is required")
	}
	unlockLifecycle, err := n.lockAgentLifecycle(ctx, agentID)
	if err != nil {
		return nil, err
	}
	lifecycleLocked := true
	defer func() {
		if lifecycleLocked {
			unlockLifecycle()
		}
	}()
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return nil, err
	}

	// Record invocation start for observability.
	startedAt := time.Now().UTC()
	goalID := fmt.Sprintf("goal_%d", startedAt.UnixNano())
	invocation := AgentInvocation{
		GoalID:    goalID,
		AgentID:   agent.ID,
		ProjectID: agent.ProjectID,
		Status:    AgentInvocationRunning,
		StartedAt: startedAt,
	}
	_ = RecordAgentInvocation(st, invocation)

	cfg, err := currentAgentConfig(st, agent)
	if err != nil {
		return nil, err
	}
	policy = applyAgentModeExecutionPolicy(cfg, policy)
	if cfg.Provider == "" || cfg.Profile == "" {
		return nil, fmt.Errorf("agent %s has no persisted provider/profile", agentID)
	}
	if strings.TrimSpace(workspace) == "" {
		project, err := st.GetProject(agent.ProjectID)
		if err != nil {
			return nil, err
		}
		workspace, err = n.resolveExecutionWorkspace(ctx, project, agent, cfg)
		if err != nil {
			return nil, err
		}
	}

	d, err := n.controlDrivers().Get(cfg.Provider)
	if err != nil {
		return nil, err
	}
	profile := model.Profile{Provider: cfg.Provider, Name: cfg.Profile}
	caps := d.EffectiveCaps(ctx, profile)
	if caps.Headless.Status != driver.CapabilitySupported || caps.SubmitPrompt.Status != driver.CapabilitySupported {
		return nil, fmt.Errorf("provider %s:%s cannot execute autonomous prompt: headless=%s submit_prompt=%s", cfg.Provider, cfg.Profile, caps.Headless.Status, caps.SubmitPrompt.Status)
	}
	if cfg.AgentSpec.HasCustomBehavior() {
		compiledContext, compileErr := intelligence.NewNexusEngine(nil).CompileExecutionContext(ctx, intelligence.ExecutionContextRequest{
			Agent:   cfg.AgentSpec,
			Task:    intelligence.WorkPackageContext{Title: "Direct Agent request", Goal: prompt, Role: cfg.AgentSpec.Role},
			Runtime: intelligence.RuntimeConstraints{Provider: cfg.Provider, Model: cfg.Model, Workspace: workspace, Isolation: cfg.Isolation, Capabilities: []string{"headless", "submit_prompt"}},
		})
		if compileErr != nil {
			return nil, fmt.Errorf("compile agent execution context: %w", compileErr)
		}
		prompt = compiledContext.SystemInstructions + "\n\n" + compiledContext.TaskInstructions
	}
	kickoffArgs, err := d.BuildKickoffArgs(ctx, profile, prompt)
	if err != nil {
		return nil, fmt.Errorf("build provider kickoff args: %w", err)
	}
	if policy.VerifyIsolation == nil {
		policy.VerifyIsolation = n.sandboxIsolationVerifier(cfg.Provider, cfg.Profile)
	}
	kickoffArgs, err = missionProviderArgs(cfg.Provider, kickoffArgs, policy)
	if err != nil {
		return nil, err
	}
	kickoffArgs = withAnswerFile(cfg.Provider, kickoffArgs, policy.AnswerFile)

	// OS sandbox: when the provider has no native verified sandbox and the
	// host wrapper is available, wrap the launch so the effective boundary is
	// real (bwrap/sandbox-exec). Review turns get a read-only workspace; write
	// turns get workspace-write; both keep only loopback network. This is the
	// same boundary providerEffectiveIsolation() requires before admission.
	launchOptions := missionBrowserOptions(cfg.Options, policy.Contract.AllowExternalNetwork)
	launchOptions = sandboxLaunchOptions(cfg.Provider, policy.Review, launchOptions)
	if _, sandboxed := launchOptions["sandbox"]; sandboxed && policy.Review {
		// A sandboxed read-only turn selects the provider-enforced read-only
		// agent (OpenCode permissions) inside the OS boundary.
		if agentName, reason := n.providerReadOnlyAgent(ctx, cfg.Provider, cfg.Profile); agentName != "" {
			kickoffArgs = providerReadOnlyAgentArgs(cfg.Provider, agentName, kickoffArgs)
		} else if cfg.Provider == "opencode" && reason != "" {
			return nil, fmt.Errorf("provider %s cannot start a verified read-only agent: %s", cfg.Provider, reason)
		}
	}

	// Do not silently steal an unrelated live terminal session. Mission agents
	// are expected to be dedicated or stopped between headless turns.
	if gen, gerr := st.CurrentGeneration(agent.ID); gerr == nil && gen.RuntimeID != "" && n.runtimeAlive(gen.RuntimeID) {
		return nil, fmt.Errorf("agent %s already has a live runtime %s; take control or stop it before autonomous execution", agent.ID, gen.RuntimeID)
	}

	var guardDir string
	pathPrepend := []string(nil)
	if policy.Contract.DisallowDestructiveGit || !policy.Contract.AllowGitPush || !policy.Contract.AllowDeploy || !policy.Contract.AllowExternalNetwork || !policy.Contract.AllowSecretAccess || !policy.Contract.AllowPaidServices {
		guardDir, err = os.MkdirTemp("", "nexus-autonomy-guards-*")
		if err != nil {
			return nil, fmt.Errorf("create autonomy command guards: %w", err)
		}
		defer os.RemoveAll(guardDir)
		if _, err := autonomyguard.WriteCommandGuards(guardDir, autonomyguard.Policy{
			DisallowDestructiveGit: policy.Contract.DisallowDestructiveGit,
			AllowGitPush:           policy.Contract.AllowGitPush,
			AllowDeploy:            policy.Contract.AllowDeploy,
			AllowExternalNetwork:   policy.Contract.AllowExternalNetwork,
			AllowSecretAccess:      policy.Contract.AllowSecretAccess,
			AllowPaidServices:      policy.Contract.AllowPaidServices,
		}); err != nil {
			return nil, fmt.Errorf("prepare autonomy command guards: %w", err)
		}
		pathPrepend = []string{guardDir}
	}

	launchAttempted = true
	sess, err := n.launcher.Launch(ctx, launcher.LaunchOptions{
		AgentID:     agent.ID,
		ProjectID:   agent.ProjectID,
		ProviderID:  cfg.Provider,
		ProfileID:   cfg.Profile,
		Workspace:   workspace,
		Args:        kickoffArgs,
		Model:       cfg.Model,
		Environment: cfg.Environment,
		Isolation:   cfg.Isolation,
		Options:     launchOptions,
		PathPrepend: pathPrepend,
	})
	if err != nil {
		return nil, fmt.Errorf("launch autonomous agent runtime: %w", err)
	}
	if sess == nil || strings.TrimSpace(sess.RuntimeID) == "" {
		return nil, fmt.Errorf("launcher returned no runtime identity")
	}
	if policy.OnRuntimeLaunched != nil {
		if callbackErr := policy.OnRuntimeLaunched(sess.RuntimeID); callbackErr != nil {
			if stopErr := n.stopRuntime(sess.RuntimeID); stopErr != nil {
				callbackErr = errors.Join(callbackErr, fmt.Errorf("%w: %v", errMissionRuntimeStopFailed, stopErr))
			}
			return &agentPromptExecution{RuntimeID: sess.RuntimeID}, fmt.Errorf("persist launched runtime identity: %w", callbackErr)
		}
	}

	revisionID := agent.CurrentRevisionID
	if revisionID == "" {
		rev, revErr := st.AddRevision(agent.ID, cfg.ConfigJSON())
		if revErr != nil {
			n.stopRuntime(sess.RuntimeID)
			return nil, revErr
		}
		revisionID = rev.ID
	}
	generation, err := st.AddGeneration(store.RuntimeGeneration{
		AgentID:    agent.ID,
		RevisionID: revisionID,
		RuntimeID:  sess.RuntimeID,
		Provider:   cfg.Provider,
		Profile:    cfg.Profile,
		Continuity: "NEW_SESSION",
		StartedAt:  time.Now().UTC(),
		State:      "RUNNING",
	})
	if err != nil {
		n.stopRuntime(sess.RuntimeID)
		return nil, fmt.Errorf("persist autonomous runtime generation: %w", err)
	}

	agent.Status = store.AgentWorking
	agent.ContinuityStatus = "NEW_SESSION"
	now := time.Now().UTC()
	agent.LastStartedAt = &now
	_ = st.UpdateAgent(agent)
	n.notifyRuntimeChanged(agent.ID, "", sess.RuntimeID, cfg.Provider, cfg.Profile, "NEW_SESSION")
	n.notifyContinuity(agent.ID, "NEW_SESSION")
	n.notifyAgentState(agent.ID, store.AgentWorking)
	unlockLifecycle()
	lifecycleLocked = false

	output, runErr := n.captureRuntimeOutput(ctx, sess.RuntimeID)
	stoppedAt := time.Now().UTC()
	_ = st.StopGeneration(generation.ID, stoppedAt)
	agent.Status = store.AgentStopped
	if runErr != nil {
		if stopErr := n.stopRuntime(sess.RuntimeID); stopErr != nil {
			runErr = errors.Join(runErr, fmt.Errorf("%w: %v", errMissionRuntimeStopFailed, stopErr))
		}
		agent.Status = store.AgentFailed
	}
	_ = st.UpdateAgent(agent)
	n.notifyAgentState(agent.ID, agent.Status)

	// Record invocation completion for observability.
	finishedAt := time.Now().UTC()
	invocation.FinishedAt = &finishedAt
	status := "COMPLETED"
	if runErr != nil {
		invocation.Status = AgentInvocationFailed
		invocation.Errors = []string{runErr.Error()}
		status = "FAILED"
	} else {
		invocation.Status = AgentInvocationCompleted
	}
	_ = RecordAgentInvocation(st, invocation)

	// Cost Intelligence is observational: duration and attribution are known
	// here, while token/cost fields remain NULL until a trustworthy provider
	// source reports them. UNKNOWN must never be serialized as zero.
	accountScope := ""
	if info := profilepkg.GetAccountInfo(cfg.Provider, cfg.Profile); info.AccountScope.Verifiable() {
		accountScope = info.AccountScope.Key()
	}
	_, _ = st.RecordCostObservation(store.CostObservation{
		ProjectID:           agent.ProjectID,
		MissionRunID:        policy.MissionRunID,
		PackageID:           policy.PackageID,
		SessionID:           policy.ObservationSessionID,
		InvocationID:        goalID,
		AgentID:             agent.ID,
		RuntimeGenerationID: generation.ID,
		RuntimeID:           sess.RuntimeID,
		Provider:            cfg.Provider,
		Profile:             cfg.Profile,
		Model:               cfg.Model,
		Branch:              executionBranch(ctx, workspace),
		WorkspaceKind:       cfg.Isolation,
		DurationMS:          max(finishedAt.Sub(startedAt).Milliseconds(), 0),
		CostKind:            store.CostKindUnknown,
		Source:              "runtime_observation",
		Status:              status,
		AccountScope:        accountScope,
		ObservedAt:          finishedAt,
	})

	if runErr != nil {
		failure := classifier.Classify(runErr, output)
		return &agentPromptExecution{RuntimeID: sess.RuntimeID, Output: output, Failure: failure, Model: cfg.Model, DurationMS: max(finishedAt.Sub(startedAt).Milliseconds(), 0)},
			fmt.Errorf("autonomous runtime %s failed: %w", sess.RuntimeID, runErr)
	}
	return &agentPromptExecution{RuntimeID: sess.RuntimeID, Output: output, Model: cfg.Model, DurationMS: max(finishedAt.Sub(startedAt).Milliseconds(), 0)}, nil
}

func applyAgentModeExecutionPolicy(cfg AgentConfig, policy agentPromptPolicy) agentPromptPolicy {
	if mode, ok := AgentModeForRole(cfg.AgentSpec.Role); ok && mode.ReadOnlyByDefault {
		policy.Review = true
	}
	return policy
}

func executionBranch(ctx context.Context, workspace string) string {
	if strings.TrimSpace(workspace) == "" {
		return ""
	}
	branchCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := executil.GitCommandContext(branchCtx, "git", "-C", workspace, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return ""
	}
	branch := strings.TrimSpace(string(out))
	if branch == "HEAD" {
		return ""
	}
	return branch
}

func autonomyRequiresVerifiedIsolation(contract runner.AutonomyContract) bool {
	return contract.DisallowDestructiveGit ||
		!contract.AllowGitPush ||
		!contract.AllowDeploy ||
		!contract.AllowExternalNetwork ||
		!contract.AllowSecretAccess ||
		!contract.AllowPaidServices ||
		len(contract.AllowedFilePatterns) > 0
}

// providerSupportsOSSandbox reports whether Nexus may wrap this provider in
// the host OS sandbox (bubblewrap/sandbox-exec) to obtain a verified
// filesystem/network boundary when the provider itself declares none. Only
// local CLI providers without their own verified native sandbox qualify.
func providerSupportsOSSandbox(provider string) bool {
	provider = strings.ToLower(strings.TrimSpace(provider))
	switch provider {
	case "opencode", "claude", "agy", "cursor", "gemini":
		return true
	default:
		return false
	}
}

// nativeProviderIsolation returns the provider's own declared isolation level
// (without the OS-sandbox promotion).
func nativeProviderIsolation(provider string, review bool) (spec.IsolationGuarantee, bool) {
	providerSpec, ok := spec.Get(strings.ToLower(strings.TrimSpace(provider)))
	if !ok {
		return spec.IsolationUnverified, false
	}
	if review {
		level := providerSpec.ReviewIsolationLevel()
		return level, level == spec.IsolationReadOnlyNoNetwork
	}
	level := providerSpec.AutonomousIsolationLevel()
	return level, level == spec.IsolationWorkspaceWriteNoNetwork
}

// providerSandboxCapable reports whether the host can actually wrap this
// provider launch in the OS sandbox (bwrap/sandbox-exec present and usable).
func providerSandboxCapable(provider string) bool {
	// The OS boundary is currently only enforced by the Linux bubblewrap
	// wrapper (the macOS seatbelt profile is not verified yet); other hosts
	// fail closed instead of claiming an unproven boundary.
	if runtime.GOOS != "linux" {
		return false
	}
	if !providerSupportsOSSandbox(provider) {
		return false
	}
	return sandbox.SandboxAvailable(sandbox.SandboxReadOnly) && sandbox.SandboxAvailable(sandbox.SandboxWorkspaceWrite)
}

// sandboxLaunchOptions wraps the launch when Nexus itself supplies the
// filesystem/network boundary for a provider without a native sandbox.
func sandboxLaunchOptions(provider string, review bool, options map[string]any) map[string]any {
	if options == nil {
		options = map[string]any{}
	}
	if _, native := nativeProviderIsolation(provider, review); native {
		return options
	}
	if !providerSandboxCapable(provider) {
		return options
	}
	mode := sandbox.SandboxWorkspaceWrite
	if review {
		mode = sandbox.SandboxReadOnly
	}
	options["sandbox"] = string(mode)
	return options
}

// providerEffectiveIsolation returns the isolation guarantee Nexus can
// enforce for this provider. A provider that declares its own native sandbox
// keeps it; providers without one need BOTH the host wrapper and a verified
// enforcement record (the side-effect-free probe that observed the workspace
// write denied in read-only mode and allowed in workspace-write mode). A
// missing wrapper or a missing probe fails closed (UNVERIFIED).
//
// The verification record is supplied by the caller through effectiveIsolation;
// keeping it explicit keeps this predicate pure.
type isolationVerifier func(provider string) (verified bool, mechanism string)

func providerEffectiveIsolation(provider string, review bool, verify isolationVerifier) (spec.IsolationGuarantee, string) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	providerSpec, ok := spec.Get(provider)
	if !ok {
		return spec.IsolationUnverified, "provider contract is unknown"
	}
	level := providerSpec.AutonomousIsolationLevel()
	if review {
		level = providerSpec.ReviewIsolationLevel()
	}
	if level != spec.IsolationUnverified {
		return level, ""
	}
	if !providerSandboxCapable(provider) {
		return spec.IsolationUnverified, ""
	}
	if verify == nil {
		return spec.IsolationUnverified, ""
	}
	if verified, mechanism := verify(provider); verified {
		if mechanism == "" {
			mechanism = "OS sandbox"
		}
		return spec.IsolationWorkspaceWriteNoNetwork, mechanism
	}
	return spec.IsolationUnverified, ""
}

func providerSatisfiesAutonomyIsolation(provider string, contract runner.AutonomyContract, review bool, verify isolationVerifier) (bool, string) {
	if review {
		guarantee, _, err := reviewIsolationLevel(provider, verify)
		if err != nil {
			return false, err.Error()
		}
		if !reviewIsolationSatisfies[guarantee] {
			return false, "read-only/no-network isolation is not verified for this provider"
		}
		return true, ""
	}
	if !autonomyRequiresVerifiedIsolation(contract) {
		return true, ""
	}
	level, _ := providerEffectiveIsolation(provider, false, verify)
	if level != spec.IsolationWorkspaceWriteNoNetwork {
		return false, "workspace-write/no-network isolation is not verified for this provider"
	}
	return true, ""
}

func filterAccountsByAutonomyIsolation(accounts []ProviderAccount, contract runner.AutonomyContract, review bool) ([]ProviderAccount, []string) {
	return filterAccountsByIsolation(accounts, contract, review, nil)
}

func filterAccountsByIsolation(accounts []ProviderAccount, contract runner.AutonomyContract, review bool, verify isolationVerifier) ([]ProviderAccount, []string) {
	eligible := make([]ProviderAccount, 0, len(accounts))
	rejected := make([]string, 0)
	for _, account := range accounts {
		if ok, reason := providerSatisfiesAutonomyIsolation(account.Provider, contract, review, verify); ok {
			eligible = append(eligible, account)
		} else {
			rejected = append(rejected, fmt.Sprintf("%s:%s (%s)", account.Provider, account.Profile, reason))
		}
	}
	return eligible, rejected
}

// missionIsolationCandidates applies the approved autonomous isolation
// contract to the affinity-selected candidates. When every affinity candidate
// is rejected by the isolation contract and the affinity is not an explicit
// user PIN, the whole registered pool is re-filtered so a verified provider
// can run the step instead of blocking the mission on an unverifiable one.
// A PIN is the maestro's explicit runtime choice and never drifts silently.
func missionIsolationCandidates(accounts, candidates []ProviderAccount, contract runner.AutonomyContract, preferenceMode AffinityMode) ([]ProviderAccount, []string, bool) {
	elig, rej := filterAccountsByAutonomyIsolation(candidates, contract, false)
	if len(elig) > 0 || len(rej) == 0 || preferenceMode == AffinityPin {
		return elig, rej, false
	}
	poolElig, poolRej := filterAccountsByAutonomyIsolation(accounts, contract, false)
	if len(poolElig) == 0 {
		return elig, rej, false
	}
	return poolElig, poolRej, true
}

// withAnswerFile asks codex to also write its last message to a file.
func withAnswerFile(provider string, args []string, file string) []string {
	at := slices.Index(args, "exec")
	if file == "" || !strings.EqualFold(provider, "codex") || at < 0 {
		return args
	}
	return slices.Insert(slices.Clone(args), at+1, "--output-last-message", file)
}

func missionProviderArgs(provider string, args []string, policy agentPromptPolicy) ([]string, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	out := append([]string(nil), args...)
	providerSpec, ok := spec.Get(provider)
	if !ok {
		return nil, fmt.Errorf("provider %s is not approved for autonomous coding", provider)
	}
	if supported, reason := providerSatisfiesAutonomyIsolation(provider, policy.Contract, policy.Review, policy.VerifyIsolation); !supported {
		return nil, fmt.Errorf("provider %s cannot satisfy the Mission isolation contract: %s", provider, reason)
	}
	if policy.Review {
		// Providers with a provider-native read-only mode use it; providers
		// sandboxed by the host OS boundary rely on that enforced boundary
		// instead of a CLI-level read-only flag.
		if len(providerSpec.ReviewMode) == 0 && !providerSandboxCapable(provider) {
			return nil, fmt.Errorf("provider %s has no verified read-only headless review mode", provider)
		}
		if provider == "codex" && len(out) > 1 && out[0] == "exec" {
			return append(append([]string(nil), providerSpec.ReviewMode...), out...), nil
		}
		return append(out, providerSpec.ReviewMode...), nil
	}

	// A coding Mission must not hang waiting for an approval prompt. Auto-approval
	// is an explicit contract decision and is restricted by Nexus to the Agent's
	// isolated workspace plus prompt-level no-push/no-deploy boundaries.
	if !policy.Contract.AllowToolAutoApproval {
		return nil, fmt.Errorf("%s autonomous coding requires allow_tool_auto_approval", provider)
	}
	switch provider {
	case "agy", "claude", "codex":
		// Codex parses exec options before its positional prompt. Appending
		// approval flags after the prompt makes current Codex releases report
		// "unexpected argument" and prevents the autonomous runtime from
		// starting. Keep the prompt last while preserving the public spec.
		if provider == "codex" && len(out) > 1 && out[0] == "exec" {
			return append(append([]string(nil), providerSpec.AutoApproval...), out...), nil
		}
		return append(out, providerSpec.AutoApproval...), nil
	case "opencode":
		if len(out) > 0 && out[0] == "run" {
			out = append(append([]string{"run"}, providerSpec.AutoApproval...), out[1:]...)
		} else {
			out = append(append([]string(nil), providerSpec.AutoApproval...), out...)
		}
		return out, nil
	case "cursor":
		return append(out, providerSpec.AutoApproval...), nil
	default:
		return nil, fmt.Errorf("provider %s is not approved for autonomous coding", provider)
	}
}

func (n *Nexus) captureRuntimeOutput(ctx context.Context, runtimeID string) (string, error) {
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		return "", fmt.Errorf("attach to runtime output: %w", err)
	}
	defer client.Close()

	resp, err := client.Send(protocol.CmdAttach, nil)
	if err != nil {
		return "", fmt.Errorf("attach runtime stream: %w", err)
	}
	var history string
	_ = json.Unmarshal(resp.Data, &history)
	_ = client.ClearDeadline()

	type readResult struct {
		data []byte
		err  error
	}
	ch := make(chan readResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Bounded read: an agent command that streams unbounded output (a
		// runaway test loop, a verbose build) must not grow server memory
		// without limit and then deposit a giant blob into SQLite. Past the
		// cap the reader keeps draining (so the provider process still
		// terminates normally) but the excess is discarded and the result is
		// marked truncated honestly. The cap mirrors the SDK's own 8 MiB git
		// output bound.
		const maxRuntimeOutput = 8 << 20
		data, readErr := io.ReadAll(io.LimitReader(client.Reader(), maxRuntimeOutput))
		if readErr == nil {
			// Drain the remainder so the attach connection reaches EOF.
			_, _ = io.Copy(io.Discard, client.Reader())
		}
		ch <- readResult{data: data, err: readErr}
	}()

	select {
	case <-ctx.Done():
		_ = client.Close()
		// Wait for the reader goroutine to finish after connection close.
		wg.Wait()
		return history, ctx.Err()
	case rr := <-ch:
		output := history + string(rr.data)
		if rr.err != nil && !strings.Contains(strings.ToLower(rr.err.Error()), "closed") {
			return output, rr.err
		}
		// The host closes attached clients after process termination. Registry is
		// persisted cross-process, so reload and reject provider process failures.
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if sess, ok := n.runtimeRegistry().Get(runtimeID); ok {
				switch sess.State {
				case registry.StateFailed:
					return output, fmt.Errorf("provider process exited with failure")
				case registry.StateStopped:
					return output, nil
				}
			}
			time.Sleep(25 * time.Millisecond)
		}
		// The stream ended but the provider did not: this is lost contact, not
		// an answer. The error makes the caller stop the process.
		if sess, ok := n.runtimeRegistry().Get(runtimeID); ok && sess.ProviderLive() {
			return output, fmt.Errorf("lost contact with the agent while it was still working")
		}
		return output, nil
	}
}

// workspaceFingerprint is used to prove an independent reviewer did not alter
// the implementation workspace. It hashes tracked diffs and untracked file
// contents, not merely filenames.
func workspaceFingerprint(ctx context.Context, workspace string) (string, error) {
	if strings.TrimSpace(workspace) == "" {
		return "", fmt.Errorf("workspace is required")
	}
	if _, err := exec.LookPath("git"); err != nil {
		return "", err
	}
	rootOut, err := executil.GitCommandContext(ctx, "git", "-C", workspace, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(string(rootOut))
	h := sha256.New()

	// Include the Git object identity, not only worktree/index deltas. A local
	// commit can leave status/diff clean while still crossing a replay boundary.
	headOut, err := executil.GitCommandContext(ctx, "git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", err
	}
	_, _ = h.Write([]byte("HEAD\x00"))
	_, _ = h.Write(bytes.TrimSpace(headOut))
	_, _ = h.Write([]byte("\x00"))

	for _, args := range [][]string{
		{"-C", root, "status", "--porcelain=v2", "-z"},
		{"-C", root, "diff", "--binary", "--no-ext-diff"},
		{"-C", root, "diff", "--binary", "--cached", "--no-ext-diff"},
	} {
		out, cmdErr := executil.GitCommandContext(ctx, "git", args...).Output()
		if cmdErr != nil {
			return "", cmdErr
		}
		_, _ = h.Write(out)
	}

	untrackedOut, err := executil.GitCommandContext(ctx, "git", "-C", root, "ls-files", "--others", "--exclude-standard", "-z").Output()
	if err != nil {
		return "", err
	}
	paths := strings.Split(string(untrackedOut), "\x00")
	sort.Strings(paths)
	for _, rel := range paths {
		if rel == "" {
			continue
		}
		clean := filepath.Clean(rel)
		if strings.HasPrefix(clean, ".."+string(os.PathSeparator)) || filepath.IsAbs(clean) {
			continue
		}
		_, _ = h.Write([]byte(clean))
		data, readErr := os.ReadFile(filepath.Join(root, clean))
		if readErr == nil {
			_, _ = h.Write(data)
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// A browser can reach destinations that provider CLI network guards cannot
// intercept. Autonomous Missions may only receive the Browser if the Mission
// contract explicitly permits external network access.
func missionBrowserOptions(existing map[string]any, allowNetwork bool) map[string]any {
	out := make(map[string]any, len(existing)+1)
	for key, value := range existing {
		out[key] = value
	}
	if !allowNetwork {
		out["nexus_browser_enabled"] = false
	}
	return out
}
