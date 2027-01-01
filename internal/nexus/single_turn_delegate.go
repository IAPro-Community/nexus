package nexus

import (
	"context"
	"fmt"
	"github.com/IAPro-Community/nexus/internal/control/driver"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/sandbox"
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
	// PreferProfile pins an exact account profile (paired with PreferProvider
	// or uniquely matched across registered accounts). An explicit profile
	// fails closed if ineligible instead of silently switching accounts.
	PreferProfile string
	// PreferModel overrides the provider model when the CLI declares support.
	PreferModel string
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
	// Workspace is the folder a read-only turn reads, already checked to belong
	// to the project. Empty means the project folder.
	Workspace string
	// History carries the prior conversation of a multi-turn surface (oldest
	// first). It is prepended to the compiled prompt inside bounded fences so
	// a follow-up turn ("e o build depois disso?") has the real context
	// instead of amnesia. Providers with durable sessions still get fresh
	// sessions per turn; history is the only durable continuity.
	History []SingleTurnHistoryEntry
	// Guidance is advice for the agent about this turn, such as the route of
	// the external Maestro. It is not part of what the person wrote and never
	// takes part in choosing the account, the role or the permissions.
	Guidance string
	// Attachments came with this message. AttachmentDir holds every file of
	// the conversation, so a follow-up can still open an earlier one.
	Attachments   []SingleTurnAttachment
	AttachmentDir string
	// ObservationSessionID links the cost observation of this turn to the
	// calling surface's session (workspace chat session id, composer session
	// id). It is metadata only — never forwarded to the provider.
	ObservationSessionID string
	// OnResourceSelected, when set, fires as soon as the scheduler picks the
	// provider/profile for this turn — before the CLI launches. Surfaces use
	// it to show honest attribution ("running via codex") during the turn
	// instead of "provider not chosen yet" for up to 10 minutes.
	// OnOutput receives what a read-only question has printed so far.
	OnOutput           func(progress string)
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

// SingleTurnResolvedResource is the canonical pre-turn resource resolution
// shared by the chat preview endpoint and DelegateSingleTurn so the account
// displayed before a turn never differs from the account actually executed.
type SingleTurnResolvedResource struct {
	Provider      string `json:"provider"`
	Profile       string `json:"profile"`
	Model         string `json:"model,omitempty"`
	DisplayName   string `json:"display_name,omitempty"`
	Source        string `json:"source"` // "explicit_profile" | "explicit_provider" | "scheduler" | "none"
	Eligible      bool   `json:"eligible"`
	ExecutionMode string `json:"execution_mode"`
	Reason        string `json:"reason,omitempty"`
	// Alternatives are accounts that could run this turn when chosen by hand.
	// Only present when the current choice cannot.
	Alternatives []SingleTurnAlternative `json:"alternatives,omitempty"`
}

// SingleTurnAlternative is one account the person may pick instead.
type SingleTurnAlternative struct {
	Provider string `json:"provider"`
	Profile  string `json:"profile"`
}

const singleTurnMaxAlternatives = 3

// singleTurnAlternatives applies the same rule as an explicit choice to every
// registered account. Different providers come first: when one is refused, its
// other accounts usually are too.
func (n *Nexus) singleTurnAlternatives(ctx context.Context, req SingleTurnDelegateRequest, readOnly bool) []SingleTurnAlternative {
	accounts, err := n.ListResourcesContext(ctx)
	if err != nil {
		return nil
	}
	if req.Consult {
		accounts = accountsThatAnswerQuestions(accounts)
	}
	if !readOnly {
		accounts = accountsThatChangeFiles(accounts)
	}
	req.ExplicitSelection = true
	var first, others []SingleTurnAlternative
	seen := map[string]bool{}
	for _, account := range accounts {
		if account.Profile == "" {
			continue
		}
		req.PreferProvider = account.Provider
		need, err := singleTurnRequirements(req, account.Provider, true, readOnly)
		if err != nil {
			return nil
		}
		if RecommendResources([]ProviderAccount{account}, need, PolicyPreferProvider).Recommended == nil {
			continue
		}
		option := SingleTurnAlternative{Provider: account.Provider, Profile: account.Profile}
		if seen[strings.ToLower(account.Provider)] {
			others = append(others, option)
			continue
		}
		seen[strings.ToLower(account.Provider)] = true
		first = append(first, option)
	}
	all := append(first, others...)
	if len(all) > singleTurnMaxAlternatives {
		all = all[:singleTurnMaxAlternatives]
	}
	return all
}

func singleTurnRequirements(req SingleTurnDelegateRequest, preferProvider string, explicit, readOnly bool) (TaskRequirements, error) {
	need := ClassifyTaskRequirements(req.Prompt)
	need.PreferProvider = preferProvider
	need.ExplicitSelection = explicit
	if req.Consult {
		need.TaskKind = "consultation"
		need.Role = "reviewer"
		need.AcceptableRoles = []string{"reviewer", "investigator"}
		need.Confidence = "HIGH"
	}
	modeDef, ok := AgentModeForRole(need.Role)
	if !ok {
		return need, fmt.Errorf("delegated specialist role %q is not registered", need.Role)
	}
	need.Role = modeDef.Role
	need.RequiredCapabilities = []string{"headless", "submit_prompt"}
	if readOnly {
		need.RequiredCapabilities = append(need.RequiredCapabilities, "read_only_review")
	}
	return need, nil
}

// accountsThatAnswerQuestions keeps those whose protected, read-only run can
// reach a model. A box without network reaches only a model server on this
// computer that the CLI is pointed at.
func accountsThatAnswerQuestions(accounts []ProviderAccount) []ProviderAccount {
	out := make([]ProviderAccount, 0, len(accounts))
	for _, account := range accounts {
		provider := strings.ToLower(account.Provider)
		home, _ := launcher.ProviderProfileHome(provider, account.Profile)
		mode := consultSandboxMode(provider)
		if mode == sandbox.SandboxReadOnlyOnline {
			// Only for this question: the listed account is left as it is.
			account.Capabilities = maps.Clone(account.Capabilities)
			if account.Capabilities == nil {
				account.Capabilities = map[string]string{}
			}
			account.Capabilities["read_only_review"] = string(driver.CapabilitySupported)
		}
		if mode != sandbox.SandboxReadOnly || reachesLocalModel(home) {
			out = append(out, account)
		}
	}
	return out
}

func reachesLocalModel(profileHome string) bool {
	fromProfile, _ := readProfileGatewayBaseURL(profileHome)
	forwarded := gatewayForwardPorts(profileHome)
	for _, raw := range []string{os.Getenv("OPENAI_BASE_URL"), os.Getenv("OPENCODE_BASE_URL"), fromProfile} {
		address, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || !slices.Contains([]string{"127.0.0.1", "localhost", "::1"}, address.Hostname()) {
			continue
		}
		for _, port := range launcher.GatewayLoopbackPortsFromEnv(raw) {
			if slices.Contains(forwarded, port) {
				return true
			}
		}
	}
	return false
}

func errNoAnswerInSafeMode(provider string) error {
	return fmt.Errorf("%s does not answer in safe mode yet: its protected run has no network. Choose another account, or use it in a terminal", provider)
}

// accountsThatChangeFiles keeps those whose delegated write can be confined and
// still reach a model: a CLI with a sandbox of its own, or one whose box without
// network reaches a model server on this computer.
func accountsThatChangeFiles(accounts []ProviderAccount) []ProviderAccount {
	out := make([]ProviderAccount, 0, len(accounts))
	for _, account := range accounts {
		provider := strings.ToLower(account.Provider)
		providerSpec, ok := spec.Get(provider)
		if !ok || len(providerSpec.AutoApproval) == 0 {
			continue
		}
		home, _ := launcher.ProviderProfileHome(provider, account.Profile)
		if providerSpec.AutonomousIsolationLevel() == spec.IsolationWorkspaceWriteNoNetwork ||
			(providerSandboxCapable(provider) && reachesLocalModel(home)) {
			out = append(out, account)
		}
	}
	return out
}

func errNoWriteFromChat(provider string) error {
	return fmt.Errorf("%s cannot change files from the chat yet: Nexus cannot confine its writes without cutting its network. Choose another account, or use it in a terminal", provider)
}

func accountsNamed(accounts []ProviderAccount, provider, profile string) []ProviderAccount {
	out := make([]ProviderAccount, 0, len(accounts))
	for _, account := range accounts {
		if (provider == "" || strings.EqualFold(account.Provider, provider)) &&
			(profile == "" || strings.EqualFold(account.Profile, profile)) {
			out = append(out, account)
		}
	}
	return out
}

func (n *Nexus) selectSingleTurnAccount(ctx context.Context, req SingleTurnDelegateRequest, readOnly bool) (ProviderAccount, string, string, error) {
	preferProvider := strings.ToLower(strings.TrimSpace(req.PreferProvider))
	preferProfile := strings.TrimSpace(req.PreferProfile)
	explicitProvider := ""
	selectorExplicit := req.ExplicitSelection && (preferProvider != "" || preferProfile != "")
	if req.Prompt != "" {
		if provider, ok, resolveErr := n.ResolveRegisteredProviderPreference(req.Prompt, req.CurrentProvider); resolveErr != nil {
			return ProviderAccount{}, "", "", resolveErr
		} else if ok {
			explicitProvider = strings.ToLower(strings.TrimSpace(provider))
			if preferProvider != "" && !strings.EqualFold(preferProvider, explicitProvider) {
				preferProfile = ""
			}
			preferProvider = explicitProvider
			selectorExplicit = false
		}
	}

	resourceReq, err := singleTurnRequirements(req, preferProvider, selectorExplicit, readOnly)
	if err != nil {
		return ProviderAccount{}, "", "", err
	}

	accounts, err := n.ListResourcesContext(ctx)
	if err != nil {
		return ProviderAccount{}, "", "", err
	}
	// Both kinds of turn run in a box: refuse before sending whoever cannot
	// work inside it.
	keep, refusal := accountsThatAnswerQuestions, errNoAnswerInSafeMode
	if !readOnly {
		keep, refusal = accountsThatChangeFiles, errNoWriteFromChat
	}
	if req.Consult || !readOnly {
		wanted := accounts
		accounts = keep(accounts)
		if selectorExplicit || explicitProvider != "" {
			if named := accountsNamed(wanted, preferProvider, preferProfile); len(named) > 0 && len(keep(named)) == 0 {
				return ProviderAccount{}, "explicit_profile", "", refusal(named[0].Provider)
			}
		}
		if len(accounts) == 0 && len(wanted) > 0 {
			return ProviderAccount{}, "none", "", refusal(wanted[0].Provider)
		}
	}
	policy := PolicyBalanced
	if preferProfile != "" {
		matched := make([]ProviderAccount, 0, len(accounts))
		for _, account := range accounts {
			if !strings.EqualFold(account.Profile, preferProfile) {
				continue
			}
			if preferProvider != "" && !strings.EqualFold(account.Provider, preferProvider) {
				continue
			}
			matched = append(matched, account)
		}
		if len(matched) == 0 {
			return ProviderAccount{}, "explicit_profile", "", fmt.Errorf("explicitly requested account %s is not registered for this provider", preferProfile)
		}
		rec := RecommendResources(matched, resourceReq, PolicyPreferProvider)
		if rec.Recommended == nil {
			return ProviderAccount{}, "explicit_profile", "", fmt.Errorf("explicitly requested account %s is not eligible: %s", preferProfile, rec.Explanation)
		}
		return rec.Recommended.Account, "explicit_profile", rec.Explanation, nil
	}

	candidateAccounts := accounts
	source := "scheduler"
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
			source = "explicit_provider"
		} else if explicitProvider != "" {
			capability := "write-capable"
			if readOnly {
				capability = "read-only"
			}
			return ProviderAccount{}, "explicit_provider", "", fmt.Errorf("explicitly requested provider %s has no eligible registered %s resource: %s", explicitProvider, capability, preferredRecommendation.Explanation)
		} else if selectorExplicit {
			return ProviderAccount{}, "explicit_provider", "", fmt.Errorf("explicitly requested provider %s has no eligible resource: %s", preferProvider, preferredRecommendation.Explanation)
		}
	}
	recommendation := RecommendResources(candidateAccounts, resourceReq, policy)
	if recommendation.Recommended == nil && explicitProvider == "" && !selectorExplicit && preferProvider != "" && len(candidateAccounts) != len(accounts) {
		recommendation = RecommendResources(accounts, resourceReq, policy)
		source = "scheduler"
	}
	if recommendation.Recommended == nil {
		return ProviderAccount{}, "none", "", fmt.Errorf("no eligible registered resource for delegated turn: %s", recommendation.Explanation)
	}
	return recommendation.Recommended.Account, source, recommendation.Explanation, nil
}

