//go:build linux

package voice

import (
	"os/exec"
	"syscall"
)

// dieWithNexus leaves no engine holding memory after Nexus is killed.
func dieWithNexus(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}
