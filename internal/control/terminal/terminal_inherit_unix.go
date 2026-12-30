//go:build !windows

package terminal

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/IAPro-Community/IAPro-SDK/ospty"
	"github.com/creack/pty"
)

// inheritingSession starts a command that carries ExtraFiles. ospty.Options has
// no way to pass open descriptors to the child, and the runtime relies on the
// child holding a locked file to prove that a profile is still in use. Drop this
// file once the SDK accepts extra files.
type inheritingSession struct {
	cmd  *exec.Cmd
	ptmx *os.File
}

func startInheritingSession(cmd *exec.Cmd, rows, cols int) (ospty.Session, error) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ospty.ErrUnavailable, err)
	}
	defer tty.Close()
	if err := pty.Setsize(ptmx, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}); err != nil {
		_ = ptmx.Close()
		return nil, err
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		_ = ptmx.Close()
		return nil, err
	}
	return &inheritingSession{cmd: cmd, ptmx: ptmx}, nil
}

func (s *inheritingSession) Read(p []byte) (int, error)  { return s.ptmx.Read(p) }
func (s *inheritingSession) Write(p []byte) (int, error) { return s.ptmx.Write(p) }
func (s *inheritingSession) Close() error                { return s.ptmx.Close() }
func (s *inheritingSession) PID() int                    { return s.cmd.Process.Pid }

func (s *inheritingSession) Resize(cols, rows uint16) error {
	return pty.Setsize(s.ptmx, &pty.Winsize{Rows: rows, Cols: cols})
}

func (s *inheritingSession) Wait() (int, error) {
	err := s.cmd.Wait()
	if s.cmd.ProcessState == nil {
		return -1, err
	}
	return s.cmd.ProcessState.ExitCode(), err
}

func (s *inheritingSession) KillTree() error { return s.signalGroup(syscall.SIGKILL) }

func (s *inheritingSession) Signal(signal os.Signal) error {
	sig, ok := signal.(syscall.Signal)
	if !ok {
		return errors.ErrUnsupported
	}
	return s.signalGroup(sig)
}

func (s *inheritingSession) signalGroup(sig syscall.Signal) error {
	if err := syscall.Kill(-s.PID(), sig); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}
