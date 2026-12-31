//go:build !windows

package keepawake

import (
	"os/exec"
	"testing"
	"time"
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
	// A loaded machine may take longer than the usual wait to run the helper.
	// The refusal is reported as soon as it ends, so this does not slow the test.
	usual := helperSettle
	helperSettle = time.Minute
	t.Cleanup(func() { helperSettle = usual })
	if _, err := hold(exec.Command("sh", "-c", "sleep 0.5; exit 1")); err == nil {
		t.Fatal("a helper that exits must not count as held")
	}
}
