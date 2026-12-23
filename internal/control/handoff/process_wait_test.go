package handoff

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestWaitForProcessStopHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	started := time.Now()
	if waitForProcessStop(ctx, os.Getpid(), time.Second) {
		t.Fatal("waitForProcessStop returned success for a canceled context")
	}
	if elapsed := time.Since(started); elapsed >= 100*time.Millisecond {
		t.Fatalf("cancellation took %s", elapsed)
	}
}

// Nothing listens on this endpoint, so the dial keeps retrying until its
// deadline. Canceling the handoff must end that wait.
func TestRequestSourceStopHonorsCancellationWhileDialing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		requestSourceStop(ctx, "stop-dial-cancel")
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("dial returned before cancellation; the test no longer covers the retry wait")
	case <-time.After(100 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("canceled source stop kept dialing")
	}
}
