//go:build linux

package web

import (
	"bufio"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const tunnelOwnerEnv = "NEXUS_TEST_TUNNEL_OWNER"

// TestTunnelOwnerProcess is the process that owns the tunnel in the test below.
func TestTunnelOwnerProcess(t *testing.T) {
	if os.Getenv(tunnelOwnerEnv) != "1" {
		t.Skip("only runs as the owner of the tunnel")
	}
	started := make(chan *exec.Cmd)
	go func() {
		// The thread of the request ends with it; the tunnel must not.
		runtime.LockOSThread()
		cmd := exec.Command("sleep", "60")
		if _, err := startOwnedProcess(cmd); err != nil {
			t.Error(err)
		}
		started <- cmd
	}()
	cmd := <-started
	time.Sleep(300 * time.Millisecond)
	_, _ = os.Stdout.WriteString("tunnel " + strconv.Itoa(cmd.Process.Pid) + "\n")
	time.Sleep(time.Minute)
}

// Nexus runs with KillMode=process, so nothing else would close the public
// address of a server that was killed.
func TestTunnelEndsWithTheServerThatOpenedIt(t *testing.T) {
	owner := exec.Command(os.Args[0], "-test.run=^TestTunnelOwnerProcess$")
	owner.Env = append(os.Environ(), tunnelOwnerEnv+"=1")
	out, err := owner.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = owner.Process.Kill() }()

	pid := 0
	for lines := bufio.NewScanner(out); lines.Scan(); {
		if text, ok := strings.CutPrefix(lines.Text(), "tunnel "); ok {
			pid, _ = strconv.Atoi(text)
			break
		}
	}
	if pid == 0 {
		t.Fatal("the owner did not start the tunnel")
	}
	defer func() { _ = syscall.Kill(pid, syscall.SIGKILL) }()
	if !runningProcess(pid) {
		t.Fatal("the tunnel ended with the request that opened it")
	}

	_ = owner.Process.Signal(syscall.SIGKILL)
	_ = owner.Wait()
	for deadline := time.Now().Add(10 * time.Second); runningProcess(pid); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the tunnel is still open after its server was killed")
		}
	}
}

func runningProcess(pid int) bool {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	_, state, _ := strings.Cut(string(stat), ") ")
	return !strings.HasPrefix(state, "Z")
}
