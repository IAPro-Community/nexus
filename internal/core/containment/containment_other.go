//go:build !linux

package containment

import (
	"errors"
	"os/exec"
)

// This build has no re-checkable containment primitive for the platform yet, so
// every token stays unproven. The reservation is kept blocked and recovery is an
// explicit operator action, never an assumption that descendants ended.
//
// Windows will verify via Job Object accounting; macOS has no equivalent
// lifecycle primitive. Both must be implemented and compiled on their own
// platform before this build may treat a token as proof.

// SupervisorMode is the argv marker of the supervisor helper. It is declared on
// every platform so the arg dispatch compiles, but only Linux implements it.
const SupervisorMode = "containment-supervisor"

// Supervisor is declared on every platform so callers compile; Start refuses on
// platforms without an implemented supervisor.
type Supervisor struct{}

// Start refuses on platforms without an implemented supervisor: starting an
// uncontained provider while claiming containment would be worse than a clear
// refusal.
func Start(string, []string, []string, StartOptions) (*Supervisor, error) {
	return nil, errors.New("containment supervisor is not implemented on this platform")
}

// NewCommand is present for cross-platform callers; unsupported platforms fail
// closed instead of returning a direct command that could be mistaken for a
// contained provider.
func NewCommand(string, []string, []string, StartOptions) (*exec.Cmd, Token, error) {
	return nil, Token{}, errors.New("containment supervisor is not implemented on this platform")
}

// Kill is unavailable without a supervisor.
func (s *Supervisor) Kill() error {
	return errors.New("containment supervisor is not implemented on this platform")
}

func verifySubreaper(*Token) Verdict {
	return Verdict{Reason: "subreaper containment cannot be re-checked on this platform"}
}

func proveNeverStarted(*Token) Verdict {
	return Verdict{Reason: "pre-start containment cannot be re-checked on this platform"}
}

// IsSupervisorInvocation reports whether argv asks for the supervisor helper.
func IsSupervisorInvocation(args []string) (bool, []string) {
	if len(args) == 0 || args[0] != SupervisorMode {
		return false, nil
	}
	return true, args[1:]
}

// RunSupervisor refuses on platforms without an implemented supervisor: starting
// an uncontained provider while claiming containment would be worse than a clear
// refusal.
func RunSupervisor([]string) int {
	return 2
}
