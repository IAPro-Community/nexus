package terminal

import (
	"context"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const embeddedTerm = "TERM=xterm-256color"

// prepareInteractiveCommand gives the PTY child a usable TERM. The parent may
// have none at all (the system service) or TERM=dumb (wrapper shells); either
// way shells cannot move the cursor and provider TUIs think they are not on a
// terminal. A real TERM chosen by the user is kept.
func prepareInteractiveCommand(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	env := cmd.Env
	if env == nil {
		env = os.Environ()
	}
	at := -1
	for i, entry := range env {
		if strings.HasPrefix(entry, "TERM=") {
			at = i // the last entry wins
		}
	}
	switch {
	case at < 0 && runtime.GOOS == "windows":
		return // ConPTY programs do not read TERM.
	case at < 0:
		cmd.Env = append(append([]string(nil), env...), embeddedTerm)
	case env[at] == "TERM=" || env[at] == "TERM=dumb":
		cmd.Env = append([]string(nil), env...)
		cmd.Env[at] = embeddedTerm
	}
}

// Backend abstracts platform-specific terminal emulation (Unix PTY, Windows ConPTY).
type Backend interface {
	io.Reader
	io.Writer
	io.Closer

	// Start launches the process wrapped in the platform terminal subsystem.
	Start(cmd *exec.Cmd, initialRows, initialCols int) error

	// Resize updates the terminal dimensions if supported by the backend.
	Resize(rows, cols int) error

	// PID returns the process ID of the supervised child process.
	PID() int

	// Wait blocks until the supervised child process terminates.
	Wait() error

	// WaitContext blocks until the child terminates or ctx is canceled.
	// On context cancellation the child is forcefully killed.
	WaitContext(ctx context.Context) error

	// Signal delivers an interrupt-style signal to the child (graceful stop).
	Signal(sig os.Signal) error

	// Kill forcefully terminates the child process tree.
	Kill() error

	// SupportsResize indicates whether dynamic window resizing is active.
	SupportsResize() bool

	// SupportsRawMode indicates whether VT/raw mode is supported.
	SupportsRawMode() bool

	// Mechanism returns a truthful description of the terminal backend in use.
	Mechanism() string

	// Supervise attaches the child process tree to the backend's lifecycle
	// supervisor. It is a no-op on platforms without a native tree primitive.
	Supervise() error
}

// NewBackend instantiates the optimal terminal backend for the current OS.
func NewBackend() Backend {
	return newPlatformBackend()
}

// NewBackendForProvider instantiates a terminal backend using provider-specific
// platform policy where a runtime requires a real pseudo-terminal.
func NewBackendForProvider(providerID string) Backend {
	return newPlatformBackendForProvider(providerID)
}

// BackendMechanismForProvider describes the terminal mechanism selected for a
// provider on the current platform.
func BackendMechanismForProvider(providerID string) string {
	return platformBackendMechanismForProvider(providerID)
}
