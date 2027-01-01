package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/gorilla/websocket"
)

// viewTerminal serves one agent terminal on a test host and returns how a
// viewer attaches and reads its next lease message.
func viewTerminal(t *testing.T, prefix string) (
	agentID string, runtimeID string, host *terminalAttachTestHost,
	dial func() *websocket.Conn, lease func(*websocket.Conn) TerminalMessage,
) {
	t.Helper()
	runtimeID = prefix + "-" + strings.TrimSpace(time.Now().Format("150405.000000000"))
	agentID = runtimeID + "-agent"
	host = startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
		return terminalAttachStatus(runtimeID, os.Getpid())
	})
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "test", ProfileID: "default",
		Workspace: t.TempDir(), PID: os.Getpid(), HostPID: os.Getpid(),
		State: registry.StateRunning, ControlLevel: registry.ControlLevelTerminal,
		ControlEndpoint: protocol.EndpointPath(runtimeID),
	}); err != nil {
		t.Fatal(err)
	}
	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	t.Cleanup(server.Close)

	dial = func() *websocket.Conn {
		conn, _, err := websocket.DefaultDialer.Dial(
			"ws"+strings.TrimPrefix(server.URL, "http")+"/?mode=view", http.Header{"Origin": []string{server.URL}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		return conn
	}
	lease = func(conn *websocket.Conn) TerminalMessage {
		for {
			var message TerminalMessage
			if err := conn.ReadJSON(&message); err != nil {
				t.Fatalf("read lease: %v", err)
			}
			if message.Type == "lease" {
				return message
			}
		}
	}

	return agentID, runtimeID, host, dial, lease
}

// Opening an agent to watch it takes no keyboard. The person asks for it by
// typing, and only then does this client write.
func TestTerminalViewModeTakesNoKeyboardUntilAsked(t *testing.T) {
	agentID, _, host, dial, lease := viewTerminal(t, "view")

	first := dial()
	if got := lease(first); got.Role != "VIEW_ONLY" || got.Code != leaseFreeCode {
		t.Fatalf("a free terminal must be watched, not taken: %+v", got)
	}
	// The role is announced again once the history has been sent.
	if got := lease(first); got.Role != "VIEW_ONLY" || got.Code != leaseFreeCode {
		t.Fatalf("the second announcement must agree: %+v", got)
	}
	if DefaultBroker().Writer(agentID) != nil {
		t.Fatal("opening the terminal took the keyboard")
	}
	// Its window still decides the size while nobody types.
	if err := first.WriteJSON(TerminalMessage{Type: "resize", Rows: 40, Cols: 100}); err != nil {
		t.Fatal(err)
	}
	host.waitFor(t, protocol.CmdResize)

	if err := first.WriteJSON(TerminalMessage{Type: "lease_acquire", IfFree: true}); err != nil {
		t.Fatal(err)
	}
	if got := lease(first); got.Role != "CONTROL" {
		t.Fatalf("typing must get the keyboard of a free terminal: %+v", got)
	}

	second := dial()
	if got := lease(second); got.Role != "VIEW_ONLY" || got.Code == leaseFreeCode {
		t.Fatalf("a terminal in use is not free: %+v", got)
	}
	// Leaving does not hand the keyboard to someone who only watches.
	_ = first.Close()
	time.Sleep(300 * time.Millisecond)
	if DefaultBroker().Writer(agentID) != nil {
		t.Fatal("a watcher was promoted without asking")
	}
}

// Whoever asks for a free keyboard checks it and takes it in one step: another
// device that got there first keeps it.
func TestFreeKeyboardIsNotTakenFromWhoeverGotItFirst(t *testing.T) {
	agentID, runtimeID, _, dial, lease := viewTerminal(t, "race")
	first := dial()
	lease(first)
	lease(first)
	second := dial()
	lease(second)
	lease(second)

	// Hold the terminal's lease lock, let the second ask, then give the
	// keyboard to the first before the second is served.
	unlock := lockTerminalLease(runtimeID)
	if err := second.WriteJSON(TerminalMessage{Type: "lease_acquire", IfFree: true}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	holder := DefaultBroker().anyConnectionExcept(agentID, nil)
	if holder == nil || !DefaultBroker().TakeControl(agentID, holder) {
		t.Fatal("could not give the keyboard to a viewer")
	}
	unlock()
	time.Sleep(200 * time.Millisecond)
	if DefaultBroker().Writer(agentID) != holder {
		t.Fatal("asking for a free keyboard took it from whoever holds it")
	}
}

// A viewer that saw the keyboard in use is told when it becomes free.
func TestViewersLearnThatTheKeyboardBecameFree(t *testing.T) {
	_, _, _, dial, lease := viewTerminal(t, "freed")
	first := dial()
	lease(first)
	lease(first)
	if err := first.WriteJSON(TerminalMessage{Type: "lease_acquire", IfFree: true}); err != nil {
		t.Fatal(err)
	}
	if got := lease(first); got.Role != "CONTROL" {
		t.Fatalf("lease = %+v", got)
	}
	second := dial()
	lease(second)
	lease(second)
	_ = first.Close()
	if got := lease(second); got.Role != "VIEW_ONLY" || got.Code != leaseFreeCode {
		t.Fatalf("the viewer was not told: %+v", got)
	}
}

// With nobody typing, one lone viewer fits the terminal to its window. A second
// device opening it must not shrink the first one's screen.
func TestOnlyALoneViewerSizesAFreeTerminal(t *testing.T) {
	agentID, _, _, dial, lease := viewTerminal(t, "size")
	first := dial()
	lease(first)
	lease(first)
	viewer := DefaultBroker().anyConnectionExcept(agentID, nil)
	if !DefaultBroker().MayResize(agentID, viewer, true) {
		t.Fatal("a lone viewer sizes a free terminal")
	}
	second := dial()
	lease(second)
	lease(second)
	other := DefaultBroker().anyConnectionExcept(agentID, viewer)
	if DefaultBroker().MayResize(agentID, other, true) || DefaultBroker().MayResize(agentID, viewer, true) {
		t.Fatal("two viewers: neither resizes what the other is reading")
	}
}

// anyConnectionExcept returns an attached connection of the agent other than skip.
func (b *AgentTerminalBroker) anyConnectionExcept(agentID string, skip *websocket.Conn) *websocket.Conn {
	b.mu.Lock()
	defer b.mu.Unlock()
	if state := b.agents[agentID]; state != nil {
		for conn := range state.connections {
			if conn != skip {
				return conn
			}
		}
	}
	return nil
}
