//go:build linux

package web

import (
	"os/exec"
	"runtime"
	"sync"
	"syscall"
)

// startOwnedProcess starts cmd so that the kernel ends it when this server dies,
// even by SIGKILL. The service keeps the processes it leaves behind, and a tunnel
// without its server would hold a public address open.
//
// The kernel watches the thread that started the process, not the program, so one
// thread stays reserved until release is called after the process exits.
func startOwnedProcess(cmd *exec.Cmd) (release func(), err error) {
	started := make(chan error)
	exited := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if cmd.SysProcAttr == nil {
			cmd.SysProcAttr = &syscall.SysProcAttr{}
		}
		cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
		err := cmd.Start()
		started <- err
		if err == nil {
			<-exited
		}
	}()
	return sync.OnceFunc(func() { close(exited) }), <-started
}
