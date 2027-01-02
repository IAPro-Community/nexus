package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/control/host"
	"github.com/IAPro-Community/nexus/internal/control/launchenv"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	controlterminal "github.com/IAPro-Community/nexus/internal/control/terminal"
	controltui "github.com/IAPro-Community/nexus/internal/control/tui"
	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	providerspec "github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/hudlink"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/promotion"
	"github.com/IAPro-Community/nexus/internal/profile"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
	"github.com/IAPro-Community/nexus/internal/service"
)

func controlCmd(args []string) error {
	if len(args) == 0 {
		target, err := controltui.RunControlTUI(context.Background())
		if err != nil {
			return err
		}
		if target != "" {
			return attachRuntime(target)
		}
		return nil
	}

	switch args[0] {
	case "ui", "tui":
		target, err := controltui.RunControlTUI(context.Background())
		if err != nil {
			return err
		}
		if target != "" {
			return attachRuntime(target)
		}
		return nil
	case "monitor":
		runtimeID := ""
		if len(args) > 1 {
			runtimeID = args[1]
		}
		return controltui.RunControlMonitor(context.Background(), runtimeID)
	case "web":
		return controlWebCmd(args[1:])
	case "help", "-h", "--help":
		controlHelp()
		return nil
	case "start":
		return controlStartCmd(args[1:])
	case "running", "list", "ls":
		return controlRunningCmd(args[1:])
	case "status":
		return controlStatusCmd(args[1:])
	case "attach":
		return controlAttachCmd(args[1:])
	case "stop":
		return controlStopCmd(args[1:])
	case "handoff":
		return controlHandoffCmd(args[1:])
	case "continue":
		return controlContinueCmd(args[1:])
	case "admission", "admissions":
		return controlAdmissionCmd(args[1:])
	case "cleanup":
		return controlCleanupCmd(args[1:])
	case "doctor":
		return controlDoctorCmd(args[1:])
	default:
		return fmt.Errorf("unknown control command %q. Run '%s control --help' for usage", args[0], progName())
	}
}

func controlHelp() {
	p := progName()
	fmt.Printf(`Nexus Control Center — Supervised Agent Runtimes

USAGE:
  %s control [subcommand] [flags]
  %s ui

SUBCOMMANDS:
  (no args)                     Open interactive Bubble Tea Control Center
  monitor [runtime-id]          Open read-only sidecar monitor (never attaches)
  start <provider> [--profile <name>] [args...]
                                Start a supervised runtime session
  running [--json]              List active managed runtimes (alias: %s ps)
  status <runtime-id> [--json]  Display runtime details
  attach <runtime-id>           Connect terminal to running session
  stop <runtime-id>             Gracefully stop a runtime
  handoff <runtime-id> <provider:profile>
                                Same-provider account handoff (Codex native session transfer)
  continue <runtime-id> --with <provider[:profile]>
                                Cross-provider context handoff (WorkCheckpoint, all providers)
  admission [--list|--verify] [--json]
                                List pending launch reservations and live containment verdicts
  admission --clear <id> [--confirm]
                                Dry-run or clear one reservation only after verified proof
  cleanup                       Clean up stale runtime records and dead sockets
  doctor [--json] [--repair]     Audit control runtime environment and drivers
  web [--port <port>] [--no-open] [--listen <ip>] [--remote]
                                Open browser-based Web Workspace OS
                                Default port: 13000 (override with NEXUS_WEB_PORT env var)
                                Serves loopback UI (nexus.localhost alias; optional /etc/hosts with NEXUS_ENABLE_HOSTS_FILE=1)
  web open                      Reopen the running Web UI from any terminal
  web url                       Print the current Web UI URL (with auth token if needed)

FLAGS:
  --json                        Output in machine-readable JSON format
  -h, --help                    Show this help message
`, p, p, p)
}

func controlWebCmd(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "open":
			return controlWebReopenCmd(false)
		case "url":
			return controlWebReopenCmd(true)
		}
	}

	options, err := parseControlWebArgs(args, os.Getenv("NEXUS_WEB_PORT"))
	if err != nil {
		return err
	}
	if options.help {
		controlWebHelp()
		return nil
	}

	if err := service.ProtectSessionsOnStart(context.Background()); err != nil {
		slog.Warn("Restarting the Nexus service may end open sessions", "error", err)
	}

	if !options.remote {
		if active, err := web.ReadLoopbackListenStateForBind(options.host, options.port); err == nil {
			fmt.Printf("Nexus web is already running at %s.\n", active.URL)
			if options.noOpen {
				return nil
			}
			// Use the vetted origin rather than a persisted launch URL so the
			// bootstrap capability stays on this local instance.
			target := strings.TrimRight(active.URL, "/") + "/"
			if active.BootstrapToken != "" {
				target += "#nexus_bootstrap=" + url.QueryEscape(active.BootstrapToken)
			}
			return web.OpenBrowser(target)
		}
	}

	core, err := NewCore(CoreConfig{
		Host:              options.host,
		Port:              options.port,
		NoOpen:            options.noOpen,
		Remote:            options.remote,
		ManagerInternal:   options.managerInternal,
		ManagerAllowCIDRs: options.managerAllowCIDRs,
	})
	if err != nil {
		return err
	}

	// The tray-resident HUD is a companion of the workspace core: started
	// together and stopped together. It is skipped for remote/LAN servers and
	// can be disabled with NEXUS_HUD_SPAWN=0.
	var hudMu sync.Mutex
	var hudProc *hudlink.Process
	stopHUDCompanion := func() {
		hudMu.Lock()
		proc := hudProc
		hudProc = nil
		hudMu.Unlock()
		if proc != nil {
			proc.Close()
		}
	}
	startHUDCompanion := func() {
		if options.remote || !isLoopbackHost(options.host) {
			return
		}
		proc, spawnErr := hudlink.Spawn()
		if spawnErr != nil {
			fmt.Fprintf(os.Stderr, "nexus web: HUD companion unavailable: %v\n", spawnErr)
			return
		}
		if proc == nil {
			return
		}
		hudMu.Lock()
		hudProc = proc
		hudMu.Unlock()
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nShutting down Nexus Control Center...")
		stopHUDCompanion()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = core.Stop(ctx)
		os.Exit(0)
	}()

	go func() {
		<-core.Ready()
		bootstrapURL := core.BootstrapURL()
		fmt.Println("=== Nexus Control Center (Web UI) ===")
		openURL := core.URL()
		if options.managerInternal {
			openURL = strings.TrimRight(openURL, "/") + "/manager"
			fmt.Printf("Manager:   %s\n", openURL)
		} else {
			fmt.Printf("URL:       %s\n", openURL)
		}
		fmt.Println("Press Ctrl+C to stop the Web Control Center.")
		fmt.Printf("Reopen from any terminal: %s web open\n", progName())
		startHUDCompanion()

		if !options.noOpen {
			time.Sleep(200 * time.Millisecond)
			if options.managerInternal {
				_ = web.OpenBrowser(openURL)
			} else {
				_ = web.OpenBrowser(bootstrapURL)
			}
		}
	}()

	runErr := core.Start(context.Background())
	stopHUDCompanion()
	return runErr
}

