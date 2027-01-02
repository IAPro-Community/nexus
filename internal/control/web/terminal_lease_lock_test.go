package web

import (
	"testing"
	"time"
)

func TestTerminalLeaseLocksAreIndependentByRuntime(t *testing.T) {
	unlockFirst := lockTerminalLease("runtime-a")
	defer unlockFirst()

	secondAcquired := make(chan struct{})
	go func() {
		unlockSecond := lockTerminalLease("runtime-b")
		close(secondAcquired)
		unlockSecond()
	}()

	select {
	case <-secondAcquired:
	case <-time.After(time.Second):
		t.Fatal("a held lease lock for another runtime blocked acquisition")
	}
}

func TestTerminalLeaseEpochIsMonotonic(t *testing.T) {
	first := nextTerminalLeaseEpoch()
	second := nextTerminalLeaseEpoch()
	if second <= first {
		t.Fatalf("lease epochs did not increase: first=%d second=%d", first, second)
	}
}
