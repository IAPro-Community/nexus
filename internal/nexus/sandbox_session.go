package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	controldriver "github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// agentDiscoveryTimeout bounds the non-LLM provider introspection used to
// resolve the native read-only agent name.
const agentDiscoveryTimeout = 90 * time.Second

var (
	agentDiscoveryMu    sync.Mutex
	agentDiscoveryCache = map[string]agentDiscoveryEntry{}
)

type agentDiscoveryEntry struct {
	agentName string
	err       string
	checkedAt time.Time
}

// providerReadOnlyAgent resolves the native OpenCode agent that carries the
// projected read-only permissions. Nexus materializes the projection into the
// provider profile and OpenCode itself enforces the rules; the sandboxed turn
// then selects that agent instead of the default write-capable one.
func (n *Nexus) providerReadOnlyAgent(ctx context.Context, providerID, profileName string) (string, string) {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	profileName = strings.TrimSpace(profileName)
	if providerID == "" || profileName == "" {
		return "", "provider/profile is required"
	}
	switch providerID {
	case "opencode":
		// OpenCode enforces read-only through the projected agent permissions.
	default:
		// Other providers keep their native review mode; no agent selection.
		return "", ""
	}
	key := providerID + "|" + profileName
	agentDiscoveryMu.Lock()
	entry, ok := agentDiscoveryCache[key]
	agentDiscoveryMu.Unlock()
	if ok && entry.err == "" && entry.agentName != "" && time.Since(entry.checkedAt) < 10*time.Minute {
		return entry.agentName, ""
	}

	driver, err := n.controlDrivers().Get(providerID)
	if err != nil {
		return "", err.Error()
	}
	detection, err := driver.Detect(ctx)
	if err != nil || !detection.Installed {
		return "", "provider binary is not installed"
	}
	discovery, err := n.EnsureProviderReadOnlyProjection(ctx, providerID, profileName, detection.Version)
	if err != nil {
		agentDiscoveryMu.Lock()
		agentDiscoveryCache[key] = agentDiscoveryEntry{err: err.Error(), checkedAt: time.Now()}
		agentDiscoveryMu.Unlock()
		return "", err.Error()
	}
	agentDiscoveryMu.Lock()
	agentDiscoveryCache[key] = agentDiscoveryEntry{agentName: discovery.AgentName, checkedAt: time.Now()}
	agentDiscoveryMu.Unlock()
	return discovery.AgentName, ""
}

// providerReadOnlyAgentArgs selects the native read-only agent for a headless
// turn. The provider applies the agent's permission rules to the session.
func providerReadOnlyAgentArgs(providerID, agentName string, args []string) []string {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	switch providerID {
	case "opencode":
		out := []string{"run", "--agent", agentName}
		if len(args) > 1 && args[0] == "run" {
			out = append(out, args[1:]...)
		}
		return out
	default:
		return args
	}
}

// readOnlyTurnNotice tells the agent what the sandbox enforces, so a request to
// change files gets a useful answer instead of a series of refused writes.
const readOnlyTurnNotice = "Este turno é somente leitura: você pode ler o projeto, mas não pode alterar arquivos. " +
	"Se o pedido exigir alterações, explique o que mudaria e diga que, para aplicar, é preciso escolher o modo Autônomo e enviar de novo. " +
	"Responda no idioma da pessoa."