// ResolveSingleTurnResource computes the exact account that would run a turn
// without launching a CLI, calling an LLM, or spending quota.
func (n *Nexus) ResolveSingleTurnResource(ctx context.Context, req SingleTurnDelegateRequest) (*SingleTurnResolvedResource, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	mode := strings.ToUpper(strings.TrimSpace(req.ExecutionMode))
	if mode != "YOLO" {
		mode = "SAFE"
	}
	readOnly := mode != "YOLO" || req.Consult
	account, source, explanation, err := n.selectSingleTurnAccount(ctx, req, readOnly)
	if err != nil {
		return &SingleTurnResolvedResource{
			Provider:      strings.ToLower(strings.TrimSpace(req.PreferProvider)),
			Profile:       strings.TrimSpace(req.PreferProfile),
			Model:         strings.TrimSpace(req.PreferModel),
			Source:        source,
			Eligible:      false,
			ExecutionMode: mode,
			Reason:        err.Error(),
			Alternatives:  n.singleTurnAlternatives(ctx, req, readOnly),
		}, nil
	}
	display := account.Provider
	if account.Profile != "" {
		display = account.Provider + " · " + account.Profile
	}
	return &SingleTurnResolvedResource{
		Provider:      account.Provider,
		Profile:       account.Profile,
		Model:         strings.TrimSpace(req.PreferModel),
		DisplayName:   display,
		Source:        source,
		Eligible:      true,
		ExecutionMode: mode,
		Reason:        explanation,
	}, nil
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
	selectorExplicit := req.ExplicitSelection && (preferProvider != "" || strings.TrimSpace(req.PreferProfile) != "")
	if provider, ok, resolveErr := n.ResolveRegisteredProviderPreference(req.Prompt, req.CurrentProvider); resolveErr != nil {
		return nil, resolveErr
	} else if ok {
		explicitProvider := strings.ToLower(strings.TrimSpace(provider))
		if preferProvider != "" && !strings.EqualFold(preferProvider, explicitProvider) {
			req.PreferProfile = ""
		}
		preferProvider = explicitProvider
		req.PreferProvider = explicitProvider
		selectorExplicit = false
	}

	skills := append([]string(nil), req.SkillIDs...)
	if len(skills) == 0 {
		skills, err = n.ResolveAutomaticSkillIDs(ctx, req.ProjectID, req.Prompt)
		if err != nil {
			return nil, fmt.Errorf("resolve automatic skills: %w", err)
		}
	}
	compiled, err := n.CompileAgentPromptForProject(req.ProjectID, promptWithAttachments(req.Prompt, req.Attachments), skills)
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
	selected, _, _, err := n.selectSingleTurnAccount(ctx, req, readOnly)
	if err != nil {
		return nil, err
	}
	if req.OnResourceSelected != nil {
		req.OnResourceSelected(selected.Provider, selected.Profile)
	}

	contract := runner.DefaultAutonomyContract()
	verifyIsolation := n.sandboxIsolationVerifier(selected.Provider, selected.Profile)
	if providerSandboxCapable(selected.Provider) {
		// The admission record is the side-effect-free enforcement probe; a
		// cached verdict from an earlier turn is reused.
		if !n.sandboxEnforcementVerified(selected.Provider, selected.Profile) {
			// A write that cannot be verified is refused by its contract below.
			if _, probeErr := n.ProbeSandboxEnforcement(ctx, selected.Provider, selected.Profile); probeErr != nil && readOnly && !req.Consult {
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
			Model:    strings.TrimSpace(req.PreferModel),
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
	if modelName := strings.TrimSpace(req.PreferModel); modelName != "" {
		cfg.Model = modelName
	}
	cfg.Isolation = "project"
	cfg.AgentSpec = missionAgentSpec(modeDef.Role, taskReq)
	if _, err := n.SafeApply(ctx, agent.ID, cfg); err != nil {
		return nil, fmt.Errorf("configure delegated specialist: %w", err)
	}

	prompt := promptWithGuidance(req.Guidance, compiled.CompiledPrompt)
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
	answerFile := ""
	if strings.EqualFold(selected.Provider, "codex") {
		answerDir, err := os.MkdirTemp("", "nexus-answer-*")
		if err != nil {
			return nil, fmt.Errorf("prepare the answer file: %w", err)
		}
		defer os.RemoveAll(answerDir)
		answerFile = filepath.Join(answerDir, "answer")
		promptPolicy.AnswerFile = answerFile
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
		SkillIDs: append([]string(nil), skills...), Output: consultAnswer(selected.Provider, execution.Output, answerFile),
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

// promptWithGuidance puts the advice before the request, clearly apart from it.
func promptWithGuidance(guidance, prompt string) string {
	if guidance = strings.TrimSpace(guidance); guidance == "" {
		return prompt
	}
	return guidance + "\n\n---\n\n" + prompt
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
