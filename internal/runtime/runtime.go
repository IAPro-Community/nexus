package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	stdruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/term"

	sdkprocess "github.com/IAPro-Community/IAPro-SDK/providers/process"
	sdkruntime "github.com/IAPro-Community/IAPro-SDK/runtime"

	controlterminal "github.com/IAPro-Community/nexus/internal/control/terminal"
	"github.com/IAPro-Community/nexus/internal/core/classifier"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/executil"
)

// terminalKeyboardModeReset disables optional terminal input protocols that
// can remain enabled after an interrupted TUI session. Those protocols make
// normal keys arrive as CSI text in terminal emulators that do not fully
// negotiate them (notably embedded VS Code terminals).
// The reset also leaves application cursor/keypad mode. Without DECCKM being
// cleared, a TTY recovered after Ctrl+C can keep emitting SS3 arrow reports
// (ESC O A/B), which older or embedded terminal bridges render as literal
// characters in the provider prompt. It also resets all mouse tracking modes
// (?1000, ?1002, ?1003, ?1005, ?1006, ?1007, ?1015) to prevent motion reports from leaking.
const terminalKeyboardModeReset = "\x1b[<u\x1b[>4;0m\x1b[?1l\x1b>\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1004l\x1b[?1005l\x1b[?1006l\x1b[?1007l\x1b[?1015l\x1b[?2004l"

func writeTerminalKeyboardModeReset(out io.Writer) {
	_, _ = io.WriteString(out, terminalKeyboardModeReset)
}

// GuardInteractiveTerminalKeyboardModes resets optional keyboard reporting
// before a provider TUI starts and after it exits. It is a no-op unless both
// ends are real terminals, so pipes and JSON output remain byte-clean.
func GuardInteractiveTerminalKeyboardModes(stdin, stdout *os.File) func() {
	if stdin == nil || stdout == nil || !term.IsTerminal(int(stdin.Fd())) || !term.IsTerminal(int(stdout.Fd())) {
		return func() {}
	}
	writeTerminalKeyboardModeReset(stdout)
	return func() { writeTerminalKeyboardModeReset(stdout) }
}

// ReassertInteractiveTerminalKeyboardModes repairs terminal state after an
// interrupted provider turn. Some TUIs restore their keyboard protocol just
// after consuming Ctrl+C, so reset once immediately and twice after that turn
// transition. No bytes are emitted for pipes or redirected output.
func ReassertInteractiveTerminalKeyboardModes(stdin, stdout *os.File) {
	if stdin == nil || stdout == nil || !term.IsTerminal(int(stdin.Fd())) || !term.IsTerminal(int(stdout.Fd())) {
		return
	}
	writeTerminalKeyboardModeReset(stdout)
	for _, delay := range []time.Duration{75 * time.Millisecond, 300 * time.Millisecond} {
		time.AfterFunc(delay, func() { writeTerminalKeyboardModeReset(stdout) })
	}
}

// WrapWithIsolatedSecretServiceChecked refuses an explicit isolation request
// when the native platform has no verified credential-isolation mechanism.
// This prevents Windows/macOS from silently degrading an opt-in security
// boundary into a passthrough launch.
func WrapWithIsolatedSecretServiceChecked(bin string, args []string) (string, []string, error) {
	isolator := DefaultCredentialIsolator()
	capability := isolator.Capability()
	if capability.Status != CredentialSupported {
		return "", nil, fmt.Errorf("credential isolation unavailable on %s (%s): %s", isolator.Platform(), capability.Mechanism, capability.Reason)
	}
	wrappedBin, wrappedArgs := isolator.WrapCommand(bin, args)
	return wrappedBin, wrappedArgs, nil
}

// EnhancedPATH builds a robust, prioritized and deduplicated PATH string
// including the provider binary directory, active developer toolchains
// (Node/NVM, Bun, Cargo, PNPM), user directories, and standard system paths.
//
// The real host home is prioritized ahead of the isolated profile home so a
// host-installed Nexus binary is never shadowed by a stale profile copy. The
// candidate policy itself is shared with the SDK.
func EnhancedPATH(extraDirs ...string) string {
	home, _ := os.UserHomeDir()
	realHome := strings.TrimSpace(config.BaseHome())
	homes := make([]string, 0, 2)
	if realHome != "" {
		homes = append(homes, realHome)
	}
	if home != "" && (realHome == "" || filepath.Clean(home) != filepath.Clean(realHome)) {
		homes = append(homes, home)
	}
	return sdkruntime.EnhancedPATHForHomes(homes, extraDirs...)
}

