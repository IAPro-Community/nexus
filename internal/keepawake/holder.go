// Package keepawake stops the computer from idling to sleep while something
// needs to reach it, such as a phone using remote access. Closing a laptop lid
// still sleeps it.
package keepawake

import (
	"log/slog"
	"sync"
)

const reason = "Nexus: acesso remoto ligado"

// Holder keeps at most one wake request. A nil Holder does nothing.
type Holder struct {
	mu      sync.Mutex
	release func()
	acquire func(string) (func(), error)
}

// New returns a Holder that uses this system's wake request.
func New() *Holder { return &Holder{acquire: acquire} }

// Set holds or releases the request. A system that cannot hold one is only
// logged: remote access keeps working while the computer stays on.
func (h *Holder) Set(on bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case on && h.release == nil:
		release, err := h.acquire(reason)
		if err != nil {
			slog.Warn("could not keep the computer awake", "error", err)
			return
		}
		h.release = release
	case !on && h.release != nil:
		h.release()
		h.release = nil
	}
}