type controlWebOptions struct {
	port              int
	host              string
	noOpen            bool
	remote            bool
	managerInternal   bool
	managerAllowCIDRs []string
	help              bool
}

type stringListFlag []string

func (values *stringListFlag) String() string { return strings.Join(*values, ",") }
func (values *stringListFlag) Set(value string) error {
	for _, cidr := range strings.Split(value, ",") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			return errors.New("manager allow CIDR cannot be empty")
		}
		*values = append(*values, cidr)
	}
	return nil
}

func parseControlWebArgs(args []string, envPort string) (controlWebOptions, error) {
	options := controlWebOptions{port: web.DefaultPort, host: "127.0.0.1"}
	if parsed, err := strconv.Atoi(envPort); err == nil && parsed > 0 && parsed <= 65535 {
		options.port = parsed
	}

	flags := flag.NewFlagSet("web", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.IntVar(&options.port, "port", options.port, "HTTP port (0 selects an available port)")
	flags.IntVar(&options.port, "p", options.port, "HTTP port (shorthand for --port)")
	flags.StringVar(&options.host, "listen", options.host, "IP address to bind")
	flags.StringVar(&options.host, "l", options.host, "IP address to bind (shorthand for --listen)")
	flags.BoolVar(&options.noOpen, "no-open", false, "Do not open a browser automatically")
	flags.BoolVar(&options.remote, "remote", false, "Enable remote access mode")
	flags.BoolVar(&options.managerInternal, "manager-internal", false, "Enable passwordless Manager access from allowed private networks")
	flags.Var((*stringListFlag)(&options.managerAllowCIDRs), "manager-allow-cidr", "Private CIDR allowed to access /manager; repeat or use comma-separated values")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			options.help = true
			return options, nil
		}
		return controlWebOptions{}, fmt.Errorf("invalid web option: %w", err)
	}
	if flags.NArg() > 0 {
		return controlWebOptions{}, fmt.Errorf("unexpected web argument %q; run '%s web --help' for usage", flags.Arg(0), progName())
	}
	if options.port < 0 || options.port > 65535 {
		return controlWebOptions{}, fmt.Errorf("web port must be between 0 and 65535, got %d", options.port)
	}
	if strings.TrimSpace(options.host) == "" {
		return controlWebOptions{}, errors.New("web listen address cannot be empty")
	}
	if len(options.managerAllowCIDRs) > 0 && !options.managerInternal {
		return controlWebOptions{}, errors.New("--manager-allow-cidr requires --manager-internal")
	}
	if options.managerInternal {
		options.remote = true
		if _, err := web.ValidateManagerLAN(options.host, options.managerAllowCIDRs); err != nil {
			return controlWebOptions{}, err
		}
	}
	return options, nil
}

func controlWebHelp() {
	fmt.Printf(`Nexus Web Workspace OS

USAGE:
  %s web [flags]

FLAGS:
  -p, --port <port>    HTTP port; 0 selects an available port (default: %d or NEXUS_WEB_PORT)
  -l, --listen <ip>    IP address to bind (default: 127.0.0.1)
      --no-open         Do not open a browser automatically
      --remote          Enable remote access mode
      --manager-internal Enable passwordless access to the standalone Manager
      --manager-allow-cidr <CIDR[,CIDR...]>
                         Required with --manager-internal; may be repeated
                         Configure the server's private IP in --listen and the
                         client network here. Open http://<server-ip>:<port>/manager.
  -h, --help            Show this help message

ACESSO REMOTO:
  NEXUS_TUNNEL_TOKEN + NEXUS_TUNNEL_HOSTNAME
    Sobem um Cloudflare Named Tunnel e publicam um hostname fixo, o mesmo a
    cada execução. É o que mantém válido um app instalado no celular. A porta
    local precisa ser fixa, porque a regra de ingress do dashboard aponta para
    um http://localhost:<porta> específico.

  NEXUS_REMOTE_ORIGIN
    Publica um endereço privado e estável (um nome de tailnet do Tailscale ou
    um DNS interno servido por proxy confiável), por exemplo
    https://nexus.tail1234.ts.net. Nesse modo o Nexus emite o convite de
    pareamento para esse endereço sem subir o túnel do Cloudflare. A
    publicação descreve um endereço exato: mesmo esquema, hostname e porta.

ACESSO INTERNO DO MANAGER:
  --listen <IP privado do servidor> --manager-internal --manager-allow-cidr <CIDR privado>
    Abre /manager sem usuário e senha para máquinas dentro dos CIDRs informados.
    Não inicia túnel público nem Remote Connect. A página e as APIs de Manager
    ficam limitadas aos endereços de origem configurados.
`, progName(), web.DefaultPort)
}

// isLoopbackHost reports whether the resolved bind host stays on this machine,
// which the linked HUD companion requires to attach over loopback.
func isLoopbackHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "", "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

func controlWebReopenCmd(printOnly bool) error {
	state, err := web.ReadListenState()
	if err != nil {
		return fmt.Errorf("%s", localization.T("web.reopenNotRunning", map[string]any{
			"Start": progName() + " web", "Open": progName() + " web open",
		}))
	}
	target := state.BootstrapURL
	if target == "" {
		target = state.URL
	}
	if state.ManagerInternal {
		target = strings.TrimRight(state.URL, "/") + "/manager"
	}
	if !state.ManagerInternal && state.BootstrapToken != "" && !strings.Contains(target, "#nexus_bootstrap=") {
		target = strings.TrimRight(state.URL, "/") + "/#nexus_bootstrap=" + state.BootstrapToken
	}
	if printOnly {
		fmt.Println(target)
		return nil
	}
	if err := web.OpenBrowser(target); err != nil {
		fmt.Println(target)
		return fmt.Errorf("%s: %w", localization.T("web.openBrowserFailed"), err)
	}
	fmt.Printf("Opened %s\n", target)
	return nil
}

