package web

import (
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

// Reloading the page or losing the network must not hand the terminal to the
// device that was only watching it.
func TestDetachKeepsControlWithTheSameDevice(t *testing.T) {
	sameDevice := func(a, b string) bool { return a == b }
	for name, tc := range map[string]struct {
		observer string
		promoted bool
	}{
		"another device stays a viewer":   {observer: "phone", promoted: false},
		"another tab of the same browser": {observer: "desk", promoted: true},
	} {
		t.Run(name, func(t *testing.T) {
			b := &AgentTerminalBroker{agents: map[string]*agentTerminalState{}}
			writer, observer := &websocket.Conn{}, &websocket.Conn{}
			b.Attach("agent", writer, true, &sync.Mutex{})
			b.SetSession("agent", writer, "desk", sameDevice)
			b.Attach("agent", observer, true, &sync.Mutex{})
			b.SetSession("agent", observer, tc.observer, sameDevice)

			b.Detach("agent", writer)

			if got := b.IsWriter("agent", observer); got != tc.promoted {
				t.Fatalf("observer writes = %v, want %v", got, tc.promoted)
			}
		})
	}
}
