//go:build !windows

package keepawake

import (
	"os/exec"
	"testing"
)

func TestHoldEndsTheHelperOnRelease(t *testing.T) {
	cmd := exec.Command("cat")
	release, err := hold(cmd)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if cmd.ProcessState == nil {
		t.Fatal("helper still running after release")
	}
}

func TestHoldReportsAHelperThatIsRefused(t *testing.T) {
	if _, err := hold(exec.Command("false")); err == nil {
		t.Fatal("a helper that exits must not count as held")
	}
}