// controlHostCmd is the internal background daemon worker running as: ai __control-host --runtime <runtime-id>
func controlHostCmd(args []string) error {
	var runtimeID string
	for i := 0; i < len(args); i++ {
		if args[i] == "--runtime" && i+1 < len(args) {
			runtimeID = args[i+1]
			i++
		}
	}
	if runtimeID == "" {
		return errors.New("missing --runtime <id> parameter")
	}

	reg := registry.DefaultRegistry()
	sess, ok := reg.Get(runtimeID)
	if !ok {
		return fmt.Errorf("runtime %q not found in registry", runtimeID)
	}
	// A detached host rebuilds the provider command from the registry, so it
	// must revalidate the persisted policy instead of trusting the launch that
	// created the record.
	if err := launcher.EnsureProfileExecutable(sess.ProviderID, sess.ProfileID); err != nil {
		return err
	}

	d, err := driver.DefaultRegistry().Get(sess.ProviderID)
	if err != nil {
		return fmt.Errorf("driver not found for provider %s: %w", sess.ProviderID, err)
	}
	discoverer := launcher.DriverSessionDiscoverer(d)

	p := model.Profile{Name: sess.ProfileID, Provider: sess.ProviderID}
	launchArgs, customCommand, browserEnv, envelopeErr := launcher.ConsumeLaunchEnvelopeWithBrowser(runtimeID)
	if envelopeErr != nil {
		// Compatibility for runtimes created before private launch envelopes.
		launchArgs = sess.Args
		if len(launchArgs) == 0 {
			return fmt.Errorf("failed to consume private launch envelope: %w", envelopeErr)
		}
	}
	bin, cmdArgs, env := sess.Binary, launchArgs, sess.Env
	if !customCommand {
		bin, cmdArgs, env, err = d.BuildCommand(context.Background(), p, launchArgs)
		if err != nil {
			return fmt.Errorf("failed to build runtime command: %w", err)
		}
	}

	// Runtimes are reconstructed in a detached host from a registry that
	// intentionally strips secrets. Deliver only the short-lived browser
	// capability through the private, consumed-once launch envelope.
	if len(browserEnv) > 0 {
		env = launchenv.Merge(env, browserEnv, nil)
	}

	// Detached launches rebuild the provider command above from the private
	// envelope, so the OS sandbox wrap happens here (the launching process
	// only records the nexus.os_sandbox label). Standalone launches are
	// already wrapped by the launcher with the in-process host.
	if modeText := strings.TrimSpace(sess.Labels["nexus.os_sandbox"]); modeText != "" && !customCommand {
		mode, modeErr := launcher.ParseSandboxMode(modeText)
		if modeErr != nil || mode == launcher.SandboxNone {
			return fmt.Errorf("invalid sandbox mode %q recorded on runtime %s", modeText, runtimeID)
		}
		sandboxSpec, wrappedArgs, wrappedEnv, wrapErr := launcher.BuildSandboxWithOptions(mode, sess.Workspace, bin, cmdArgs, env, launcher.BuildSandboxOptions(mode, env))
		if wrapErr != nil {
			return fmt.Errorf("wrap provider with OS sandbox: %w", wrapErr)
		}
		defer launcher.CloseSharedHostBridges()
		if sandboxSpec.Cleanup != nil {
			defer sandboxSpec.Cleanup()
		}
		bin, cmdArgs, env = sandboxSpec.Binary, wrappedArgs, wrappedEnv
		env = append(env, launcher.SandboxEnvMarker+"="+string(mode), launcher.NetworkEnvMarker+"="+string(launcher.NetworkLoopbackOnly))
	}
	sh, err := host.NewSessionHost(host.Config{
		Session:             sess,
		Registry:            reg,
		Binary:              bin,
		Args:                cmdArgs,
		Env:                 env,
		Cwd:                 sess.Workspace,
		SessionIDDiscoverer: discoverer,
		SessionIDProver:     launcher.DriverSessionProver(d),
	})
	if err != nil {
		return fmt.Errorf("failed to create SessionHost: %w", err)
	}

	if err := sh.Start(); err != nil {
		return fmt.Errorf("failed to start SessionHost: %w", err)
	}

	// Detached hosts outlive their launching CLI: keep the resident quota
	// monitor alive here so quota-driven continuity keeps working after the
	// attach process detaches or exits. StartQuotaMonitor is idempotent, and
	// its O_EXCL lease elects a single collector across processes (attach
	// CLIs, web core, sibling hosts).
	nexus.Default().StartQuotaMonitor(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigChan
		sh.Stop()
	}()

	sh.Wait()
	return nil
}

// ensureLaunchProfileExecutable revalidates the monitoring policy of an
// explicitly selected launch profile after resolution. Automatic selection is
// revalidated by the launcher once it resolves a profile.
func ensureLaunchProfileExecutable(providerID, profileName string) error {
	return launcher.EnsureProfileExecutable(providerID, profileName)
}

// ensureHandoffTargetExecutable validates an account-handoff target spec
// ("provider:profile" or "profile") against the persisted monitoring policy.
// A spec without a provider inherits the source provider, mirroring the
// handoff service's own resolution.
func ensureHandoffTargetExecutable(sourceRuntimeID, targetSpec string) error {
	targetSpec = strings.TrimSpace(targetSpec)
	providerID := ""
	profileName := targetSpec
	if idx := strings.Index(targetSpec, ":"); idx != -1 {
		providerID = strings.TrimSpace(targetSpec[:idx])
		profileName = strings.TrimSpace(targetSpec[idx+1:])
	} else if source, ok := registry.DefaultRegistry().Get(strings.TrimSpace(sourceRuntimeID)); ok {
		providerID = source.ProviderID
	}
	if profileName == "" {
		return nil
	}
	return launcher.EnsureProfileExecutable(providerID, profileName)
}

func controlStartCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s start <provider> [--profile <name>] [args...]", progName())
	}

	providerID := args[0]
	var profileName string
	var extraArgs []string

	for i := 1; i < len(args); i++ {
		if (args[i] == "--profile" || args[i] == "-p") && i+1 < len(args) {
			profileName = args[i+1]
			i++
		} else {
			extraArgs = append(extraArgs, args[i])
		}
	}
	profileName, balanced := resolveProfileSelection(profileName)

	ctx := context.Background()

	fmt.Fprintf(os.Stderr, "⚡ [nexus] iniciando %s…\n", providerID)

	// 1. Resolve Profile using the shared explicit/best/default fallback policy.
	cwd, _ := os.Getwd()
	cfg, _ := config.LoadConfig()
	qEng := quota.NewEngine(5 * time.Minute)
	sel := scheduler.NewSelector(cfg, qEng, cooldown.NewTracker())
	sel.SetSessionLoad(claude.WithBackgroundLoad(registry.DefaultRegistry().SessionLoad()))
	allProfiles, err := profile.List()
	if err != nil {
		return err
	}
	var candidates []model.Profile
	accounts := make(map[string]model.AccountInfo)
	for _, candidate := range allProfiles {
		if candidate.Provider != providerID || candidate.Disabled {
			continue
		}
		candidates = append(candidates, candidate)
		account := profile.GetAccountInfo(providerID, candidate.Name)
		snapshot := profile.PeekUsageSnapshot(providerID, candidate.Name)
		account.Usage = snapshot
		accounts[candidate.Name] = account
	}
	if len(candidates) == 0 {
		return fmt.Errorf("no enabled profiles configured for provider %s", providerID)
	}
	// The explicitly selected profile is revalidated after resolution and
	// before any launch work. Automatic selection stays a no-op here and is
	// enforced by the launcher so a single dispatch path owns the policy.
	if err := ensureLaunchProfileExecutable(providerID, profileName); err != nil {
		return err
	}
	candidates, err = launchableProfiles(providerID, profileName, candidates)
	if err != nil {
		return err
	}

	// 2. Launch via unified RuntimeLauncher. Auto-selected profiles fall back
	// when Codex exclusive maintenance holds the TUI lock.
	sess, profileName, err := launchWithBusyFailover(
		ctx,
		launcher.Default(),
		sel,
		providerID,
		profileName,
		cwd,
		cfg.Defaults[providerID],
		candidates,
		accounts,
		launcher.LaunchOptions{Args: extraArgs},
		os.Stderr,
		cfg.AutomaticFallback,
		balanced,
	)
	if err != nil {
		if errors.Is(err, codex.ErrTUIBusy) {
			return busyProfileError(providerID, profileName)
		}
		return err
	}

	fmt.Printf("✓ Started supervised %s runtime (ID: %s, Profile: %s, Control: %s)\n",
		strings.ToUpper(providerID), sess.RuntimeID, profileName, sess.ControlLevel)
	fmt.Printf("  Connecting interactive terminal...\n\n")

	time.Sleep(50 * time.Millisecond)
	return attachRuntime(sess.RuntimeID)
}

func controlRunningCmd(args []string) error {
	jsonMode := hasFlag(args, "--json")
	reg := registry.DefaultRegistry()
	_, _ = reg.CleanupStale()
	active := reg.ListActive()

	if jsonMode {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(active)
	}

	if len(active) == 0 {
		fmt.Printf("No active supervised runtimes. Start one with: %s start <provider>\n", progName())
		return nil
	}

	fmt.Printf("%-16s %-10s %-15s %-12s %-12s %s\n", "ID", "PROVIDER", "PROFILE", "STATE", "CONTROL", "WORKSPACE")
	fmt.Println(strings.Repeat("─", 80))
	for _, s := range active {
		fmt.Printf("%-16s %-10s %-15s %-12s %-12s %s\n",
			s.RuntimeID, strings.ToUpper(s.ProviderID), s.ProfileID, s.State, s.ControlLevel, s.Workspace,
		)
	}
	return nil
}

func controlStatusCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s control status <runtime-id> [--json]", progName())
	}
	runtimeID := args[0]
	jsonMode := hasFlag(args, "--json")

	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		// Fallback to registry
		reg := registry.DefaultRegistry()
		s, ok := reg.Get(runtimeID)
		if !ok {
			return fmt.Errorf("runtime %q not found or endpoint unreachable: %w", runtimeID, err)
		}
		if jsonMode {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(s)
		}
		fmt.Printf("Runtime ID:  %s\nProvider:    %s\nProfile:     %s\nState:       %s (Host unreachable)\n", s.RuntimeID, s.ProviderID, s.ProfileID, s.State)
		return nil
	}
	defer client.Close()

	st, err := client.Status()
	if err != nil {
		return err
	}

	if jsonMode {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(st)
	}

	fmt.Printf("Runtime ID:         %s\n", st.RuntimeID)
	fmt.Printf("Provider:           %s\n", strings.ToUpper(st.ProviderID))
	fmt.Printf("Profile:            %s\n", st.ProfileID)
	if st.ProviderSessionID != "" {
		fmt.Printf("Provider Session:   %s\n", st.ProviderSessionID)
	}
	fmt.Printf("PID:                %d\n", st.PID)
	fmt.Printf("State:              %s\n", st.State)
	fmt.Printf("Control Level:      %s\n", st.ControlLevel)
	fmt.Printf("Workspace:          %s\n", st.Workspace)
	fmt.Printf("Started At:         %s\n", st.StartedAt.Format(time.RFC3339))
	if st.DroppedOutputChunks > 0 {
		fmt.Printf("Dropped Output:     %d chunks (slow consumer)\n", st.DroppedOutputChunks)
	}
	return nil
}

func controlAttachCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s attach <runtime-id>", progName())
	}
	return attachRuntime(args[0])
}

func attachRuntime(runtimeID string) error {
	return attachRuntimeWithInput(runtimeID, nil)
}

// validateAttachSessionStatus is the fail-closed process identity check shared
// by the CLI attach path. After the live host proves the exact recorded
// generation and PIDs, a row left STALE by a retired binary-fingerprint gate
// is recovered to the active state the host reports.
func validateAttachSessionStatus(reg *registry.Registry, session registry.RuntimeSession, status protocol.StatusData) error {
	if err := registry.ValidateLiveProcessIdentity(session, status); err != nil {
		if reg != nil {
			_, _ = reg.MarkStaleIfProcessIdentity(session.RuntimeID, session)
		}
		return fmt.Errorf("runtime %q changed generation/PID before attach and was rejected; recreate the session with %s codex --yolo (the old process was not terminated): %w", session.RuntimeID, progName(), err)
	}
	if session.State != registry.StateStale || reg == nil {
		return nil
	}
	hostState := registry.RuntimeState(status.State)
	if !hostState.IsActive() {
		return fmt.Errorf("runtime %q is not active (state %s); recreate the session with %s codex --yolo", session.RuntimeID, status.State, progName())
	}
	_, err := reg.RecoverStaleLiveRuntime(session.RuntimeID, session, hostState)
	if err != nil {
		return fmt.Errorf("runtime %q could not recover its live STALE state: %w", session.RuntimeID, err)
	}
	// The row may have moved on concurrently (for example a replacement
	// generation or another attachment that recovered it). Never attach to a
	// process generation that no longer matches the registry row, and never
	// mark a concurrently replaced active generation STALE from this stale
	// attach attempt.
	latest, ok := reg.Get(session.RuntimeID)
	if !ok {
		return fmt.Errorf("runtime %q disappeared before attach; recreate the session with %s codex --yolo", session.RuntimeID, progName())
	}
	if !latest.IsActive() {
		return fmt.Errorf("runtime %q is not active (state %s); recreate the session with %s codex --yolo", session.RuntimeID, latest.State, progName())
	}
	if err := registry.ValidateLiveProcessIdentity(latest, status); err != nil {
		return fmt.Errorf("runtime %q changed generation/PID before attach and was rejected; recreate the session with %s codex --yolo (the old process was not terminated): %w", session.RuntimeID, progName(), err)
	}
	return nil
}

