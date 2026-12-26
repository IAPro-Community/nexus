package web

import (
	"sync"
	"sync/atomic"
	"time"
)

type terminalLeaseLockEntry struct {
	mu   sync.Mutex
	refs int
}

var terminalLeaseLocks = struct {
	sync.Mutex
	entries map[string]*terminalLeaseLockEntry
}{entries: make(map[string]*terminalLeaseLockEntry)}

// lockTerminalLease serializes lease epochs for one runtime without allowing a
// slow host to block unrelated agents. Entries disappear when the last waiter
// releases the lock.
func lockTerminalLease(runtimeID string) func() {
	terminalLeaseLocks.Lock()
	entry := terminalLeaseLocks.entries[runtimeID]
	if entry == nil {
		entry = &terminalLeaseLockEntry{}
		terminalLeaseLocks.entries[runtimeID] = entry
	}
	entry.refs++
	terminalLeaseLocks.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		terminalLeaseLocks.Lock()
		entry.refs--
		if entry.refs == 0 && terminalLeaseLocks.entries[runtimeID] == entry {
			delete(terminalLeaseLocks.entries, runtimeID)
		}
		terminalLeaseLocks.Unlock()
	}
}

var terminalLeaseEpoch atomic.Uint64

// nextTerminalLeaseEpoch remains monotonic within one process while also
// catching up to wall time after an older server process reconnects.
func nextTerminalLeaseEpoch() uint64 {
	for {
		previous := terminalLeaseEpoch.Load()
		candidate := uint64(time.Now().UnixNano())
		if candidate <= previous {
			candidate = previous + 1
		}
		if terminalLeaseEpoch.CompareAndSwap(previous, candidate) {
			return candidate
		}
	}
}
