package doctor

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
)

func TestStorageProcessAliveOnEveryPlatform(t *testing.T) {
	if !storageProcessAlive(os.Getpid()) {
		t.Fatal("the running test process must count as alive")
	}
	finished := exec.Command("go", "version")
	if runtime.GOOS != "windows" {
		finished = exec.Command("/bin/sh", "-c", "exit 0")
	}
	if err := finished.Run(); err != nil {
		t.Skipf("cannot run a disposable process: %v", err)
	}
	if storageProcessAlive(finished.Process.Pid) || storageProcessAlive(0) {
		t.Fatal("a finished process must not count as alive")
	}
}