// attachRuntimeWithInput attaches to a supervised runtime and, for
// interactive sessions, follows continuity replacements so an account handoff
// never kicks the user back to the shell mid-work. Follow rules (Input
// Integrity Gate):
//   - the replacement runtime is attached fresh: its screen streams from its
//     own ring buffer; the source history is never replayed into it;
//   - typed input is never replayed across generations: only bytes sent after
//     the new attach reach the new PTY, and each byte is delivered exactly
//     once;
//   - programmatic prompt delivery (input != nil) targets exactly one runtime
//     generation and never follows.
func attachRuntimeWithInput(runtimeID string, input func(io.Writer) error) error {
	for hop := 0; ; hop++ {
		err := attachRuntimeOnce(runtimeID, input)
		if err != nil {
			return err
		}
		if hop == 0 && input != nil {
			return nil
		}
		next, ok := waitForContinuityReplacementReg(registry.DefaultRegistry(), runtimeID, "")
		if !ok {
			return nil
		}
		fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.continuity.sessionMigrated", map[string]any{
			"Runtime": next.RuntimeID, "Provider": next.ProviderID, "Profile": next.ProfileID,
		}))
		runtimeID = next.RuntimeID
		input = nil
	}
}

func attachRuntimeOnce(runtimeID string, input func(io.Writer) error) error {
	// No compatibility gate here (retired with the maximus sync): the runtime
	// handshake below (generation/PID check) is the fail-closed attach
	// authority. Unknown IDs still fail fast with a recreate hint.
	reg := registry.DefaultRegistry()
	session, ok := reg.Get(runtimeID)
	if !ok {
		return fmt.Errorf("runtime %q not found; start a new session with: %s codex --yolo", runtimeID, progName())
	}
	previousRuntime, hadPreviousRuntime := os.LookupEnv("NEXUS_RUNTIME_ID")
	_ = os.Setenv("NEXUS_RUNTIME_ID", runtimeID)
	defer func() {
		if hadPreviousRuntime {
			_ = os.Setenv("NEXUS_RUNTIME_ID", previousRuntime)
		} else {
			_ = os.Unsetenv("NEXUS_RUNTIME_ID")
		}
	}()

	tty := controlterminal.NewTTYController(os.Stdin, os.Stdout)
	if err := tty.Enter(); err != nil {
		return err
	}
	defer func() { _ = tty.Restore() }()

	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		return fmt.Errorf("failed to attach to runtime %q: %w", runtimeID, err)
	}
	defer client.Close()

	// 1. Put user terminal into Raw Mode if stdin is a terminal
	isTerm := term.IsTerminal(int(os.Stdin.Fd()))
	defer nexusruntime.GuardInteractiveTerminalKeyboardModes(os.Stdin, os.Stdout)()
	if isTerm {
		// 2. Register window resize signal listener.
		sigChan := make(chan os.Signal, 1)
		stopResizeWatch := protocol.NotifyWinSizeChange(sigChan)
		defer stopResizeWatch()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		interruptChan := make(chan os.Signal, 1)
		signal.Notify(interruptChan, os.Interrupt)
		defer signal.Stop(interruptChan)

		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-interruptChan:
					_ = tty.Reassert()
				case <-sigChan:
					if w, h, err := term.GetSize(int(os.Stdin.Fd())); err == nil && w > 0 && h > 0 {
						go func(rows, cols int) {
							rpcClient, err := protocol.NewClient(runtimeID)
							if err == nil {
								_ = rpcClient.Resize(rows, cols)
								_ = rpcClient.Close()
							}
						}(h, w)
					}
				}
			}
		}()

		// Send initial terminal window size
		if w, h, err := term.GetSize(int(os.Stdin.Fd())); err == nil && w > 0 && h > 0 {
			_ = client.Resize(h, w)
		}
	}

	status, err := client.Status()
	if err != nil {
		_, _ = reg.MarkStaleIfProcessIdentity(runtimeID, session)
		return fmt.Errorf("runtime %q could not prove its process generation before attach: %v; recreate the session with %s codex --yolo", runtimeID, err, progName())
	}
	if err := validateAttachSessionStatus(reg, session, status); err != nil {
		return err
	}

	// 3. Send Attach command to switch connection to raw streaming
	resp, err := client.Send(protocol.CmdAttach, nil)
	if err != nil {
		return fmt.Errorf("attach failed: %w", err)
	}

	// Disable deadline after Attach RPC
	_ = client.ClearDeadline()

	rawConn := client.RawConn()
	output := nexusruntime.NewTerminalOutputScrubber(os.Stdout)
	// The SessionHost already owns input coalescing and mouse-metadata
	// filtering immediately before the provider PTY. A second timed input
	// scrubber here delayed Escape/CSI fragments twice and could turn a
	// selector arrow into a stray Escape followed by literal "[A"/"[B".
	// Preserve stdin write boundaries and ordering without a client timer.
	inputStream := nexusruntime.NewTerminalTracingWriter(rawConn, runtimeID, "cli.input")
	defer func() { _ = output.Flush() }()

	// Replay ring-buffer history through the same scrubber used for live PTY
	// output. A provider may have enabled mouse/keyboard protocols before attach;
	// replaying those DECSET sequences raw would re-enable them on the outer
	// terminal and make SGR reports leak into the provider prompt.
	var history string
	if json.Unmarshal(resp.Data, &history) == nil && history != "" {
		_, _ = output.Write([]byte(history))
	}

	// 4. Stream stdout from runtime host to user terminal
	errChan := make(chan error, 2)
	go func() {
		defer rawConn.Close()
		r := client.Reader()
		if r != nil && r.Buffered() > 0 {
			buf := make([]byte, r.Buffered())
			n, _ := r.Read(buf)
			if n > 0 {
				_, _ = output.Write(buf[:n])
			}
		}
		_, copyErr := io.Copy(output, rawConn)
		errChan <- copyErr
	}()

	// 5. Stream user stdin to runtime host
	go func() {
		defer rawConn.Close()
		if input != nil {
			errChan <- input(inputStream)
			return
		}
		stdin := io.TeeReader(os.Stdin, nexusruntime.NewTerminalTracingWriter(nil, runtimeID, "cli.stdin"))
		_, copyErr := io.Copy(inputStream, stdin)
		errChan <- copyErr
	}()

	<-errChan
	// The stream can end without Ctrl+C (provider crash, endpoint loss, or
	// disconnect). Recover before deferred restoration on every exit.
	_ = tty.Reassert()
	return nil
}

