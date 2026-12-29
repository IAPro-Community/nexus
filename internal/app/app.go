package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/control/flags"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/exitcode"
	"github.com/IAPro-Community/nexus/internal/core/fallback"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	providerspec "github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/core/session"
	"github.com/IAPro-Community/nexus/internal/core/telemetry"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/IAPro-Community/nexus/internal/release"
	"github.com/IAPro-Community/nexus/internal/tui"
)

func initRegistry() *provider.Registry {
	return profile.Registry()
}

func progName() string {
	if len(os.Args) > 0 && os.Args[0] != "" {
		base := filepath.Base(os.Args[0])
		if base != "" && base != "." && base != "/" {
			return base
		}
	}
	return "nexus"
}

func Run(args []string) error {
	// Release the process-wide store before the CLI exits so SQLite never
	// keeps the data directory locked after the command returns.
	defer nexus.ReleaseDefault()
	return runCommand(args)
}

func runCommand(args []string) error {
	initRegistry()
	cfg, _ := config.LoadConfig()
	localization.Set(localization.Resolve("", cfg.Language))
	flagLanguage, remaining, err := localization.ExtractGlobalFlag(args)
	if err != nil {
		return err
	}
	args = remaining
	localization.Set(localization.Resolve(flagLanguage, cfg.Language))

	if len(args) == 0 {
		suggestSetupOnFirstRun()
		return interactive(nil)
	}

	if len(args) == 1 && args[0] == "--tui" {
		return interactiveTUI()
	}

	// Short form: nexus codex:work -- --model ... or nexus codex:auto
	if strings.Contains(args[0], ":") {
		parts := strings.SplitN(args[0], ":", 2)
		prov := parts[0]
		prof := parts[1]
		if isSupportedProvider(prov) {
			return executeProviderWithSmartSelection(prov, prof, trimDashDash(args[1:]))
		}
	}

	// `nexus <command> --help` answers before the handler runs: help must never
	// execute the command (some handlers open a TUI, spawn a provider or dump
	// data). Provider commands keep their merged help below.
	if topic, ok := commandHelpTopic(args); ok {
		return printCommandHelp(topic)
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 && args[1] == "all" {
			usageAll()
			return nil
		}
		if len(args) > 1 && isSupportedProvider(args[1]) {
			if args[1] == "omp" {
				showOMPPreviewHelp()
				return nil
			}
			return flags.ShowProviderHelp(args[1])
		}
		if len(args) > 1 {
			if topic, ok := canonicalHelpTopic(args[1]); ok {
				return printCommandHelp(topic)
			}
		}
		usage()
		return nil
	case "version", "--version", "-v":
		return versionCmd(args[1:])
	case "release":
		return release.Run(".")
	case "web", "open", "serve":
		// `serve` is the alias the getting-started docs use for headless hosts.
		return controlWebCmd(args[1:])
	case "plan", "plans":
		return planCmd(args[1:])
	case "agents", "agent":
		return agentsCmd(args[1:])
	case "projects", "project":
		return projectsCmd(args[1:])
	case "conductor":
		return conductorCmd(args[1:])
	case "start":
		return controlStartCmd(args[1:])
	case "stop":
		return controlStopCmd(args[1:])
	case "ps", "running":
		return controlRunningCmd(args[1:])
	case "attach":
		return controlAttachCmd(args[1:])
	case "handoff":
		return controlHandoffCmd(args[1:])
	case "continue":
		for _, a := range args[1:] {
			if a == "--with" || strings.HasPrefix(a, "--with=") {
				return controlContinueCmd(args[1:])
			}
		}
		return resumeCmd(args[1:])
	case "providers":
		return providersCmd(args[1:])
	case "extensions":
		return extensionsCmd(args[1:])
	case "profiles", "list", "ls":
		return profilesCmd(args[1:])
	case "paths":
		return paths()
	case "doctor":
		return doctorCmd(args[1:])
	case "security":
		return securityCmd(args[1:])
	case "add":
		return addCmd(args[1:])
	case "import":
		return importCmd()
	case "remove", "rm":
		return removeCmd(args[1:])
	case "rename":
		return renameCmd(args[1:])
	case "login":
		return loginCmd(args[1:])
	case "logout":
		return logoutCmd(args[1:])
	case "inspect":
		return inspectCmd(args[1:])
	case "completion":
		return completionCmd(args[1:])
	case "run":
		return runCmd(args[1:])
	case "resume":
		return resumeCmd(args[1:])
	case "switch", "swap", "use":
		return useCmd(args[1:])
	case "current":
		return currentCmd(args[1:])
	case "status":
		return statusCmd(args[1:])
	case "resets":
		return resetsCmd(args[1:])
	case "usage", "quota":
		return usageCmd(args[1:])
	case "cost":
		return costCmd(args[1:])
	case "audit":
		return auditCmd(args[1:])
	case "sessions":
		return sessionsCmd(args[1:])
	case "storage":
		return storageCmd(args[1:])
	case "workspaces":
		return workspacesCmd(args[1:])
	case "bind":
		return bindCmd(args[1:])
	case "unbind":
		return unbindCmd(args[1:])
	case "bindings":
		return bindingsCmd(args[1:])
	case "explain":
		return explainCmd(args[1:])
	case "setup":
		return setupCmd(args[1:])
	case "accounts", "account":
		return accountsCmd(args[1:])
	case "runtime", "runtimes":
		return runtimeCmd(args[1:])
	case "history":
		return historyCmd(args[1:])
	case "stats":
		return statsCmd(args[1:])
	case "export":
		return exportCmd(args[1:])
	case "issue-report":
		return issueReportCmd(args[1:])
	case "update", "upgrade":
		return updateCmd(args[1:])
	case "maestro":
		return maestroCmd(args[1:])
	case "config":
		return configCmd(args[1:])
	case "control", "ui":
		return controlCmd(args[1:])
	case "tunnel":
		return tunnelCmd(args[1:])
	case "service":
		return serviceCmd(args[1:])
	case "__control-host":
		return controlHostCmd(args[1:])
	case "sandbox-helper":
		// OS sandbox network helpers (filter proxy / loopback bridge) run as
		// this same binary inside the private network namespace.
		if code, handled := sandbox.RunHelper(args[1:]); handled {
			if code != 0 {
				os.Exit(code)
			}
			return nil
		}
		return fmt.Errorf("unknown sandbox helper %q", strings.Join(args[1:], " "))
	case containment.SupervisorMode:
		// The containment supervisor owns one provider subtree and attests its
		// emptiness. It must run as this same binary so the evidence never
		// depends on an external wrapper.
		if code := containment.RunSupervisor(args[1:]); code != 0 {
			os.Exit(code)
		}
		return nil
	case "codex", "agy", "claude", "opencode", "cursor", "zcode", "omp":
		prov := args[0]
		if flags.IsHelpFlag(args[1:]) {
			if prov == "omp" {
				showOMPPreviewHelp()
				return nil
			}
			return flags.ShowProviderHelp(prov)
		}
		targetProfile := ""
		rest := args[1:]
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") && !isCodexResume(prov, rest) {
			targetProfile = rest[0]
			rest = rest[1:]
		}
		if targetProfile == "auto" {
			targetProfile = ""
		}
		return executeProviderWithSmartSelection(prov, targetProfile, trimDashDash(rest))
	default:
		if strings.HasPrefix(args[0], "-") {
			// Auto selection for configured default provider
			cfg, _ := config.LoadConfig()
			for prov, prof := range cfg.Defaults {
				if prof != "" {
					return executeProviderWithSmartSelection(prov, prof, trimDashDash(args))
				}
			}
			return fmt.Errorf("no default profile configured; specify provider, e.g.: %s codex", progName())
		}
		return fmt.Errorf("unknown command %q; run '%s help'", args[0], progName())
	}
}

func isSupportedProvider(p string) bool {
	switch strings.ToLower(p) {
	case "codex", "agy", "claude", "opencode", "cursor", "zcode", "omp":
		return true
	default:
		return false
	}
}

func trimDashDash(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}
	return args
}

