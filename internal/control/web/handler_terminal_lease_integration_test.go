package web

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/gorilla/websocket"
)

func TestTerminalHubDoesNotGrantControlWhenHostRejectsLease(t *testing.T) {
	runtimeID := "terminal-lease-rejected-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "-")
	agentID := runtimeID + "-agent"
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatalf("listen for runtime attach: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	hostResult := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			hostResult <- acceptErr
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		writeResponse := func(response protocol.Response) error {
			frame, marshalErr := json.Marshal(response)
			if marshalErr != nil {
				return marshalErr
			}
			_, writeErr := conn.Write(append(frame, '\n'))
			return writeErr
		}
		attachFrame, readErr := reader.ReadBytes('\n')
		if readErr != nil {
			hostResult <- readErr
			return
		}
		var attachRequest protocol.Request
		if readErr = json.Unmarshal(attachFrame, &attachRequest); readErr != nil {
			hostResult <- readErr
			return
		}
		attachResponse, _ := protocol.NewResponse("")
		attachResponse.ID = attachRequest.ID
		if writeErr := writeResponse(attachResponse); writeErr != nil {
			hostResult <- writeErr
			return
		}
		leaseFrame, readErr := reader.ReadBytes('\n')
		if readErr != nil {
			hostResult <- readErr
			return
		}
		var leaseRequest protocol.Request
		if readErr = json.Unmarshal(leaseFrame, &leaseRequest); readErr != nil {
			hostResult <- readErr
			return
		}
		if leaseRequest.Command != protocol.CmdLeaseAcquire {
			hostResult <- io.ErrUnexpectedEOF
			return
		}
		rejection := protocol.NewErrorResponse("lease_stale")
		rejection.CorrelationID = leaseRequest.ID
		if writeErr := writeResponse(rejection); writeErr != nil {
			hostResult <- writeErr
			return
		}
		hostResult <- nil
		_, _ = io.Copy(io.Discard, conn)
	}()

	session := registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "test", ProfileID: "default",
		Workspace: t.TempDir(), State: registry.StateRunning, Transport: "mock",
		ControlEndpoint: protocol.EndpointPath(runtimeID), ProjectID: "project-test",
	}
	reg := registry.NewRegistry("")
	if err := reg.Register(session); err != nil {
		t.Fatalf("register terminal fixture: %v", err)
	}
	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	t.Cleanup(server.Close)
	conn, response, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(server.URL, "http"),
		http.Header{"Origin": []string{server.URL}},
	)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("connect terminal WebSocket (HTTP %d): %v", status, err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	sawViewOnly := false
	sawLeaseError := false
	for !sawViewOnly || !sawLeaseError {
		var message TerminalMessage
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read lease rejection frame: %v", err)
		}
		if message.Type == "lease" && message.Role == "CONTROL" {
			t.Fatal("browser was granted CONTROL after SessionHost rejected lease acquisition")
		}
		if message.Type == "lease" && message.Role == "VIEW_ONLY" {
			sawViewOnly = true
		}
		if message.Type == "error" && message.Code == "HOST_LEASE_WRITE_FAILED" {
			sawLeaseError = true
		}
	}
	select {
	case err := <-hostResult:
		if err != nil {
			t.Fatalf("fake SessionHost lease response: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("fake SessionHost did not process lease acquisition")
	}
}

func TestTerminalHubPreservesReadAheadOutputAfterAttach(t *testing.T) {
	runtimeID := "terminal-read-ahead-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000000000"), ".", "-")
	agentID := runtimeID + "-agent"
	listener, err := protocol.Listen(runtimeID)
	if err != nil {
		t.Fatalf("listen for runtime attach: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	hostResult := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			hostResult <- acceptErr
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		attachFrame, readErr := reader.ReadBytes('\n')
		if readErr != nil {
			hostResult <- readErr
			return
		}
		var attachRequest protocol.Request
		if readErr = json.Unmarshal(attachFrame, &attachRequest); readErr != nil {
			hostResult <- readErr
			return
		}
		attachResponse, _ := protocol.NewResponse("")
		attachResponse.ID = attachRequest.ID
		attachBytes, marshalErr := json.Marshal(attachResponse)
		if marshalErr != nil {
			hostResult <- marshalErr
			return
		}
		// Put PTY output in the same write as the attach response. The RPC
		// client's buffered reader may read ahead beyond the response newline.
		if _, writeErr := conn.Write(append(append(attachBytes, '\n'), []byte("HELLO")...)); writeErr != nil {
			hostResult <- writeErr
			return
		}
		leaseFrame, readErr := reader.ReadBytes('\n')
		if readErr != nil {
			hostResult <- readErr
			return
		}
		var leaseRequest protocol.Request
		if readErr = json.Unmarshal(leaseFrame, &leaseRequest); readErr != nil {
			hostResult <- readErr
			return
		}
		if leaseRequest.Command != protocol.CmdLeaseAcquire {
			hostResult <- io.ErrUnexpectedEOF
			return
		}
		leaseResponse := protocol.Response{
			Version:       protocol.ProtocolVersion,
			OK:            true,
			Code:          "LEASE_ACQUIRED",
			CorrelationID: leaseRequest.ID,
			Timestamp:     time.Now(),
		}
		leaseBytes, marshalErr := json.Marshal(leaseResponse)
		if marshalErr != nil {
			hostResult <- marshalErr
			return
		}
		if _, writeErr := conn.Write(append(leaseBytes, '\n')); writeErr != nil {
			hostResult <- writeErr
			return
		}
		hostResult <- nil
		_, _ = io.Copy(io.Discard, conn)
	}()

	session := registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "test", ProfileID: "default",
		Workspace: t.TempDir(), State: registry.StateRunning, Transport: "mock",
		ControlEndpoint: protocol.EndpointPath(runtimeID), ProjectID: "project-test",
	}
	reg := registry.NewRegistry("")
	if err := reg.Register(session); err != nil {
		t.Fatalf("register terminal fixture: %v", err)
	}
	hub := NewTerminalHub(nil, reg)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.HandleWebSocket(w, r, agentID, runtimeID)
	}))
	t.Cleanup(server.Close)
	conn, response, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(server.URL, "http"),
		http.Header{"Origin": []string{server.URL}},
	)
	if err != nil {
		status := 0
		if response != nil {
			status = response.StatusCode
		}
		t.Fatalf("connect terminal WebSocket (HTTP %d): %v", status, err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	sawOutput := false
	sawControl := false
	for !sawOutput || !sawControl {
		var message TerminalMessage
		if err := conn.ReadJSON(&message); err != nil {
			t.Fatalf("read terminal startup frame: %v (output=%v control=%v)", err, sawOutput, sawControl)
		}
		if message.Type == "output" && strings.Contains(message.Data, "HELLO") {
			sawOutput = true
		}
		if message.Type == "lease" && message.Role == "CONTROL" {
			sawControl = true
		}
	}
	select {
	case err := <-hostResult:
		if err != nil {
			t.Fatalf("fake SessionHost attach/lease flow: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("fake SessionHost did not process attach and lease acquisition")
	}
}
