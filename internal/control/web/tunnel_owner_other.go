//go:build !linux

package web

import "os/exec"

// startOwnedProcess only starts cmd: the other systems have no equivalent of the
// signal Linux sends when the parent dies.
func startOwnedProcess(cmd *exec.Cmd) (release func(), err error) {
	return func() {}, cmd.Start()
}
