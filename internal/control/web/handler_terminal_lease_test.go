package web

import (
	"bufio"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

func TestAttachedTerminalControlWaitsForHostLeaseResponse(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	control := newAttachedTerminalControl(clientConn, nil)
	go func() {
		line, err := bufio.NewReader(hostConn).ReadBytes('\n')
		if err != nil {
			return
		}
		var request protocol.Request
		if json.Unmarshal(line, &request) != nil {
			return
		}
		response := protocol.Response{
			Version:       protocol.ProtocolVersion,
			OK:            true,
			Code:          "LEASE_ACQUIRED",
			CorrelationID: request.ID,
			Timestamp:     time.Now(),
		}
		frame, _ := json.Marshal(response)
		control.dispatchResponse(append(frame, '\n'))
	}()

	response, err := control.send(protocol.CmdLeaseAcquire, terminalLeaseCommand{Epoch: 42})
	if err != nil {
		t.Fatalf("lease response failed: %v", err)
	}
	if response.Code != "LEASE_ACQUIRED" {
		t.Fatalf("lease code=%q, want LEASE_ACQUIRED", response.Code)
	}
}

func TestAttachedTerminalControlRejectsHostLeaseRejection(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	control := newAttachedTerminalControl(clientConn, nil)
	requests := make(chan protocol.Request, 1)
	go func() {
		line, err := bufio.NewReader(hostConn).ReadBytes('\n')
		if err != nil {
			return
		}
		var request protocol.Request
		if json.Unmarshal(line, &request) != nil {
			return
		}
		requests <- request
		response := protocol.Response{
			Version:       protocol.ProtocolVersion,
			OK:            false,
			Error:         "lease_stale",
			CorrelationID: request.ID,
			Timestamp:     time.Now(),
		}
		frame, _ := json.Marshal(response)
		control.dispatchResponse(append(frame, '\n'))
	}()

	err := sendAttachedLeaseCommandWithRetry(control, terminalLeaseCommand{Epoch: 41})
	if err == nil || !strings.Contains(err.Error(), "lease_stale") {
		t.Fatalf("lease rejection error=%v, want lease_stale", err)
	}
	if request := <-requests; request.Command != protocol.CmdLeaseAcquire {
		t.Fatalf("request command=%q, want lease_acquire", request.Command)
	}
}

func TestAttachedTerminalControlDoesNotTreatWriteAsHostAcknowledgement(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	control := newAttachedTerminalControl(clientConn, nil)
	go func() {
		_, _ = bufio.NewReader(hostConn).ReadBytes('\n')
		// The host receives the request but deliberately sends no response.
	}()

	_, err := control.sendWithTimeout(protocol.CmdLeaseAcquire, terminalLeaseCommand{Epoch: 43}, 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("missing host response error=%v, want timeout", err)
	}
}

func TestAttachedTerminalControlRejectsOversizedRPCBeforeWriting(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	control := newAttachedTerminalControl(clientConn, nil)
	_, err := control.sendWithTimeout(
		protocol.CmdInput,
		protocol.InputPayload{Data: strings.Repeat("x", protocol.MaxFrameSize)},
		20*time.Millisecond,
	)
	if terminalCommandRejectionCode(err) != "REQUEST_TOO_LARGE" {
		t.Fatalf("oversized request error=%v, want REQUEST_TOO_LARGE", err)
	}
	_ = hostConn.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
	if _, readErr := hostConn.Read(make([]byte, 1)); readErr == nil || !strings.Contains(readErr.Error(), "timeout") {
		t.Fatalf("oversized request wrote bytes to the attached stream: %v", readErr)
	}
}

func TestLeaseReleaseWithoutConfirmedEpochDoesNotWriteHostCommand(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()
	control := newAttachedTerminalControl(clientConn, nil)
	if err := sendAttachedTerminalLeaseRelease(control, 0); err != nil {
		t.Fatalf("skip release without a confirmed lease: %v", err)
	}
	_ = hostConn.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
	if _, err := hostConn.Read(make([]byte, 1)); err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("epoch-zero lease release wrote a host command: %v", err)
	}
}

func TestTimedOutLeaseRetryClosesAttachedStream(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer hostConn.Close()

	control := newAttachedTerminalControl(clientConn, nil)
	requestRead := make(chan error, 1)
	go func() {
		_, err := bufio.NewReader(hostConn).ReadBytes('\n')
		requestRead <- err
	}()
	err := sendAttachedLeaseCommandWithRetryTimeout(control, terminalLeaseCommand{Epoch: 44}, 1, 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("lease error=%v, want host response timeout", err)
	}
	if readErr := <-requestRead; readErr != nil {
		t.Fatalf("host did not receive lease request: %v", readErr)
	}
	_ = hostConn.SetReadDeadline(time.Now().Add(time.Second))
	if _, readErr := hostConn.Read(make([]byte, 1)); readErr == nil {
		t.Fatal("attached stream remained open after an unconfirmed lease timeout")
	}
}