func interactive(args []string) error {
	for _, a := range args {
		if a == "--tui" {
			return interactiveTUI()
		}
	}
	// Default primary product experience: Launch Web Workspace OS (§Phase I)
	return controlWebCmd(args)
}

func interactiveTUI() error {
	return usageCmd(nil)
}

func executeProviderWithSmartSelection(provName, explicitProfile string, args []string) error {
	return executeProviderWithSmartSelectionMode(provName, explicitProfile, args, false)
}

// executeProviderFromUsage preserves the account selected in the Usage table
// as the first attempt, then permits a one-shot fallback if admission rejects
// it. Usage selection is an explicit request to launch with an available
// account, and the fallback is confined to this invocation.
func executeProviderFromUsage(provName, explicitProfile string, args []string) error {
	return executeProviderWithSmartSelectionMode(provName, explicitProfile, args, true)
}

func executeProviderWithSmartSelectionMode(provName, explicitProfile string, args []string, fallbackSelectedProfile bool) error {
	if provName == "codex" {
		if req, ok := parseCodexResume(args); ok {
			return resumeCodex(explicitProfile, req)
		}
	}
	if provName == "claude" {
		if handled, err := runClaudeSessionCommand(explicitProfile, args); handled {
			return err
		}
	}
	return launchProvider(provName, explicitProfile, args, fallbackSelectedProfile)
}

// isCodexResume tells `nexus codex resume` from `nexus codex <profile>`.
func isCodexResume(provName string, rest []string) bool {
	return provName == "codex" && len(rest) > 0 && rest[0] == "resume"
}

func launchProvider(provName, explicitProfile string, args []string, fallbackSelectedProfile bool) error {
	if provName == "claude" {
		launch, err := prepareClaudeLaunch(explicitProfile, args)
		if err != nil || launch.done {
			return err
		}
		explicitProfile, args = launch.profile, launch.args
	}
	explicitProfile, balanced := resolveProfileSelection(explicitProfile)
	if provName == "omp" {
		if balanced {
			return fmt.Errorf("OMP automatic account balancing is not supported until its identity-scoped quota contract is verified")
		}
		return executeOMPPreview(explicitProfile, args)
	}
	if hasProviderLaunchFlag(args, "--continue") {
		cwd := mustWorkingDirectory()
		resolvedProfile, resumeArgs, err := resolveContinueSession(provName, explicitProfile, cwd)
		if err != nil {
			return err
		}
		canCrossResume := false
		if reg := initRegistry(); reg != nil {
			if adp, ok := reg.Get(provName); ok {
				canCrossResume = adp.Capabilities().CrossAccountResume
			}
		}
		if explicitProfile == "" && canCrossResume {
			// When no specific profile was requested and the provider supports
			// cross-account session resume (shared history), do not lock to the
			// historical profile. Let smart/balanced selection pick the profile
			// with available quota while resuming the session.
		} else {
			explicitProfile = resolvedProfile
		}
		args = append(removeProviderLaunchFlag(args, "--continue"), resumeArgs...)
	}
	resolver := NewLaunchModeResolver(LaunchModeInput{
		Args:       args,
		StdinIsTTY: IsTerminal(),
		Provider:   provName,
	})
	result := resolver.ResolveWithReason()

	switch result.Mode {
	case LaunchModeSupervised:
		return executeProviderSupervised(provName, explicitProfile, resolver.StripControlFlags(), resolver.WantInteractiveLead(), resolver.RequireInteractiveLead(), balanced, fallbackSelectedProfile)
	case LaunchModeDirect:
		args = resolver.StripControlFlags()
	}

	// Keep quota monitoring alive for the lifetime of direct provider commands,
	// including nexus agy/codex/cursor invocations.
	nexus.Default().StartQuotaMonitor(context.Background())
	reg := initRegistry()
	pAdapter, ok := reg.Get(provName)
	if !ok {
		return fmt.Errorf("unknown provider %q (exit code: %d)", provName, exitcode.ProviderNotFound)
	}

	cfg, _ := config.LoadConfig()
	args = flags.Normalize(provName, args, cfg.FlagAliases)
	qEng := quota.NewEngine(5 * time.Minute)
	cdTracker := cooldown.NewTracker()
	sel := scheduler.NewSelector(cfg, qEng, cdTracker)
	sel.SetSessionLoad(claude.WithBackgroundLoad(registry.DefaultRegistry().SessionLoad()))
	exec := fallback.NewExecutor(sel, cdTracker)
	exec.OnQuotaBlocked = resetBlocked

	allProfiles, err := profile.List()
	if err != nil {
		return err
	}

	var candidates []model.Profile
	accounts := make(map[string]model.AccountInfo)
	for _, p := range allProfiles {
		if p.Provider != provName || p.Disabled {
			continue
		}
		candidates = append(candidates, p)
		accounts[p.Name] = profile.GetAccountInfo(provName, p.Name)
		snapshot := profile.PeekUsageSnapshot(provName, p.Name)
		account := accounts[p.Name]
		account.Usage = snapshot
		accounts[p.Name] = account
		// Peek is launch-only evidence: never persist ESTIMATED last-known
		// into usage.json (that would poison Refresh/scheduler cache).
	}

	if len(candidates) == 0 {
		// A missing CLI and a missing account need different fixes. Saying
		// "no profiles configured" for an uninstalled provider sends the user
		// through a login flow that cannot help.
		if det := pAdapter.Detect(context.Background()); !det.Installed {
			reason := strings.TrimSpace(det.Error)
			if reason == "" {
				reason = "binary not found in PATH"
			}
			return fmt.Errorf("%s is not installed: %s. Install the %s CLI, then run '%s doctor'", provName, reason, provName, progName())
		}
		// An explicit profile that does not exist must name what was asked for;
		// otherwise a typo reads as "this provider has no accounts at all".
		if explicitProfile != "" {
			return fmt.Errorf("profile %q not found for provider %s. Run: %s accounts add %s <name> (or %s providers list to see configured profiles)", explicitProfile, provName, progName(), provName, progName())
		}
		return fmt.Errorf("no profiles configured for provider %s. Run: %s accounts add %s <name>", provName, progName(), provName)
	}

	candidates, err = launchableProfiles(provName, explicitProfile, candidates)
	if err != nil {
		return err
	}
	// Announce the launch only once the provider and the requested profile are
	// known to exist: printing "iniciando" before validation made a typo look
	// like a refused launch instead of a wrong name.
	fmt.Fprintf(os.Stderr, "⚡ [nexus] iniciando %s…\n", provName)

	// Direct/scripted launches share the same bounded Codex quota freshness
	// rules as the default supervised TTY route. Explicit profiles skip probe.
	refreshCodexLaunchQuota(context.Background(), provName, explicitProfile, candidates, accounts)
	resetBeforeLaunch(explicitProfile, candidates, accounts)

	// Pre-check: warn if ALL accounts are unavailable before launching.
	allUnavailable := true
	for _, p := range candidates {
		acc := accounts[p.Name]
		var snap model.UsageSnapshot
		if accounts[p.Name].AccountScope.Verifiable() {
			snap, _ = qEng.GetCachedUsageForScope(accounts[p.Name].AccountScope)
		}
		qv := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
		if qv.IsAvailable() {
			allUnavailable = false
			break
		}
	}
	if allUnavailable {
		fmt.Fprintf(os.Stderr, "\n⚠  NENHUMA QUOTA ATUAL CONFIRMADA para %s:\n\n", strings.ToUpper(provName))
		for _, p := range candidates {
			acc := accounts[p.Name]
			var snap model.UsageSnapshot
			if accounts[p.Name].AccountScope.Verifiable() {
				snap, _ = qEng.GetCachedUsageForScope(accounts[p.Name].AccountScope)
			}
			qv := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
			reason := localization.T(qv.AvailabilityLabelKey())
			detail := ""
			if len(qv.AvailReasons.ExhaustedWindows) > 0 {
				detail = " " + localization.T("launch.exhaustedWindows", map[string]any{
					"Windows": strings.Join(qv.AvailReasons.ExhaustedWindows, ", "),
				})
			}
			fmt.Fprintf(os.Stderr, "   ✗ %s: %s%s\n", p.Name, reason, detail)
		}
		fmt.Fprintf(os.Stderr, "%s\n\n", localization.T("launch.quotaHint", map[string]any{
			"P": progName(), "Provider": provName,
		}))
	}

	cwd, _ := os.Getwd()
	ctx := context.Background()

	return exec.RunWithFallbackStrategyContext(ctx, provName, cwd, explicitProfile, candidates, accounts, cfg.AutomaticFallback, balanced, func(runCtx context.Context, p model.Profile) (model.Failure, error) {
		accInfo := accounts[p.Name]
		accEmail := accInfo.Email
		if accEmail == "" {
			accEmail = p.Name
		}
		var snap model.UsageSnapshot
		if accInfo.AccountScope.Verifiable() {
			snap, _ = qEng.GetCachedUsageForScope(accInfo.AccountScope)
		}
		var capInfo string
		qvCap := quota.BuildQuotaView(snap, accEmail, accInfo.Plan)
		if summary := qvCap.CompactGroupSummary(); summary != "" {
			capInfo = fmt.Sprintf(" [Cap: %s]", summary)
		}
		selectionLabel := localization.T("launch.selectionSmartQuota")
		if balanced {
			selectionLabel = localization.T("launch.selectionRoundRobin")
		}
		fmt.Fprintf(os.Stderr, "%s\n", localization.T("launch.usingProfile", map[string]any{
			"P": progName(), "Provider": provName, "Profile": p.Name,
			"Account": accEmail, "Selection": selectionLabel, "Capacity": capInfo,
		}))

		start := time.Now()
		_ = telemetry.LogEvent(telemetry.Event{
			Type:         telemetry.EventSessionStarted,
			ProviderID:   provName,
			ProfileID:    p.Name,
			Workspace:    cwd,
			AccountScope: accInfo.AccountScope,
		})

		fail, runErr := pAdapter.Run(runCtx, p, args)
		dur := time.Since(start)

		if errors.Is(runErr, codex.ErrTUIBusy) {
			busyErr := fmt.Errorf("%s profile %s is temporarily unavailable for maintenance; retry shortly", provName, p.Name)
			return model.Failure{Kind: model.FailureCommand, Message: busyErr.Error()}, busyErr
		}

		if fail.Kind != model.FailureNone && fail.Kind != "" {
			_ = telemetry.LogEvent(telemetry.Event{
				Type:         telemetry.EventRateLimitDetected,
				ProviderID:   provName,
				ProfileID:    p.Name,
				Workspace:    cwd,
				DurationMs:   dur.Milliseconds(),
				FailureKind:  fail.Kind,
				AccountScope: accInfo.AccountScope,
			})
		}
		return fail, runErr
	}, scheduler.SelectionRequirements{Model: launchRequestedModel("", args)})
}

