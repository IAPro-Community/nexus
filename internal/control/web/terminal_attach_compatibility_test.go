package web

import (
	"bufio"
	"encoding/json"
	"net"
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

type terminalAttachTestHost struct {
	listener net.Listener
	status   func() protocol.StatusData
	seen     chan protocol.CommandType
	done     chan struct{}
}

func startTerminalAttachTestHost(t *testing.T, runtimeID string, status func() protocol.StatusData) *terminalAttachTestHost {
	t.Helper()
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatalf("listen for runtime control endpoint: %v", err)
	}
	h := &terminalAttachTestHost{
		listener: listener,
		status:   status,
		seen:     make(chan protocol.CommandType, 16),
		done:     make(chan struct{}),
	}
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go h.serve(conn)
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
	})
	return h
}

func (h *terminalAttachTestHost) serve(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		line = extractAttachedTestRequestFrame(line)
		if len(line) == 0 {
			continue
		}
		var request protocol.Request
		if json.Unmarshal(line, &request) != nil {
			continue
		}
		h.seen <- request.Command
		response := protocol.Response{
			Version:       protocol.ProtocolVersion,
			ID:            request.ID,
			CorrelationID: request.ID,
			OK:            true,
			Timestamp:     time.Now(),
		}
		switch request.Command {
		case protocol.CmdPing, protocol.CmdStatus:
			raw, _ := json.Marshal(h.status())
			response.Data = raw
			response.Code = "STATUS_OK"
		case protocol.CmdAttach:
			raw, _ := json.Marshal("")
			response.Data = raw
		case protocol.CmdLeaseAcquire:
			response.Code = "LEASE_ACQUIRED"
		case protocol.CmdLeaseRelease:
			response.Code = "LEASE_RELEASED"
		}
		frame, marshalErr := json.Marshal(response)
		if marshalErr != nil {
			return
		}
		if _, writeErr := conn.Write(append(frame, '\n')); writeErr != nil {
			return
		}
	}
}

func (h *terminalAttachTestHost) waitFor(t *testing.T, want protocol.CommandType) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case command := <-h.seen:
			if command == want {
				return
			}
		case <-deadline:
			t.Fatalf("host did not receive %s; saw commands before timeout", want)
		}
	}
}

func terminalAttachStatus(runtimeID string, pid int) protocol.StatusData {
	return protocol.StatusData{
		RuntimeID: runtimeID,
		PID:       pid,
		HostPID:   os.Getpid(),
		State:     string(registry.StateRunning),
	}
}

func TestTerminalAttachAllowsLiveHostWithStaleBinaryFingerprint(t *testing.T) {
	runtimeID := "binary-upgraded-" + strings.TrimSpace(time.Now().Format("150405.000000000"))
	agentID := runtimeID + "-agent"
	host := startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
		return terminalAttachStatus(runtimeID, os.Getpid())
	})
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:                 runtimeID,
		AgentID:                   agentID,
		ProviderID:                "test",
		ProfileID:                 "default",
		Workspace:                 t.TempDir(),
		PID:                       os.Getpid(),
		HostPID:                   os.Getpid(),
		HostBinaryPath:            "/missing/old-nexus",
		HostBinaryFingerprint:     strings.Repeat("0", 64),
		ProviderBinaryPath:        "/missing/old-provider",
		ProviderBinaryFingerprint: strings.Repeat("1", 64),
		State:                     registry.StateRunning,
		ControlLevel:              registry.ControlLevelTerminal,
		ControlEndpoint:           protocol.EndpointPath(runtimeID),
	}); err != nil {
		t.Fatalf("register runtime: %v", err)
	}

	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	invalidOrigin := http.Header{"Origin": []string{"https://untrusted.example"}}
	_, response, err := websocket.DefaultDialer.Dial(wsURL, invalidOrigin)
	if err == nil {
		t.Fatal("expected untrusted Origin to be rejected")
	}
	if response == nil || response.StatusCode != http.StatusForbidden {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("expected 403 for untrusted Origin, got %d", status)
	}
	stored, ok := reg.Get(runtimeID)
	if !ok || stored.State != registry.StateRunning {
		t.Fatalf("untrusted Origin must not mutate runtime state, got %+v (found=%v)", stored, ok)
	}

	header := http.Header{"Origin": []string{server.URL}}
	conn, response, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("expected attach to a live upgraded host, got HTTP %d: %v", status, err)
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	sawControl := false
	for !sawControl {
		var message struct {
			Type string `json:"type"`
			Code string `json:"code"`
			Role string `json:"role"`
		}
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read attach frame: %v", err)
		}
		if message.Type == "error" {
			t.Fatalf("unexpected attach error: %+v", message)
		}
		if message.Type == "lease" && message.Role == "CONTROL" {
			sawControl = true
		}
	}
	host.waitFor(t, protocol.CmdAttach)
	stored, ok = reg.Get(runtimeID)
	if !ok || stored.State != registry.StateRunning {
		t.Fatalf("live host must stay RUNNING after upgrade-compatible attach, got %+v (found=%v)", stored, ok)
	}
}

