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

// Opening an agent to watch it takes no keyboard. The person asks for it by
// typing, and only then does this client write.
func TestTerminalViewModeTakesNoKeyboardUntilAsked(t *testing.T) {
	runtimeID := "view-" + strings.TrimSpace(time.Now().Format("150405.000000000"))
	agentID := runtimeID + "-agent"
	host := startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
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
	defer server.Close()

	dial := func() *websocket.Conn {
		conn, _, err := websocket.DefaultDialer.Dial(
			"ws"+strings.TrimPrefix(server.URL, "http")+"/?mode=view", http.Header{"Origin": []string{server.URL}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		return conn
	}
	lease := func(conn *websocket.Conn) TerminalMessage {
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