func sessionWorkspaceMatches(sessionWorkspace, currentWorkspace string) bool {
	if sessionWorkspace == "" || currentWorkspace == "" {
		return true
	}
	return sessionWorkspace == currentWorkspace || strings.HasPrefix(currentWorkspace, sessionWorkspace+string(os.PathSeparator))
}

func resolveContinueSession(providerID, profileName, workspace string) (string, []string, error) {
	var items []conversation.Conversation
	if profileName != "" {
		adapter, ok := initRegistry().Get(providerID)
		if !ok {
			return "", nil, fmt.Errorf("provider %s is not registered", providerID)
		}
		reader, ok := adapter.(provider.ConversationProvider)
		if !ok {
			return "", nil, fmt.Errorf("provider %s does not support session history", providerID)
		}
		sessions, err := reader.ListConversations(context.Background(), model.Profile{Provider: providerID, Name: profileName}, workspace)
		if err != nil {
			return "", nil, err
		}
		for _, item := range sessions {
			items = append(items, conversation.Conversation{ID: item.ID, Title: item.Title, Provider: item.ProviderID, Profile: item.ProfileID, Workspace: item.Workspace, LastModified: item.UpdatedAt, Automation: item.Automation})
		}
	} else {
		items = conversation.ListRecent(0, workspace)
	}
	latest := latestConversationForProfile(items, providerID, profileName, workspace)
	if latest.ID == "" {
		return "", nil, fmt.Errorf("no recent %s session found for profile %s", providerID, profileName)
	}
	if latest.Profile == "" {
		cfg, _ := config.LoadConfig()
		latest.Profile = cfg.Defaults[providerID]
	}
	return buildProviderResumeArgs(providerID, latest.Profile, latest.ID)
}

func buildProviderResumeArgs(providerID, profileName, sessionID string) (string, []string, error) {
	spec, ok := providerspec.Get(providerID)
	if !ok || spec.Resume == nil {
		return "", nil, fmt.Errorf("provider %s does not support session resume", providerID)
	}
	return profileName, spec.Resume(sessionID), nil
}

func latestConversationForProfile(conversations []conversation.Conversation, providerID, profileName, workspace string) conversation.Conversation {
	var latest conversation.Conversation
	for _, item := range conversations {
		if item.Automation || item.Provider != providerID || (profileName != "" && item.Profile != "" && item.Profile != profileName) || !sessionWorkspaceMatches(item.Workspace, workspace) {
			continue
		}
		if latest.ID == "" || item.LastModified.After(latest.LastModified) {
			latest = item
		}
	}
	return latest
}

func resolveProfileSelection(value string) (profileName string, balanced bool) {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "auto", "balance", "balanced":
		return "", true
	default:
		return value, false
	}
}

func executeResume(provName, profName, sessionID string, args []string) error {
	reg := initRegistry()
	pAdapter, ok := reg.Get(provName)
	if !ok {
		return fmt.Errorf("provider %q not found", provName)
	}

	if profName == "" {
		cfg, _ := config.LoadConfig()
		profName = cfg.Defaults[provName]
		if profName == "" {
			ps, _ := profile.List()
			for _, p := range ps {
				if p.Provider == provName {
					profName = p.Name
					break
				}
			}
		}
	}

	p := model.Profile{Provider: provName, Name: profName}
	if convProv, ok := pAdapter.(provider.ConversationProvider); ok {
		fail, err := convProv.Resume(context.Background(), p, sessionID, args)
		if err != nil {
			return err
		}
		if fail.Kind != model.FailureNone && fail.Kind != "" {
			return fmt.Errorf("%s", fail.Message)
		}
		return nil
	}

	return fmt.Errorf("provider %s does not support session resume (exit code: %d)", provName, exitcode.ResumeUnsupported)
}

