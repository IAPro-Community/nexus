//go:build windows

package terminal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/IAPro-Community/IAPro-SDK/ospty"
)

// Windows terminal backend.
//
// Interactive coding CLIs use ConPTY via IAPro-SDK/ospty (which also handles
// hardened .cmd/.bat shell shims, STARTF_USESTDHANDLES, and suspended Job
// Object containment). Unknown or generic providers default to standard pipes.
// AI_CLI_ENABLE_CONPTY=1 opts other providers in and AI_CLI_DISABLE_CONPTY=1
// preserves the compatibility pipe fallback.

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procCloseHandle              = modKernel32.NewProc("CloseHandle")
	procTerminateJobObject       = modKernel32.NewProc("TerminateJobObject")
	procCreateJobObjectW         = modKernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = modKernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = modKernel32.NewProc("AssignProcessToJobObject")
	procOpenProcess              = modKernel32.NewProc("OpenProcess")
)

type windowsBackend struct {
	mu         sync.Mutex
	providerID string
	cmd        *exec.Cmd
	session    ospty.Session
	inPipe     io.WriteCloser
	rPipe      io.ReadCloser
	hProcess   uintptr
	pid        int
	hJob       uintptr
	isConPTY   bool
	mechanism  string
}

func newPlatformBackend() Backend {
	return &windowsBackend{}
}

func newPlatformBackendForProvider(providerID string) Backend {
	return &windowsBackend{providerID: strings.TrimSpace(providerID)}
}

// BackendMechanism reports the platform's primary terminal backend.
func BackendMechanism() string { return "Windows standard pipes (ConPTY opt-in)" }

func platformBackendMechanismForProvider(providerID string) string {
	if !shouldUseConPTY(providerID) {
		return BackendMechanism()
	}
	if os.Getenv("AI_CLI_ENABLE_CONPTY") != "1" {
		switch strings.ToLower(strings.TrimSpace(providerID)) {
		case "codex":
			return "Windows ConPTY (automatic for supervised Codex)"
		case "agy":
			return "Windows ConPTY (automatic for supervised AGY)"
		case "opencode":
			return "Windows ConPTY (automatic for supervised OpenCode)"
		case "claude":
			return "Windows ConPTY (automatic for supervised Claude)"
		case "cursor":
			return "Windows ConPTY (automatic for supervised Cursor)"
		case "zcode":
			return "Windows ConPTY (automatic for supervised ZCode)"
		case "shell":
			return "Windows ConPTY (automatic for interactive Shell)"
		}
	}
	return "Windows ConPTY (explicit opt-in)"
}

func shouldUseConPTY(providerID string) bool {
	if os.Getenv("AI_CLI_DISABLE_CONPTY") == "1" {
		return false
	}
	if os.Getenv("AI_CLI_ENABLE_CONPTY") == "1" {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(providerID)) {
	case "codex", "agy", "opencode", "claude", "cursor", "zcode", "shell":
		return true
	default:
		return false
	}
}

func (b *windowsBackend) Start(cmd *exec.Cmd, initialRows, initialCols int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if cmd.Err != nil {
		return cmd.Err
	}
	prepareInteractiveCommand(cmd)

	b.cmd = cmd
	if initialRows <= 0 {
		initialRows = 24
	}
	if initialCols <= 0 {
		initialCols = 80
	}

	conPTYEnabled := shouldUseConPTY(b.providerID)
	conPTYUnavailable := false
	if conPTYEnabled {
		var args []string
		if len(cmd.Args) > 1 {
			args = cmd.Args[1:]
		}
		session, err := ospty.Start(context.Background(), cmd.Path, ospty.Options{
			Args: args,
			Env:  cmd.Environ(),
			Dir:  cmd.Dir,
			Cols: uint16(initialCols),
			Rows: uint16(initialRows),
		})
		if err == nil {
			b.session = session
			b.pid = session.PID()
			b.isConPTY = true
			b.mechanism = "ConPTY (IAPro-SDK/ospty)"
			cmd.Stdin = nil
			cmd.Stdout = nil
			cmd.Stderr = nil
			cmd.Process = &os.Process{Pid: b.pid}
			return nil
		}
		if !errors.Is(err, ospty.ErrUnavailable) {
			return err
		}
		conPTYUnavailable = true
	}

	inPipe, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		_ = inPipe.Close()
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	cmd.Stderr = cmd.Stdout
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	if err := cmd.Start(); err != nil {
		_ = inPipe.Close()
		_ = outPipe.Close()
		return fmt.Errorf("failed to start process (pipe fallback): %w", err)
	}

	b.inPipe = inPipe
	b.rPipe = outPipe
	b.pid = cmd.Process.Pid
	b.isConPTY = false
	b.mechanism = "standard pipes (ConPTY opt-in disabled)"
	if conPTYUnavailable {
		b.mechanism = "standard pipes (ConPTY unavailable)"
	} else if os.Getenv("AI_CLI_DISABLE_CONPTY") == "1" {
		b.mechanism = "standard pipes (ConPTY explicitly disabled)"
	}
	return nil
}

func (b *windowsBackend) Read(p []byte) (int, error) {
	b.mu.Lock()
	session := b.session
	rPipe := b.rPipe
	b.mu.Unlock()
	if session != nil {
		return session.Read(p)
	}
	if rPipe != nil {
		return rPipe.Read(p)
	}
	return 0, io.EOF
}

func (b *windowsBackend) Write(p []byte) (int, error) {
	b.mu.Lock()
	session := b.session
	inPipe := b.inPipe
	b.mu.Unlock()
	if session != nil {
		return session.Write(p)
	}
	if inPipe != nil {
		return inPipe.Write(p)
	}
	return 0, io.ErrClosedPipe
}