// EnvSet applies environment overrides and removes unset keys from the base
// environment slice. Override/unset rules are shared with the SDK; the host
// additionally keeps only the first entry per key (case-insensitive on
// Windows), so a raw environment carrying `Path` and `PATH` cannot produce an
// ambiguous child environment.
func EnvSet(base []string, overrides map[string]string, unset ...string) []string {
	merged := sdkruntime.EnvSet(base, overrides, unset...)
	seen := make(map[string]bool, len(merged))
	out := merged[:0]
	for _, entry := range merged {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) != 2 || parts[0] == "" {
			continue
		}
		key := envKeyForGOOS(parts[0], stdruntime.GOOS)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, entry)
	}
	return out
}

func envKeyForGOOS(key, goos string) string {
	if goos == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

// DisableSessionSecretService prevents non-interactive provider probes from
// reaching (or autolaunching) the user's desktop Secret Service. Merely
// removing DBUS_SESSION_BUS_ADDRESS is insufficient: D-Bus clients may then
// discover and connect to the user's session bus via autolaunch.
func DisableSessionSecretService(env []string) []string {
	return EnvSet(env, map[string]string{
		// A present, deliberately unreachable address disables D-Bus autolaunch.
		// /dev/null cannot become a Unix socket, so this fails closed on Unix;
		// providers on other platforms simply ignore the variable.
		"DBUS_SESSION_BUS_ADDRESS": "unix:path=/dev/null",
	}, "AI_HOST_DBUS_SESSION_BUS_ADDRESS", "GNOME_KEYRING_CONTROL", "GNOME_KEYRING_PID")
}

// RunInteractive executes an external CLI in full interactive TTY passthrough mode.
func RunInteractive(bin string, args []string, env []string, cwd string, providerIDs ...string) (model.Failure, error) {
	providerID := ""
	if len(providerIDs) > 0 {
		providerID = providerIDs[0]
	}
	return runInteractive(bin, args, env, cwd, providerID, "", nil)
}

// RunInteractiveWithProfile is RunInteractive for a direct provider run of a
// concrete profile. Once the child process exists, its real PID is recorded on
// the process-local admission reservation so a crashed caller can be
// reconciled by process identity instead of staying blocked forever.
func RunInteractiveWithProfile(bin string, args []string, env []string, cwd, providerID, profileName string) (model.Failure, error) {
	return runInteractive(bin, args, env, cwd, providerID, profileName, nil)
}

// RunInteractiveWithProfileContext is the context-aware direct provider path.
// When the caller bound a launch admission and this build can verify process
// containment, Linux starts the provider beneath the verified subreaper
// primitive and records the resulting containment proof on that exact
// reservation. Platforms without a verifier keep the ordinary process identity
// path and never claim opaque containment: the reservation stays attributable
// to the admitting process, so Release frees it at the end of the run and
// reconciliation frees it when the owner dies. Refusing to run there would
// make every direct launch unusable instead of merely unproven.
func RunInteractiveWithProfileContext(ctx context.Context, bin string, args []string, env []string, cwd, providerID, profileName string) (model.Failure, error) {
	return runInteractive(bin, args, env, cwd, providerID, profileName, profilepolicy.AdmissionFromContext(ctx))
}

// startPublishedProviderIdentityRecorder records the provider identity the
// supervisor publishes in its started record. The identity is traceability for
// crash reconciliation; the release decision stays with the supervisor's
// drained attestation, which verification re-checks against the live system.
//
// The returned stop function must run before the caller releases or hands off
// the reservation: it stops the poller, performs one final read for a provider
// that published its identity right after exiting, and waits for the poller to
// finish. That ordering keeps every write inside the reservation's turn. A
// reservation already released or replaced is discarded silently by
// RecordExecutionProcessIfPending, which never recreates a removed record.
func startPublishedProviderIdentityRecorder(admission *profilepolicy.Admission, token containment.Token, timeout time.Duration) func() {
	if admission == nil || token.StartedPath == "" {
		return func() {}
	}
	recordOnce := func() bool {
		started, err := containment.ReadStarted(token.StartedPath)
		if err != nil || started.Nonce != token.Nonce || started.ProviderPID <= 0 {
			return false
		}
		_ = admission.RecordExecutionProcessIfPending(started.ProviderPID)
		return true
	}
	stopCh := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		deadline := time.Now().Add(timeout)
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			if recordOnce() {
				return
			}
			select {
			case <-stopCh:
				// A short provider can publish after the stop request; one
				// final read keeps that identity without waiting for a tick.
				recordOnce()
				return
			case <-ticker.C:
			}
			if time.Now().After(deadline) {
				return
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(stopCh)
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
		})
	}
}