func versionCmd(args []string) error {
	if len(args) > 0 && args[0] == "--json" {
		out := buildinfo.JSON()
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	fmt.Println(buildinfo.String())
	return nil
}

func providersCmd(args []string) error {
	if len(args) > 0 && (args[0] == "status" || args[0] == "register") {
		if args[0] == "status" {
			return providerStatusCmd(args[1:])
		}
		return providerRegisterCmd(args[1:])
	}
	reg := initRegistry()
	ctx := context.Background()
	detections := reg.DetectAll(ctx)
	profiles, _ := profile.List()

	profCount := make(map[string]int)
	for _, p := range profiles {
		profCount[p.Provider]++
	}

	if len(args) > 0 && args[0] == "--json" {
		out := make(map[string]interface{})
		for _, p := range reg.List() {
			id := string(p.ID())
			det := detections[id]
			out[id] = map[string]interface{}{
				"name":         p.Name(),
				"installed":    det.Installed,
				"version":      det.Version,
				"binary_path":  det.BinaryPath,
				"profiles":     profCount[id],
				"capabilities": p.Capabilities(),
			}
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	fmt.Printf("%-14s %-12s %-24s %-10s %s\n", "PROVIDER", "INSTALLED", "VERSION", "PROFILES", "CAPABILITIES")
	for _, p := range reg.List() {
		id := string(p.ID())
		det := detections[id]
		instStr := "no"
		if det.Installed {
			instStr = "yes"
		}
		verStr := det.Version
		if verStr == "" {
			verStr = "—"
		}
		if len(verStr) > 22 {
			verStr = verStr[:20] + ".."
		}
		caps := p.Capabilities()
		capSummary := fmt.Sprintf("usage:%v resume:%v isolate:%v", caps.Usage, caps.Resume, caps.IsolatedRuntime)
		fmt.Printf("%-14s %-12s %-24s %-10d %s\n", p.Name(), instStr, verStr, profCount[id], capSummary)
	}
	return nil
}

func providerStatusCmd(args []string) error {
	jsonOutput := false
	for _, arg := range args {
		if arg == "--json" {
			jsonOutput = true
		}
	}
	reg := initRegistry()
	installations := provider.NewInstallationRegistry()
	records, err := installations.Refresh(reg, context.Background())
	if err != nil {
		return err
	}
	profiles, err := profile.List()
	if err != nil {
		return err
	}
	for i := range records {
		hasProfile := false
		hasAuthenticated := false
		for _, p := range profiles {
			if p.Provider != records[i].Provider {
				continue
			}
			hasProfile = true
			info := profile.GetAccountInfo(p.Provider, p.Name)
			if info.Authenticated {
				hasAuthenticated = true
			}
		}
		switch {
		case hasAuthenticated:
			records[i].State = provider.RegisteredAuthenticated
		case hasProfile:
			records[i].State = provider.PendingAuth
		case !records[i].Installed:
			// Preserve the installation record while making the current
			// availability explicit in JSON/CLI output.
			records[i].State = provider.InstalledUnregistered
		default:
			records[i].State = provider.InstalledUnregistered
		}
	}
	if jsonOutput {
		b, _ := json.MarshalIndent(records, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	fmt.Printf("%-12s %-24s %-18s %s\n", "PROVIDER", "BINARY", "STATE", "VERSION")
	for _, record := range records {
		fmt.Printf("%-12s %-24s %-18s %s\n", record.Provider, record.Binary, record.State, record.Version)
	}
	return nil
}

func providerRegisterCmd(args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf("usage: %s providers register <provider> [--profile <name>] [--no-login]", progName())
	}
	providerID := strings.ToLower(args[0])
	profileName := providerID
	noLogin := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--profile":
			if i+1 >= len(args) {
				return fmt.Errorf("--profile requires a name")
			}
			profileName = args[i+1]
			i++
		case "--no-login":
			noLogin = true
		default:
			return fmt.Errorf("unknown option %q", args[i])
		}
	}
	reg := initRegistry()
	if _, ok := reg.Get(providerID); !ok {
		return fmt.Errorf("unknown provider %s", providerID)
	}
	if profile.Exists(providerID, profileName) {
		return fmt.Errorf("profile %s:%s already exists", providerID, profileName)
	}
	if _, err := profile.Create(providerID, profileName); err != nil {
		return err
	}
	fmt.Printf("Registered %s:%s with an isolated profile.\n", providerID, profileName)
	if noLogin {
		fmt.Println("Authentication deferred; state is PENDING_AUTH.")
		return nil
	}
	if info := profile.GetAccountInfo(providerID, profileName); info.Authenticated {
		ident := info.Email
		if ident == "" {
			ident = info.Plan
		}
		if ident != "" {
			fmt.Printf("✓ Connected host account for %s:%s (%s).\n", providerID, profileName, ident)
		} else {
			fmt.Printf("✓ Connected host account for %s:%s.\n", providerID, profileName)
		}
		return nil
	}
	if err := loginCmd([]string{providerID, profileName}); err != nil {
		var dupErr *profile.DuplicateAccountError
		if errors.As(err, &dupErr) {
			_ = profile.Delete(providerID, profileName)
		}
		fmt.Printf("Authentication pending for %s:%s: %v\n", providerID, profileName, err)
		return err
	}
	return nil
}

func profilesCmd(args []string) error {
	if len(args) > 0 && args[0] == "dedupe" {
		cleaned, err := profile.DeduplicateAccounts(context.Background())
		if err != nil {
			return err
		}
		removedAny := false
		for _, item := range cleaned {
			label := item.AccountLabel
			if label == "" {
				label = item.Identity
			}
			if len(item.RemovedProfiles) > 0 {
				removedAny = true
				fmt.Println(localization.T("accounts.dedupe.removed", map[string]any{
					"Provider": item.Provider, "Label": label,
					"Removed": strings.Join(item.RemovedProfiles, ", "), "Kept": item.KeptProfile,
				}))
			}
			if len(item.SkippedLocked) > 0 {
				fmt.Println(localization.T("accounts.dedupe.keptInUse", map[string]any{
					"Provider": item.Provider, "Label": label,
					"Skipped": strings.Join(item.SkippedLocked, ", "),
				}))
			}
		}
		if !removedAny && len(cleaned) == 0 {
			fmt.Println(localization.T("accounts.dedupe.none"))
		}
		return nil
	}
	if cleaned, _ := profile.DeduplicateAccounts(context.Background()); len(cleaned) > 0 {
		for _, item := range cleaned {
			if len(item.RemovedProfiles) == 0 {
				continue
			}
			label := item.AccountLabel
			if label == "" {
				label = item.Identity
			}
			fmt.Fprintln(os.Stderr, localization.T("accounts.dedupe.removedNotice", map[string]any{
				"Provider": item.Provider, "Label": label,
				"Removed": strings.Join(item.RemovedProfiles, ", "), "Kept": item.KeptProfile,
			}))
		}
	}
	ps, err := profile.List()
	if err != nil {
		return err
	}
	cfg, _ := config.LoadConfig()

	if len(args) > 0 && args[0] == "--json" {
		type profileJSON struct {
			model.Profile
			Account model.AccountInfo `json:"account"`
			Default bool              `json:"is_default"`
		}
		var list []profileJSON
		for _, p := range ps {
			acc := profile.GetAccountInfo(p.Provider, p.Name)
			list = append(list, profileJSON{
				Profile: p,
				Account: acc,
				Default: cfg.Defaults[p.Provider] == p.Name,
			})
		}
		b, _ := json.MarshalIndent(list, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	if len(ps) == 0 {
		fmt.Printf("No profiles configured. Example: %s add codex work\n", progName())
		return nil
	}

	fmt.Printf("%-10s %-18s %-28s %-16s %-12s %s\n", "PROVIDER", "PROFILE", "ACCOUNT / EMAIL", "PLAN", "STATUS", "DEFAULT")
	for _, p := range ps {
		acc := profile.GetAccountInfo(p.Provider, p.Name)
		star := ""
		if cfg.Defaults[p.Provider] == p.Name {
			star = "★ (default)"
		}
		email := acc.Email
		if email == "" {
			if acc.Authenticated {
				email = "—"
			} else {
				email = "(unauthenticated)"
			}
		}
		if len(email) > 26 {
			email = email[:24] + ".."
		}
		fmt.Printf("%-10s %-18s %-28s %-16s %-12s %s\n", p.Provider, p.Name, email, acc.Plan, acc.Status, star)
	}
	if dups := profile.FindDuplicateAccountGroups(context.Background(), ps); len(dups) > 0 {
		fmt.Println()
		fmt.Println(localization.T("accounts.dedupe.detected"))
		for _, grp := range dups {
			label := grp.AccountLabel
			if label == "" {
				label = grp.Identity
			}
			fmt.Println(localization.T("accounts.dedupe.bullet", map[string]any{
				"Provider": grp.Provider, "Label": label, "Profiles": strings.Join(grp.Profiles, ", "),
			}))
		}
		fmt.Println(localization.T("accounts.dedupe.cleanupHint", map[string]any{"P": progName()}))
	}
	return nil
}

func addCmd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: %s add <provider> [name] [--no-login]", progName())
	}
	providerName := args[0]
	if err := profile.ValidateProvider(providerName); err != nil {
		return err
	}

	noLogin := false
	name := ""
	for _, a := range args[1:] {
		if a == "--no-login" {
			noLogin = true
		} else if name == "" {
			name = a
		} else {
			return fmt.Errorf("unexpected argument %q", a)
		}
	}
	if name == "" {
		fmt.Printf("Profile name for %s: ", providerName)
		s, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		name = strings.TrimSpace(s)
	}

	p, err := profile.Create(providerName, name)
	if err != nil {
		return err
	}

	reg := initRegistry()
	pAdapter, ok := reg.Get(providerName)
	if ok {
		if err := pAdapter.Prepare(context.Background(), p); err != nil {
			_ = profile.Delete(providerName, name)
			return err
		}
	}

	fmt.Printf("✓ Created %s profile %q.\n", p.Provider, p.Name)
	if d, _ := config.GetDefaultProfile(providerName); d == "" {
		_ = config.SetDefaultProfile(providerName, name)
	}

	if providerName == "omp" {
		fmt.Println("OMP preview uses isolated provider configuration. Run: NEXUS_EXPERIMENTAL_HARNESSES=1 nexus omp:" + name)
		return nil
	}
	if noLogin {
		return nil
	}
	if info := profile.GetAccountInfo(providerName, name); info.Authenticated {
		ident := info.Email
		if ident == "" {
			ident = info.Plan
		}
		if ident == "" {
			ident = "authenticated"
		}
		fmt.Printf("✓ Connected host account for %s:%s (%s).\n", p.Provider, p.Name, ident)
		return nil
	}
	if providerName == "opencode" {
		fmt.Println("OpenCode does not have a Nexus-managed login. Authenticate its chosen provider in the same runtime, for example:")
		fmt.Println("  opencode auth login <provider>")
		return nil
	}
	fmt.Printf("Starting official authentication flow for %s:%s...\n", providerName, name)
	if authProv, ok := pAdapter.(provider.AuthProvider); ok {
		if err := loginProfileCheckingDuplicate(context.Background(), authProv, p); err != nil {
			var dupErr *profile.DuplicateAccountError
			if errors.As(err, &dupErr) {
				_ = profile.Delete(providerName, name)
			}
			return err
		}
	}
	return nil
}

func importCmd() error {
	ctx := context.Background()
	results, err := profile.ImportHostSessions(ctx)
	if err != nil {
		return err
	}
	fmt.Println("Nexus Host Session Autodiscovery & Import:")
	for _, res := range results {
		switch res.Status {
		case profile.HostSessionImported:
			info := profile.GetAccountInfo(res.Provider, res.Profile)
			ident := info.Email
			if ident == "" {
				ident = info.Plan
			}
			fmt.Printf("  ✓ %-10s imported into profile %q (%s)\n", res.Provider, res.Profile, ident)
		case profile.HostSessionAlreadyAuthenticated:
			fmt.Printf("  • %-10s already authenticated (profile %q)\n", res.Provider, res.Profile)
		case profile.HostSessionNoSource:
			fmt.Printf("  — %-10s no host session found\n", res.Provider)
		case profile.HostSessionNotInstalled:
			fmt.Printf("  — %-10s not installed\n", res.Provider)
		case profile.HostSessionUnsupported:
			fmt.Printf("  — %-10s host session import not supported\n", res.Provider)
		default:
			fmt.Printf("  ? %-10s %s\n", res.Provider, res.Status)
		}
	}

	discovered := profile.ScanHostCLIs(ctx)
	var broader []profile.HostCLIDetection
	for _, d := range discovered {
		if d.Tier == 2 && (d.Installed || d.HasConfig) {
			broader = append(broader, d)
		}
	}
	if len(broader) > 0 {
		fmt.Println("\nDiscovered AI CLIs on Host (Ecosystem):")
		for _, b := range broader {
			fmt.Printf("  • %-15s (binary: %s)\n", b.Name, b.BinaryPath)
		}
	}

	return nil
}

func removeCmd(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: %s remove <provider> <name> [--yes]", progName())
	}
	prov, name := args[0], args[1]
	if !profile.Exists(prov, name) {
		return fmt.Errorf("profile %s:%s does not exist", prov, name)
	}
	yes := len(args) >= 3 && args[2] == "--yes"
	if !yes {
		fmt.Printf("Delete profile %s:%s and its isolated local storage? [y/N] ", prov, name)
		s, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		s = strings.ToLower(strings.TrimSpace(s))
		if s != "y" && s != "yes" {
			fmt.Println("Canceled.")
			return nil
		}
	}
	return profile.Delete(prov, name)
}

func renameCmd(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("usage: %s rename <provider> <old_name> <new_name>", progName())
	}
	return profile.Rename(args[0], args[1], args[2])
}

