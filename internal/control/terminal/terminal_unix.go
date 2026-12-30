//go:build !windows

package terminal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"github.com/IAPro-Community/IAPro-SDK/ospty"
)

type unixPTYBackend struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	session ospty.Session
	inPipe  io.WriteCloser
	rPipe   io.ReadCloser
	isPTY   bool
}

func newPlatformBackend() Backend {
	return &unixPTYBackend{}
}

func newPlatformBackendForProvider(string) Backend { return newPlatformBackend() }

// BackendMechanism reports the platform's primary terminal backend.
func BackendMechanism() string { return "PTY (IAPro-SDK/ospty)" }

func platformBackendMechanismForProvider(string) string { return BackendMechanism() }

func (b *unixPTYBackend) Start(cmd *exec.Cmd, initialRows, initialCols int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	prepareInteractiveCommand(cmd)

	b.cmd = cmd
	if initialRows <= 0 {
		initialRows = 24
	}
	if initialCols <= 0 {
		initialCols = 80
	}

	var session ospty.Session
	var err error
	if len(cmd.ExtraFiles) > 0 {
		session, err = startInheritingSession(cmd, initialRows, initialCols)
	} else {
		var args []string
		if len(cmd.Args) > 1 {
			args = cmd.Args[1:]
		}
		session, err = ospty.Start(context.Background(), cmd.Path, ospty.Options{
			Args: args,
			Env:  cmd.Env,
			Dir:  cmd.Dir,
			Cols: uint16(initialCols),
			Rows: uint16(initialRows),
		})
	}
	if err != nil {
		if !errors.Is(err, ospty.ErrUnavailable) {
			return fmt.Errorf("failed to start process: %w", err)
		}
		// Reset Stdin, Stdout, Stderr before falling back to standard pipes.
		cmd.Stdin = nil
		cmd.Stdout = nil
		cmd.Stderr = nil
		if cmd.SysProcAttr == nil {
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		} else {
			cmd.SysProcAttr.Setsid = false
			cmd.SysProcAttr.Setctty = false
			cmd.SysProcAttr.Setpgid = true
		}

		// Fallback to standard pipes if PTY cannot be created (e.g. strict sandbox)
		inPipe, pipeErr := cmd.StdinPipe()
		if pipeErr != nil {
			return fmt.Errorf("failed to create stdin pipe: %w", pipeErr)
		}
		outPipe, pipeErr := cmd.StdoutPipe()
		if pipeErr != nil {
			return fmt.Errorf("failed to create stdout pipe: %w", pipeErr)
		}
		cmd.Stderr = cmd.Stdout

		if startErr := cmd.Start(); startErr != nil {
			return fmt.Errorf("failed to start process: %w", startErr)
		}

		b.inPipe = inPipe
		b.rPipe = outPipe
		b.isPTY = false
		return nil
	}

	b.session = session
	b.isPTY = true
	if cmd.Process == nil {
		cmd.Process = &os.Process{Pid: session.PID()}
	}
	return nil
}

func (b *unixPTYBackend) Read(p []byte) (int, error) {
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

func (b *unixPTYBackend) Write(p []byte) (int, error) {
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

func (b *unixPTYBackend) Resize(rows, cols int) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.isPTY || b.session == nil || rows <= 0 || cols <= 0 {
		return nil
	}

	return b.session.Resize(uint16(cols), uint16(rows))
}

func (b *unixPTYBackend) Close() error {
	b.mu.Lock()
	session := b.session
	b.session = nil
	inPipe := b.inPipe
	b.inPipe = nil
	rPipe := b.rPipe
	b.rPipe = nil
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
	return nil
}

func (b *unixPTYBackend) PID() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.session != nil {
		return b.session.PID()
	}
	if b.cmd != nil && b.cmd.Process != nil {
		return b.cmd.Process.Pid
	}
	return 0
}

func (b *unixPTYBackend) SupportsResize() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.isPTY
}

func (b *unixPTYBackend) SupportsRawMode() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.isPTY
}

func (b *unixPTYBackend) Mechanism() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.isPTY && b.rPipe != nil {
		return "standard pipes (PTY unavailable)"
	}
	return "PTY (IAPro-SDK/ospty)"
}

func (b *unixPTYBackend) Supervise() error { return nil }

func (b *unixPTYBackend) Wait() error {
	b.mu.Lock()
	session := b.session
	cmd := b.cmd
	b.mu.Unlock()
	if session != nil {
		_, err := session.Wait()
		return err
	}
	if cmd == nil {
		return nil
	}
	return cmd.Wait()
}

func (b *unixPTYBackend) WaitContext(ctx context.Context) error {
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

// Signal delivers sig to the child process group.
func (b *unixPTYBackend) Signal(sig os.Signal) error {
	b.mu.Lock()
	session := b.session
	cmd := b.cmd
	b.mu.Unlock()
	if session != nil {
		signaler, ok := session.(ospty.Signaler)
		if !ok {
			return errors.ErrUnsupported
		}
		sysSig, ok := sig.(syscall.Signal)
		if !ok {
			sysSig = syscall.SIGTERM
		}
		return signaler.Signal(sysSig)
	}
	if cmd == nil || cmd.Process == nil || cmd.Process.Pid <= 0 {
		return nil
	}
	sysSig, ok := sig.(syscall.Signal)
	if !ok {
		sysSig = syscall.SIGTERM
	}
	if err := syscall.Kill(-cmd.Process.Pid, sysSig); err != nil {
		return cmd.Process.Signal(sig)
	}
	return nil
}

// Kill forcefully terminates the child process group.
func (b *unixPTYBackend) Kill() error {
	b.mu.Lock()
	session := b.session
	cmd := b.cmd
	b.mu.Unlock()
	if session != nil {
		return session.KillTree()
	}
	if cmd == nil || cmd.Process == nil || cmd.Process.Pid <= 0 {
		return nil
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