func runInteractive(bin string, args []string, env []string, cwd, providerID, profileName string, admission *profilepolicy.Admission) (model.Failure, error) {
	defer GuardInteractiveTerminalKeyboardModes(os.Stdin, os.Stdout)()
	resolved, err := ResolveCommand(bin)
	if err != nil {
		return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
	}
	cmd := exec.Command(resolved.LauncherPath, append(resolved.PrefixArgs, args...)...)
	contained := false
	var pendingContainment *containment.Token
	if admission != nil && containment.Supported() {
		token, err := profilepolicy.PrepareContainmentRun()
		if err != nil {
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		containedCommand, commandToken, err := containment.NewCommand(resolved.LauncherPath, append(resolved.PrefixArgs, args...), env, containment.StartOptions{
			Dir:         cwd,
			StartedPath: token.StartedPath,
			ProofPath:   token.ProofPath,
			Nonce:       token.Nonce,
		})
		if err != nil {
			containment.CleanRun(token.StartedPath, token.ProofPath)
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		pendingContainment = &commandToken
		cmd = containedCommand
	}
	// Some embedded/browser terminals expose TERM=dumb even though the child
	// still has an interactive stdin. Modern provider CLIs interpret that value
	// as an unsafe non-TUI terminal and stop for a confirmation prompt whose
	// input cannot be rendered correctly. Give the interactive child a real
	// terminal type while preserving all other caller-provided environment.
	cmd.Env = NormalizeInteractiveEnv(env)
	cmd.Dir = cwd
	executil.HideWindow(cmd)
	// Direct provider launches own the caller's TTY just as supervised attach
	// does. Reset private keyboard modes before Start and restore the captured
	// terminal state on every exit path, including provider crashes.
	tty := controlterminal.NewTTYController(os.Stdin, os.Stdout)
	if err := tty.Enter(); err != nil {
		if pendingContainment != nil {
			containment.CleanRun(pendingContainment.StartedPath, pendingContainment.ProofPath)
		}
		return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
	}
	defer func() { _ = tty.Restore() }()
	if pendingContainment != nil {
		if err := admission.BeginContainment(*pendingContainment); err != nil {
			containment.CleanRun(pendingContainment.StartedPath, pendingContainment.ProofPath)
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		contained = true
		// Record the provider identity the supervisor publishes once the
		// provider exists. It is traceability evidence only: the reservation
		// releases on the supervisor's drained attestation, never on this
		// record. The stop function runs before this turn returns, so the
		// caller's Release never races a late write.
		stopIdentityRecorder := startPublishedProviderIdentityRecorder(admission, *pendingContainment, 10*time.Second)
		defer stopIdentityRecorder()
	}

	var errBuf bytes.Buffer
	// Fatal provider errors occasionally surface only on stdout (e.g. AGY
	// weekly quota text). Keep a bounded tail so classification can consult
	// it when stderr carries no actionable signal — without buffering the
	// whole conversation in memory.
	stdoutTail := &tailBuffer{max: 16 * 1024}
	output := NewTerminalOutputScrubber(os.Stdout)
	defer func() { _ = output.Flush() }()
	interactiveTTY := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	var terminalBackend controlterminal.Backend
	var terminalOutputDone chan error
	recordProvider := func(int) {}
	if profileName != "" && providerID != "" {
		if contained {
			// BeginContainment already declared this launch durably.
			recordProvider = func(pid int) { profilepolicy.RecordActiveProcess(providerID, profileName, pid) }
		} else {
			launch, err := profilepolicy.BeginActiveLaunch(providerID, profileName, cmd)
			if err != nil {
				return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
			}
			defer launch.Finish()
			recordProvider = launch.Started
		}
	}
	if interactiveTTY {
		terminalBackend = controlterminal.NewBackendForProvider(providerID)
		rows, cols := 24, 80
		if currentCols, currentRows, sizeErr := term.GetSize(int(os.Stdout.Fd())); sizeErr == nil {
			rows, cols = currentRows, currentCols
		}
		if err := terminalBackend.Start(cmd, rows, cols); err != nil {
			if contained && cmd.Process == nil {
				_ = admission.AbortContainmentBeforeStart()
			}
			_ = terminalBackend.Close()
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		recordProvider(terminalBackend.PID())
		if !terminalBackend.SupportsRawMode() {
			mechanism := terminalBackend.Mechanism()
			_ = terminalBackend.Kill()
			_ = terminalBackend.Wait()
			_ = terminalBackend.Close()
			err := fmt.Errorf("interactive terminal unavailable (%s)", mechanism)
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		terminalOutputDone = make(chan error, 1)
		go func() {
			_, copyErr := io.Copy(io.MultiWriter(output, stdoutTail), terminalBackend)
			terminalOutputDone <- copyErr
		}()
		detachStdin := attachDefaultStdinRelay(terminalBackend)
		defer detachStdin()
	} else {
		cmd.Stdin = os.Stdin
		cmd.Stdout = io.MultiWriter(output, stdoutTail)
		cmd.Stderr = io.MultiWriter(output, &errBuf)
	}

	sigChan := make(chan os.Signal, 1)
	signals := []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT}
	if terminalBackend != nil {
		signals = append(signals, interactiveResizeSignals()...)
	}
	signal.Notify(sigChan, signals...)
	defer signal.Stop(sigChan)
	signalDone := make(chan struct{})
	defer close(signalDone)

	if terminalBackend == nil {
		if err := cmd.Start(); err != nil {
			if contained {
				_ = admission.AbortContainmentBeforeStart()
			}
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
		recordProvider(cmd.Process.Pid)
	}

	go func() {
		for {
			select {
			case <-signalDone:
				return
			case sig := <-sigChan:
				if isInteractiveResizeSignal(sig) && terminalBackend != nil {
					if cols, rows, sizeErr := term.GetSize(int(os.Stdout.Fd())); sizeErr == nil {
						_ = terminalBackend.Resize(rows, cols)
					}
					continue
				}
				if sig == os.Interrupt {
					_ = tty.Reassert()
				}
				if terminalBackend != nil {
					_ = terminalBackend.Signal(sig)
				} else if cmd.Process != nil {
					_ = cmd.Process.Signal(sig)
				}
				if sig == syscall.SIGINT {
					ReassertInteractiveTerminalKeyboardModes(os.Stdin, os.Stdout)
				}
			}
		}
	}()

	if terminalBackend != nil {
		if stdruntime.GOOS == "windows" {
			err = terminalBackend.Wait()
		} else {
			err = cmd.Wait()
		}
		select {
		case <-terminalOutputDone:
		case <-time.After(2 * time.Second):
			_ = terminalBackend.Close()
			<-terminalOutputDone
		}
		_ = terminalBackend.Close()
	} else {
		err = cmd.Wait()
	}
	// A provider can leave private modes enabled even after a normal exit or a
	// SIGINT-mediated cancellation. Reassert before deferred termios restore so
	// the outer shell always receives a safe terminal.
	_ = tty.Reassert()
	if err != nil {
		var exitErr *exec.ExitError
		stderrText := errBuf.String()
		if terminalBackend != nil {
			stderrText = stdoutTail.String()
		}
		if errors.As(err, &exitErr) {
			return classifyExitFailure(exitErr, stderrText, stdoutTail.String()), err
		}
		if terminalBackend != nil {
			return classifier.Classify(err, stdoutTail.String()), err
		}
		return model.Failure{Kind: model.FailureUnknown, Message: err.Error()}, err
	}

	return model.Failure{Kind: model.FailureNone}, nil
}

// tailBuffer keeps only the last max bytes written to it, so interactive
// session output can be inspected without buffering an entire conversation.
type tailBuffer struct {
	buf []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.max; over > 0 {
		copy(t.buf, t.buf[over:])
		t.buf = t.buf[:len(t.buf)-over]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return string(t.buf) }

// classifyExitFailure prefers stderr evidence; when stderr yields no
// actionable kind (None/Unknown), it consults the bounded stdout tail once.
// Fatal provider errors (AGY weekly quota) sometimes surface only on stdout,
// while stderr stays the precise channel for auth/usage signals.
func classifyExitFailure(exitErr error, stderr, stdoutTail string) model.Failure {
	fail := classifier.Classify(exitErr, stderr)
	if fail.Kind == model.FailureNone || fail.Kind == model.FailureUnknown {
		if strings.TrimSpace(stdoutTail) != "" {
			if tail := classifier.Classify(exitErr, stdoutTail); tail.Kind != model.FailureNone && tail.Kind != model.FailureUnknown {
				return tail
			}
		}
	}
	return fail
}

// NormalizeInteractiveEnv prevents provider TUIs from entering their
// TERM=dumb safety prompt when Nexus is itself running inside an interactive
// PTY exposed by the web terminal or a wrapper shell.
func NormalizeInteractiveEnv(env []string) []string {
	for i, entry := range env {
		if entry == "TERM=dumb" {
			copyEnv := append([]string(nil), env...)
			copyEnv[i] = "TERM=xterm-256color"
			return copyEnv
		}
	}
	return env
}

// EnvCodexDisableKeyboardEnhancement keeps the Codex TUI on its legacy key
// encoding. Nexus terminals are xterm.js surfaces, which do not implement the
// Kitty/CSI-u protocol Codex enables by default; without this switch space and
// other keys can be dropped or arrive as escape residue.
const EnvCodexDisableKeyboardEnhancement = "CODEX_TUI_DISABLE_KEYBOARD_ENHANCEMENT"

// ApplyEmbeddedTerminalCompat fills provider-TUI compatibility defaults for
// any process started inside Nexus' embedded terminal. It only adds keys that
// are absent, so a value the user set explicitly is never overwritten. The
// result is a new slice when a key is added; the caller's slice is untouched.
func ApplyEmbeddedTerminalCompat(env []string) []string {
	if hasEnvKey(env, EnvCodexDisableKeyboardEnhancement) {
		return env
	}
	out := make([]string, 0, len(env)+1)
	out = append(out, env...)
	return append(out, EnvCodexDisableKeyboardEnhancement+"=1")
}

// hasEnvKey reports whether env already defines key, using the platform's
// environment-name casing rules.
func hasEnvKey(env []string, key string) bool {
	want := envKeyForGOOS(key, stdruntime.GOOS)
	for _, entry := range env {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) == 2 && envKeyForGOOS(parts[0], stdruntime.GOOS) == want {
			return true
		}
	}
	return false
}

// RunCommandCapture executes a command non-interactively and captures its combined stdout and stderr.
func RunCommandCapture(ctx context.Context, bin string, args []string, env []string, cwd string) (string, error) {
	return RunCommandCaptureWithPID(ctx, bin, args, env, cwd, nil)
}

// RunCommandCaptureWithPID is RunCommandCapture with a start callback that
// receives the real child PID. Callers that hold an admission reservation use
// it to record a traceable process identity before the command can outlive
// them, so a crash does not require guessing whether work is still running.
func RunCommandCaptureWithPID(ctx context.Context, bin string, args []string, env []string, cwd string, onStart func(pid int)) (string, error) {
	return runCommandCapture(ctx, bin, args, env, cwd, onStart, true)
}

// RunCommandStdout keeps CLI diagnostics and echoed prompts out of model replies.
func RunCommandStdout(ctx context.Context, bin string, args []string, env []string, cwd string) (string, error) {
	return runCommandCapture(ctx, bin, args, env, cwd, nil, false)
}

func runCommandCapture(ctx context.Context, bin string, args []string, env []string, cwd string, onStart func(pid int), combined bool) (string, error) {
	resolved, err := ResolveCommand(bin)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, resolved.LauncherPath, append(resolved.PrefixArgs, args...)...)
	cmd.Env = env
	cmd.Dir = cwd
	executil.HideConsoleWindow(cmd)

	buf := &captureBuffer{cancel: cancel}
	cmd.Stdout = buf
	if combined {
		cmd.Stderr = buf
	}
	child, err := sdkprocess.Start(cmd, sdkprocess.Options{ProcessGroup: true})
	if err != nil {
		return "", err
	}
	if onStart != nil {
		onStart(cmd.Process.Pid)
	}
	err = child.Wait()
	if buf.truncated {
		err = errors.Join(ErrCaptureLimit, err)
	}
	return buf.data.String(), err
}

// A partial response must never be interpreted as a complete provider result.
const maxCaptureBytes = 4 << 20

var ErrCaptureLimit = errors.New("command output exceeds capture limit")

type captureBuffer struct {
	data      bytes.Buffer
	truncated bool
	cancel    context.CancelFunc
}

// os/exec serializes writes when stdout and stderr share this writer.
func (b *captureBuffer) Write(p []byte) (int, error) {
	n := min(len(p), maxCaptureBytes-b.data.Len())
	_, _ = b.data.Write(p[:n])
	if n < len(p) && !b.truncated {
		b.truncated = true
		b.cancel()
	}
	return len(p), nil
}

// InternalBinDir ensures helper binaries (such as ai-browser) exist in a runtime dir.
func InternalBinDir() (string, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	binDir := filepath.Join(dataDir, "runtime", "bin")
	if err := os.MkdirAll(binDir, 0700); err != nil {
		return "", err
	}

	selfExe, err := os.Executable()
	if err != nil {
		return binDir, nil
	}

	dst := BrowserHelperPath(binDir)
	_ = os.Remove(dst)
	if stdruntime.GOOS == "windows" {
		// Never hard-link the running Nexus/test executable on Windows. Windows
		// keeps executing images delete-protected, so a hard link makes the helper
		// impossible for TempDir/test cleanup to remove while the parent process is
		// alive. Use an independent copy instead.
		in, openErr := os.Open(selfExe)
		if openErr != nil {
			return "", openErr
		}
		defer in.Close()
		out, createErr := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0700)
		if createErr != nil {
			return "", createErr
		}
		if _, copyErr := io.Copy(out, in); copyErr != nil {
			_ = out.Close()
			return "", copyErr
		}
		if closeErr := out.Close(); closeErr != nil {
			return "", closeErr
		}
	} else if err := os.Symlink(selfExe, dst); err != nil {
		return "", err
	}

	return binDir, nil
}

// BrowserHelperPath returns the executable path providers should place in BROWSER.
func BrowserHelperPath(binDir string) string {
	return sdkruntime.BrowserHelperPath(binDir)
}

// NoBrowserBinDir returns a directory of no-op browser helpers for background
// provider probes. AGY ignores BROWSER=false in some OAuth fallbacks and calls
// xdg-open directly; putting inert shims first on PATH keeps those probes from
// opening Google login tabs every monitor tick.
func NoBrowserBinDir() (string, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	binDir := filepath.Join(dataDir, "runtime", "no-browser")
	if err := os.MkdirAll(binDir, 0700); err != nil {
		return "", err
	}

	names := []string{"ai-browser", "xdg-open", "x-www-browser", "gnome-www-browser", "www-browser", "open"}
	if stdruntime.GOOS == "windows" {
		script := "@echo off\r\nrem Nexus no-browser shim: refuse background browser opens.\r\nexit /b 0\r\n"
		for _, name := range names {
			if err := os.WriteFile(filepath.Join(binDir, name+".cmd"), []byte(script), 0600); err != nil {
				return "", err
			}
		}
		return binDir, nil
	}

	script := "#!/bin/sh\n# Nexus no-browser shim: refuse to open URLs from background probes.\nexit 0\n"
	for _, name := range names {
		path := filepath.Join(binDir, name)
		if err := os.WriteFile(path, []byte(script), 0700); err != nil {
			return "", err
		}
	}
	return binDir, nil
}

// NoBrowserHelperPath returns the inert helper providers should place in BROWSER.
func NoBrowserHelperPath(binDir string) string {
	name := "ai-browser"
	if stdruntime.GOOS == "windows" {
		name += ".cmd"
	}
	return filepath.Join(binDir, name)
}
