package runtime

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestCaptureLimitAndStartCallback(t *testing.T) {
	if os.Getenv("NEXUS_TEST_CAPTURE") == "yes" {
		_, _ = os.Stdout.Write(make([]byte, maxCaptureBytes+1))
		os.Exit(0)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	starts := 0
	out, err := RunCommandCaptureWithPID(context.Background(), exe, []string{"-test.run=^TestCaptureLimitAndStartCallback$"}, append(os.Environ(), "NEXUS_TEST_CAPTURE=yes"), "", func(pid int) {
		if pid <= 0 {
			t.Fatal("bad pid")
		}
		starts++
	})
	if !errors.Is(err, ErrCaptureLimit) || len(out) != maxCaptureBytes || starts != 1 {
		t.Fatalf("len=%d starts=%d err=%v", len(out), starts, err)
	}
}