// runSandboxedConsult answers a message in a single read-only turn: the
// provider's native read-only agent (OpenCode permissions) inside the OS
// sandbox (read-only workspace, loopback-only network) or, for Codex, its own
// read-only command sandbox. Nothing is persisted
// as an Agent/Generation; the provider's own session is not resumable by Nexus.
func (n *Nexus) runSandboxedConsult(ctx context.Context, req SingleTurnDelegateRequest, providerID, profileName string) (string, error) {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	driver, err := n.controlDrivers().Get(providerID)
	if err != nil {
		return "", err
	}
	providerSpec, ok := spec.Get(providerID)
	if !ok {
		return "", fmt.Errorf("provider %s is not approved for delegated turns", providerID)
	}
	agentName, reason := n.providerReadOnlyAgent(ctx, providerID, profileName)
	if agentName == "" && providerID == "opencode" {
		return "", fmt.Errorf("provider %s cannot start a verified read-only agent: %s", providerID, reason)
	}
	profile := model.Profile{Provider: providerID, Name: profileName}
	compiled, err := n.CompileAgentPromptForProject(req.ProjectID, promptWithAttachments(req.Prompt, req.Attachments), req.SkillIDs)
	if err != nil {
		return "", fmt.Errorf("compile consult prompt: %w", err)
	}
	prompt := readOnlyTurnNotice + "\n\n" + promptWithGuidance(req.Guidance, compiled.CompiledPrompt)
	if history := renderSingleTurnHistory(req.History); history != "" {
		prompt = history + "\n\n---\n\n" + prompt
	}
	kickoff, err := driver.BuildKickoffArgs(ctx, profile, prompt)
	if err != nil {
		return "", fmt.Errorf("build provider kickoff args: %w", err)
	}
	if agentName != "" {
		kickoff = providerReadOnlyAgentArgs(providerID, agentName, kickoff)
	}
	if modelName := strings.TrimSpace(req.PreferModel); modelName != "" {
		kickoff, err = controldriver.ApplyLaunchConfiguration(providerID, modelName, nil, kickoff)
		if err != nil {
			return "", fmt.Errorf("apply model override for %s: %w", providerID, err)
		}
	}
	profileHome, _ := launcher.ProviderProfileHome(providerID, profileName)
	answerFile, gatewayURL := "", ""
	if providerID == "codex" {
		if gatewayURL, err = codexConfigGateway(profileHome); err != nil {
			return "", err
		}
		answerDir, err := os.MkdirTemp("", "nexus-consult-*")
		if err != nil {
			return "", fmt.Errorf("prepare the answer file: %w", err)
		}
		defer func() { _ = os.RemoveAll(answerDir) }()
		answerFile = filepath.Join(answerDir, "answer")
	}
	kickoff = consultArgs(providerID, kickoff, providerSpec.ReviewMode, answerFile, gatewayURL)
	kickoff = append(kickoff, attachmentArgs(providerID, req.AttachmentDir, req.Attachments)...)
	workspace := strings.TrimSpace(req.Workspace)
	if st, openErr := n.OpenProject(); openErr == nil && workspace == "" {
		if project, projectErr := st.GetProject(req.ProjectID); projectErr == nil {
			workspace = project.CanonicalPath
		}
	}
	if strings.TrimSpace(workspace) == "" {
		return "", fmt.Errorf("project workspace is required for a sandboxed consult")
	}
	if req.OnOutput != nil {
		ctx = launcher.WithOutputWatcher(ctx, func(raw string) {
			if progress := consultProgress(providerID, raw); progress != "" {
				req.OnOutput(progress)
			}
		})
	}
	result, cleanup, runErr := launcher.RunSandboxedProvider(ctx, driver, profile, kickoff, workspace, consultSandboxMode(providerID), gatewayForwardPorts(profileHome), attachmentMounts(req.AttachmentDir)...)
	if cleanup != nil {
		defer cleanup()
	}
	if runErr != nil {
		said := ""
		if result != nil {
			said = result.Output
		}
		return "", consultFailure(providerID, runErr, consultSaid(providerID, said))
	}
	output := consultAnswer(providerID, result.Output, answerFile)
	if output == "" {
		return "", fmt.Errorf("provider %s:%s returned an empty answer", providerID, profileName)
	}
	startedAt, finishedAt := time.Now(), time.Now()
	st, _ := n.OpenProject()
	if st != nil {
		_ = recordSandboxedConsultObservation(st, req, providerID, profileName, workspace, startedAt, finishedAt)
	}
	return output, nil
}

