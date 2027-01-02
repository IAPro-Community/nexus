package web

import (
	"context"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const (
	// terminalObserveMode is the ?mode= value of a client that only watches.
	terminalObserveMode = "observe"
	// terminalViewMode is the ?mode= value of a client that opened the terminal
	// and takes the keyboard only when the person types.
	terminalViewMode = "view"
	// leaseFreeCode tells a viewer that nobody holds the keyboard.
	leaseFreeCode    = "LEASE_FREE"
	terminalSizePoll = time.Second
)

// terminalSizeKeeper tells a watching client the grid the terminal really has
// and puts that grid back after the client typed at its own size.
type terminalSizeKeeper struct {
	enabled bool
	read    func() ([2]int, bool)
	apply   func(rows, cols int)

	mu    sync.Mutex
	saved [2]int
}

func newTerminalSizeKeeper(sess registry.RuntimeSession, enabled bool) *terminalSizeKeeper {
	return &terminalSizeKeeper{
		enabled: enabled,
		read:    func() ([2]int, bool) { return currentTerminalSize(sess) },
		apply: func(rows, cols int) {
			client, err := protocol.NewClient(sess.RuntimeID)
			if err != nil {
				return
			}
			_ = client.Resize(rows, cols)
			_ = client.Close()
		},
	}
}

// remember keeps the size in use before this client starts typing.
func (k *terminalSizeKeeper) remember() {
	if !k.enabled {
		return
	}
	if size, ok := k.read(); ok {
		k.mu.Lock()
		k.saved = size
		k.mu.Unlock()
	}
}

// restore returns the remembered size once. A client that took the terminal
// over fits its own window, so its size must not be overwritten.
func (k *terminalSizeKeeper) restore(takenOver bool) {
	k.mu.Lock()
	size := k.saved
	k.saved = [2]int{}
	k.mu.Unlock()
	if !takenOver && size[0] > 0 && size[1] > 0 {
		k.apply(size[0], size[1])
	}
}

// announce sends the current grid when it differs from last. An unknown size
// is never invented: the client keeps the one it has.
func (k *terminalSizeKeeper) announce(last [2]int, send func(any) error) [2]int {
	size, ok := k.read()
	if !ok || size == last {
		return last
	}
	_ = send(TerminalMessage{Type: "size", Rows: size[0], Cols: size[1]})
	return size
}

func (k *terminalSizeKeeper) follow(last [2]int, send func(any) error, stop <-chan struct{}) {
	ticker := time.NewTicker(terminalSizePoll)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			last = k.announce(last, send)
		}
	}
}

// currentTerminalSize asks the operating system first, because hosts started
// by an older Nexus do not report their size.
func currentTerminalSize(sess registry.RuntimeSession) ([2]int, bool) {
	if size, ok := processTerminalSize(sess.PID); ok {
		return size, true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	client, err := protocol.NewClientContext(ctx, sess.RuntimeID)
	if err != nil {
		return [2]int{}, false
	}
	defer func() { _ = client.Close() }()
	status, err := client.PingStatusContext(ctx)
	if err != nil || status.Rows <= 0 || status.Cols <= 0 {
		return [2]int{}, false
	}
	return [2]int{status.Rows, status.Cols}, true
}
