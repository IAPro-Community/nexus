package launcher

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/browsercontrol"
	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/host"
	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/control/launchenv"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/extensions"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

// ProjectTerminalEnv names the project terminal a process runs in.
const ProjectTerminalEnv = "NEXUS_PROJECT_TERMINAL"

// LaunchOptions defines parameters for launching a supervised AI runtime.
type LaunchOptions struct {
	RuntimeID         string
	AgentID           string
	ProjectID         string
	ProjectName       string
	Title             string
	ProviderID        string
	ProfileID         string
	AccountScope      model.AccountScope `json:"account_scope,omitempty"`
	ProviderSessionID string
	Workspace         string
	Args              []string
	Standalone        bool // If true, runs host in-process instead of spawning detached daemon
	Timeout           time.Duration
	Model             string            `json:"model,omitempty"`
	Environment       map[string]string `json:"environment,omitempty"`
	Isolation         string            `json:"isolation,omitempty"`
	Options           map[string]any    `json:"options,omitempty"`
	Labels            map[string]string `json:"labels,omitempty"`
	PathPrepend       []string          `json:"path_prepend,omitempty"`
	// Admission carries a reservation the caller already acquired for
	// ProviderID/ProfileID. It exists so a handoff can reserve the target
	// profile under the admission lock before stopping the origin runtime, and
	// then transfer that same reservation to the new runtime without opening a
	// window where the target is unreserved. When set, Launch does not admit
	// again and owns the reservation: on success it is handed off to the
	// runtime, on failure Launch releases it. The caller must not release it
	// after a successful Launch (Release is idempotent, but ownership is here).
	Admission *profilepolicy.Admission
}

// Launcher unifies supervised SessionHost spawning and handshake verification across all commands.
type Launcher struct {
	reg     *registry.Registry
	drivers *driver.Registry
}

var (
	defaultLauncherMu      sync.Mutex
	defaultLauncher        *Launcher
	defaultLauncherReg     *registry.Registry
	defaultLauncherDrivers *driver.Registry
)

// Default returns the process-wide launcher bound to the current registry
// singletons. Rebinding lazily when ResetDefaultRegistryForTest swaps the
// registry prevents a package-init capture of the user's real data directory
// before test isolation env is applied.
func Default() *Launcher {
	reg := registry.DefaultRegistry()
	drivers := driver.DefaultRegistry()
	defaultLauncherMu.Lock()
	defer defaultLauncherMu.Unlock()
	if defaultLauncher == nil || defaultLauncherReg != reg || defaultLauncherDrivers != drivers {
		defaultLauncher = &Launcher{reg: reg, drivers: drivers}
		defaultLauncherReg = reg
		defaultLauncherDrivers = drivers
	}
	return defaultLauncher
}

func NewLauncher() *Launcher {
	return &Launcher{
		reg:     registry.DefaultRegistry(),
		drivers: driver.DefaultRegistry(),
	}
}

func traceCaptureShellLaunchStage(stage string) {
	if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
		slog.Info("nexus_docs_capture_launcher_shell_stage=" + stage)
	}
}

// DriverSessionDiscoverer resolves the optional session-id discovery hook for
// a driver. Terminal-only drivers (Codex) may need to read the provider's own
// session store; drivers without discovery return nil and the host falls back
// to structured provider session ids. Exported because detached host daemons
// reconstruct their SessionHost in the app layer.
func DriverSessionDiscoverer(d driver.ControlDriver) host.SessionIDDiscovererFunc {
	discoverer, ok := d.(driver.SessionIDDiscoverer)
	if !ok {
		return nil
	}
	return func(ctx context.Context, session registry.RuntimeSession, startedAt time.Time) (string, error) {
		return discoverer.DiscoverSessionID(ctx, model.Profile{Name: session.ProfileID, Provider: session.ProviderID}, session.Workspace, startedAt)
	}
}