// gatewayForwardPorts lists the loopback ports a sandboxed turn keeps
// reachable: local model gateways the provider profile is configured to use
// (OPENAI_BASE_URL and the same override read from the isolated profile
// config). Everything else stays unreachable.
func gatewayForwardPorts(profileHome string) []int {
	var raw []string
	raw = append(raw, os.Getenv("OPENAI_BASE_URL"), os.Getenv("OPENCODE_BASE_URL"))
	if strings.TrimSpace(profileHome) != "" {
		if value, err := readProfileGatewayBaseURL(profileHome); err == nil {
			raw = append(raw, value)
		}
	}
	seen := map[int]bool{}
	var ports []int
	for _, baseURL := range raw {
		for _, port := range launcher.GatewayLoopbackPortsFromEnv(baseURL) {
			if !seen[port] {
				seen[port] = true
				ports = append(ports, port)
			}
		}
	}
	// The local Nexus gateway routes model traffic for profiles pointed at it;
	// forward the canonical port only when something is actually listening.
	for _, port := range []int{18080} {
		if seen[port] || !portOpen(port) {
			continue
		}
		seen[port] = true
		ports = append(ports, port)
	}
	return ports
}

func portOpen(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// readProfileGatewayBaseURL extracts provider.*.options.baseURL from the
// isolated OpenCode profile config (non-secret; the API key stays a file ref).
func readProfileGatewayBaseURL(profileHome string) (string, error) {
	path := filepath.Join(profileHome, ".config", "opencode", "opencode.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var cfg struct {
		Provider map[string]struct {
			Options struct {
				BaseURL string `json:"baseURL"`
			} `json:"options"`
		} `json:"provider"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", err
	}
	for _, provider := range cfg.Provider {
		if strings.TrimSpace(provider.Options.BaseURL) != "" {
			return provider.Options.BaseURL, nil
		}
	}
	return "", nil
}

// recordSandboxedConsultObservation records the consult cost observation with
// the chat session as correlation, so questions show up in usage honestly.
func recordSandboxedConsultObservation(st *store.Store, req SingleTurnDelegateRequest, providerID, profileName, workspace string, startedAt, finishedAt time.Time) error {
	_, err := st.RecordCostObservation(store.CostObservation{
		ProjectID:     req.ProjectID,
		Provider:      providerID,
		Profile:       profileName,
		SessionID:     req.ObservationSessionID,
		WorkspaceKind: "project",
		Branch:        executionBranch(context.Background(), workspace),
		DurationMS:    finishedAt.Sub(startedAt).Milliseconds(),
		CostKind:      store.CostKindUnknown,
		Source:        "runtime_observation",
		Status:        "COMPLETED",
		ObservedAt:    finishedAt,
	})
	return err
}

// readOnlySessionMessage is returned to surfaces when a provider can neither
// enforce read-only itself nor be sandboxed by the host. It is an honest
// capability statement, never a silent downgrade to a write-capable turn.
func readOnlySessionMessage(providerID string) string {
	return fmt.Sprintf("provider %s cannot answer in a verified read-only session on this host (no native read-only enforcement and no OS sandbox); the turn stayed with the Lead", providerID)
}

// PrepareSandboxedProvider records the OS sandbox enforcement verdict for a
// provider profile so admission gates can trust it within the TTL. It is
// side-effect-free: it runs only the shell canary probe inside the wrapper.
func (n *Nexus) PrepareSandboxedProvider(ctx context.Context, providerID, profileName string) (SandboxEnforcement, error) {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	if !providerSupportsOSSandbox(providerID) || !providerSandboxCapable(providerID) {
		return SandboxEnforcement{Provider: providerID}, fmt.Errorf("provider %s has no verified OS sandbox boundary on this host", providerID)
	}
	if n.sandboxEnforcementVerified(providerID, profileName) {
		return SandboxEnforcement{Provider: providerID, Mechanism: sandboxBinaryName(), ReadOnlyWrite: true, WorkspaceWrite: true, NetworkLocked: true}, nil
	}
	return n.ProbeSandboxEnforcement(ctx, providerID, profileName)
}

// consultSandboxMode is the OS sandbox wrapped around the provider process.
// Codex has its own read-only, no-network sandbox for the commands it runs,
// which cannot start inside ours, and the process itself must reach the model.
func consultSandboxMode(providerID string) sandbox.SandboxMode {
	if providerID == "codex" {
		return sandbox.SandboxNone
	}
	// Claude calls its model itself. With read tools only (consultArgs) and the
	// files locked by the operating system, it needs nothing else closed.
	if providerID == "claude" && providerSandboxCapable(providerID) {
		return sandbox.SandboxReadOnlyOnline
	}
	return sandbox.SandboxReadOnly
}

// consultFailure adds the last lines the CLI printed, without secrets: an exit
// status alone does not tell whether to wait, sign in or choose another account.
func consultFailure(providerID string, runErr error, output string) error {
	lines := make([]string, 0, 3)
	all := strings.Split(strings.TrimSpace(output), "\n")
	for i := len(all) - 1; i >= 0 && len(lines) < 3; i-- {
		if line := strings.TrimSpace(all[i]); line != "" {
			lines = append([]string{line}, lines...)
		}
	}
	said := []rune(security.Redact(strings.Join(lines, " | ")))
	if len(said) == 0 {
		return runErr
	}
	if len(said) > 300 {
		said = said[len(said)-300:]
	}
	return fmt.Errorf("%w; %s said: %s", runErr, providerID, string(said))
}

// consultArgs adds the provider's read-only flags where its CLI accepts them.
// For Codex, what runs outside its command sandbox (MCP servers, hooks, apps,
// plugins, browser) is switched off, the user config that declares them is
// ignored, and the turn is ephemeral.
func consultArgs(providerID string, args, review []string, answerFile, gatewayURL string) []string {
	// Plan mode alone would still run the project's hooks and MCP servers, so a
	// Claude question gets read tools and none of the project's configuration.
	if providerID == "claude" {
		return append(args, "--safe-mode", "--strict-mcp-config", "--tools", "Read,Grep,Glob",
			"--permission-mode", "dontAsk", "--setting-sources", "user",
			// Events as they happen, so a running question shows progress.
			"--no-session-persistence", "--output-format", "stream-json",
			"--verbose", "--include-partial-messages")
	}
	if providerID != "codex" || len(args) == 0 || args[0] != "exec" {
		return append(args, review...)
	}
	out := append(append([]string(nil), review...), "exec", "--ephemeral", "--json",
		"--ignore-user-config", "--ignore-rules", "-c", `approval_policy="never"`)
	for _, feature := range []string{"apps", "hooks", "plugins", "remote_plugin", "browser_use", "computer_use", "image_generation"} {
		out = append(out, "--disable", feature)
	}
	if gatewayURL != "" {
		out = append(out, "-c", "openai_base_url="+strconv.Quote(gatewayURL))
	}
	if answerFile != "" {
		out = append(out, "--output-last-message", answerFile)
	}
	return append(out, args[1:]...)
}

var (
	codexBaseURLLine       = regexp.MustCompile(`^openai_base_url\s*=\s*"([^"]*)"`)
	codexModelProviderLine = regexp.MustCompile(`^model_provider\s*=\s*"([^"]*)"`)
)

// codexConfigGateway reads the model endpoint of a profile whose config the turn
// ignores. Only the top-level table counts. A custom model provider cannot be
// carried over, so it is refused instead of falling back to another endpoint.
func codexConfigGateway(profileHome string) (string, error) {
	data, err := os.ReadFile(filepath.Join(profileHome, "config.toml"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	baseURL := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			break
		}
		if m := codexBaseURLLine.FindStringSubmatch(line); m != nil {
			baseURL = m[1]
		}
		if m := codexModelProviderLine.FindStringSubmatch(line); m != nil && m[1] != "openai" {
			return "", fmt.Errorf("o perfil usa o provedor de modelo %q, que o Chat somente leitura não carrega; use o modo Autônomo", m[1])
		}
	}
	return baseURL, nil
}
