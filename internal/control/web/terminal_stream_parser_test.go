package web

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

func terminalLeaseResponseFrame(t *testing.T, requestID string) []byte {
	t.Helper()
	response := protocol.Response{
		Version:       protocol.ProtocolVersion,
		OK:            true,
		Code:          "LEASE_ACQUIRED",
		CorrelationID: requestID,
		Timestamp:     time.Now(),
	}
	frame, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	return append(frame, '\n')
}

func TestTerminalStreamParserExtractsControlFrameAfterOutput(t *testing.T) {
	var parser terminalStreamParser
	frame := terminalLeaseResponseFrame(t, "req-1")
	input := append([]byte("\x1b[Khello"), frame...)
	events := parser.push(input)
	if len(events) != 2 {
		t.Fatalf("events=%d, want output followed by control", len(events))
	}
	if events[0].control || string(events[0].data) != "\x1b[Khello" {
		t.Fatalf("first event=%#v, want exact PTY output", events[0])
	}
	if !events[1].control || !protocol.IsWireControlFrame(events[1].data) {
		t.Fatalf("second event=%#v, want control frame", events[1])
	}
}

func TestTerminalStreamParserKeepsSplitControlPrefixAndFrame(t *testing.T) {
	var parser terminalStreamParser
	first := parser.push([]byte("output{\"ver"))
	if len(first) != 1 || first[0].control || string(first[0].data) != "output" {
		t.Fatalf("first events=%#v, want only preceding output", first)
	}
	frame := terminalLeaseResponseFrame(t, "req-2")
	second := parser.push(append([]byte("sion\":1"), frame[len(`{"version":1`):]...))
	if len(second) != 1 || !second[0].control || !protocol.IsWireControlFrame(second[0].data) {
		t.Fatalf("second events=%#v, want completed control frame", second)
	}
}

func TestTerminalStreamParserPreservesInvalidProtocolLookingOutput(t *testing.T) {
	var parser terminalStreamParser
	input := []byte(`prefix {"version":1,"ok":true,"timestamp":"provider output"}` + "\n")
	events := parser.push(input)
	var output []byte
	for _, event := range events {
		if event.control {
			t.Fatalf("invalid protocol-like output was extracted as control: %#v", event)
		}
		output = append(output, event.data...)
	}
	if !bytes.Equal(output, input) {
		t.Fatalf("output=%q, want invalid protocol-like bytes unchanged", output)
	}
}

func TestTerminalStreamParserExtractsResponseAfterFalsePrefixWithoutNewline(t *testing.T) {
	var parser terminalStreamParser
	fakePrefix := []byte(`provider output {"version":1,"name":"not an RPC"`)
	response := terminalLeaseResponseFrame(t, "req-after-fake-prefix")
	events := parser.push(append(fakePrefix, response...))
	var output []byte
	var controls int
	for _, event := range events {
		if event.control {
			controls++
			if !protocol.IsWireControlFrame(event.data) {
				t.Fatalf("control event=%#v, want real control response", event)
			}
			continue
		}
		output = append(output, event.data...)
	}
	if !bytes.Equal(output, fakePrefix) {
		t.Fatalf("output=%q, want false prefix preserved as %q", output, fakePrefix)
	}
	if controls != 1 {
		t.Fatalf("control events=%d, want one real control response", controls)
	}
}

func TestTerminalStreamParserFlushesLongFalseResponsePrefixWhenIdle(t *testing.T) {
	var parser terminalStreamParser
	fakeOutput := []byte(`{"version":1,"name":"provider output"`)
	if events := parser.push(fakeOutput); len(events) != 0 {
		t.Fatalf("events before idle=%#v, want ambiguous output held briefly", events)
	}
	events := parser.flushIdle()
	if len(events) != 1 || events[0].control || !bytes.Equal(events[0].data, fakeOutput) {
		t.Fatalf("idle events=%#v, want complete false prefix emitted unchanged", events)
	}
}

func TestTerminalStreamParserFlushesShortMarkerAfterIdle(t *testing.T) {
	var parser terminalStreamParser
	events := parser.push([]byte("screen{"))
	if len(events) != 1 || string(events[0].data) != "screen" {
		t.Fatalf("events=%#v, want output before the short marker", events)
	}
	idle := parser.flushIdle()
	if len(idle) != 1 || idle[0].control || string(idle[0].data) != "{" {
		t.Fatalf("idle events=%#v, want the buffered literal brace", idle)
	}
}
