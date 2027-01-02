package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestProtocolSerialization(t *testing.T) {
	req, err := NewRequest(CmdResize, ResizePayload{Rows: 24, Cols: 80})
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	if req.Command != CmdResize {
		t.Errorf("expected CmdResize, got %s", req.Command)
	}
	if req.ID == "" {
		t.Errorf("expected request ID to be populated")
	}

	resp, err := NewResponse(StatusData{
		RuntimeID:          "rt-123",
		State:              "RUNNING",
		PID:                42,
		ProviderGeneration: 123456,
		HostPID:            7,
		HostGeneration:     654321,
	})
	if err != nil {
		t.Fatalf("failed to create response: %v", err)
	}
	if !resp.OK {
		t.Errorf("expected OK true")
	}
	var status StatusData
	if err := json.Unmarshal(resp.Data, &status); err != nil {
		t.Fatalf("failed to decode status data: %v", err)
	}
	if status.ProviderGeneration != 123456 || status.HostGeneration != 654321 {
		t.Fatalf("process generations were not serialized: %+v", status)
	}

	errResp := NewErrorResponse("something went wrong")
	if errResp.OK || errResp.Error != "something went wrong" {
		t.Errorf("unexpected error response: %+v", errResp)
	}
}

func TestControlResponseHasStableEnvelope(t *testing.T) {
	resp := NewControlResponse(ControlResult{
		OK: true, Code: "STOP_REQUESTED", RuntimeID: "rt-1", Action: string(CmdStop),
		State: "STOPPING", Message: "stop requested", CorrelationID: "lineage-1",
	})
	if !resp.OK || resp.Code != "STOP_REQUESTED" || resp.RuntimeID != "rt-1" || resp.Action != string(CmdStop) || resp.State != "STOPPING" || resp.CorrelationID != "lineage-1" {
		t.Fatalf("unexpected control response: %+v", resp)
	}
	var payload ControlResult
	if err := json.Unmarshal(resp.Data, &payload); err != nil {
		t.Fatal(err)
	}
	if payload != (ControlResult{OK: true, Code: "STOP_REQUESTED", RuntimeID: "rt-1", Action: string(CmdStop), State: "STOPPING", Message: "stop requested", CorrelationID: "lineage-1"}) {
		t.Fatalf("unexpected response data: %+v", payload)
	}
}

func TestSendContextInterruptsBlockedConnection(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	client := &Client{runtimeID: "context-test", conn: clientConn, reader: bufio.NewReader(clientConn)}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	started := time.Now()
	_, err := client.SendContext(ctx, CmdPing, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("SendContext error = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(started); elapsed >= time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
	if client.conn != nil {
		t.Fatal("canceled transport remained reusable after an interrupted RPC")
	}
}

func TestClientServerCommunication(t *testing.T) {
	runtimeID := "test-rt-001"
	l, err := Listen(runtimeID)
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer l.Close()

	// Mock Server
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadBytes('\n')
			if err != nil {
				return
			}
			var req Request
			if err := json.Unmarshal(line, &req); err != nil {
				return
			}

			var resp Response
			switch req.Command {
			case CmdPing:
				resp, _ = NewResponse("pong")
			case CmdStatus:
				resp, _ = NewResponse(StatusData{
					RuntimeID: runtimeID,
					State:     "RUNNING",
					PID:       1001,
				})
			default:
				resp = NewErrorResponse("unknown command")
			}
			data, _ := json.Marshal(resp)
			_, _ = conn.Write(append(data, '\n'))
		}
	}()

	client, err := NewClient(runtimeID)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	if err := client.Ping(); err != nil {
		t.Errorf("ping failed: %v", err)
	}

	st, err := client.Status()
	if err != nil {
		t.Fatalf("status failed: %v", err)
	}
	if st.RuntimeID != runtimeID || st.State != "RUNNING" || st.PID != 1001 {
		t.Errorf("unexpected status data: %+v", st)
	}
}

func TestSubmitPromptRequestUsesDedicatedCommandAndPayload(t *testing.T) {
	req, err := NewRequest(CmdSubmitPrompt, SubmitPromptPayload{Prompt: "/ai literal prompt"})
	if err != nil {
		t.Fatal(err)
	}
	if req.Command != CmdSubmitPrompt {
		t.Fatalf("command=%s", req.Command)
	}
	var payload SubmitPromptPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Prompt != "/ai literal prompt" {
		t.Fatalf("prompt=%q", payload.Prompt)
	}
}