func resolveLoginTarget(args []string) (string, string, error) {
	if len(args) == 1 {
		return args[0], args[0], nil
	}
	if len(args) == 2 {
		return args[0], args[1], nil
	}
	return "", "", fmt.Errorf("usage: %s login <provider> [name]", progName())
}

func loginCmd(args []string) error {
	prov, name, err := resolveProfileArgs(args, "login")
	if err != nil {
		return err
	}
	if !profile.Exists(prov, name) {
		return fmt.Errorf("profile %s:%s does not exist", prov, name)
	}
	reg := initRegistry()
	pAdapter, ok := reg.Get(prov)
	if !ok {
		return fmt.Errorf("unknown provider %s", prov)
	}
	p := model.Profile{Provider: prov, Name: name}
	if authProv, ok := pAdapter.(provider.AuthProvider); ok {
		return loginProfileCheckingDuplicate(context.Background(), authProv, p)
	}
	return fmt.Errorf("provider %s does not support login", prov)
}

func loginProfileCheckingDuplicate(ctx context.Context, authProv provider.AuthProvider, p model.Profile) error {
	if err := authProv.Login(ctx, p); err != nil {
		return err
	}
	if dupErr := profile.ValidateNoDuplicateAccount(ctx, p.Provider, p.Name); dupErr != nil {
		_ = authProv.Logout(ctx, p)
		_ = profile.SuppressHostAuthLink(p.Provider, p.Name)
		return dupErr
	}
	return nil
}

// resolveProfileArgs accepts "<provider> <name>" and, when the provider has a
// single unambiguous profile, the shorter "<provider>" form. The short form
// keeps the copyable command from the UI from repeating the provider name
// (`nexus login codex` instead of `nexus login codex codex`).
func resolveProfileArgs(args []string, verb string) (string, string, error) {
	if len(args) == 2 {
		return args[0], args[1], nil
	}
	if len(args) != 1 {
		return "", "", fmt.Errorf("usage: %s %s <provider> [<name>]", progName(), verb)
	}
	prov := strings.TrimSpace(args[0])
	if prov == "" {
		return "", "", fmt.Errorf("usage: %s %s <provider> [<name>]", progName(), verb)
	}
	if profile.Exists(prov, prov) {
		return prov, prov, nil
	}
	all, err := profile.List()
	if err != nil {
		return "", "", err
	}
	var matches []string
	for _, p := range all {
		if p.Provider == prov && !p.Disabled {
			matches = append(matches, p.Name)
		}
	}
	switch len(matches) {
	case 1:
		return prov, matches[0], nil
	case 0:
		return "", "", fmt.Errorf("no profile found for provider %s; run %s providers register %s", prov, progName(), prov)
	default:
		sort.Strings(matches)
		return "", "", fmt.Errorf("provider %s has multiple profiles (%s); specify one: %s %s %s <name>", prov, strings.Join(matches, ", "), progName(), verb, prov)
	}
}

func logoutCmd(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: %s logout <provider> <name>", progName())
	}
	prov, name := args[0], args[1]
	if !profile.Exists(prov, name) {
		return fmt.Errorf("profile %s:%s does not exist", prov, name)
	}
	reg := initRegistry()
	pAdapter, ok := reg.Get(prov)
	if !ok {
		return fmt.Errorf("unknown provider %s", prov)
	}
	p := model.Profile{Provider: prov, Name: name}
	if authProv, ok := pAdapter.(provider.AuthProvider); ok {
		return authProv.Logout(context.Background(), p)
	}
	return nil
}

func useCmd(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: %s use <provider> <name>", progName())
	}
	if err := config.SetDefaultProfile(args[0], args[1]); err != nil {
		return err
	}
	fmt.Printf("Default %s profile: %s\n", args[0], args[1])
	return nil
}

