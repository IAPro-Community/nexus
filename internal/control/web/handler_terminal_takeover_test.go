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

// Opening a terminal must not take the keyboard from whoever is typing on
// another device. Asking for it with a click still does.
func TestOpeningATerminalDoesNotTakeItFromAnotherDevice(t *testing.T) {
	runtimeID := "takeover-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "-")
	agentID := runtimeID + "-agent"
	startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
		return terminalAttachStatus(runtimeID, os.Getpid())
	})
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "test", ProfileID: "default",
		Workspace: t.TempDir(), PID: os.Getpid(), HostPID: os.Getpid(),
		State: registry.StateRunning, ControlLevel: registry.ControlLevelTerminal,
		ControlEndpoint: protocol.EndpointPath(runtimeID),
	}); err != nil {
		t.Fatalf("register runtime: %v", err)
	}
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	hub := NewTerminalHub(auth, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	defer server.Close()

	device := func() (*websocket.Conn, func(string) (*websocket.Conn, <-chan string)) {
		session, err := auth.CreateSession()
		if err != nil {
			t.Fatal(err)
		}
		header := http.Header{"Origin": {server.URL}, "Cookie": {sessionCookieName + "=" + session.ID}}
		open := func(firstMessage string) (*websocket.Conn, <-chan string) {
			conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), header)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = conn.Close() })
			roles := make(chan string, 16)
			go func() {
				for {
					var message TerminalMessage
					if err := conn.ReadJSON(&message); err != nil {
						return
					}
					if message.Type == "lease" {
						roles <- message.Role
					}
				}
			}()
			if err := conn.WriteMessage(websocket.TextMessage, []byte(firstMessage)); err != nil {
				t.Fatal(err)
			}
			return conn, roles
		}
		return nil, open
	}
	lastRole := func(roles <-chan string) string {
		role := ""
		for {
			select {
			case role = <-roles:
			case <-time.After(300 * time.Millisecond):
				return role
			}
		}
	}
	const onOpen = `{"type":"lease_acquire","if_free":true}`

	_, computer := device()
	_, typing := computer(onOpen)
	if role := lastRole(typing); role != "CONTROL" {
		t.Fatalf("the first to open = %q, want CONTROL", role)
	}

	_, other := device()
	second, watching := other(onOpen)
	if role := lastRole(watching); role != "VIEW_ONLY" {
		t.Fatalf("opening on another device = %q, want VIEW_ONLY", role)
	}
	if role := lastRole(typing); role == "VIEW_ONLY" {
		t.Fatal("whoever was typing lost the terminal because another device opened it")
	}

	// The same device opening it again, as after a reload, keeps typing.
	_, again := computer(onOpen)
	if role := lastRole(again); role != "CONTROL" {
		t.Fatalf("reopening on the same device = %q, want CONTROL", role)
	}

	if err := second.WriteMessage(websocket.TextMessage, []byte(`{"type":"lease_acquire"}`)); err != nil {
		t.Fatal(err)
	}
	if role := lastRole(watching); role != "CONTROL" {
		t.Fatalf("an explicit request = %q, want CONTROL", role)
	}
}
