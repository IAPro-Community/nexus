package handoff

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// TestSourceMayStillWriteUsesRecordedProviderIdentity pins the H3 writer barrier
// on the identity evidence each row actually carries:
//
//   - With a recorded ProviderGeneration, the generation-aware probe is
//     authoritative. A live PID that started well after the recorded generation
//     belongs to a recycled PID, so it cannot be a writer for this session and
//     must not keep a handoff blocked.
//   - A live PID inside the recorded generation (or a dead PID) decides alone.
//   - Legacy rows without a ProviderGeneration keep the conservative bare-PID
//     check: their identity cannot be verified, so a live PID is still treated
//     as a possible writer.
func TestSourceMayStillWriteUsesRecordedProviderIdentity(t *testing.T) {
	// A disposable process stands in for a recycled PID owner, so the test never
	// depends on the PID of another process on the machine.
	recycled := exec.Command("/bin/sh", "-c", "sleep 30")
	if err := recycled.Start(); err != nil {
		t.Skipf("cannot start a disposable helper process: %v", err)
	}
	t.Cleanup(func() { _ = recycled.Process.Kill(); _ = recycled.Wait() })
	if !registry.IsProcessAlive(recycled.Process.Pid) {
		t.Fatal("fixture helper process must be alive")
	}

	t.Run("recycled pid with recorded generation is not a writer", func(t *testing.T) {
		source := registry.RuntimeSession{
			PID:                recycled.Process.Pid,
			ProviderGeneration: time.Now().Add(-time.Minute).UnixNano(),
		}
		if source.ProviderLive() {
			t.Fatal("fixture must make the recorded generation reject the live PID")
		}
		if sourceMayStillWrite(source) {
			t.Fatal("a PID recycled from a foreign process must not keep the no-two-writers barrier closed")
		}
	})

	t.Run("live pid inside recorded generation is a writer", func(t *testing.T) {
		source := registry.RuntimeSession{
			PID:                recycled.Process.Pid,
			ProviderGeneration: time.Now().UnixNano(),
		}
		if !sourceMayStillWrite(source) {
			t.Fatal("a live PID born inside the recorded generation must block the handoff")
		}
	})

	t.Run("legacy row without generation stays conservative", func(t *testing.T) {
		if !sourceMayStillWrite(registry.RuntimeSession{PID: recycled.Process.Pid}) {
			t.Fatal("a legacy row without a provider generation cannot prove PID reuse and must keep the barrier closed")
		}
	})

	t.Run("dead pid is never a writer", func(t *testing.T) {
		if sourceMayStillWrite(registry.RuntimeSession{PID: 1 << 30, ProviderGeneration: time.Now().UnixNano()}) {
			t.Fatal("a dead PID must not block a safe handoff")
		}
		if sourceMayStillWrite(registry.RuntimeSession{PID: 1 << 30, ProviderGeneration: 0}) {
			t.Fatal("a dead PID without a generation must not block a safe handoff")
		}
	})
}

// The recycled-PID probe must not leak the test process identity: a nil PID or
// the current process still follow the same rule the barrier documents.
func TestSourceMayStillWriteKeepsCurrentProcessFenced(t *testing.T) {
	if !sourceMayStillWrite(registry.RuntimeSession{PID: os.Getpid()}) {
		t.Fatal("a legacy row pointing at a live process must stay fenced")
	}
	if sourceMayStillWrite(registry.RuntimeSession{PID: os.Getpid(), ProviderGeneration: time.Now().Add(-time.Hour).UnixNano()}) {
		t.Fatal("a generation recorded an hour before this process started proves PID reuse")
	}
}