func currentCmd(args []string) error {
	providers := []string{"codex", "agy", "claude", "opencode", "cursor", "zcode"}
	if len(args) >= 1 && args[0] != "--json" {
		providers = []string{args[0]}
	}
	isJSON := len(args) >= 1 && (args[0] == "--json" || (len(args) >= 2 && args[1] == "--json"))

	cwd, _ := os.Getwd()
	cfg, _ := config.LoadConfig()

	if isJSON {
		out := make(map[string]map[string]string)
		for _, p := range providers {
			bound := config.GetBinding(cwd, p)
			def := cfg.Defaults[p]
			out[p] = map[string]string{
				"bound":   bound,
				"default": def,
			}
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	fmt.Printf("Workspace: %s\n\n", cwd)
	for _, p := range providers {
		bound := config.GetBinding(cwd, p)
		def := cfg.Defaults[p]
		if def == "" {
			def = "(none)"
		}
		boundStr := ""
		if bound != "" {
			boundStr = fmt.Sprintf(" [bound: %s]", bound)
		}
		fmt.Printf("%-10s %s%s\n", p, def, boundStr)
	}
	return nil
}

func statusCmd(args []string) error {
	if len(args) == 0 {
		return profilesCmd(nil)
	}
	prov := args[0]
	name := ""
	if strings.Contains(prov, ":") {
		parts := strings.SplitN(prov, ":", 2)
		prov = parts[0]
		name = parts[1]
	} else if len(args) >= 2 {
		name = args[1]
	}

	if name == "" {
		return profilesCmd(nil)
	}

	acc := profile.GetAccountInfo(prov, name)
	fmt.Printf("=== %s:%s Status ===\n", strings.ToUpper(prov), name)
	fmt.Printf("Email:         %s\n", acc.Email)
	fmt.Printf("Plan:          %s\n", acc.Plan)
	fmt.Printf("Status:        %s\n", acc.Status)
	fmt.Printf("Health:        %s\n", acc.Health)
	if !acc.ExpiresAt.IsZero() {
		fmt.Printf("Expires At:    %s\n", acc.ExpiresAt.Format(time.RFC3339))
	}
	return nil
}

// usageJSONRow is the machine-readable row of `nexus usage --json`. It keeps
// the raw snapshot plus the derived quota view and eligibility so web, TUI and
// CLI surfaces can agree on the same fixture.
type usageJSONRow struct {
	model.UsageSnapshot
	QuotaView       quota.QuotaView        `json:"quota_view"`
	QuotaProjection *quota.QuotaProjection `json:"quota_projection,omitempty"`
	Eligibility     quota.Eligibility      `json:"eligibility"`
	Health          model.ProviderHealth   `json:"health"`
	Authenticated   bool                   `json:"authenticated"`
	// Unconfigured marks a provider that is installed but has no profile yet;
	// it stays visible on purpose so tooling never hides an installed CLI.
	Unconfigured bool `json:"unconfigured,omitempty"`
	// Insight is the state, pace and forecast shared with the TUI and the Manager.
	Insight quota.AccountInsight `json:"insight"`
}

func sessionsCmd(args []string) error {
	if len(args) > 0 && args[0] == "unify" {
		return sessionsUnifyCmd(args[1:])
	}
	cwd, _ := os.Getwd()
	list := conversation.ListRecent
	if hasProviderLaunchFlag(args, "--all") {
		list = conversation.ListRecentWithAutomation
		args = removeProviderLaunchFlag(args, "--all")
	}
	convs := list(50, cwd)

	if len(args) > 0 && args[0] == "search" && len(args) >= 2 {
		q := args[1]
		var filtered []conversation.Conversation
		for _, c := range convs {
			if strings.Contains(strings.ToLower(c.Title), strings.ToLower(q)) ||
				strings.Contains(strings.ToLower(c.ID), strings.ToLower(q)) ||
				strings.Contains(strings.ToLower(c.Workspace), strings.ToLower(q)) {
				filtered = append(filtered, c)
			}
		}
		convs = filtered
	}

	if len(args) > 0 && args[len(args)-1] == "--json" {
		b, _ := json.MarshalIndent(convs, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	if len(convs) == 0 {
		fmt.Println(localization.T("sessions.noneFound"))
		return nil
	}

	// The session list is a full-screen TUI: check for a terminal before
	// building it, so the raw "could not open a new TTY" never reaches the
	// user (same guard as the resume picker).
	if !IsTerminal() {
		return errors.New(localization.T("sessions.pickerNeedsTTY", map[string]any{
			"JSON":   progName() + " sessions --json",
			"Resume": progName() + " resume <id>",
		}))
	}
	rows := make([]tui.DataTableRow, 0, len(convs))
	for _, c := range convs {
		values := []string{c.Provider, c.ID, c.Title, c.Workspace}
		rows = append(rows, tui.DataTableRow{Values: values, SearchText: strings.Join(values, " ")})
	}
	return tui.RunDataTable(tui.DataTableOptions{
		Title:             localization.T("sessions.title"),
		FilterPlaceholder: localization.T("sessions.filterPlaceholder"),
		Columns: []tui.DataTableColumn{
			{Title: localization.T("tui.usage.col_provider"), Width: 12},
			{Title: localization.T("sessions.col_session"), Width: 28},
			{Title: localization.T("sessions.col_title"), Width: 30},
			{Title: localization.T("sessions.col_workspace"), Width: 38},
		},
		Rows: rows,
	})
}

func workspacesCmd(args []string) error {
	cwd, _ := os.Getwd()
	convs := conversation.ListRecent(100, cwd)
	cfg, _ := config.LoadConfig()

	var sessions []model.Session
	for _, c := range convs {
		sessions = append(sessions, model.Session{
			ProviderID: c.Provider,
			ID:         c.ID,
			Title:      c.Title,
			Workspace:  c.Workspace,
			UpdatedAt:  c.LastModified,
		})
	}

	store := session.NewStore()
	wsList := store.GroupByWorkspace(sessions, cfg)

	if len(args) > 0 && args[0] == "--json" {
		b, _ := json.MarshalIndent(wsList, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	fmt.Printf("Active Workspaces (%d discovered):\n\n", len(wsList))
	for _, ws := range wsList {
		fmt.Printf("📁 %s\n", ws.Path)
		if len(ws.Bindings) > 0 {
			fmt.Printf("   Bindings: %+v\n", ws.Bindings)
		}
		fmt.Printf("   Sessions: %d\n\n", len(ws.Sessions))
	}
	return nil
}

func bindCmd(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: %s bind <provider>:<profile>", progName())
	}
	parts := strings.SplitN(args[0], ":", 2)
	if len(parts) != 2 {
		return fmt.Errorf("usage: %s bind <provider>:<profile>", progName())
	}
	prov, prof := parts[0], parts[1]
	cwd, _ := os.Getwd()
	if err := config.BindWorkspace(cwd, prov, prof); err != nil {
		return err
	}
	fmt.Printf("✓ Bound workspace %s to %s:%s\n", cwd, prov, prof)
	return nil
}

func unbindCmd(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: %s unbind <provider>", progName())
	}
	cwd, _ := os.Getwd()
	if err := config.UnbindWorkspace(cwd, args[0]); err != nil {
		return err
	}
	fmt.Printf("✓ Unbound provider %s from workspace %s\n", args[0], cwd)
	return nil
}

func bindingsCmd(args []string) error {
	cfg, _ := config.LoadConfig()
	if len(args) > 0 && args[0] == "--json" {
		b, _ := json.MarshalIndent(cfg.Bindings, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	if len(cfg.Bindings) == 0 {
		fmt.Println("No workspace bindings configured.")
		return nil
	}
	for ws, b := range cfg.Bindings {
		fmt.Printf("%s:\n", ws)
		for p, prof := range b {
			fmt.Printf("  • %-10s -> %s\n", p, prof)
		}
	}
	return nil
}

func explainCmd(args []string) error {
	asJSON := false
	var positional []string
	for _, a := range args {
		if a == "--json" {
			asJSON = true
			continue
		}
		positional = append(positional, a)
	}
	if len(positional) != 1 {
		return fmt.Errorf("usage: %s explain <provider> [--json]", progName())
	}
	prov := positional[0]
	cfg, _ := config.LoadConfig()
	qEng := quota.NewEngine(5 * time.Minute)
	cdTracker := cooldown.NewTracker()
	sel := scheduler.NewSelector(cfg, qEng, cdTracker)
	sel.SetSessionLoad(claude.WithBackgroundLoad(registry.DefaultRegistry().SessionLoad()))

	ps, _ := profile.List()
	var candidates []model.Profile
	accounts := make(map[string]model.AccountInfo)
	for _, p := range ps {
		if p.Provider == prov {
			candidates = append(candidates, p)
			accounts[p.Name] = profile.GetAccountInfo(prov, p.Name)
			snap := profile.GetUsageSnapshot(prov, p.Name)
			account := accounts[p.Name]
			account.Usage = snap
			accounts[p.Name] = account
		}
	}

	cwd, _ := os.Getwd()
	res, _ := sel.SelectBestProfile(context.Background(), prov, cwd, candidates, accounts, nil)
	if asJSON {
		b, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(security.Redact(string(b)))
		return nil
	}
	fmt.Print(renderSelectionExplanation(prov, res))
	return nil
}

func exportCmd(_ []string) error {
	reg := initRegistry()
	ctx := context.Background()
	detections := reg.DetectAll(ctx)
	ps, _ := profile.List()
	cfg, _ := config.LoadConfig()

	exportData := map[string]interface{}{
		"version":    buildinfo.Version,
		"os":         runtime.GOOS,
		"detections": detections,
		"profiles":   ps,
		"config":     cfg,
	}

	b, _ := json.MarshalIndent(exportData, "", "  ")
	sanitized := security.Redact(string(b))
	fmt.Println(sanitized)
	return nil
}

func issueReportCmd(_ []string) error {
	reg := initRegistry()
	ctx := context.Background()
	detections := reg.DetectAll(ctx)

	var sb strings.Builder
	sb.WriteString("### Environment Diagnostics\n\n")
	fmt.Fprintf(&sb, "- IAPro Nexus Version: `%s`\n", buildinfo.Version)
	fmt.Fprintf(&sb, "- OS: `%s`\n\n", runtime.GOOS)
	sb.WriteString("### Installed Providers\n\n")
	for id, det := range detections {
		fmt.Fprintf(&sb, "- **%s**: Installed=%v, Version=`%s`\n", id, det.Installed, det.Version)
	}
	fmt.Println(security.Redact(sb.String()))
	return nil
}

func configCmd(args []string) error {
	if len(args) == 0 || args[0] == "show" {
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}
		b, _ := json.MarshalIndent(cfg, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	if args[0] == "validate" {
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}
		issues := cfg.Validate()
		if len(issues) == 0 {
			fmt.Println("✓ " + localization.T("config.valid"))
			return nil
		}
		fmt.Println(localization.T("config.issues"))
		for _, is := range issues {
			fmt.Printf("  ⚠ %s\n", is)
		}
		return nil
	}
	if args[0] == "language" {
		if len(args) != 2 || !localization.IsSupported(args[1]) {
			return errors.New(localization.T("error.config_usage"))
		}
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}
		value := args[1]
		if value != "auto" {
			value = localization.Normalize(value)
		}
		cfg.Language = value
		if err := config.SaveConfig(cfg); err != nil {
			return err
		}
		localization.Set(localization.Resolve("", value))
		fmt.Println(localization.T("config.language_saved", map[string]any{"Language": value}))
		return nil
	}
	if args[0] == "fallback" {
		if len(args) != 2 || (args[1] != "enable" && args[1] != "disable") {
			return errors.New(localization.T("error.config_usage"))
		}
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}
		cfg.AutomaticFallback = args[1] == "enable"
		if err := config.SaveConfig(cfg); err != nil {
			return err
		}
		if cfg.AutomaticFallback {
			fmt.Println(localization.T("config.fallback_enabled"))
		} else {
			fmt.Println(localization.T("config.fallback_disabled"))
		}
		return nil
	}
	return errors.New(localization.T("error.config_usage"))
}

func inspectCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s inspect <provider> <name>", progName())
	}
	prov := args[0]
	name := ""
	if strings.Contains(prov, ":") {
		parts := strings.SplitN(prov, ":", 2)
		prov = parts[0]
		name = parts[1]
	} else if len(args) >= 2 {
		name = args[1]
	}
	info, err := profile.Inspect(prov, name)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(info, "", "  ")
	fmt.Println(string(b))
	return nil
}

func runCmd(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: %s run <provider> [profile] [--] [args...]", progName())
	}
	// Preserve the historical provider form while making the canonical Nexus
	// task form executable: nexus run "corrija a UI React". The task form
	// enters the same Flow -> AgentMatcher -> ResourceScheduler -> runtime
	// pipeline used by the control plane.
	if !isRunProviderInvocation(args) {
		if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
			fmt.Printf("usage: %s run <goal>\n       %s run <provider> [profile] [--] [args...]\n", progName(), progName())
			return nil
		}
		return runGoalCmd(args)
	}
	prov := args[0]
	prof := ""
	rest := args[1:]
	if strings.Contains(prov, ":") {
		parts := strings.SplitN(prov, ":", 2)
		prov = parts[0]
		prof = parts[1]
	} else if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") && !isCodexResume(prov, rest) {
		prof = rest[0]
		rest = rest[1:]
	}
	return executeProviderWithSmartSelection(prov, prof, trimDashDash(rest))
}

