//go:build linux

package containment

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// SupervisorMode is the argv marker of the supervisor helper. Production
// invokes it from the same binary (`nexus containment-supervisor ...`), so the
// boundary never depends on an external wrapper being installed.
const SupervisorMode = "containment-supervisor"

const (
	supervisorProofFlag   = "--proof"
	supervisorStartedFlag = "--started"
	supervisorNonceFlag   = "--nonce"
)

// supervisorBeforeProviderStart is a no-op in production. The Linux test
// binary installs a gate here to queue a stop deterministically after the
// started marker is durable and before any provider can exist.
var supervisorBeforeProviderStart = func() {}

// IsSupervisorInvocation reports whether argv asks for the supervisor helper and
// returns the remaining arguments.
func IsSupervisorInvocation(args []string) (bool, []string) {
	if len(args) == 0 || args[0] != SupervisorMode {
		return false, nil
	}
	return true, args[1:]
}

// Supervisor owns one provider run inside a subreaper subtree. The supervisor is
// a separate process on purpose: PR_SET_CHILD_SUBREAPER and waitpid(-1) are
// process-wide, so running them in the Nexus process would steal exit statuses
// from unrelated children.
type Supervisor struct {
	cmd   *exec.Cmd
	token Token
}

// Start launches provider under a supervisor that becomes a child subreaper
// before the provider exists. The returned token is durable evidence: it names
// the supervisor identity, the started record published before the provider
// existed, and the attestation the supervisor writes only after it drained its
// own subtree to ECHILD.
//
// The token carries the started path before the supervisor has published its
// identity, so a reservation admitted with it is always re-checkable even if
// this process dies immediately.
func Start(provider string, args []string, env []string, opts StartOptions) (*Supervisor, error) {
	cmd, token, err := NewCommand(provider, args, env, opts)
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("supervisor: start: %w", err)
	}
	return &Supervisor{cmd: cmd, token: token}, nil
}

// NewCommand constructs the helper command without starting it. Interactive
// runtimes use this to attach the helper itself to their PTY; the helper then
// starts the provider with the same terminal descriptors after becoming a
// subreaper.
func NewCommand(provider string, args []string, env []string, opts StartOptions) (*exec.Cmd, Token, error) {
	if strings.TrimSpace(provider) == "" {
		return nil, Token{}, errors.New("supervisor: provider binary is required")
	}
	if strings.TrimSpace(opts.ProofPath) == "" || strings.TrimSpace(opts.StartedPath) == "" || strings.TrimSpace(opts.Nonce) == "" {
		return nil, Token{}, errors.New("supervisor: started path, proof path and nonce are required")
	}
	self, err := os.Executable()
	if err != nil {
		return nil, Token{}, fmt.Errorf("supervisor: resolve own executable: %w", err)
	}
	argv := []string{
		SupervisorMode,
		supervisorProofFlag, opts.ProofPath,
		supervisorStartedFlag, opts.StartedPath,
		supervisorNonceFlag, opts.Nonce,
		"--", provider,
	}
	argv = append(argv, args...)
	cmd := exec.Command(self, argv...)
	cmd.Env = env
	cmd.Dir = opts.Dir
	// If Nexus crashes after the reservation is durable but before the
	// supervisor publishes its started marker, terminate this helper before it
	// can create a provider. Once the supervisor has installed its SIGTERM
	// handler, it drains and attests the subtree instead of orphaning children.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	cmd.Stdin = opts.Stdin
	cmd.Stdout = opts.Stdout
	cmd.Stderr = opts.Stderr
	token := Token{
		Kind:        Subreaper,
		StartedPath: opts.StartedPath,
		ProofPath:   opts.ProofPath,
		Nonce:       opts.Nonce,
	}
	return cmd, token, nil
}

// Token returns the durable containment evidence for the reservation. It is
// valid even before the supervisor publishes its identity: verification reads
// the started record from the path carried here.
func (s *Supervisor) Token() Token {
	if s == nil {
		return Token{}
	}
	return s.token
}

// PID returns the supervisor process identity.
func (s *Supervisor) PID() int {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return 0
	}
	return s.cmd.Process.Pid
}

// Kill terminates the supervisor without waiting for its drain. A killed
// supervisor writes no emptiness attestation, so its reservation stays blocked.
func (s *Supervisor) Kill() error {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return nil
	}
	return s.cmd.Process.Kill()
}