func TestPingStatusContextFallsBackToStatusForLegacyPong(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	serverErr := make(chan error, 2)
	go func() {
		reader := bufio.NewReader(serverConn)
		for attempt := 0; attempt < 2; attempt++ {
			line, err := reader.ReadBytes('\n')
			if err != nil {
				serverErr <- err
				return
			}
			var req Request
			if err := json.Unmarshal(line, &req); err != nil {
				serverErr <- err
				return
			}
			var resp Response
			switch attempt {
			case 0:
				if req.Command != CmdPing {
					serverErr <- errors.New("first request was not ping")
					return
				}
				resp, err = NewResponse("pong")
			case 1:
				if req.Command != CmdStatus {
					serverErr <- errors.New("legacy ping fallback did not call status")
					return
				}
				resp, err = NewResponse(StatusData{RuntimeID: "legacy", PID: 42, HostPID: 7, State: "RUNNING"})
			}
			if err != nil {
				serverErr <- err
				return
			}
			frame, err := json.Marshal(resp)
			if err != nil {
				serverErr <- err
				return
			}
			if _, err := serverConn.Write(append(frame, '\n')); err != nil {
				serverErr <- err
				return
			}
		}
		serverErr <- nil
	}()

	client := &Client{runtimeID: "legacy", conn: clientConn, reader: bufio.NewReader(clientConn)}
	status, err := client.PingStatusContext(context.Background())
	if err != nil {
		t.Fatalf("legacy ping fallback failed: %v", err)
	}
	if status.RuntimeID != "legacy" || status.PID != 42 || status.HostPID != 7 || status.State != "RUNNING" {
		t.Fatalf("unexpected status from fallback: %+v", status)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("mock legacy host failed: %v", err)
	}
}

func TestPingStatusContextRejectsMalformedPingWithoutFallback(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	serverErr := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(serverConn)
		line, err := reader.ReadBytes('\n')
		if err != nil {
			serverErr <- err
			return
		}
		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			serverErr <- err
			return
		}
		resp, _ := NewResponse("not-a-status")
		frame, _ := json.Marshal(resp)
		_, err = serverConn.Write(append(frame, '\n'))
		serverErr <- err
	}()

	client := &Client{runtimeID: "malformed", conn: clientConn, reader: bufio.NewReader(clientConn)}
	if _, err := client.PingStatusContext(context.Background()); err == nil {
		t.Fatal("malformed ping data must not fall back to status")
	}
	_ = client.Close()
	if err := <-serverErr; err != nil {
		t.Fatalf("mock host failed: %v", err)
	}
}

func TestSendAttachAcceptsEscapedFullTerminalHistory(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	// ANSI control bytes expand sixfold when JSON-encoded (\u001b), which is
	// why an in-memory history well under the host's 3 MiB ring can exceed the
	// generic 1 MiB RPC line budget after escaping.
	history := strings.Repeat("\x1b[31m", 200_000)
	serverErr := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(serverConn)
		if _, err := reader.ReadBytes('\n'); err != nil {
			serverErr <- err
			return
		}
		resp, err := NewResponse(history)
		if err != nil {
			serverErr <- err
			return
		}
		frame, err := json.Marshal(resp)
		if err != nil {
			serverErr <- err
			return
		}
		if len(frame) <= MaxRPCResponseSize {
			serverErr <- errors.New("test fixture must exceed the generic RPC response limit")
			return
		}
		_, err = serverConn.Write(append(frame, '\n'))
		serverErr <- err
	}()

	client := &Client{runtimeID: "attach-history-limit", conn: clientConn, reader: bufio.NewReader(clientConn)}
	resp, err := client.Send(CmdAttach, nil)
	if err != nil {
		t.Fatalf("attach response rejected: %v", err)
	}
	var got string
	if err := json.Unmarshal(resp.Data, &got); err != nil {
		t.Fatalf("decode attach history: %v", err)
	}
	if got != history {
		t.Fatalf("attach history mismatch: got %d bytes, want %d", len(got), len(history))
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("mock host failed: %v", err)
	}
}

func TestSendNonAttachStillRejectsResponseBeyondGenericLimit(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	serverErr := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(serverConn)
		if _, err := reader.ReadBytes('\n'); err != nil {
			serverErr <- err
			return
		}
		resp, err := NewResponse(strings.Repeat("x", MaxRPCResponseSize))
		if err != nil {
			serverErr <- err
			return
		}
		frame, err := json.Marshal(resp)
		if err != nil {
			serverErr <- err
			return
		}
		_, err = serverConn.Write(append(frame, '\n'))
		serverErr <- err
	}()

	client := &Client{runtimeID: "rpc-limit", conn: clientConn, reader: bufio.NewReader(clientConn)}
	if _, err := client.Send(CmdStatus, nil); err == nil || !strings.Contains(err.Error(), "max size") {
		t.Fatalf("non-attach response should stay bounded by the generic limit, got %v", err)
	}
	// The peer write can fail once the client drops the pipe after the limit.
	<-serverErr
}