func (b *windowsBackend) Resize(rows, cols int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.isConPTY || b.session == nil || rows <= 0 || cols <= 0 {
		return nil
	}
	return b.session.Resize(uint16(cols), uint16(rows))
}

func (b *windowsBackend) Close() error {
	b.mu.Lock()
	session := b.session
	b.session = nil
	inPipe := b.inPipe
	b.inPipe = nil
	rPipe := b.rPipe
	b.rPipe = nil
	hProcess := b.hProcess
	b.hProcess = 0
	hJob := b.hJob
	b.hJob = 0
	b.mu.Unlock()

	if session != nil {
		return session.Close()
	}
	if inPipe != nil {
		_ = inPipe.Close()
	}
	if rPipe != nil {
		_ = rPipe.Close()
	}
	if hProcess != 0 {
		_ = closeHandle(hProcess)
	}
	if hJob != 0 {
		_ = closeHandle(hJob)
	}
	return nil
}

func createKillOnCloseJob(process uintptr) (uintptr, error) {
	job, _, err := procCreateJobObjectW.Call(0, 0)
	if job == 0 {
		return 0, fmt.Errorf("CreateJobObjectW failed: %v", err)
	}
	// JOBOBJECT_EXTENDED_LIMIT_INFORMATION size is 112 bytes on 32-bit Windows
	// and 144 bytes on 64-bit Windows: 112 + 8*(sizeof(uintptr)-4).
	infoSize := 112 + 8*(unsafe.Sizeof(uintptr(0))-4)
	info := make([]byte, infoSize)
	*(*uint32)(unsafe.Pointer(&info[16])) = 0x00002000 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if result, _, callErr := procSetInformationJobObject.Call(job, 9, uintptr(unsafe.Pointer(&info[0])), uintptr(len(info))); result == 0 {
		_ = closeHandle(job)
		return 0, fmt.Errorf("SetInformationJobObject failed: %v", callErr)
	}
	if result, _, callErr := procAssignProcessToJobObject.Call(job, process); result == 0 {
		_ = closeHandle(job)
		return 0, fmt.Errorf("AssignProcessToJobObject failed: %v", callErr)
	}
	return job, nil
}

func (b *windowsBackend) Supervise() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.session != nil || b.hJob != 0 {
		return nil
	}
	process := b.hProcess
	if process == 0 && b.cmd != nil && b.cmd.Process != nil {
		const (
			processTerminate = 0x0001
			processSetQuota  = 0x0100
		)
		h, _, _ := procOpenProcess.Call(processTerminate|processSetQuota, 0, uintptr(b.cmd.Process.Pid))
		process = h
		if process != 0 {
			b.hProcess = process
		}
	}
	if process == 0 {
		return errors.New("provider process handle unavailable")
	}
	job, err := createKillOnCloseJob(process)
	if err != nil {
		return err
	}
	b.hJob = job
	return nil
}

func (b *windowsBackend) PID() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pid
}

func (b *windowsBackend) Wait() error {
	b.mu.Lock()
	session := b.session
	cmd := b.cmd
	b.mu.Unlock()
	if session != nil {
		code, err := session.Wait()
		if err == nil && code != 0 {
			return fmt.Errorf("process exited with code %d", code)
		}
		return err
	}
	if cmd != nil {
		return cmd.Wait()
	}
	return nil
}

func (b *windowsBackend) WaitContext(ctx context.Context) error {
	done := make(chan error, 1)
	go func() { done <- b.Wait() }()
	select {
	case <-ctx.Done():
		_ = b.Kill()
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (b *windowsBackend) Signal(sig os.Signal) error {
	b.mu.Lock()
	session := b.session
	inPipe := b.inPipe
	cmd := b.cmd
	b.mu.Unlock()
	if session != nil {
		signaler, ok := session.(ospty.Signaler)
		if !ok {
			return errors.ErrUnsupported
		}
		err := signaler.Signal(sig)
		if sig != os.Interrupt && errors.Is(err, errors.ErrUnsupported) {
			// Other graceful signals have no direct ConPTY equivalent. SessionHost
			// escalates to Kill after its bounded graceful-stop timeout.
			return nil
		}
		return err
	}
	if sig == os.Interrupt && inPipe != nil {
		_, err := inPipe.Write([]byte{0x03})
		return err
	}
	if cmd != nil && cmd.Process != nil {
		return cmd.Process.Signal(sig)
	}
	return nil
}

func (b *windowsBackend) Kill() error {
	b.mu.Lock()
	session := b.session
	hJob := b.hJob
	cmd := b.cmd
	b.mu.Unlock()
	if session != nil {
		return session.KillTree()
	}
	if hJob != 0 {
		r, _, e := procTerminateJobObject.Call(hJob, 1)
		if r != 0 {
			return nil
		}
		jobErr := fmt.Errorf("TerminateJobObject failed: %v", e)
		if cmd != nil && cmd.Process != nil {
			if processErr := cmd.Process.Kill(); processErr != nil {
				return fmt.Errorf("%v; process kill failed: %v", jobErr, processErr)
			}
		}
		return jobErr
	}
	if cmd != nil && cmd.Process != nil {
		return cmd.Process.Kill()
	}
	return nil
}

func (b *windowsBackend) SupportsResize() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.isConPTY
}

func (b *windowsBackend) SupportsRawMode() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.isConPTY
}

func (b *windowsBackend) Mechanism() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.mechanism == "" {
		return "unknown"
	}
	return b.mechanism
}

func closeHandle(h uintptr) error {
	if h == 0 {
		return nil
	}
	r, _, e := procCloseHandle.Call(h)
	if r == 0 {
		return e
	}
	return nil
}