// attachInteractiveLeadRuntime keeps the Lead Agent lifecycle bound to the
// supervised session while preserving byte-transparent provider I/O. Complete
// prompt lines pass through the promotion policy; control sequences and
// bracketed paste are never interpreted as prompt text.
func attachInteractiveLeadRuntime(runtimeID string, n *nexus.Nexus, session registry.RuntimeSession, agentID string) error {
	currentID := runtimeID
	current := session
	for {
		err := attachInteractiveLeadRuntimeOnce(currentID, n, current, agentID)
		if n != nil {
			_ = n.ReleaseInteractiveLeadRuntime(context.Background(), agentID, currentID)
		}
		if err != nil {
			return err
		}
		next, ok := waitForContinuityReplacement(n, currentID, agentID)
		if !ok {
			return nil
		}
		fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.continuity.runtimeReplaced", map[string]any{
			"Old": currentID, "New": next.RuntimeID, "Provider": next.ProviderID, "Profile": next.ProfileID,
		}))
		currentID = next.RuntimeID
		current = next
	}
}

func waitForContinuityReplacement(n *nexus.Nexus, oldRuntimeID, agentID string) (registry.RuntimeSession, bool) {
	if n == nil {
		return registry.RuntimeSession{}, false
	}
	return waitForContinuityReplacementReg(n.RuntimeRegistry(), oldRuntimeID, agentID)
}

// waitForContinuityReplacementReg waits briefly for the continuity successor of
// a replaced runtime. It returns false immediately unless the source runtime is
// flagged with a pending continuity handoff, so a normal provider exit never
// delays the caller.
func waitForContinuityReplacementReg(reg *registry.Registry, oldRuntimeID, agentID string) (registry.RuntimeSession, bool) {
	if reg == nil {
		return registry.RuntimeSession{}, false
	}
	old, ok := reg.Get(oldRuntimeID)
	if !ok || old.Labels == nil || old.Labels["nexus.continuity_pending"] != "true" {
		return registry.RuntimeSession{}, false
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		for _, candidate := range reg.List() {
			if candidate.ParentRuntimeID != oldRuntimeID {
				continue
			}
			if agentID != "" && candidate.AgentID != agentID {
				continue
			}
			if candidate.Labels == nil || candidate.Labels["nexus.continuity_replaces_runtime"] != oldRuntimeID {
				continue
			}
			switch candidate.State {
			case registry.StateRunning, registry.StateWaiting, registry.StateStarting:
				return candidate, true
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return registry.RuntimeSession{}, false
}

func attachInteractiveLeadRuntimeOnce(runtimeID string, n *nexus.Nexus, session registry.RuntimeSession, agentID string) error {
	if n == nil || session.ProjectID == "" || agentID == "" {
		return attachRuntime(runtimeID)
	}
	mode := interactiveDelegationMode(session)
	// OFF disables heuristic Mission promotion. Explicit Mission requests and
	// named-provider handoffs remain user-owned in-session actions.
	return attachRuntimeWithInput(runtimeID, func(conn io.Writer) error {
		shadow := promotion.NewLineShadow()
		promoter := promotion.NewPromoter(n, session.ProviderID)
		buf := make([]byte, 1024)
		pendingASK := ""
		startMission := func(prompt string, fallbackToLead bool) {
			missionMode := mode
			if promotion.IsExplicitMissionRequest(prompt) {
				missionMode = nexus.DelegationAuto
			}
			accepted, startErr := startInteractiveDelegatedMission(n, session, agentID, prompt, missionMode)
			if startErr != nil {
				safeAdmissionFallback := fallbackToLead && accepted != nil && accepted.FallbackSafe
				if safeAdmissionFallback {
					// A heuristic promotion is disposable only when the Core
					// proved that Mission admission failed before a run existed.
					// Remove its temporary WorkPlan before returning ownership
					// to the interactive Lead.
					if strings.TrimSpace(accepted.PlanID) != "" {
						_ = n.DeleteWorkPlan(context.Background(), accepted.PlanID)
					}
					// The prompt is still present in the provider TUI because
					// Enter was held. Submit it unchanged to the Lead exactly once.
					_, _ = conn.Write([]byte("\r"))
					_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.notAdmitted", map[string]any{"Error": startErr}))
					return
				}

				// Explicit Mission requests never silently degrade to Direct.
				// The same conservative rule applies to untyped/internal start
				// failures: without a proven admission boundary, do not risk
				// duplicate side effects by submitting the prompt to the Lead.
				_, _ = conn.Write([]byte(clearLineSequence(session.ProviderID)))
				if accepted != nil && accepted.AdmissionBlocked {
					if strings.TrimSpace(accepted.PlanID) != "" {
						_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.admissionBlockedPlan", map[string]any{
							"Plan": accepted.PlanID, "Stage": accepted.AdmissionStage, "Error": startErr,
						}))
					} else {
						_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.admissionBlocked", map[string]any{
							"Stage": accepted.AdmissionStage, "Error": startErr,
						}))
					}
				} else if accepted != nil && strings.TrimSpace(accepted.AdmissionStage) != "" {
					if strings.TrimSpace(accepted.PlanID) != "" {
						_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.preparationFailedPlan", map[string]any{
							"Plan": accepted.PlanID, "Stage": accepted.AdmissionStage, "Error": startErr,
						}))
					} else {
						_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.preparationFailed", map[string]any{
							"Stage": accepted.AdmissionStage, "Error": startErr,
						}))
					}
				} else {
					_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.promotionFailed", map[string]any{"Error": startErr}))
				}
				return
			}
			_, _ = conn.Write([]byte(clearLineSequence(session.ProviderID)))
			_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.started", map[string]any{"Run": accepted.RunID}))
			go waitInteractiveDelegatedMission(n, session, agentID, prompt, accepted)
		}
		for {
			nread, err := os.Stdin.Read(buf)
			if nread > 0 {
				input := buf[:nread]
				if pendingASK != "" {
					answer := input[0]
					input = input[1:]
					switch answer {
					case 'y', 'Y', 's', 'S':
						// Confirmation makes this a user-owned Mission request:
						// admission failure must be shown, not executed as Direct.
						startMission(pendingASK, false)
					case 'n', 'N':
						_, _ = conn.Write([]byte("\r"))
					default:
						_, _ = conn.Write([]byte("\r"))
					}
					pendingASK = ""
				}
				if len(input) == 0 {
					if err != nil {
						return err
					}
					continue
				}
				event := shadow.Consume(input)
				if _, writeErr := conn.Write(event.Forward); writeErr != nil {
					return writeErr
				}
				if event.Submit {
					for _, line := range event.Submissions {
						if promotion.IsExplicitMissionRequest(line) {
							startMission(line, false)
							continue
						}
						if mode == nexus.DelegationOff {
							provider, delegate, delegateErr := n.ResolveExplicitProviderDelegate(line, session.ProviderID)
							if delegateErr != nil || !delegate {
								_, _ = conn.Write([]byte("\r"))
								continue
							}
							_, _ = conn.Write([]byte(clearLineSequence(session.ProviderID)))
							_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.delegating", map[string]any{"Target": provider}))
							go runInteractiveSingleTurnDelegate(n, session, agentID, line, provider)
							continue
						}
						// Hold Enter through both routing and Mission admission.
						// The provider receives the original line only when the
						// Lead owns it or a heuristic Mission cannot be admitted.
						decision := decideInteractiveSubmitDecision(context.Background(), promoter, session.ProjectID, line, mode)
						if decision.Action == promotion.KeepWithLead {
							_, _ = conn.Write([]byte("\r"))
							continue
						}
						if decision.Action == promotion.Delegate {
							_, _ = conn.Write([]byte(clearLineSequence(session.ProviderID)))
							_, _ = fmt.Fprintf(os.Stderr, "\r\n%s\r\n", localization.T("control.mission.delegatingImplicit", map[string]any{"Target": decision.Intent.TaskRequirements.PreferProvider}))
							go runInteractiveSingleTurnDelegate(n, session, agentID, line, decision.Intent.TaskRequirements.PreferProvider)
							continue
						}
						if decision.Action == promotion.Ask {
							_, _ = fmt.Fprint(os.Stderr, "\r\n"+localization.T("control.mission.promotePrompt"))
							pendingASK = line
							continue
						}
						startMission(line, shouldFallbackPromotionToLead(decision))
					}
				}
			}
			if err != nil {
				return err
			}
		}
	})
}