func isRunProviderInvocation(args []string) bool {
	if len(args) == 0 {
		return false
	}
	if isSupportedProvider(args[0]) {
		return true
	}
	providerID, profileName, hasProfile := strings.Cut(args[0], ":")
	return hasProfile && isSupportedProvider(providerID) && profileName != "" &&
		strings.TrimSpace(profileName) == profileName && !strings.ContainsAny(profileName, " \t\r\n")
}

func runGoalCmd(args []string) error {
	goal := strings.TrimSpace(strings.Join(args, " "))
	if goal == "" {
		return fmt.Errorf("%s", localization.T("goal.missingObjective"))
	}
	if !nexus.AdvancedFeatureEnabled("MISSIONS") {
		return fmt.Errorf("%s", localization.T("goal.autonomyDisabled"))
	}

	ctx := context.Background()
	n := nexus.Default()
	// Release the process-wide store when the command returns so SQLite does
	// not keep the data directory locked. Windows cannot remove a database
	// file that is still open.
	defer nexus.ReleaseDefault()
	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	projects, err := st.ListProjects()
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		return fmt.Errorf("%s", localization.T("goal.noProject"))
	}
	project := projects[0]
	intentDecision, decisionErr := n.DecideIntentForProject(ctx, project.ID, goal)
	if decisionErr != nil {
		return fmt.Errorf("%s: %w", localization.T("goal.decideIntent"), decisionErr)
	}
	if intentDecision.Strategy == nexus.IntentClarify {
		return fmt.Errorf("BLOCKED_NEEDS_USER: %s", strings.Join(intentDecision.BlockingQuestions, "; "))
	}
	proposal, err := n.DecomposePromptIntoFlowProposal(ctx, nexus.FlowDecompositionRequest{
		ProjectID:      project.ID,
		Goal:           goal,
		SourcePrompt:   goal,
		Simple:         intentDecision.Strategy == nexus.IntentDirect,
		DelegationMode: nexus.DelegationAuto,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", localization.T("goal.decompose"), err)
	}
	flowPlan := nexus.WorkPlanFromFlow(proposal.Flow)
	structuredFacts, err := nexus.PersistIntentDecisionFacts(flowPlan.StructuredFacts, intentDecision)
	if err != nil {
		return fmt.Errorf("%s: %w", localization.T("goal.persistIntent"), err)
	}
	plan, err := n.CreateWorkPlan(ctx, project.ID, proposal.Title, proposal.Description, flowPlan.Phases, structuredFacts)
	if err != nil {
		return fmt.Errorf("%s: %w", localization.T("goal.persistPlan"), err)
	}
	run, err := n.StartMissionRun(ctx, plan.ID, "", runner.DefaultAutonomyContract(), true)
	if err != nil {
		return fmt.Errorf("iniciar tarefa: %w", err)
	}
	requirements := nexus.ClassifyTaskRequirements(goal)
	return waitAndPrintMission(ctx, n, run, map[string]any{
		"autonomous":             true,
		"plan_id":                plan.ID,
		"project_id":             project.ID,
		"intent_decision":        intentDecision,
		"task_requirements":      requirements,
		"requires_decomposition": requirements.RequiresDecomposition,
	})
}