// Stop asks a running supervisor to interrupt its provider, drain its subtree
// and write its emptiness attestation. It never kills the supervisor: killing
// would orphan descendants and lose the proof. The caller still has to Wait.
func (s *Supervisor) Stop() error {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return errors.New("supervisor: not started")
	}
	pid := s.cmd.Process.Pid
	if pid <= 0 {
		return errors.New("supervisor: invalid supervisor pid")
	}
	// Never signal by bare PID: after Wait reaps the supervisor the PID may be
	// recycled, and a stale signal would reach an unrelated process. The
	// started record names the identity the supervisor published before the
	// provider existed; refuse when the live process no longer matches it.
	if strings.TrimSpace(s.token.StartedPath) == "" {
		return errors.New("supervisor: no started identity to authorize a signal")
	}
	started, err := readStarted(s.token.StartedPath)
	if err != nil {
		return fmt.Errorf("supervisor: read started identity: %w", err)
	}
	if started.SupervisorPID != pid || started.SupervisorGeneration <= 0 {
		return fmt.Errorf("supervisor: pid %d is not the recorded supervisor identity", pid)
	}
	current, err := processStartGeneration(pid)
	if err != nil {
		return fmt.Errorf("supervisor: recorded identity is no longer observable: %w", err)
	}
	if current != started.SupervisorGeneration {
		return fmt.Errorf("supervisor: pid %d now belongs to another process", pid)
	}
	// Process.Signal uses the runtime's process handle and reports
	// os.ErrProcessDone after Wait instead of reaching a recycled PID.
	return s.cmd.Process.Signal(syscall.SIGTERM)
}

// Wait waits for the supervisor to end. A non-nil error means the provider run
// failed or the supervisor could not prove its subtree empty; in both cases no
// emptiness attestation exists and the reservation must stay blocked.
func (s *Supervisor) Wait() error {
	if s == nil || s.cmd == nil {
		return errors.New("supervisor: not started")
	}
	return s.cmd.Wait()
}

// RunSupervisor is the helper body. It becomes a subreaper, publishes its own
// identity before the provider exists, runs the provider, and writes the
// emptiness attestation only after the kernel reports that no descendant
// remains. Any failure returns before the attestation is written, so a failed
// drain can never look like proof.
func RunSupervisor(args []string) int {
	parsed, err := parseSupervisorArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "containment supervisor: %v\n", err)
		return 2
	}
	if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
		fmt.Fprintf(os.Stderr, "containment supervisor: PR_SET_CHILD_SUBREAPER: %v\n", err)
		return 3
	}
	self, err := processStartGeneration(os.Getpid())
	if err != nil {
		fmt.Fprintf(os.Stderr, "containment supervisor: capture own identity: %v\n", err)
		return 3
	}
	// Register before publishing the marker. Owner death after this point queues
	// a stop signal for the pre-provider check below; after the provider starts,
	// the same handler kills and drains the subtree instead of orphaning it.
	// SIGQUIT joins the stop set: an unhandled default would kill this
	// supervisor without an attestation and fence the reservation.
	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer signal.Stop(stopCh)
	// Publish the supervisor identity before the provider exists. A crash after
	// this point always has a started record, so verification can never mistake
	// "provider never started" for "provider started and vanished".
	started := Started{
		Kind:                 Subreaper,
		Nonce:                parsed.nonce,
		SupervisorPID:        os.Getpid(),
		SupervisorGeneration: self,
		StartedAt:            time.Now().UTC(),
	}
	if err := writeStarted(parsed.startedPath, started); err != nil {
		fmt.Fprintf(os.Stderr, "containment supervisor: publish started identity: %v\n", err)
		return 4
	}
	supervisorBeforeProviderStart()
	// A parent-death/stop signal queued in the marker-to-provider window proves
	// no provider existed yet. Drain the empty subtree and attest it without
	// launching the provider.
	select {
	case <-stopCh:
		if !drainSubtree(subtreeDrainTimeout) {
			fmt.Fprintln(os.Stderr, "containment supervisor: pre-start subtree not proven empty; no emptiness attestation written")
			return 6
		}
		if err := writeProof(parsed.proofPath, Proof{
			Kind:                 Subreaper,
			Nonce:                parsed.nonce,
			SupervisorPID:        os.Getpid(),
			SupervisorGeneration: self,
			EmptyAt:              time.Now().UTC(),
		}); err != nil {
			fmt.Fprintf(os.Stderr, "containment supervisor: write pre-start attestation: %v\n", err)
			return 7
		}
		return 143
	default:
	}
	cmd := exec.Command(parsed.provider, parsed.providerArgs...)
	cmd.Env = os.Environ()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		// The provider never started. The started record exists, so no
		// emptiness attestation can be written; a later drain (which reports
		// ECHILD because no child exists) proves the subtree empty and the
		// supervisor still attests it. The exit code reports the failed exec.
		fmt.Fprintf(os.Stderr, "containment supervisor: start provider: %v\n", err)
		if drainSubtree(subtreeDrainTimeout) {
			_ = writeProof(parsed.proofPath, Proof{
				Kind:                 Subreaper,
				Nonce:                parsed.nonce,
				SupervisorPID:        os.Getpid(),
				SupervisorGeneration: self,
				EmptyAt:              time.Now().UTC(),
			})
		}
		return 5
	}
	// Publish the provider identity as additional traceability once it exists.
	// The release proof remains the drain attestation: a crash before this
	// rewrite only loses the traceability PID, never the supervisor identity
	// that the started record already carries.
	if providerGen, genErr := processStartGeneration(cmd.Process.Pid); genErr == nil {
		started.ProviderPID = cmd.Process.Pid
		started.ProviderGeneration = providerGen
		_ = writeStarted(parsed.startedPath, started)
	}
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	var runErr error
	interrupted := false
	select {
	case runErr = <-waitCh:
	case <-stopCh:
		interrupted = true
		// Kill only our own provider child; descendants are reaped below as
		// children this supervisor adopted.
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		runErr = <-waitCh
	}
	if !drainSubtree(subtreeDrainTimeout) {
		fmt.Fprintln(os.Stderr, "containment supervisor: subtree not proven empty; no emptiness attestation written")
		return 6
	}
	proof := Proof{
		Kind:                 Subreaper,
		Nonce:                parsed.nonce,
		SupervisorPID:        os.Getpid(),
		SupervisorGeneration: self,
		EmptyAt:              time.Now().UTC(),
	}
	if err := writeProof(parsed.proofPath, proof); err != nil {
		fmt.Fprintf(os.Stderr, "containment supervisor: write attestation: %v\n", err)
		return 7
	}
	if interrupted {
		return 143
	}
	if runErr != nil {
		return 8
	}
	return 0
}