// DriverSessionProver resolves the optional process-bound session proof of a
// driver, or nil when it cannot prove anything.
func DriverSessionProver(d driver.ControlDriver) host.SessionIDProverFunc {
	prover, ok := d.(driver.SessionIDProver)
	if !ok {
		return nil
	}
	return func(ctx context.Context, session registry.RuntimeSession) (string, error) {
		return prover.ProveSessionID(ctx, model.Profile{Name: session.ProfileID, Provider: session.ProviderID}, session.PID)
	}
}

// EnsureProfileExecutable revalidates the persisted per-profile monitoring
// policy for an already resolved provider/profile pair. Callers that resolve a
// profile before starting a process (or before stopping the origin runtime of a
// handoff) must use this instead of assuming an earlier read is still valid.
// Read-only quota queries never call it.
func EnsureProfileExecutable(providerID, profileID string) error {
	if strings.TrimSpace(providerID) == "" || strings.TrimSpace(profileID) == "" {
		return nil
	}
	if err := profilepolicy.CheckExecution(providerID, profileID); err != nil {
		return fmt.Errorf("profile %s:%s cannot start work: %w", providerID, profileID, err)
	}
	return nil
}

// Launch allocates, starts, and verifies a supervised runtime.
func (l *Launcher) Launch(ctx context.Context, opts LaunchOptions) (*registry.RuntimeSession, error) {
	var admission *profilepolicy.Admission
	switch {
	case opts.Admission != nil:
		// Adopted reservation: the caller reserved the profile before some
		// irreversible step (stopping the origin runtime of a handoff), so this
		// launch must not admit again or drop it before the runtime owns it.
		if strings.TrimSpace(opts.ProviderID) == "" || strings.TrimSpace(opts.ProfileID) == "" {
			return nil, fmt.Errorf("adopted admission requires provider and profile")
		}
		if !opts.Admission.Matches(opts.ProviderID, opts.ProfileID) {
			return nil, fmt.Errorf("adopted admission does not match profile %s:%s", opts.ProviderID, opts.ProfileID)
		}
		pending, err := opts.Admission.Pending()
		if err != nil {
			return nil, fmt.Errorf("profile %s:%s cannot adopt admission: %w", opts.ProviderID, opts.ProfileID, err)
		}
		if !pending {
			return nil, fmt.Errorf("profile %s:%s admission is no longer reserved", opts.ProviderID, opts.ProfileID)
		}
		admission = opts.Admission
	case strings.TrimSpace(opts.ProviderID) != "" && strings.TrimSpace(opts.ProfileID) != "":
		if err := EnsureProfileExecutable(opts.ProviderID, opts.ProfileID); err != nil {
			return nil, err
		}
		extensions.Prepare(ctx, opts.ProviderID, opts.ProfileID)
		var admitErr error
		admission, admitErr = profilepolicy.AdmitExecution(opts.ProviderID, opts.ProfileID)
		if admitErr != nil {
			return nil, fmt.Errorf("profile %s:%s cannot start work: %w", opts.ProviderID, opts.ProfileID, admitErr)
		}
	}
	if admission != nil && !opts.AccountScope.Verifiable() {
		// The reservation captured the account generation under the admission
		// lock. Real callers (mission execution, config handoff) leave
		// AccountScope empty, so relying on the caller-supplied field would make
		// the runtime row look like a foreign generation and reject a second
		// launch of the very same profile and generation.
		if captured, ok := admission.CapturedScope(); ok {
			opts.AccountScope = captured
		}
	}
	admissionHandedOff := false
	// retainAdmission is set once a child may exist that the launcher could not
	// bind to a durable identity. Releasing the reservation then would hand the
	// profile to monitoring while an orphaned provider may still be writing, so
	// the record stays for reconciliation to clear after proving process death.
	retainAdmission := false
	defer func() {
		if admission != nil && !admissionHandedOff && !retainAdmission {
			_ = admission.Release()
		}
	}()
	captureShell := strings.EqualFold(opts.ProviderID, "shell")
	if captureShell {
		traceCaptureShellLaunchStage("start")
	}
	if opts.RuntimeID == "" {
		opts.RuntimeID = fmt.Sprintf("%s-%s", opts.ProviderID, ids.NewRuntimeID())
	}
	if opts.Workspace == "" {
		if strings.TrimSpace(opts.ProjectID) != "" {
			return nil, fmt.Errorf("project runtime requires an explicit workspace (refusing server CWD fallback)")
		}
		cwd, _ := os.Getwd()
		opts.Workspace = cwd
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}
	cleanupOrphanLaunchEnvelopes(10 * time.Minute)
	if captureShell {
		traceCaptureShellLaunchStage("orphan-cleanup-done")
	}

	if captureShell {
		traceCaptureShellLaunchStage("driver-lookup-start")
	}
	d, err := l.drivers.Get(opts.ProviderID)
	if captureShell {
		traceCaptureShellLaunchStage("driver-lookup-finished")
	}
	if err != nil {
		return nil, fmt.Errorf("unknown driver for provider %q: %w", opts.ProviderID, err)
	}

	prof := model.Profile{
		Provider: opts.ProviderID,
		Name:     opts.ProfileID,
	}

	launchModel := opts.Model
	if strings.EqualFold(strings.TrimSpace(opts.ProviderID), "agy") && strings.TrimSpace(launchModel) == "" {
		quotaEngine := quota.NewEngine(quota.DefaultTTL)
		var cachedUsage model.UsageSnapshot
		if opts.AccountScope.Verifiable() {
			cachedUsage, _ = quotaEngine.GetCachedUsageForScope(opts.AccountScope)
		}
		if !quotaEngine.Trustworthy(cachedUsage) {
			cachedUsage.Windows = nil
		}
		launchModel = driver.ResolveLaunchModel(opts.ProviderID, launchModel, cachedUsage)
	}
	if captureShell {
		traceCaptureShellLaunchStage("launch-config-start")
	}
	protocolMode, _ := opts.Options["agent_protocol"].(string)
	if protocolMode != "" {
		if os.Getenv("NEXUS_EXPERIMENTAL_HARNESSES") != "1" {
			return nil, fmt.Errorf("structured agent protocol requires NEXUS_EXPERIMENTAL_HARNESSES=1")
		}
		if launchModel != "" || len(opts.Args) != 0 {
			return nil, fmt.Errorf("structured agent protocol requires no unverified model override or interactive arguments")
		}
		if template, _ := opts.Options["command_template"].(string); template != "" {
			return nil, fmt.Errorf("structured protocol cannot use remote command_template")
		}
	}
	configuredArgs, err := driver.ApplyLaunchConfiguration(opts.ProviderID, launchModel, opts.Options, opts.Args)
	if captureShell {
		traceCaptureShellLaunchStage("launch-config-finished")
	}
	if err != nil {
		return nil, fmt.Errorf("invalid launch configuration for %s:%s: %w", opts.ProviderID, opts.ProfileID, err)
	}
	var bin string
	var extraArgs []string
	var env []string
	customCommand := false

	if template, ok := opts.Options["command_template"].(string); ok && strings.TrimSpace(template) != "" {
		// A custom target owns provider installation/isolation on the far side
		// (Docker/VPN, WSL, SSH, wrapper, etc.). Do not require the logical
		// provider binary to exist on the Nexus host before resolving the
		// wrapper command.
		profileHome := ""
		if value, ok := opts.Options["target_profile_home"].(string); ok {
			profileHome = strings.TrimSpace(value)
		}
		targetWorkspace := ""
		if value, ok := opts.Options["target_workspace"].(string); ok {
			targetWorkspace = strings.TrimSpace(value)
		}
		bin, extraArgs, err = ResolveCommandTemplateContext(template, CommandTemplateContext{
			Cwd:         opts.Workspace,
			TargetCwd:   targetWorkspace,
			Args:        configuredArgs,
			Provider:    opts.ProviderID,
			Profile:     opts.ProfileID,
			ProfileHome: profileHome,
		})
		if err != nil {
			return nil, fmt.Errorf("invalid command template: %w", err)
		}
		customBaseEnv := append([]string(nil), os.Environ()...)
		customBaseEnv = append(customBaseEnv,
			"AI_PROVIDER="+opts.ProviderID,
			"AI_PROFILE="+opts.ProfileID,
		)
		env = launchenv.Merge(customBaseEnv, opts.Environment, opts.PathPrepend)
		customCommand = true
	} else {
		if captureShell {
			traceCaptureShellLaunchStage("build-command-start")
		}
		if protocolMode != "" {
			bin, extraArgs, env, err = driver.BuildWireCommand(ctx, d, prof, protocolMode, configuredArgs)
		} else {
			bin, extraArgs, env, err = d.BuildCommand(ctx, prof, configuredArgs)
		}
		if captureShell {
			traceCaptureShellLaunchStage("build-command-finished")
		}
		if err != nil {
			return nil, fmt.Errorf("failed to build command for %s:%s: %w", opts.ProviderID, opts.ProfileID, err)
		}
		env = launchenv.Merge(env, opts.Environment, opts.PathPrepend)
	}
	if captureShell {
		traceCaptureShellLaunchStage("command-built")
	}
	// Browser capability provisioning is central, never per-model. Custom
	// remote command templates are deliberately excluded because local
	// loopback is not necessarily reachable from Docker/SSH targets.
	if !customCommand && protocolMode == "" {
		// Browser support is additive; a missing provider MCP helper must
		// never prevent an otherwise valid agent runtime from starting.
		priorArgs := append([]string(nil), extraArgs...)
		priorEnv := append([]string(nil), env...)
		extraArgs, env, err = configureBrowserMCP(opts, env, extraArgs)
		if err != nil {
			slog.Warn("Nexus Browser capability unavailable", "provider", opts.ProviderID, "error", err)
			extraArgs, env = priorArgs, priorEnv
		}
	}
	if opts.Workspace != "" && !customCommand {
		info, statErr := os.Stat(opts.Workspace)
		if statErr != nil {
			return nil, fmt.Errorf("workspace directory %q does not exist: %w", opts.Workspace, statErr)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("workspace path %q is not a directory", opts.Workspace)
		}
	}

	sandboxMode := ProviderSandboxMode(opts.Options)
	sandboxOptions := SandboxOptions{}
	if sandboxMode != SandboxNone {
		if customCommand || protocolMode != "" {
			return nil, fmt.Errorf("OS sandbox is only supported for local provider launches")
		}
		if err := EnsureSandboxAvailable(sandboxMode); err != nil {
			return nil, fmt.Errorf("sandbox %s unavailable: %w", sandboxMode, err)
		}
		if opts.Standalone {
			sandboxOptions = buildSandboxOptions(sandboxMode, env)
		}
	}

	resolved, err := runtime.ResolveCommand(bin)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve executable for %s:%s: %w", opts.ProviderID, opts.ProfileID, err)
	}
	bin = resolved.LauncherPath
	extraArgs = append(append([]string(nil), resolved.PrefixArgs...), extraArgs...)
	if sandboxMode != SandboxNone && opts.Standalone {
		// Wrap the provider command with the OS sandbox (bwrap / sandbox-exec).
		// The provider binary + args become the sandboxed payload; the wrapper
		// binary becomes the launched command. A marker in the environment
		// records that the turn ran under an OS boundary. Detached launches
		// keep the RAW provider argv in the private envelope (the detached
		// host rebuilds the command via the driver and wraps it there, guided
		// by the nexus.os_sandbox label below); wrapping here as well would
		// feed bwrap flags to the provider binary.
		sandboxSpec, wrappedArgs, wrappedEnv, sandboxErr := BuildSandboxWithOptions(sandboxMode, opts.Workspace, bin, extraArgs, env, sandboxOptions)
		if sandboxErr != nil {
			return nil, fmt.Errorf("wrap provider with OS sandbox: %w", sandboxErr)
		}
		bin = sandboxSpec.Binary
		extraArgs = wrappedArgs
		env = wrappedEnv
		env = append(env, SandboxEnvMarker+"="+string(sandboxMode), NetworkEnvMarker+"="+string(NetworkLoopbackOnly))
	}
	if opts.ProviderID == "shell" && opts.ProjectID != "" {
		// Lets an agent typed into this terminal say where it was opened.
		env = append(env, ProjectTerminalEnv+"="+opts.RuntimeID)
	}
	if captureShell {
		traceCaptureShellLaunchStage("command-resolved")
	}

	if captureShell {
		traceCaptureShellLaunchStage("runtime-metadata-start")
	}
	title := opts.Title
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("%s (%s)", strings.ToUpper(opts.ProviderID), opts.ProfileID)
	}
	hostBinaryPath, _ := os.Executable()
	hostBinaryFingerprint, _ := registry.BinaryFingerprint(hostBinaryPath)
	providerBinaryFingerprint, _ := registry.BinaryFingerprint(bin)
	if captureShell {
		traceCaptureShellLaunchStage("runtime-metadata-finished")
	}

	sessionLabels := cloneLabels(opts.Labels)
	if sandboxMode != SandboxNone {
		if sessionLabels == nil {
			sessionLabels = map[string]string{}
		}
		sessionLabels["nexus.os_sandbox"] = string(sandboxMode)
	}
	if protocolMode != "" {
		if sessionLabels == nil {
			sessionLabels = map[string]string{}
		}
		sessionLabels["nexus.agent_protocol"] = protocolMode
	}
	if customCommand {
		if sessionLabels == nil {
			sessionLabels = map[string]string{}
		}
		sessionLabels["nexus.execution_adapter"] = "command_template"
		if targetKind, ok := opts.Options["target_kind"].(string); ok && strings.TrimSpace(targetKind) != "" {
			sessionLabels["nexus.target_kind"] = strings.ToLower(strings.TrimSpace(targetKind))
		} else {
			sessionLabels["nexus.target_kind"] = "custom"
		}
	}

	// Detached hosts consume arguments through a one-time private envelope;
	// standalone hosts can keep them in memory without registry persistence.
	registryArgs := append([]string(nil), extraArgs...)
	if !opts.Standalone {
		registryArgs = nil
	}
	sess := registry.RuntimeSession{
		RuntimeID:                 opts.RuntimeID,
		AgentID:                   opts.AgentID,
		ProjectID:                 opts.ProjectID,
		ProjectName:               opts.ProjectName,
		Title:                     title,
		ProviderID:                opts.ProviderID,
		ProfileID:                 opts.ProfileID,
		AccountScope:              opts.AccountScope,
		ProviderSessionID:         opts.ProviderSessionID,
		Model:                     launchModel,
		Workspace:                 opts.Workspace,
		Binary:                    bin,
		HostBinaryPath:            hostBinaryPath,
		HostBinaryFingerprint:     hostBinaryFingerprint,
		ProviderBinaryPath:        bin,
		ProviderBinaryFingerprint: providerBinaryFingerprint,
		Args:                      registryArgs,
		Env:                       env,
		State:                     registry.StateStarting,
		ControlLevel:              d.EffectiveCaps(ctx, prof).ControlLevel,
		ControlEndpoint:           protocol.EndpointPath(opts.RuntimeID),
		StartedAt:                 time.Now(),
		MachineID:                 registry.LocalMachineID(),
		Location:                  "local",
		Transport:                 "ipc",
		Labels:                    sessionLabels,
	}

	if protocolMode != "" {
		sess.ControlLevel = registry.ControlLevelEvents
	}
	if captureShell {
		traceCaptureShellLaunchStage("session-register-start")
	}
	if err := l.reg.Register(sess); err != nil {
		return nil, fmt.Errorf("failed to register runtime session: %w", err)
	}
	if captureShell {
		traceCaptureShellLaunchStage("session-register-finished")
		traceCaptureShellLaunchStage("session-registered")
	}
	var supervisedHost *host.SessionHost
	var detachedProcess *os.Process
	cleanupFailedLaunch := func() {
		// Preserve the last durable evidence before deleting the runtime row.
		// A failed handshake can leave a provider child behind, and the row is
		// the only place its identity was recorded. When no child identity
		// exists at all, nothing could have outlived the launch and the caller's
		// reservation is released normally after cleanup.
		if admission != nil {
			if row, ok := l.reg.Get(opts.RuntimeID); ok && (row.PID > 0 || row.HostPID > 0) {
				_ = admission.RecordProcess(row.RuntimeID, row.HostPID, row.HostGeneration, row.PID, row.ProviderGeneration)
				retainAdmission = true
			}
		}
		if captureShell {
			traceCaptureShellLaunchStage("cleanup-start")
			traceCaptureShellLaunchStage("cleanup-envelope-remove-start")
		}
		removeLaunchEnvelope(opts.RuntimeID)
		browsercontrol.RevokeRuntimeCapability(opts.RuntimeID)
		if captureShell {
			traceCaptureShellLaunchStage("cleanup-envelope-remove-finished")
		}
		if supervisedHost != nil {
			if captureShell {
				traceCaptureShellLaunchStage("cleanup-supervised-terminate-start")
			}
			_ = supervisedHost.Terminate()
			if captureShell {
				traceCaptureShellLaunchStage("cleanup-supervised-terminate-finished")
			}
		}
		if detachedProcess != nil {
			// Ask the host to terminate its provider first when its endpoint is
			// already reachable; killing only the detached host can orphan the
			// provider process on some platforms.
			cleanupCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			if captureShell {
				traceCaptureShellLaunchStage("cleanup-protocol-dial-start")
			}
			client, clientErr := protocol.NewClient(opts.RuntimeID)
			if captureShell {
				if clientErr == nil {
					traceCaptureShellLaunchStage("cleanup-protocol-dial-connected")
				} else {
					traceCaptureShellLaunchStage("cleanup-protocol-dial-failed")
				}
			}
			if clientErr == nil {
				if captureShell {
					traceCaptureShellLaunchStage("cleanup-protocol-terminate-start")
				}
				_, _ = client.SendContext(cleanupCtx, protocol.CmdTerminate, nil)
				if captureShell {
					traceCaptureShellLaunchStage("cleanup-protocol-terminate-finished")
					traceCaptureShellLaunchStage("cleanup-protocol-close-start")
				}
				_ = client.Close()
				if captureShell {
					traceCaptureShellLaunchStage("cleanup-protocol-close-finished")
				}
			}
			cancel()
			if captureShell {
				traceCaptureShellLaunchStage("cleanup-protocol-finished")
				traceCaptureShellLaunchStage("cleanup-host-kill-start")
			}
			_ = detachedProcess.Kill()
			if captureShell {
				traceCaptureShellLaunchStage("cleanup-host-kill-finished")
				traceCaptureShellLaunchStage("cleanup-host-wait-start")
			}
			_, _ = detachedProcess.Wait()
			if captureShell {
				traceCaptureShellLaunchStage("cleanup-host-wait-finished")
			}
		}
		if captureShell {
			traceCaptureShellLaunchStage("cleanup-endpoint-remove-start")
		}
		_ = os.Remove(protocol.EndpointPath(opts.RuntimeID))
		if captureShell {
			traceCaptureShellLaunchStage("cleanup-endpoint-remove-finished")
			traceCaptureShellLaunchStage("cleanup-registry-delete-start")
		}
		_ = l.reg.Delete(opts.RuntimeID)
		if captureShell {
			traceCaptureShellLaunchStage("cleanup-registry-delete-finished")
		}
	}

	if opts.Standalone {
		sh, err := host.NewSessionHost(host.Config{
			Session:             sess,
			Registry:            l.reg,
			Binary:              bin,
			Args:                extraArgs,
			Env:                 env,
			Cwd:                 opts.Workspace,
			InitialRows:         24,
			InitialCols:         80,
			SessionIDDiscoverer: DriverSessionDiscoverer(d),
			SessionIDProver:     DriverSessionProver(d),
		})
		if err != nil {
			cleanupFailedLaunch()
			return nil, fmt.Errorf("failed to initialize SessionHost: %w", err)
		}
		supervisedHost = sh
		if err := sh.Start(); err != nil {
			cleanupFailedLaunch()
			return nil, fmt.Errorf("failed to start SessionHost: %w", err)
		}
	} else {
		if err := createLaunchEnvelopeWithBrowser(opts.RuntimeID, extraArgs, customCommand, env); err != nil {
			_ = l.reg.UpdateState(opts.RuntimeID, registry.StateFailed)
			return nil, fmt.Errorf("failed to create private launch envelope: %w", err)
		}
		selfExe, err := os.Executable()
		if err != nil {
			selfExe = "ai"
		}
		detachedProcess, err = SpawnDetachedHost(selfExe, opts.RuntimeID)
		if err != nil {
			cleanupFailedLaunch()
			return nil, fmt.Errorf("failed to spawn detached SessionHost daemon: %w", err)
		}
		sess.HostPID = detachedProcess.Pid
		_ = l.reg.Register(sess)
		if captureShell {
			traceCaptureShellLaunchStage("host-spawned")
		}
	}

	// Handshake: wait for IPC endpoint to be active and responsive.
	// Detached hosts that fail during Start (e.g. Codex TUI lease busy) exit
	// immediately; fail fast from the host log instead of waiting the full timeout.
	if captureShell {
		traceCaptureShellLaunchStage("handshake-start")
	}
	status, err := waitForRuntimeHandshake(ctx, opts.RuntimeID, detachedProcess, opts.Timeout)
	if err != nil {
		if captureShell {
			traceCaptureShellLaunchStage("handshake-failed")
		}
		fault := registry.StartupFaultIPCTimeout
		if isEarlyHostExit(err) {
			fault = registry.StartupFaultProcessSupervision
		}
		_ = l.reg.UpdateStartupStage(opts.RuntimeID, registry.StartupProviderStarting, fault)
		cleanupFailedLaunch()
		if captureShell {
			traceCaptureShellLaunchStage("handshake-cleanup-finished")
		}
		return nil, fmt.Errorf("runtime handshake failed for %s: %w", opts.RuntimeID, err)
	}

	if captureShell {
		traceCaptureShellLaunchStage("handshake-ready")
		traceCaptureShellLaunchStage("status-ready")
	}

	// SessionHost assigns the authoritative process identity during Start and
	// exposes it through the status handshake. Copy it back before the final
	// registry write; otherwise this launcher-owned snapshot can replace the
	// host's non-zero generation with the zero value from launch time.
	sess.PID = status.PID
	sess.ProviderGeneration = status.ProviderGeneration
	sess.HostPID = status.HostPID
	sess.HostGeneration = status.HostGeneration
	if status.HostBinaryPath != "" {
		sess.HostBinaryPath = status.HostBinaryPath
	}
	if status.HostBinaryFingerprint != "" {
		sess.HostBinaryFingerprint = status.HostBinaryFingerprint
	}
	if status.ProviderBinaryPath != "" {
		sess.ProviderBinaryPath = status.ProviderBinaryPath
	}
	if status.ProviderBinaryFingerprint != "" {
		sess.ProviderBinaryFingerprint = status.ProviderBinaryFingerprint
	}
	sess.State = registry.StateRunning
	_ = l.reg.Register(sess)
	if captureShell {
		traceCaptureShellLaunchStage("status-ready")
	}
	if admission != nil {
		if err := admission.RecordProcess(sess.RuntimeID, sess.HostPID, sess.HostGeneration, sess.PID, sess.ProviderGeneration); err != nil {
			// The provider may already be running. Stop it, and keep the
			// reservation instead of releasing it: a failed record proves
			// nothing about the child's death.
			_ = l.Stop(opts.RuntimeID)
			retainAdmission = true
			return nil, fmt.Errorf("record launch admission processes: %w", err)
		}
		if err := admission.HandOffToRuntime(sess.RuntimeID); err != nil {
			// The runtime is active and traceable; the residual reservation is
			// reconciled once the recorded processes are proven gone. Never drop
			// it here: that would reopen the race while the runtime is alive.
			slog.Warn("monitoring admission handoff deferred", "runtime", sess.RuntimeID, "profile", fmt.Sprintf("%s:%s", opts.ProviderID, opts.ProfileID), "error", err)
		}
		admissionHandedOff = true
	}

	return &sess, nil
}

