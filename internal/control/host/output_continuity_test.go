package host

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

func outputHost(clientQueue int) *SessionHost {
	return &SessionHost{
		ringBuffer:    NewRingBuffer(1 << 20),
		fanout:        NewBoundedFanout(clientQueue),
		clients:       make(map[net.Conn]bool),
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		terminalInput: nexusruntime.NewTerminalInputScrubber(io.Discard),
	}
}

func attachViewer(host *SessionHost) (net.Conn, net.Conn) {
	client, server := net.Pipe()
	payload, _ := json.Marshal(protocol.TerminalClientPayload{ClientID: "viewer", ActorID: "viewer", Observe: true})
	host.handleRPCRequest(server, protocol.Request{
		Version: protocol.ProtocolVersion, ID: "attach", Command: protocol.CmdAttach, Payload: payload,
	})
	return client, server
}

// screenNumbers reads the attach reply and the stream up to the line "end" and
// returns what a terminal would show: a full reset forgets everything before it.
func screenNumbers(t *testing.T, conn net.Conn) []int {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	frame, err := reader.ReadBytes('\n')
	if err != nil {
		t.Fatalf("read attach reply: %v", err)
	}
	var reply protocol.Response
	var history string
	if err := json.Unmarshal(frame, &reply); err != nil {
		t.Fatalf("decode attach reply: %v", err)
	}
	if err := json.Unmarshal(reply.Data, &history); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	var seen bytes.Buffer
	seen.WriteString(history)
	for !strings.Contains(seen.String(), "end\n") {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			t.Fatalf("stream stopped after %d bytes: %v", seen.Len(), err)
		}
		seen.Write(line)
	}
	screen := seen.String()
	if at := strings.LastIndex(screen, "\x1bc"); at >= 0 {
		screen = screen[at+2:]
	}
	var numbers []int
	for _, line := range strings.Split(screen, "\n") {
		if n, err := strconv.Atoi(line); err == nil {
			numbers = append(numbers, n)
		}
	}
	return numbers
}

func assertWhole(t *testing.T, numbers []int, last int) {
	t.Helper()
	if len(numbers) == 0 || numbers[len(numbers)-1] != last {
		t.Fatalf("screen does not reach line %d (%d lines)", last, len(numbers))
	}
	for i := 1; i < len(numbers); i++ {
		if numbers[i] != numbers[i-1]+1 {
			t.Fatalf("line %d is followed by line %d", numbers[i-1], numbers[i])
		}
	}
}

func emitLines(writer *io.PipeWriter, count int) {
	for i := 1; i <= count; i++ {
		fmt.Fprintf(writer, "%d\n", i)
	}
	fmt.Fprint(writer, "end\n")
}

func TestOutputIsWholeForAViewerThatJoinsWhileItFlows(t *testing.T) {
	const lines = 2000
	for round := range 40 {
		host := outputHost(lines * 2)
		reader, writer := io.Pipe()
		go host.streamReader(reader)
		go emitLines(writer, lines)
		time.Sleep(time.Duration(round%8) * time.Millisecond)
		client, server := attachViewer(host)
		assertWhole(t, screenNumbers(t, client), lines)
		host.fanout.RemoveClient(server)
		_ = client.Close()
		_ = writer.Close()
	}
}

func TestASlowViewerGetsTheScreenAgainInsteadOfAHole(t *testing.T) {
	const lines = 500
	host := outputHost(4)
	client, server := attachViewer(host)
	defer client.Close()
	defer host.fanout.RemoveClient(server)

	reader, writer := io.Pipe()
	done := make(chan struct{})
	go func() { host.streamReader(reader); close(done) }()
	// Nothing is read until everything has been written, so the queue overflows.
	emitLines(writer, lines)
	_ = writer.Close()
	<-done

	assertWhole(t, screenNumbers(t, client), lines)
}
