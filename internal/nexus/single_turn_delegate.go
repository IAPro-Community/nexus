package nexus

import (
	"context"
	"fmt"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// SingleTurnDelegateRequest is a bounded provider/specialist handoff that does
// not create a WorkPlan or MissionRun. It is intended for one synchronous turn
// whose result is returned to the interactive Lead.
type SingleTurnDelegateRequest struct {
	ProjectID      string
	Prompt         string
	PreferProvider string
	// ExplicitSelection: true when the provider came from a user-facing
	// selector (not a soft hint). Relaxes only quota evidence (UNKNOWN/
	// UNSUPPORTED); auth, health, capabilities and rate limits stay hard gates.
	ExplicitSelection bool
	CurrentProvider   string
	SkillIDs          []string
	ExecutionMode     string
	// Consult: true when the turn is a question/message rather than an
	// implementation order. A consult never modifies the project: it runs as
	// a read-only turn (native read-only agent when the provider enforces it,
	// OS read-only sandbox otherwise) and requires no write consent.
	Consult bool
	// History carries the prior conversation of a multi-turn surface (oldest
	// first). It is prepended to the compiled prompt inside bounded fences so
	// a follow-up turn ("e o build depois disso?") has the real context
	// instead of amnesia. Providers with durable sessions still get fresh
	// sessions per turn; history is the only durable continuity.
	History []SingleTurnHistoryEntry
	// ObservationSessionID links the cost observation of this turn to the
	// calling surface's session (workspace chat session id, composer session
	// id). It is metadata only — never forwarded to the provider.
	ObservationSessionID string
	// OnResourceSelected, when set, fires as soon as the scheduler picks the
	// provider/profile for this turn — before the CLI launches. Surfaces use
	// it to show honest attribution ("running via codex") during the turn
	// instead of "provider not chosen yet" for up to 10 minutes.
	OnResourceSelected func(provider, profile string)
	// OnAgentReady fires before the provider process is launched. It gives the
	// caller an identity to stop even if the turn is lost during the launch.
	// A consultation has no Agent and never calls it.
	OnAgentReady func(agentID string)
	// OnRuntimeLaunched fires when the provider process exists, before any
	// output is captured. Surfaces use it to expose the runtime id for
	// streaming and cancellation while the turn is still running.
	OnRuntimeLaunched func(runtimeID string)
}

// SingleTurnHistoryEntry is one prior exchange of a multi-turn conversation.
type SingleTurnHistoryEntry struct {
	Role string // "user" or "assistant" (system notes are skipped by callers)
	Text string
}

// SingleTurnDelegateResult records the actual resource used and the bounded
// output returned by the delegated turn.
type SingleTurnDelegateResult struct {
	AgentID  string   `json:"agent_id"`
	Provider string   `json:"provider"`
	Profile  string   `json:"profile"`
	SkillIDs []string `json:"skill_ids,omitempty"`
	Output   string   `json:"output"`
	// Model and DurationMS give surfaces honest per-turn visibility: which
	// model actually answered and how long the provider took. Both are
	// recorded facts from the launch, never estimates.
	Model      string `json:"model,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	// RuntimeID exposes the delegated runtime so callers can cancel it; it is
	// empty once the headless turn already finished.
	RuntimeID string `json:"runtime_id,omitempty"`
}

// DelegateSingleTurn selects a registered resource through the canonical
// scheduler, creates/reuses a dedicated specialist Agent, executes exactly one
// headless turn, and returns its output. It never creates a Mission.
func (n *Nexus) DelegateSingleTurn(ctx context.Context, req SingleTurnDelegateRequest) (*SingleTurnDelegateResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	req.ProjectID = strings.TrimSpace(req.ProjectID)
	req.Prompt = strings.TrimSpace(req.Prompt)
	if req.ProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	project, err := st.GetProject(req.ProjectID)
	if err != nil {
		return nil, err
	}

	preferProvider := strings.ToLower(strings.TrimSpace(req.PreferProvider))
	explicitProvider := ""
	// A provider chosen in the surface selector is an explicit user choice too
	// (chat selectbox, workspace binding). It is honored as a provider
	// preference and may relax only the quota-evidence gate, never auth/health.
	selectorExplicit := req.ExplicitSelection && preferProvider != ""
	if provider, ok, resolveErr := n.ResolveRegisteredProviderPreference(req.Prompt, req.CurrentProvider); resolveErr != nil {
		return nil, resolveErr
	} else if ok {
		explicitProvider = strings.ToLower(strings.TrimSpace(provider))
		// The explicit user request is authoritative over any softer caller hint.
		preferProvider = explicitProvider
		selectorExplicit = false
	}

	skills := append([]string(nil), req.SkillIDs...)
	if len(skills) == 0 {
		skills, err = n.ResolveAutomaticSkillIDs(ctx, req.ProjectID, req.Prompt)
		if err != nil {
			return nil, fmt.Errorf("resolve automatic skills: %w", err)
		}
	}
	compiled, err := n.CompileAgentPromptForProject(req.ProjectID, req.Prompt, skills)
	if err != nil {
		return nil, fmt.Errorf("compile delegated prompt: %w", err)
	}

	taskReq := ClassifyTaskRequirements(req.Prompt)
	taskReq.PreferProvider = preferProvider
	taskReq.ExplicitSelection = selectorExplicit
	if req.Consult {
		// A question is not an implementation assignment: it uses the
		// read-only review role so the turn can never modify the project.
		taskReq.TaskKind = "consultation"
		taskReq.Role = "reviewer"
		taskReq.AcceptableRoles = []string{"reviewer", "investigator"}
		taskReq.Confidence = "HIGH"
	}
	modeDef, ok := AgentModeForRole(taskReq.Role)
	if !ok {
		return nil, fmt.Errorf("delegated specialist role %q is not registered", taskReq.Role)
	}
	// Use the canonical taxonomy role everywhere below: the classifier's raw
	// role (e.g. "implementer") is an alias, not a registered mode.
	taskReq.Role = modeDef.Role
	readOnly := modeDef.ReadOnlyByDefault || req.Consult
	if _, err := validateSingleTurnExecutionMode(readOnly, req.ExecutionMode); err != nil {
		return nil, err
	}
	// Agent specialization owns semantic capabilities. Provider allocation only
	// hard-gates the transport/runtime capabilities needed for one headless turn.
	resourceReq := taskReq
	resourceReq.RequiredCapabilities = []string{"headless", "submit_prompt"}
	if readOnly {
		resourceReq.RequiredCapabilities = append(resourceReq.RequiredCapabilities, "read_only_review")
	}

	accounts, err := n.ListResourcesContext(ctx)
	if err != nil {
		return nil, err
	}
	policy := PolicyBalanced
	candidateAccounts := accounts
	if preferProvider != "" {
		policy = PolicyPreferProvider
		preferred := make([]ProviderAccount, 0, len(accounts))
		for _, account := range accounts {
			if strings.EqualFold(account.Provider, preferProvider) {
				preferred = append(preferred, account)
			}
		}
		preferredRecommendation := RecommendResources(preferred, resourceReq, policy)
		if preferredRecommendation.Recommended != nil {
			candidateAccounts = preferred
		} else if explicitProvider != "" {
			capability := "write-capable"
			if readOnly {
				capability = "read-only"
			}
			return nil, fmt.Errorf("explicitly requested provider %s has no eligible registered %s resource: %s", explicitProvider, capability, preferredRecommendation.Explanation)
		}
	}
	recommendation := RecommendResources(candidateAccounts, resourceReq, policy)
	if recommendation.Recommended == nil && explicitProvider == "" && preferProvider != "" && len(candidateAccounts) != len(accounts) {
		// A soft preference may reopen the registered pool. An explicit provider
		// request never does: it fails closed rather than pretending another
		// provider satisfied the user's instruction.
		recommendation = RecommendResources(accounts, resourceReq, policy)
	}
	if recommendation.Recommended == nil {
		return nil, fmt.Errorf("no eligible registered resource for delegated turn: %s", recommendation.Explanation)
	}
	selected := recommendation.Recommended.Account
	if req.OnResourceSelected != nil {
		req.OnResourceSelected(selected.Provider, selected.Profile)
	}

	contract := runner.DefaultAutonomyContract()
	verifyIsolation := n.sandboxIsolationVerifier(selected.Provider, selected.Profile)
	if readOnly && providerSandboxCapable(selected.Provider) {
		// The admission record is the side-effect-free enforcement probe; a
		// cached verdict from an earlier turn is reused.
		if !n.sandboxEnforcementVerified(selected.Provider, selected.Profile) {
			if _, probeErr := n.ProbeSandboxEnforcement(ctx, selected.Provider, selected.Profile); probeErr != nil && !req.Consult {
				return nil, fmt.Errorf("provider %s cannot start a verified read-only turn: %w", selected.Provider, probeErr)
			}
		}
	}
	if !readOnly {
		providerSpec, ok := spec.Get(selected.Provider)
		if !ok || len(providerSpec.AutoApproval) == 0 {
			return nil, fmt.Errorf("provider %s has no verified YOLO contract for in-session delegated writes", selected.Provider)
		}
		if _, err := missionProviderArgs(selected.Provider, providerSpec.Kickoff("delegated write preflight"), agentPromptPolicy{Contract: contract, VerifyIsolation: verifyIsolation}); err != nil {
			return nil, fmt.Errorf("provider %s cannot satisfy the delegated write contract: %w", selected.Provider, err)
		}
	}

	if req.Consult {
		// A question never becomes an Agent/Generation: the read-only turn runs
		// in the sandbox and its answer returns to the Lead.
		output, consultErr := n.runSandboxedConsult(ctx, req, selected.Provider, selected.Profile)
		if consultErr != nil {
			return nil, fmt.Errorf("execute consultation with %s:%s: %w", selected.Provider, selected.Profile, consultErr)
		}
		return &SingleTurnDelegateResult{
			Provider: selected.Provider, Profile: selected.Profile,
			SkillIDs: append([]string(nil), skills...), Output: output,
		}, nil
	}

	agent, err := n.ensureSingleTurnDelegateAgent(st, project, taskReq)
	if err != nil {
		return nil, err
	}
	cfg, _ := currentAgentConfig(st, agent)
	cfg.Provider = selected.Provider
	cfg.Profile = selected.Profile
	cfg.Isolation = "project"
	cfg.AgentSpec = missionAgentSpec(modeDef.Role, taskReq)
	if _, err := n.SafeApply(ctx, agent.ID, cfg); err != nil {
		return nil, fmt.Errorf("configure delegated specialist: %w", err)
	}

	prompt := compiled.CompiledPrompt
	if history := renderSingleTurnHistory(req.History); history != "" {
		// Bounded transcript fence: the current ask stays last and unambiguous.
		prompt = history + "\n\n---\n\n" + prompt
	}
	promptPolicy := agentPromptPolicy{
		Contract:             contract,
		Review:               readOnly,
		ObservationSessionID: req.ObservationSessionID,
		OnRuntimeLaunched: func(runtimeID string) error {
			if req.OnRuntimeLaunched != nil {
				req.OnRuntimeLaunched(runtimeID)
			}
			return nil
		},
		VerifyIsolation: verifyIsolation,
	}
	if readOnly {
		// Read-only turns need a verified boundary: the provider's native
		// read-only mode or the host OS sandbox. Without either the turn
		// fails closed instead of running write-capable.
		if _, native := nativeProviderIsolation(selected.Provider, true); !native && !providerSandboxCapable(selected.Provider) {
			return nil, fmt.Errorf("%s", readOnlySessionMessage(selected.Provider))
		}
	}
	if req.OnAgentReady != nil {
		req.OnAgentReady(agent.ID)
	}
	execution, err := n.executeAgentPrompt(ctx, agent.ID, project.CanonicalPath, prompt, promptPolicy)
	if err != nil {
		return nil, fmt.Errorf("execute delegated turn with %s:%s: %w", selected.Provider, selected.Profile, err)
	}
	if execution.Failure.Kind != "" {
		return nil, fmt.Errorf("delegated provider failure (%s): %s", execution.Failure.Kind, execution.Failure.Message)
	}
	return &SingleTurnDelegateResult{
		AgentID: agent.ID, Provider: selected.Provider, Profile: selected.Profile,
		SkillIDs: append([]string(nil), skills...), Output: strings.TrimSpace(execution.Output),
		Model:      execution.Model,
		DurationMS: execution.DurationMS,
		RuntimeID:  execution.RuntimeID,
	}, nil
}

func validateSingleTurnExecutionMode(readOnly bool, value string) (string, error) {
	mode := strings.ToUpper(strings.TrimSpace(value))
	if mode == "" {
		mode = "SAFE"
	}
	if !readOnly && mode != "YOLO" {
		return mode, fmt.Errorf("delegated task may modify files, but the source session is %s and cannot forward interactive approvals; the turn stayed with the Lead", mode)
	}
	return mode, nil
}

func (n *Nexus) ensureSingleTurnDelegateAgent(st *store.Store, project store.Project, req TaskRequirements) (store.Agent, error) {
	role := req.Role
	name := "Delegate · " + role
	// ListAgents excludes EPHEMERAL_WORKER agents; the delegate agent IS
	// ephemeral, so reuse requires the filtered lookup or every turn would
	// create a new specialist instead of reusing the stopped one.
	agents, err := st.ListAgentsFiltered(project.ID, string(runner.ExecutionIdentityEphemeralWorker))
	if err != nil {
		return store.Agent{}, err
	}
	for _, agent := range agents {
		if agent.Name != name || (agent.Status != store.AgentStopped && agent.Status != "") {
			continue
		}
		if gen, genErr := st.CurrentGeneration(agent.ID); genErr == nil && gen.RuntimeID != "" && n.runtimeAlive(gen.RuntimeID) {
			continue
		}
		return agent, nil
	}
	agent, err := st.CreateAgent(store.Agent{
		ProjectID: project.ID,
		Name:      name,
		Role:      role,
		// A delegated chat turn is an ephemeral specialist, not a
		// user-created agent: EPHEMERAL_WORKER keeps Agents/Sessions surfaces
		// clean (the store already excludes this identity by default) while
		// the delegate agent stays reusable across turns.
		IdentityKind: string(runner.ExecutionIdentityEphemeralWorker),
	})
	if err != nil {
		return store.Agent{}, err
	}
	cfg := AgentConfig{
		Isolation:        "project",
		AgentSpec:        missionAgentSpec(role, req),
		ContinuityPolicy: "new_session",
	}
	rev, err := st.AddRevision(agent.ID, cfg.ConfigJSON())
	if err != nil {
		_ = st.DeleteAgent(agent.ID, project.ID)
		return store.Agent{}, err
	}
	agent.CurrentRevisionID = rev.ID
	if err := st.UpdateAgent(agent); err != nil {
		_ = st.DeleteAgent(agent.ID, project.ID)
		return store.Agent{}, err
	}
	return agent, nil
}

// renderSingleTurnHistory renders the prior conversation as a bounded
// transcript. Each entry is truncated to keep the fence from swallowing the
// compiled prompt budget; system notes are skipped.
func renderSingleTurnHistory(history []SingleTurnHistoryEntry) string {
	const (
		maxEntries  = 12
		maxEntryRun = 4000
	)
	entries := make([]string, 0, len(history))
	for _, e := range history {
		role := strings.ToLower(strings.TrimSpace(e.Role))
		if role != "user" && role != "assistant" {
			continue
		}
		text := strings.TrimSpace(e.Text)
		if text == "" {
			continue
		}
		if runes := len([]rune(text)); runes > maxEntryRun {
			text = string([]rune(text)[:maxEntryRun]) + "…"
		}
		entries = append(entries, role+": "+text)
	}
	if len(entries) == 0 {
		return ""
	}
	if len(entries) > maxEntries {
		entries = entries[len(entries)-maxEntries:]
	}
	return "Transcrição da conversa até agora (contexto; a mensagem atual vem depois):\n\n" +
		strings.Join(entries, "\n\n")
}