// Stop requests a graceful protocol stop, then force-kills only process
// identities that can be proven to belong to this runtime generation.
func (l *Launcher) Stop(runtimeID string) error {
	// Revocation is immediate even if a child process takes time to stop.
	browsercontrol.RevokeRuntimeCapability(runtimeID)
	sess, ok := l.reg.Get(runtimeID)
	var protocolErr error
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		protocolErr = err
	} else {
		protocolErr = client.Stop()
		_ = client.Close()
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !sessionProcessAlive(sess, ok) {
			if protocolErr != nil && ok {
				_ = os.Remove(protocol.EndpointPath(runtimeID))
				_ = l.reg.UpdateState(runtimeID, registry.StateStale)
			}
			return protocolErr
		}
		time.Sleep(50 * time.Millisecond)
		sess, ok = l.reg.Get(runtimeID)
	}

	killErr := forceKillSession(runtimeID, sess, ok)
	_ = l.reg.UpdateState(runtimeID, registry.StateFailed)
	if killErr != nil {
		if protocolErr != nil {
			return fmt.Errorf("runtime %s stop failed (%v) and force-stop was rejected: %w", runtimeID, protocolErr, killErr)
		}
		return fmt.Errorf("runtime %s force-stop was rejected: %w", runtimeID, killErr)
	}
	if protocolErr != nil {
		return fmt.Errorf("force-stopped runtime %s after stop failure: %w", runtimeID, protocolErr)
	}
	return fmt.Errorf("force-stopped runtime %s after stop timeout", runtimeID)
}

