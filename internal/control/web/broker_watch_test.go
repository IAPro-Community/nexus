package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestAttachWatchChannelIsOpen(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	_ = b.Attach("agent-1", nil, true, &sync.Mutex{})
	ch := b.WatchRuntimeChanged("agent-1")
	if ch == nil {
		t.Fatal("attach must expose a runtime-changed channel")
	}
	select {
	case <-ch:
		t.Fatal("attach must not return an already-closed runtime-changed channel")
	default:
	}

	b.Detach("agent-1", nil)
	_ = b.Attach("agent-1", nil, true, &sync.Mutex{})
	ch2 := b.WatchRuntimeChanged("agent-1")
	if ch2 == nil {
		t.Fatal("reattach must expose a runtime-changed channel")
	}
	select {
	case <-ch2:
		t.Fatal("reattach must not inherit a closed runtime-changed channel")
	default:
	}
}

func TestAttachRecreatesNilRuntimeChanged(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.agents["agent-1"] = &agentTerminalState{
		agentID:     "agent-1",
		connections: make(map[*websocket.Conn]TerminalObserver),
	}
	_ = b.Attach("agent-1", nil, true, &sync.Mutex{})
	ch := b.WatchRuntimeChanged("agent-1")
	if ch == nil {
		t.Fatal("attach must recreate a missing runtime-changed channel")
	}
	select {
	case <-ch:
		t.Fatal("recreated channel must be open")
	default:
	}
}

func TestOversizedPromptGuardSurvivesTerminalDetachUntilPromptIsCleared(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.MarkMissionPromptBlocked("agent-1", "runtime-1", missionPromptBlockTooLarge)
	b.Detach("agent-1", nil)

	if b.MissionPromptBlockCode("agent-1", "runtime-1") != missionPromptBlockTooLarge {
		t.Fatal("blocked PTY prompt must remain guarded after the browser detaches")
	}
	b.ClearMissionPromptBlocked("agent-1", "runtime-other")
	if b.MissionPromptBlockCode("agent-1", "runtime-1") != missionPromptBlockTooLarge {
		t.Fatal("clearing another runtime must not release the guard")
	}
	b.ClearMissionPromptBlocked("agent-1", "runtime-1")
	if b.MissionPromptBlockCode("agent-1", "runtime-1") != "" {
		t.Fatal("explicit PTY cleanup must release the guard")
	}
}

func TestOversizedPromptGuardExpiresWhenRuntimeGenerationChanges(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.MarkMissionPromptBlocked("agent-1", "runtime-1", missionPromptBlockTooLarge)
	if b.MissionPromptBlockCode("agent-1", "runtime-2") != "" {
		t.Fatal("a different runtime must not inherit the old PTY line guard")
	}
	if b.MissionPromptBlockCode("agent-1", "runtime-1") != "" {
		t.Fatal("observing a new runtime must discard the stale guard")
	}
}

func TestMissionPromptBlockPreservesRecoveryReasonAcrossReconnect(t *testing.T) {
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	b.MarkMissionPromptBlocked("agent-1", "runtime-1", missionPromptBlockClearUnknown)

	if got := b.MissionPromptBlockCode("agent-1", "runtime-1"); got != missionPromptBlockClearUnknown {
		t.Fatalf("reconnect reason = %q, want %q", got, missionPromptBlockClearUnknown)
	}
}

func TestNotifyRuntimeChangedWritesFrameBeforeClosingWatcher(t *testing.T) {
	serverConnections := make(chan *websocket.Conn, 1)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			serverConnections <- conn
		}
	}))
	defer server.Close()
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	serverConn := <-serverConnections
	defer serverConn.Close()
	b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
	_ = b.Attach("agent-1", serverConn, true, &sync.Mutex{})
	watch := b.WatchRuntimeChanged("agent-1")
	watcherClosed := make(chan struct{})
	go func() {
		<-watch
		close(watcherClosed)
		_ = serverConn.Close()
	}()

	finished := make(chan struct{})
	go func() {
		b.NotifyRuntimeChanged("agent-1", "runtime-old", "runtime-new", "claude", "default", "")
		close(finished)
	}()
	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	var message TerminalMessage
	if err := client.ReadJSON(&message); err != nil {
		t.Fatalf("runtime_changed frame must reach the browser before watcher teardown: %v", err)
	}
	if message.Type != "runtime_changed" {
		t.Fatalf("unexpected frame before watcher close: %+v", message)
	}
	var payload struct {
		NewRuntimeID string `json:"new_runtime_id"`
	}
	if err := json.Unmarshal([]byte(message.Data), &payload); err != nil || payload.NewRuntimeID != "runtime-new" {
		t.Fatalf("runtime_changed payload=%q, err=%v", message.Data, err)
	}
	select {
	case <-watcherClosed:
	case <-time.After(3 * time.Second):
		t.Fatal("runtime watcher was not closed after the notification frame")
	}
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("runtime notification did not finish")
	}
}

func TestNotifyRuntimeChangedLockIsScopedToAgent(t *testing.T) {
	first := &agentTerminalState{agentID: "agent-1", runtimeID: "runtime-1", runtimeChanged: make(chan struct{})}
	second := &agentTerminalState{agentID: "agent-2", runtimeID: "runtime-2", runtimeChanged: make(chan struct{})}
	b := &AgentTerminalBroker{agents: map[string]*agentTerminalState{
		"agent-1": first,
		"agent-2": second,
	}}

	first.runtimeChangeMu.Lock()
	firstStarted := make(chan struct{})
	firstDone := make(chan struct{})
	go func() {
		close(firstStarted)
		b.NotifyRuntimeChanged("agent-1", "runtime-1", "runtime-1-next", "", "", "")
		close(firstDone)
	}()
	<-firstStarted
	select {
	case <-firstDone:
		t.Fatal("first agent notification should wait on its own runtime-change lock")
	case <-time.After(20 * time.Millisecond):
	}

	secondDone := make(chan struct{})
	go func() {
		b.NotifyRuntimeChanged("agent-2", "runtime-2", "runtime-2-next", "", "", "")
		close(secondDone)
	}()
	select {
	case <-secondDone:
	case <-time.After(time.Second):
		t.Fatal("one agent notification must not wait on another agent")
	}

	first.runtimeChangeMu.Unlock()
	select {
	case <-firstDone:
	case <-time.After(time.Second):
		t.Fatal("first agent notification did not complete after its lock was released")
	}
}