func TestTerminalAttachProcessIdentityMismatchReturnsActionableWebSocketError(t *testing.T) {
	runtimeID := "identity-mismatch-" + strings.TrimSpace(time.Now().Format("150405.000000000"))
	agentID := runtimeID + "-agent"
	host := startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
		status := terminalAttachStatus(runtimeID, os.Getpid())
		status.HostGeneration = 999 // the live process is a different generation
		return status
	})
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:       runtimeID,
		AgentID:         agentID,
		ProviderID:      "test",
		ProfileID:       "default",
		Workspace:       t.TempDir(),
		PID:             os.Getpid(),
		HostPID:         os.Getpid(),
		State:           registry.StateRunning,
		ControlLevel:    registry.ControlLevelTerminal,
		ControlEndpoint: protocol.EndpointPath(runtimeID),
	}); err != nil {
		t.Fatalf("register runtime: %v", err)
	}

	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	defer server.Close()

	header := http.Header{"Origin": []string{server.URL}}
	conn, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), header)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("expected structured WebSocket error, got HTTP %d: %v", status, err)
	}
	defer conn.Close()

	var message struct {
		Type string `json:"type"`
		Code string `json:"code"`
	}
	if err := conn.ReadJSON(&message); err != nil {
		t.Fatalf("read structured attach error: %v", err)
	}
	if message.Type != "error" || message.Code != "RUNTIME_ATTACH_INCOMPATIBLE" {
		t.Fatalf("expected runtime incompatibility code, got %+v", message)
	}
	host.waitFor(t, protocol.CmdPing)

	stored, ok := reg.Get(runtimeID)
	if !ok || stored.State != registry.StateStale {
		t.Fatalf("expected incompatible runtime to remain registered as STALE, got %+v (found=%v)", stored, ok)
	}
	if !registry.IsProcessAlive(os.Getpid()) {
		t.Fatal("attach rejection must not terminate the existing runtime host process")
	}
}

func TestTerminalObserveReleasesLegacyImplicitHostLease(t *testing.T) {
	runtimeID := "legacy-observe-" + strings.TrimSpace(time.Now().Format("150405.000000000"))
	agentID := runtimeID + "-agent"
	host := startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
		return terminalAttachStatus(runtimeID, os.Getpid())
	})
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:       runtimeID,
		AgentID:         agentID,
		ProviderID:      "test",
		ProfileID:       "default",
		Workspace:       t.TempDir(),
		PID:             os.Getpid(),
		HostPID:         os.Getpid(),
		State:           registry.StateRunning,
		ControlLevel:    registry.ControlLevelTerminal,
		ControlEndpoint: protocol.EndpointPath(runtimeID),
	}); err != nil {
		t.Fatalf("register runtime: %v", err)
	}
	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	defer server.Close()

	header := http.Header{"Origin": []string{server.URL}}
	conn, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/?mode=observe", header)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("connect observer terminal (HTTP %d): %v", status, err)
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	sawViewOnly := false
	for !sawViewOnly {
		var message struct {
			Type string `json:"type"`
			Role string `json:"role"`
		}
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read observer lease frame: %v", err)
		}
		if message.Type == "error" {
			t.Fatalf("unexpected observer attach error: %+v", message)
		}
		if message.Type == "lease" && message.Role == "VIEW_ONLY" {
			sawViewOnly = true
		}
	}
	host.waitFor(t, protocol.CmdAttach)
	host.waitFor(t, protocol.CmdLeaseRelease)
	select {
	case command := <-host.seen:
		if command == protocol.CmdLeaseAcquire {
			t.Fatal("observer must not acquire a host lease")
		}
	case <-time.After(50 * time.Millisecond):
	}
}

func TestTerminalAttachRecoversLiveStaleRuntimeFromHostState(t *testing.T) {
	runtimeID := "stale-recover-" + strings.TrimSpace(time.Now().Format("150405.000000000"))
	agentID := runtimeID + "-agent"
	host := startTerminalAttachTestHost(t, runtimeID, func() protocol.StatusData {
		status := terminalAttachStatus(runtimeID, os.Getpid())
		status.State = string(registry.StateWaiting)
		status.AttentionReason = "APPROVAL"
		status.AttentionKind = "needs_user"
		status.PromptKind = "yn"
		return status
	})
	reg := registry.NewRegistry("")
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:       runtimeID,
		AgentID:         agentID,
		ProviderID:      "test",
		ProfileID:       "default",
		Workspace:       t.TempDir(),
		PID:             os.Getpid(),
		HostPID:         os.Getpid(),
		State:           registry.StateStale,
		AttentionReason: "APPROVAL",
		AttentionKind:   "needs_user",
		PromptKind:      "yn",
		ControlLevel:    registry.ControlLevelTerminal,
		ControlEndpoint: protocol.EndpointPath(runtimeID),
	}); err != nil {
		t.Fatalf("register stale runtime: %v", err)
	}

	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	defer server.Close()

	header := http.Header{"Origin": []string{server.URL}}
	conn, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), header)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("expected STALE live runtime recovery, got HTTP %d: %v", status, err)
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	sawControl := false
	for !sawControl {
		var message struct {
			Type string `json:"type"`
			Role string `json:"role"`
		}
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read recovery attach frame: %v", err)
		}
		if message.Type == "error" {
			t.Fatalf("unexpected error during stale recovery: %+v", message)
		}
		if message.Type == "lease" && message.Role == "CONTROL" {
			sawControl = true
		}
	}
	host.waitFor(t, protocol.CmdAttach)

	stored, ok := reg.Get(runtimeID)
	if !ok || stored.State != registry.StateWaiting {
		t.Fatalf("expected STALE live runtime restored to WAITING, got %+v (found=%v)", stored, ok)
	}
	if stored.AttentionKind != "needs_user" || stored.PromptKind != "yn" || stored.AttentionReason != "APPROVAL" {
		t.Fatalf("attention metadata must be preserved when restoring STALE row: %+v", stored)
	}
}