func resumeCmd(args []string) error {
	showAutomation := hasProviderLaunchFlag(args, "--all")
	args = removeProviderLaunchFlag(args, "--all")
	if len(args) == 0 {
		return resumeFromPicker(false, showAutomation, "", nil)
	}
	sessionID := args[0]
	if found, ok := findOtherConversation(sessionID); ok {
		if len(args) == 1 {
			return resumeConversation(found)
		}
		enterSessionWorkspace(found.Workspace)
	}
	prov := "codex"
	prof := ""
	if len(args) >= 2 {
		target := args[1]
		if strings.Contains(target, ":") {
			parts := strings.SplitN(target, ":", 2)
			prov = parts[0]
			prof = parts[1]
		} else {
			prof = target
		}
	}
	if prov == "codex" {
		return resumeCodex(prof, codexResumeRequest{target: sessionID})
	}
	return executeResume(prov, prof, sessionID, nil)
}

// resumeFromPicker lets the person choose among the conversations of every
// account, optionally only the Codex ones.
func resumeFromPicker(codexOnly, showAutomation bool, profile string, extra []string) error {
	// The picker is a full-screen TUI: check for a terminal before loading
	// history, so the raw "could not open a new TTY" never reaches the user.
	if !IsTerminal() {
		return errors.New(localization.T("resume.pickerNeedsTTY", map[string]any{
			"Sessions": progName() + " sessions",
			"Resume":   progName() + " resume",
		}))
	}
	fmt.Fprintln(os.Stderr, localization.T("resume.searching"))
	convs, err := codex.ListUnifiedResumeSessions(context.Background())
	if err != nil {
		return err
	}
	var others []conversation.Conversation
	if !codexOnly {
		if others, err = conversation.ListOtherReadOnly(context.Background()); err != nil {
			return err
		}
	}
	if !showAutomation {
		others = conversation.WithoutAutomation(others)
		convs = slices.DeleteFunc(convs, func(c codex.UnifiedResumeSession) bool {
			return c.Automation || c.UnavailableReason != "" // Nothing left on disk to open.
		})
	}
	if len(convs) == 0 && len(others) == 0 {
		fmt.Println(localization.T("resume.none"))
		return nil
	}
	rows := make([]tui.DataTableRow, 0, len(convs)+len(others))
	times := make(map[string]time.Time, len(convs)+len(others))
	local := make(map[string]bool, len(convs)+len(others))
	cwd := mustWorkingDirectory()
	for _, c := range convs {
		when := "—"
		if !c.UpdatedAt.IsZero() {
			when = c.UpdatedAt.Local().Format("2006-01-02 15:04")
		}
		status := localization.T("resume.anyAccount")
		if c.UnavailableReason != "" {
			status = c.UnavailableReason
		} else if c.Diverged {
			status = localization.T("resume.divergedStatus", map[string]any{"Profile": c.Profile})
		}
		values := []string{when, c.Account, c.Title, c.Workspace, status}
		key := "codex\x00" + c.ID
		times[key] = c.UpdatedAt
		local[key] = inCurrentProject(c.Workspace, cwd)
		rows = append(rows, tui.DataTableRow{
			Key: key, Values: values, Disabled: c.UnavailableReason != "",
			SearchText: strings.Join(append(values, c.ID), " "),
			Detail: localization.T("resume.detailAccount", map[string]any{
				"Account": c.Account, "Project": c.Workspace, "Session": c.ID, "Status": status,
			}),
		})
	}
	for _, c := range others {
		when := "—"
		if !c.LastModified.IsZero() {
			when = c.LastModified.Local().Format("2006-01-02 15:04")
		}
		key := c.Provider + "\x00" + c.ID
		times[key] = c.LastModified
		local[key] = inCurrentProject(c.Workspace, cwd)
		account := c.Profile
		if account == "" {
			account = localization.T("resume.anyAccount")
		}
		values := []string{when, strings.ToUpper(c.Provider), c.Title, c.Workspace, account}
		rows = append(rows, tui.DataTableRow{Key: key, Values: values,
			SearchText: strings.Join(append(values, c.ID, c.Profile), " "),
			Detail: localization.T("resume.detailProvider", map[string]any{
				"Provider": c.Provider, "Profile": account, "Project": c.Workspace, "Session": c.ID,
			}),
		})
	}
	// The current project comes first, then the most recent.
	sort.SliceStable(rows, func(i, j int) bool {
		if local[rows[i].Key] != local[rows[j].Key] {
			return local[rows[i].Key]
		}
		return times[rows[i].Key].After(times[rows[j].Key])
	})
	selected, err := tui.SelectDataTable(tui.DataTableOptions{
		Title: localization.T("resume.pickerTitle"), FilterPlaceholder: localization.T("resume.pickerFilter"),
		Columns: []tui.DataTableColumn{
			{Title: localization.T("resume.colWhen"), Width: 16},
			{Title: localization.T("resume.colAccount"), Width: 24},
			{Title: localization.T("resume.colTitle"), Width: 48},
			{Title: localization.T("resume.colProject"), Width: 28},
			{Title: localization.T("resume.colProfileStatus"), Width: 35},
		}, Rows: rows,
	})
	if err != nil || selected == "" {
		return err
	}
	for _, c := range convs {
		if "codex\x00"+c.ID != selected {
			continue
		}
		return openCodexConversation(c, profile, extra)
	}
	for _, c := range others {
		if c.Provider+"\x00"+c.ID == selected {
			return resumeConversation(c)
		}
	}
	return errors.New(localization.T("resume.selectionMissing"))
}

func paths() error {
	d, err := config.DataDir()
	if err != nil {
		return err
	}
	c, err := config.ConfigDir()
	if err != nil {
		return err
	}
	s, err := config.StateDir()
	if err != nil {
		return err
	}
	fmt.Println("data:  ", d)
	fmt.Println("config:", c)
	fmt.Println("state: ", s)
	return nil
}

func completionCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s completion <bash|zsh|fish|powershell>", progName())
	}
	words := strings.Join(append(completionCommands(), completionProviders()...), " ")
	flags := "--supervised --direct --lead --yolo --continue --resume"
	switch args[0] {
	case "bash":
		fmt.Printf(`_nexus_completion() {
    local cur prev opts
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    opts="%s %s"
    COMPREPLY=( $(compgen -W "${opts}" -- ${cur}) )
    return 0
}
complete -F _nexus_completion nexus
complete -F _nexus_completion ai
`, words, flags)
	case "zsh":
		entries := make([]string, 0, len(completionCommands()))
		for _, command := range completionCommands() {
			description := command
			if topic, ok := canonicalHelpTopic(command); ok {
				description = localization.T("help.cmd." + topic)
			}
			entries = append(entries, fmt.Sprintf("        '%s:%s'", command, strings.ReplaceAll(description, "'", "")))
		}
		fmt.Printf(`#compdef nexus ai
_nexus() {
    local -a commands
    commands=(
%s
    )
    _describe 'command' commands
}
_nexus "$@"
`, strings.Join(entries, "\n"))
	case "fish":
		line := strings.Join(append(completionCommands(), completionProviders()...), " ") + " " + flags
		fmt.Printf("complete -c nexus -f -a \"%s\"\ncomplete -c ai -f -a \"%s\"\n", line, line)
	case "powershell", "pwsh":
		quoted := make([]string, 0)
		for _, word := range append(completionCommands(), completionProviders()...) {
			quoted = append(quoted, "'"+word+"'")
		}
		for _, flagName := range strings.Fields(flags) {
			quoted = append(quoted, "'"+flagName+"'")
		}
		fmt.Printf(`Register-ArgumentCompleter -Native -CommandName @('nexus', 'ai') -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @(
        %s
    )
    $commands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
`, strings.Join(quoted, ", "))

	default:
		return fmt.Errorf("unsupported shell %q. Supported: bash, zsh, fish, powershell", args[0])
	}
	return nil
}