func validatedRuntimeProcessPID(pid int, generation int64, label string) (int, error) {
	currentPID := os.Getpid()
	if pid <= 0 || pid == currentPID {
		return 0, nil
	}
	if generation <= 0 {
		if registry.IsProcessAlive(pid) {
			return 0, fmt.Errorf("%s PID %d is live but has no generation token", label, pid)
		}
		return 0, nil
	}
	if registry.IsProcessAliveWithGeneration(pid, generation) {
		return pid, nil
	}
	if registry.IsProcessAlive(pid) {
		return 0, fmt.Errorf("%s PID %d is live but does not match the recorded generation", label, pid)
	}
	return 0, nil
}

func forceKillSession(runtimeID string, sess registry.RuntimeSession, ok bool) error {
	if !ok {
		_ = os.Remove(protocol.EndpointPath(runtimeID))
		return nil
	}

	providerPID, providerErr := validatedRuntimeProcessPID(sess.PID, sess.ProviderGeneration, "provider")
	hostPID, hostErr := validatedRuntimeProcessPID(sess.HostPID, sess.HostGeneration, "SessionHost")
	if providerErr != nil || hostErr != nil {
		if providerErr != nil && hostErr != nil {
			return fmt.Errorf("%v; %v", providerErr, hostErr)
		}
		if providerErr != nil {
			return providerErr
		}
		return hostErr
	}

	// Kill the provider first while both identities are still verified. The
	// SessionHost is then terminated; on Windows its Job Object is an additional
	// child-cleanup barrier.
	if providerPID > 0 {
		KillProcess(providerPID)
	}
	if hostPID > 0 {
		KillProcess(hostPID)
	}
	_ = os.Remove(protocol.EndpointPath(runtimeID))
	return nil
}

func sessionProcessAlive(sess registry.RuntimeSession, ok bool) bool {
	if !ok {
		return false
	}
	currentPID := os.Getpid()
	// Raw liveness is sufficient for the wait barrier only. Destructive actions
	// are guarded by validatedRuntimeProcessPID before any signal is sent.
	if sess.PID > 0 && sess.PID != currentPID && registry.IsProcessAlive(sess.PID) {
		return true
	}
	if sess.HostPID > 0 && sess.HostPID != currentPID && registry.IsProcessAlive(sess.HostPID) {
		return true
	}
	return false
}

func cloneLabels(labels map[string]string) map[string]string {
	if len(labels) == 0 {
		return nil
	}
	out := make(map[string]string, len(labels))
	for key, value := range labels {
		out[key] = value
	}
	return out
}