func clearLineSequence(providerID string) string {
	if provider, ok := providerspec.Get(providerID); ok && provider.ClearLine != "" {
		return provider.ClearLine
	}
	return "\x15"
}

func controlStopCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s stop <runtime-id>", progName())
	}
	runtimeID := args[0]
	if err := launcher.NewLauncher().Stop(runtimeID); err != nil {
		return err
	}
	fmt.Printf("✓ Stopped runtime %s\n", runtimeID)
	return nil
}

func controlHandoffCmd(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: %s handoff <runtime-id> <provider:profile>\n  Same-provider account handoff (e.g. Codex native session transfer)", progName())
	}
	runtimeID := args[0]
	target := args[1]
	// Revalidate the handoff target after resolution and before the handoff
	// service quiesces the origin runtime: a monitoring-only target must never
	// stop a healthy source.
	if err := ensureHandoffTargetExecutable(runtimeID, target); err != nil {
		return err
	}
	newSess, err := handoff.PerformAccountHandoff(context.Background(), runtimeID, target)
	if err != nil {
		return fmt.Errorf("account handoff failed: %w", err)
	}

	fmt.Printf("✓ Account handoff completed: %s -> %s (New Runtime: %s)\n", runtimeID, target, newSess.RuntimeID)
	return attachRuntime(newSess.RuntimeID)
}

func controlContinueCmd(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: %s continue <runtime-id> --with <provider[:profile]>\n  Cross-provider context handoff using WorkCheckpoint (supported across all providers)", progName())
	}
	runtimeID := args[0]
	var targetProvider, targetProfile string

	for i := 1; i < len(args); i++ {
		if (args[i] == "--with" || args[i] == "-w") && i+1 < len(args) {
			target := args[i+1]
			if idx := strings.Index(target, ":"); idx != -1 {
				targetProvider = target[:idx]
				targetProfile = target[idx+1:]
			} else {
				targetProvider = target
			}
			i++
		}
	}

	if targetProvider == "" {
		return errors.New("missing --with <provider[:profile]> argument")
	}
	// Revalidate an explicitly named target before the origin runtime stops.
	if strings.TrimSpace(targetProfile) != "" {
		if err := launcher.EnsureProfileExecutable(targetProvider, targetProfile); err != nil {
			return err
		}
	}

	newSess, err := handoff.PerformContextHandoff(context.Background(), runtimeID, targetProvider, targetProfile)
	if err != nil {
		return fmt.Errorf("context handoff failed: %w", err)
	}

	fmt.Printf("✓ Context handoff completed: %s -> %s:%s (New Runtime: %s)\n", runtimeID, targetProvider, targetProfile, newSess.RuntimeID)
	return attachRuntime(newSess.RuntimeID)
}

// admissionIDPattern is the durable reservation identifier format: 16 random
// bytes rendered as 32 lowercase hex characters. Validating it before touching
// state keeps a mistyped argument a usage error instead of a "not found" hunt.
var admissionIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// admissionClearID returns the reservation id named by a `--clear` invocation
// and rejects everything the command surface does not define. The id is the
// token that follows `--clear` (or the value of `--clear=<id>`), never the
// first non-flag word, so a stray positional can neither be mistaken for the
// identifier nor be silently accepted beside it.
func admissionClearID(args []string) (string, error) {
	usage := fmt.Errorf("usage: %s control admission --clear <id> [--confirm]", progName())
	id := ""
	seen := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--clear":
			if seen {
				return "", usage
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return "", usage
			}
			seen = true
			id = args[i+1]
			i++
		case strings.HasPrefix(arg, "--clear="):
			if seen {
				return "", usage
			}
			seen = true
			id = strings.TrimPrefix(arg, "--clear=")
			if id == "" {
				return "", fmt.Errorf("usage: %s control admission --clear=<id>: the id is empty\n  list the reservation ids with: %s control admission --list", progName(), progName())
			}
		case arg == "--confirm", arg == "--list", arg == "--verify", arg == "--json":
			// Flags defined by `control admission`.
		case strings.HasPrefix(arg, "-"):
			return "", fmt.Errorf("usage: %s control admission: unknown flag %q", progName(), arg)
		default:
			return "", fmt.Errorf("usage: %s control admission: unexpected argument %q", progName(), arg)
		}
	}
	if !seen {
		return "", usage
	}
	return id, nil
}