// subtreeDrainTimeout bounds how long a supervisor waits for its subtree to
// empty. Expiry is a refusal, never a silent success.
const subtreeDrainTimeout = 30 * time.Second

// drainSubtree kills and reaps every child the supervisor owns until the kernel
// reports ECHILD, which proves no descendant of the supervisor exists. It only
// ever signals processes the kernel reparented to this supervisor.
func drainSubtree(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		var status unix.WaitStatus
		pid, err := unix.Wait4(-1, &status, unix.WNOHANG, nil)
		switch {
		case err == nil && pid > 0:
			continue
		case err == nil && pid == 0:
			// Children exist but none is ready to be reaped.
		case errors.Is(err, unix.ECHILD):
			return true
		case errors.Is(err, unix.EINTR):
			continue
		default:
			return false
		}
		children, listErr := childPIDs(os.Getpid())
		if listErr != nil {
			return false
		}
		for _, child := range children {
			_ = unix.Kill(child, unix.SIGKILL)
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// childPIDs lists the direct children of ppid by reading /proc. It reads only
// kernel-published identity, never signals anything it did not first confirm as
// a child of the supervisor.
func childPIDs(ppid int) ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	children := make([]int, 0, 4)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		raw, err := os.ReadFile("/proc/" + entry.Name() + "/stat")
		if err != nil {
			continue
		}
		text := string(raw)
		closeIdx := strings.LastIndex(text, ")")
		if closeIdx < 0 {
			continue
		}
		fields := strings.Fields(text[closeIdx+1:])
		if len(fields) < 2 {
			continue
		}
		parent, err := strconv.Atoi(fields[1])
		if err != nil || parent != ppid {
			continue
		}
		children = append(children, pid)
	}
	return children, nil
}

type supervisorArgs struct {
	proofPath    string
	startedPath  string
	nonce        string
	provider     string
	providerArgs []string
}

// parseSupervisorArgs reads
// `--proof <path> --started <path> --nonce <value> -- <provider> [args]`.
func parseSupervisorArgs(args []string) (supervisorArgs, error) {
	var parsed supervisorArgs
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--":
			rest := args[i+1:]
			if len(rest) == 0 {
				return supervisorArgs{}, errors.New("missing provider command after --")
			}
			parsed.provider, parsed.providerArgs = rest[0], rest[1:]
			i = len(args)
		case supervisorProofFlag:
			if i+1 >= len(args) {
				return supervisorArgs{}, errors.New("missing value for " + supervisorProofFlag)
			}
			parsed.proofPath = args[i+1]
			i++
		case supervisorStartedFlag:
			if i+1 >= len(args) {
				return supervisorArgs{}, errors.New("missing value for " + supervisorStartedFlag)
			}
			parsed.startedPath = args[i+1]
			i++
		case supervisorNonceFlag:
			if i+1 >= len(args) {
				return supervisorArgs{}, errors.New("missing value for " + supervisorNonceFlag)
			}
			parsed.nonce = args[i+1]
			i++
		default:
			return supervisorArgs{}, fmt.Errorf("unexpected supervisor argument %q", args[i])
		}
	}
	if strings.TrimSpace(parsed.provider) == "" {
		return supervisorArgs{}, errors.New("missing provider command")
	}
	if strings.TrimSpace(parsed.proofPath) == "" || strings.TrimSpace(parsed.startedPath) == "" || strings.TrimSpace(parsed.nonce) == "" {
		return supervisorArgs{}, errors.New("started path, attestation path and nonce are required")
	}
	return parsed, nil
}