// controlAdmissionCmd inspects durable launch reservations and clears one only
// with verified proof and explicit confirmation. Listing is read-only; clearing
// re-checks the evidence against the live system under the admission lock.
func controlAdmissionCmd(args []string) error {
	jsonMode := hasFlag(args, "--json")
	verify := hasFlag(args, "--verify")
	clear := hasFlag(args, "--clear") || hasFlagPrefix(args, "--clear=")
	confirm := hasFlag(args, "--confirm")
	if clear {
		id, err := admissionClearID(args)
		if err != nil {
			return err
		}
		// Validate the hex32 form before touching durable state in either
		// `--clear <id>` or `--clear=<id>`: a malformed id is a usage error,
		// never a "not found" lookup.
		if !admissionIDPattern.MatchString(id) {
			return fmt.Errorf("usage: %s control admission --clear <id>: %q is not a reservation id (32 lowercase hex characters)\n  list the reservation ids with: %s control admission --list", progName(), id, progName())
		}
		if !confirm {
			// Dry run: re-check under the admission lock with the same rule the
			// confirmed clear applies, including a refusal by an active runtime.
			preview, err := profilepolicy.PreviewClearAdmission(id)
			if err != nil {
				return err
			}
			verdict := "releasable; pass --confirm to clear"
			if !preview.Clearable {
				verdict = "would be refused: " + preview.Reason
			}
			fmt.Printf("dry-run: admission %s proven_empty=%v active_runtime=%v clearable=%v reason=%q (%s)\n",
				id, preview.ProvenEmpty, preview.ActiveRuntime, preview.Clearable, preview.Reason, verdict)
			return nil
		}
		if err := profilepolicy.ClearAdmission(id, true); err != nil {
			return err
		}
		fmt.Printf("✓ Cleared admission %s after verified proof.\n", id)
		return nil
	}
	entries, err := profilepolicy.ListAdmissions()
	if err != nil {
		return err
	}
	if jsonMode {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(entries)
	}
	if len(entries) == 0 {
		fmt.Println("No pending launch admissions.")
		return nil
	}
	for _, entry := range entries {
		state := "blocked"
		if entry.ProvenEmpty {
			state = "releasable"
		}
		fmt.Printf("%s\t%s:%s\topaque=%v\tproven_empty=%v\t%s\t%s\n", entry.ID, entry.Provider, entry.Profile, entry.OpaqueChildren, entry.ProvenEmpty, state, entry.Reason)
		if verify {
			// --verify prints the same live verdict explicitly; the reason is
			// always computed from the live system by ListAdmissions.
			fmt.Printf("  verify: %s\n", entry.Reason)
		}
	}
	return nil
}

func controlCleanupCmd(_ []string) error {
	reg := registry.DefaultRegistry()
	cleaned, _ := reg.CleanupStale()
	reaped := launcher.ReapOrphanHosts(reg.List())
	purged, _ := reg.PurgeInactive()
	// Monitoring reservations are recovered by proving process identity, never
	// by age: a reservation is dropped only after its owner and every recorded
	// process are dead and no runtime still owns the profile.
	if err := profilepolicy.ReconcileAdmissions(); err != nil {
		fmt.Printf("! Monitoring admission reconciliation failed: %v\n", err)
	}
	fmt.Printf("✓ Cleaned up %d stale records, reaped %d orphan hosts, and purged %d inactive runtimes.\n", cleaned, reaped, purged)
	return nil
}

func controlDoctorCmd(args []string) error {
	jsonMode := hasFlag(args, "--json")
	ctx := context.Background()

	reg := registry.DefaultRegistry()
	staleCount := 0
	for _, session := range reg.List() {
		if session.State == registry.StateStale {
			staleCount++
		}
	}
	if hasFlag(args, "--repair") {
		staleCount, _ = reg.CleanupStale()
	}

	var filterProvider string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			filterProvider = strings.ToLower(a)
			break
		}
	}

	allDrivers := driver.DefaultRegistry().List()
	var drivers []driver.ControlDriver
	for _, d := range allDrivers {
		if filterProvider == "" || d.ProviderID() == filterProvider {
			drivers = append(drivers, d)
		}
	}
	type driverReport struct {
		Provider     string                       `json:"provider"`
		Installed    bool                         `json:"installed"`
		Version      string                       `json:"version,omitempty"`
		BinaryPath   string                       `json:"binary_path,omitempty"`
		ControlLevel registry.ControlLevel        `json:"control_level"`
		Capabilities driver.EffectiveCapabilities `json:"capabilities"`
		Error        string                       `json:"error,omitempty"`
	}

	var dReports []driverReport
	showAll := hasFlag(args, "--all") || hasFlag(args, "--test-mode")
	for _, d := range drivers {
		if d.ProviderID() == "fake" && !showAll {
			continue
		}
		det, _ := d.Detect(ctx)
		effCaps := d.EffectiveCaps(ctx, model.Profile{Name: "default", Provider: d.ProviderID()})
		dReports = append(dReports, driverReport{
			Provider:     d.ProviderID(),
			Installed:    det.Installed,
			Version:      det.Version,
			BinaryPath:   det.BinaryPath,
			ControlLevel: effCaps.ControlLevel,
			Capabilities: effCaps,
			Error:        det.Error,
		})
	}

	ipcMechanism := "Unix Domain Socket"
	if runtime.GOOS == "windows" {
		ipcMechanism = "Windows Named Pipe"
	}

	termMechanism := controlterminal.BackendMechanism()
	if runtime.GOOS == "windows" {
		termMechanism = "Windows ConPTY / Standard Pipes"
	}

	report := map[string]any{
		"platform": map[string]string{
			"os":       runtime.GOOS,
			"arch":     runtime.GOARCH,
			"ipc":      ipcMechanism,
			"terminal": termMechanism,
		},
		"runtimes_total":  len(reg.List()),
		"runtimes_active": len(reg.ListActive()),
		"stale_cleaned":   staleCount,
		"drivers":         dReports,
	}

	if jsonMode {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}

	fmt.Println("=== Nexus Control Runtime Doctor ===")
	fmt.Printf("Platform:         %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("IPC Transport:    %s\n", ipcMechanism)
	fmt.Printf("Terminal Engine:  %s\n", termMechanism)
	fmt.Printf("Active Runtimes:  %d\n", len(reg.ListActive()))
	fmt.Printf("Total Runtimes:   %d\n", len(reg.List()))
	fmt.Printf("Stale Cleaned:    %d\n\n", staleCount)

	fmt.Println("Provider Drivers Truthful Status:")
	for _, dr := range dReports {
		mark := "✓"
		if !dr.Installed {
			mark = "✗"
		}
		verStr := dr.Version
		if verStr == "" {
			verStr = "not installed"
		}
		fmt.Printf(" %s %-10s (Version: %-18s | Control: %-8s | Resume: %s)\n",
			mark, strings.ToUpper(dr.Provider), verStr, dr.ControlLevel, dr.Capabilities.Resume.Status)
	}

	return nil
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func hasFlagPrefix(args []string, prefix string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, prefix) {
			return true
		}
	}
	return false
}
