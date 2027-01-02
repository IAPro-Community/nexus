package host

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

type failingTerminalInputWriter struct{}

func (failingTerminalInputWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

type terminalInputChannelWriter struct {
	writes chan string
}

func (w terminalInputChannelWriter) Write(data []byte) (int, error) {
	w.writes <- string(append([]byte(nil), data...))
	return len(data), nil
}

func TestAttachedStreamDoesNotLetTypedBraceSwallowLeaseRelease(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	if _, err := clientConn.Write([]byte("{")); err != nil {
		t.Fatalf("write literal opening brace: %v", err)
	}
	request, err := protocol.NewRequest(protocol.CmdLeaseRelease, nil)
	if err != nil {
		t.Fatalf("create lease release request: %v", err)
	}
	frame, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal lease release request: %v", err)
	}
	if _, err := clientConn.Write(append(frame, '\n')); err != nil {
		t.Fatalf("write lease release request: %v", err)
	}

	_ = clientConn.SetReadDeadline(time.Now().Add(time.Second))
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read lease release response: %v", err)
	}
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode lease release response: %v", err)
	}
	if !response.OK || response.CorrelationID != request.ID {
		t.Fatalf("lease release response=%+v, want correlated success", response)
	}
	if terminalInput.String() != "{" {
		t.Fatalf("terminal input=%q, want only the literal brace", terminalInput.String())
	}
	host.mu.RLock()
	writer := host.activeWriter
	host.mu.RUnlock()
	if writer != nil {
		t.Fatal("lease release request was not processed after the typed brace")
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after client disconnect")
	}
}

func TestAttachedStreamReadsControlRequestAfterRawOutputPrefix(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	if _, err := clientConn.Write([]byte("HELLO")); err != nil {
		t.Fatalf("write raw output prefix: %v", err)
	}
	request, err := protocol.NewRequest(protocol.CmdLeaseRelease, nil)
	if err != nil {
		t.Fatalf("create lease release request: %v", err)
	}
	frame, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal lease release request: %v", err)
	}
	if _, err := clientConn.Write(append(frame, '\n')); err != nil {
		t.Fatalf("write lease release request: %v", err)
	}

	_ = clientConn.SetReadDeadline(time.Now().Add(time.Second))
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read lease release response after raw input: %v", err)
	}
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode lease release response: %v", err)
	}
	if !response.OK || response.CorrelationID != request.ID {
		t.Fatalf("response=%+v, want correlated success", response)
	}
	if terminalInput.String() != "HELLO" {
		t.Fatalf("terminal input=%q, want raw prefix unchanged", terminalInput.String())
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after client disconnect")
	}
}

func TestAttachedStreamFlushesLiteralBraceAfterShortIdle(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	writes := make(chan string, 1)
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(terminalInputChannelWriter{writes: writes}),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()
	if _, err := clientConn.Write([]byte("{")); err != nil {
		t.Fatalf("write literal brace: %v", err)
	}
	select {
	case got := <-writes:
		if got != "{" {
			t.Fatalf("terminal input=%q, want literal brace", got)
		}
	case <-time.After(time.Second):
		t.Fatal("literal brace stayed buffered waiting for another key")
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after client disconnect")
	}
}

func TestAttachedStreamDropsOversizedRPCWithoutTypingIt(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	writes := make(chan string, 1)
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(terminalInputChannelWriter{writes: writes}),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	request, err := protocol.NewRequest(protocol.CmdInput, protocol.InputPayload{
		Data: strings.Repeat("x", protocol.MaxFrameSize), RequireLease: true,
	})
	if err != nil {
		t.Fatalf("create oversized input request: %v", err)
	}
	frame, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal oversized input request: %v", err)
	}
	if _, err := clientConn.Write(append(frame, '\n')); err != nil {
		t.Fatalf("write oversized input request: %v", err)
	}

	// The parser must recover at the newline instead of forwarding JSON to the
	// PTY or treating the next control command as part of the rejected frame.
	release, err := protocol.NewRequest(protocol.CmdLeaseRelease, nil)
	if err != nil {
		t.Fatalf("create lease release: %v", err)
	}
	releaseFrame, _ := json.Marshal(release)
	if _, err := clientConn.Write(append(releaseFrame, '\n')); err != nil {
		t.Fatalf("write lease release after oversized frame: %v", err)
	}
	_ = clientConn.SetReadDeadline(time.Now().Add(time.Second))
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read control response after oversized frame: %v", err)
	}
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode control response: %v", err)
	}
	if !response.OK || response.CorrelationID != release.ID {
		t.Fatalf("response=%+v, want correlated lease release", response)
	}
	select {
	case got := <-writes:
		t.Fatalf("oversized RPC bytes reached PTY: %q", got)
	default:
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after client disconnect")
	}
}

func TestAttachedStreamDropsTruncatedRPCAtEOF(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer hostConn.Close()

	writes := make(chan string, 1)
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(terminalInputChannelWriter{writes: writes}),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()
	partial := []byte(`{"version":1,"id":"req-5","command":"input","payload":{"data":"partial secret`)
	if _, err := clientConn.Write(partial); err != nil {
		t.Fatalf("write truncated RPC: %v", err)
	}
	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after truncated request")
	}
	select {
	case got := <-writes:
		t.Fatalf("truncated RPC bytes reached PTY: %q", got)
	default:
	}
}

func TestAttachedStreamDropsVeryShortControlPrefixAtEOF(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer hostConn.Close()

	writes := make(chan string, 1)
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(terminalInputChannelWriter{writes: writes}),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()
	if _, err := clientConn.Write([]byte(`{"ver`)); err != nil {
		t.Fatalf("write partial protocol prefix: %v", err)
	}
	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after short protocol prefix")
	}
	select {
	case got := <-writes:
		t.Fatalf("partial control prefix reached PTY: %q", got)
	default:
	}
}

func TestObserverAttachDoesNotClaimTheImplicitHostLease(t *testing.T) {
	observerConn, observerPeer := net.Pipe()
	cliConn, cliPeer := net.Pipe()
	defer observerConn.Close()
	defer observerPeer.Close()
	defer cliConn.Close()
	defer cliPeer.Close()

	fanout := NewBoundedFanout(4)
	defer fanout.RemoveClient(observerConn)
	defer fanout.RemoveClient(cliConn)
	var terminalInput bytes.Buffer
	host := &SessionHost{
		ringBuffer:    NewRingBuffer(64),
		fanout:        fanout,
		clients:       make(map[net.Conn]bool),
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	attach := func(conn net.Conn, id string, observe bool) {
		t.Helper()
		payload, err := json.Marshal(protocol.TerminalClientPayload{
			ClientID: "client-" + id,
			ActorID:  "actor-" + id,
			Observe:  observe,
		})
		if err != nil {
			t.Fatalf("marshal attach identity: %v", err)
		}
		host.handleRPCRequest(conn, protocol.Request{
			Version: protocol.ProtocolVersion,
			ID:      "req-" + id,
			Command: protocol.CmdAttach,
			Payload: payload,
		})
	}

	attach(observerConn, "observer", true)
	if _, err := bufio.NewReader(observerPeer).ReadBytes('\n'); err != nil {
		t.Fatalf("read observer attach response: %v", err)
	}
	host.mu.RLock()
	writerAfterObserver := host.activeWriter
	host.mu.RUnlock()
	if writerAfterObserver != nil {
		t.Fatal("read-only observer unexpectedly acquired the implicit host lease")
	}
	host.processAttachedInput(observerConn, []byte("observer raw input"))
	if terminalInput.Len() != 0 {
		t.Fatalf("observer raw bytes reached PTY: %q", terminalInput.String())
	}

	legacyInput, err := protocol.NewRequest(protocol.CmdInput, protocol.InputPayload{Data: "observer legacy input"})
	if err != nil {
		t.Fatalf("create legacy observer input: %v", err)
	}
	legacyDone := make(chan struct{})
	go func() {
		host.handleRPCRequest(observerConn, legacyInput)
		close(legacyDone)
	}()
	_ = observerPeer.SetReadDeadline(time.Now().Add(time.Second))
	frame, err := bufio.NewReader(observerPeer).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read legacy observer rejection: %v", err)
	}
	<-legacyDone
	var response protocol.Response
	if err := json.Unmarshal(frame, &response); err != nil {
		t.Fatalf("decode legacy observer rejection: %v", err)
	}
	if response.OK || response.Code != "LEASE_NOT_HELD" {
		t.Fatalf("observer CmdInput response=%+v, want LEASE_NOT_HELD", response)
	}
	host.mu.RLock()
	stillNoWriter := host.activeWriter == nil
	host.mu.RUnlock()
	if !stillNoWriter {
		t.Fatal("observer CmdInput acquired an implicit host lease")
	}

	attach(cliConn, "cli", false)
	if _, err := bufio.NewReader(cliPeer).ReadBytes('\n'); err != nil {
		t.Fatalf("read CLI attach response: %v", err)
	}
	host.mu.RLock()
	writerAfterCLI := host.activeWriter
	host.mu.RUnlock()
	if writerAfterCLI != cliConn {
		t.Fatal("CLI did not acquire the free implicit host lease after observer attach")
	}

	promote, err := protocol.NewRequest(protocol.CmdLeaseAcquire, struct {
		Epoch uint64 `json:"epoch"`
	}{Epoch: 41})
	if err != nil {
		t.Fatalf("create explicit observer promotion: %v", err)
	}
	promotionDone := make(chan struct{})
	go func() {
		host.handleRPCRequest(observerConn, promote)
		close(promotionDone)
	}()
	frame, err = bufio.NewReader(observerPeer).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read observer promotion response: %v", err)
	}
	<-promotionDone
	if err := json.Unmarshal(frame, &response); err != nil || !response.OK {
		t.Fatalf("observer promotion response=%+v decode error=%v", response, err)
	}
	host.processAttachedInput(observerConn, []byte("promoted observer input"))
	if got := terminalInput.String(); got != "promoted observer input" {
		t.Fatalf("explicitly promoted observer input=%q, want accepted PTY bytes", got)
	}

	release, err := protocol.NewRequest(protocol.CmdLeaseRelease, struct {
		Epoch uint64 `json:"epoch"`
	}{Epoch: 41})
	if err != nil {
		t.Fatalf("create explicit observer release: %v", err)
	}
	releaseDone := make(chan struct{})
	go func() {
		host.handleRPCRequest(observerConn, release)
		close(releaseDone)
	}()
	frame, err = bufio.NewReader(observerPeer).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read observer release response: %v", err)
	}
	<-releaseDone
	if err := json.Unmarshal(frame, &response); err != nil || !response.OK {
		t.Fatalf("observer release response=%+v decode error=%v", response, err)
	}
	host.processAttachedInput(observerConn, []byte("observer input after release"))
	if got := terminalInput.String(); got != "promoted observer input" {
		t.Fatalf("observer reacquired an implicit lease after explicit release: %q", got)
	}
}

func TestMalformedControlFrameBeforeAttachDoesNotBecomePTYInput(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       make(map[net.Conn]bool),
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	done := make(chan struct{})
	go func() {
		host.handleClient(hostConn)
		close(done)
	}()
	malformed := append([]byte(`{"version":1,"id":"req-before-attach","command":x}`), '\n')
	if _, err := clientConn.Write(malformed); err != nil {
		t.Fatalf("write malformed pre-attach request: %v", err)
	}
	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("pre-attach host client did not stop after disconnect")
	}
	if terminalInput.Len() != 0 {
		t.Fatalf("malformed pre-attach RPC became PTY input: %q", terminalInput.String())
	}
	if host.activeWriter != nil {
		t.Fatal("malformed pre-attach RPC claimed the implicit writer lease")
	}
}

func TestAttachedStreamTreatsCarriageReturnAfterRPCLookingTextAsTerminalInput(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	malformedCarriageReturn := append([]byte(`{"version":1,"id":"req-bad-cr","command":"input"`), '\r')
	if _, err := clientConn.Write(malformedCarriageReturn); err != nil {
		t.Fatalf("write malformed control request ending in Enter: %v", err)
	}
	malformedNewline := append([]byte(`{"version":1,"id":"req-bad-lf","command":x}`), '\n')
	if _, err := clientConn.Write(malformedNewline); err != nil {
		t.Fatalf("write malformed control request ending in newline: %v", err)
	}
	time.Sleep(150 * time.Millisecond)
	if got, want := terminalInput.String(), string(malformedCarriageReturn); got != want {
		t.Fatalf("carriage-return input=%q, want literal terminal text %q", got, want)
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached parser did not stop after disconnect")
	}
}

func TestAttachedStreamResynchronizesAfterTypedRPCPrefix(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	const typedPrefix = `{"version":1,"id":"req-user","command":"literal text that should remain terminal input`
	request, err := protocol.NewRequest(protocol.CmdLeaseAcquire, struct {
		Epoch uint64 `json:"epoch"`
	}{Epoch: 3})
	if err != nil {
		t.Fatalf("create lease request: %v", err)
	}
	frame, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal lease request: %v", err)
	}
	if _, err := clientConn.Write(append(append([]byte(typedPrefix), frame...), '\n')); err != nil {
		t.Fatalf("write typed RPC prefix followed by a real request: %v", err)
	}
	_ = clientConn.SetReadDeadline(time.Now().Add(time.Second))
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read lease response after typed prefix: %v", err)
	}
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil || !response.OK || response.CorrelationID != request.ID {
		t.Fatalf("lease response=%+v decode error=%v", response, err)
	}
	if got := terminalInput.String(); got != typedPrefix {
		t.Fatalf("typed prefix=%q, want preserved PTY bytes %q", got, typedPrefix)
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached parser did not stop after disconnect")
	}
}

func TestAttachedStreamResynchronizesAfterLargeTypedRPCPrefixWithinLeaseDeadline(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	typedPrefix := `{"version":1,"id":"req-user","command":"` + strings.Repeat(" ", 60*1024)
	request, err := protocol.NewRequest(protocol.CmdLeaseAcquire, struct {
		Epoch uint64 `json:"epoch"`
	}{Epoch: 4})
	if err != nil {
		t.Fatalf("create lease request: %v", err)
	}
	frame, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal lease request: %v", err)
	}
	if _, err := clientConn.Write(append(append([]byte(typedPrefix), frame...), '\n')); err != nil {
		t.Fatalf("write large typed text followed by a real request: %v", err)
	}

	_ = clientConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("large typed input delayed lease response beyond 2s: %v", err)
	}
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil || !response.OK || response.CorrelationID != request.ID {
		t.Fatalf("lease response=%+v decode error=%v", response, err)
	}
	if got := terminalInput.String(); got != typedPrefix {
		t.Fatalf("large typed input length=%d, want %d", len(got), len(typedPrefix))
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached parser did not stop after disconnect")
	}
}

func TestAttachedStreamFlushesLiteralRPCPrefixWhenUserPressesEnter(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	writes := make(chan string, 1)
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		fanout:        NewBoundedFanout(4),
		terminalInput: nexusruntime.NewTerminalInputScrubber(terminalInputChannelWriter{writes: writes}),
	}
	done := make(chan struct{})
	go func() {
		host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
		close(done)
	}()

	const typedPrefix = `{"version":1,"id":"req-literal`
	if _, err := clientConn.Write(append([]byte(typedPrefix), '\r')); err != nil {
		t.Fatalf("write literal request prefix and Enter: %v", err)
	}
	select {
	case got := <-writes:
		if want := typedPrefix + "\r"; got != want {
			t.Fatalf("terminal input=%q, want literal text and Enter %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("literal RPC prefix and Enter did not reach the PTY")
	}

	_ = clientConn.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("attached stream did not stop after disconnect")
	}
}

func TestAttachedStreamFlushesLiteralRPCPrefixOnInterruptAndLineClear(t *testing.T) {
	for _, key := range []struct {
		name string
		byte byte
	}{
		{name: "interrupt", byte: '\x03'},
		{name: "clear line", byte: '\x15'},
	} {
		t.Run(key.name, func(t *testing.T) {
			clientConn, hostConn := net.Pipe()
			defer clientConn.Close()
			defer hostConn.Close()

			writes := make(chan string, 1)
			host := &SessionHost{
				clients:       map[net.Conn]bool{hostConn: true},
				clientIDs:     make(map[net.Conn]string),
				clientActors:  make(map[net.Conn]string),
				activeWriter:  hostConn,
				fanout:        NewBoundedFanout(4),
				terminalInput: nexusruntime.NewTerminalInputScrubber(terminalInputChannelWriter{writes: writes}),
			}
			done := make(chan struct{})
			go func() {
				host.streamAttachedInput(hostConn, bufio.NewReader(hostConn))
				close(done)
			}()

			const typedPrefix = `{"version":1,"id":"req-`
			input := append([]byte(typedPrefix), key.byte)
			if _, err := clientConn.Write(input); err != nil {
				t.Fatalf("write literal request prefix and control key: %v", err)
			}
			select {
			case got := <-writes:
				if want := string(input); got != want {
					t.Fatalf("terminal input=%q, want literal text and control key %q", got, want)
				}
			case <-time.After(time.Second):
				t.Fatal("literal RPC prefix and control key did not reach the PTY")
			}

			_ = clientConn.Close()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("attached parser did not stop after disconnect")
			}
		})
	}
}

func TestCmdInputRequiresHostLeaseBeforeReportingAcceptance(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	otherConn, otherPeer := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()
	defer otherConn.Close()
	defer otherPeer.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  otherConn,
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	request, err := protocol.NewRequest(protocol.CmdInput, protocol.InputPayload{Data: "mobile text", RequireLease: true})
	if err != nil {
		t.Fatalf("create input request: %v", err)
	}
	done := make(chan struct{})
	go func() {
		host.handleRPCRequest(hostConn, request)
		close(done)
	}()
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read rejected input response: %v", err)
	}
	<-done
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode rejected input response: %v", err)
	}
	if response.OK || response.Code != "LEASE_NOT_HELD" || response.CorrelationID != request.ID {
		t.Fatalf("response=%+v, want correlated LEASE_NOT_HELD", response)
	}
	if terminalInput.Len() != 0 {
		t.Fatalf("non-writer input reached PTY: %q", terminalInput.String())
	}
}

func TestCmdInputReportsPTYWriteFailureInsteadOfFalseAcceptance(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		terminalInput: nexusruntime.NewTerminalInputScrubber(failingTerminalInputWriter{}),
	}
	request, err := protocol.NewRequest(protocol.CmdInput, protocol.InputPayload{Data: "mobile text", RequireLease: true})
	if err != nil {
		t.Fatalf("create input request: %v", err)
	}
	done := make(chan struct{})
	go func() {
		host.handleRPCRequest(hostConn, request)
		close(done)
	}()
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read PTY error response: %v", err)
	}
	<-done
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode PTY error response: %v", err)
	}
	if response.OK || response.Code != "TERMINAL_INPUT_WRITE_FAILED" || response.CorrelationID != request.ID {
		t.Fatalf("response=%+v, want correlated TERMINAL_INPUT_WRITE_FAILED", response)
	}
}

func TestCmdInputWithoutLeaseRejectsWhenAnotherWriterOwnsPTY(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	otherConn, otherPeer := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()
	defer otherConn.Close()
	defer otherPeer.Close()

	var terminalInput bytes.Buffer
	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  otherConn,
		terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
	}
	request, err := protocol.NewRequest(protocol.CmdInput, protocol.InputPayload{Data: "y\n"})
	if err != nil {
		t.Fatalf("create input request: %v", err)
	}
	done := make(chan struct{})
	go func() {
		host.handleRPCRequest(hostConn, request)
		close(done)
	}()
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read lease rejection: %v", err)
	}
	<-done
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode lease rejection: %v", err)
	}
	if response.OK || response.Code != "LEASE_NOT_HELD" || response.CorrelationID != request.ID {
		t.Fatalf("response=%+v, want correlated LEASE_NOT_HELD", response)
	}
	if terminalInput.Len() != 0 {
		t.Fatalf("non-writer input reached PTY: %q", terminalInput.String())
	}
}

func TestCmdRespondToAttentionRoutesThroughActiveWriterAndReportsWriteFailure(t *testing.T) {
	t.Run("routes validated attention response while another terminal client owns lease", func(t *testing.T) {
		clientConn, hostConn := net.Pipe()
		otherConn, otherPeer := net.Pipe()
		defer clientConn.Close()
		defer hostConn.Close()
		defer otherConn.Close()
		defer otherPeer.Close()

		var terminalInput bytes.Buffer
		host := &SessionHost{
			clients:       map[net.Conn]bool{hostConn: true},
			clientIDs:     make(map[net.Conn]string),
			clientActors:  make(map[net.Conn]string),
			activeWriter:  otherConn,
			terminalInput: nexusruntime.NewTerminalInputScrubber(&terminalInput),
		}
		request, err := protocol.NewRequest(protocol.CmdRespondToAttention, protocol.AttentionResponsePayload{Text: "y"})
		if err != nil {
			t.Fatalf("create attention response: %v", err)
		}
		done := make(chan struct{})
		go func() {
			host.handleRPCRequest(hostConn, request)
			close(done)
		}()
		responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
		if err != nil {
			t.Fatalf("read attention response: %v", err)
		}
		<-done
		var response protocol.Response
		if err := json.Unmarshal(responseFrame, &response); err != nil {
			t.Fatalf("decode attention response: %v", err)
		}
		if !response.OK || response.Code != "ATTENTION_RESPONSE_SUBMITTED" || response.CorrelationID != request.ID {
			t.Fatalf("response=%+v, want correlated attention acceptance", response)
		}
		if terminalInput.String() != "y\r" {
			t.Fatalf("attention input=%q, want y and Enter", terminalInput.String())
		}
	})

	t.Run("reports PTY write failure", func(t *testing.T) {
		clientConn, hostConn := net.Pipe()
		defer clientConn.Close()
		defer hostConn.Close()

		host := &SessionHost{
			clients:       map[net.Conn]bool{hostConn: true},
			clientIDs:     make(map[net.Conn]string),
			clientActors:  make(map[net.Conn]string),
			terminalInput: nexusruntime.NewTerminalInputScrubber(failingTerminalInputWriter{}),
		}
		request, err := protocol.NewRequest(protocol.CmdRespondToAttention, protocol.AttentionResponsePayload{Text: "y"})
		if err != nil {
			t.Fatalf("create attention response: %v", err)
		}
		done := make(chan struct{})
		go func() {
			host.handleRPCRequest(hostConn, request)
			close(done)
		}()
		responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
		if err != nil {
			t.Fatalf("read PTY error response: %v", err)
		}
		<-done
		var response protocol.Response
		if err := json.Unmarshal(responseFrame, &response); err != nil {
			t.Fatalf("decode PTY error response: %v", err)
		}
		if response.OK || response.Code != "TERMINAL_INPUT_WRITE_FAILED" || response.CorrelationID != request.ID {
			t.Fatalf("response=%+v, want correlated TERMINAL_INPUT_WRITE_FAILED", response)
		}
	})
}

func TestCmdSubmitPromptReportsPTYWriteFailureInsteadOfFalseAcceptance(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	host := &SessionHost{
		clients:       map[net.Conn]bool{hostConn: true},
		clientIDs:     make(map[net.Conn]string),
		clientActors:  make(map[net.Conn]string),
		activeWriter:  hostConn,
		terminalInput: nexusruntime.NewTerminalInputScrubber(failingTerminalInputWriter{}),
	}
	request, err := protocol.NewRequest(protocol.CmdSubmitPrompt, protocol.SubmitPromptPayload{Prompt: "run mission verify write failure"})
	if err != nil {
		t.Fatalf("create prompt request: %v", err)
	}
	done := make(chan struct{})
	go func() {
		host.handleRPCRequest(hostConn, request)
		close(done)
	}()
	responseFrame, err := bufio.NewReader(clientConn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read PTY error response: %v", err)
	}
	<-done
	var response protocol.Response
	if err := json.Unmarshal(responseFrame, &response); err != nil {
		t.Fatalf("decode PTY error response: %v", err)
	}
	if response.OK || response.Code != "TERMINAL_INPUT_WRITE_FAILED" || response.CorrelationID != request.ID {
		t.Fatalf("response=%+v, want correlated TERMINAL_INPUT_WRITE_FAILED", response)
	}
}

func TestLeaseReleaseIgnoresStaleEpochAfterSameStreamRegainsControl(t *testing.T) {
	clientConn, hostConn := net.Pipe()
	defer clientConn.Close()
	defer hostConn.Close()

	host := &SessionHost{
		clients:           map[net.Conn]bool{hostConn: true},
		clientIDs:         make(map[net.Conn]string),
		clientActors:      make(map[net.Conn]string),
		activeWriter:      hostConn,
		activeWriterEpoch: 200,
	}
	readResponse := func(request protocol.Request) protocol.Response {
		t.Helper()
		done := make(chan struct{})
		go func() {
			host.handleRPCRequest(hostConn, request)
			close(done)
		}()
		_ = clientConn.SetReadDeadline(time.Now().Add(time.Second))
		frame, err := bufio.NewReader(clientConn).ReadBytes('\n')
		if err != nil {
			t.Fatalf("read lease response: %v", err)
		}
		<-done
		var response protocol.Response
		if err := json.Unmarshal(frame, &response); err != nil {
			t.Fatalf("decode lease response: %v", err)
		}
		return response
	}

	staleRelease, err := protocol.NewRequest(protocol.CmdLeaseRelease, struct {
		Epoch uint64 `json:"epoch"`
	}{Epoch: 199})
	if err != nil {
		t.Fatalf("create stale lease release: %v", err)
	}
	stale := readResponse(staleRelease)
	if stale.OK || stale.Code != "lease_stale" || stale.CorrelationID != staleRelease.ID {
		t.Fatalf("stale release response=%+v, want correlated lease_stale", stale)
	}
	host.mu.RLock()
	stillWriter := host.activeWriter == hostConn
	host.mu.RUnlock()
	if !stillWriter {
		t.Fatal("stale release cleared the same stream's newer writer lease")
	}

	currentRelease, err := protocol.NewRequest(protocol.CmdLeaseRelease, struct {
		Epoch uint64 `json:"epoch"`
	}{Epoch: 200})
	if err != nil {
		t.Fatalf("create current lease release: %v", err)
	}
	current := readResponse(currentRelease)
	if !current.OK || current.CorrelationID != currentRelease.ID {
		t.Fatalf("current release response=%+v, want correlated success", current)
	}
	host.mu.RLock()
	stillWriter = host.activeWriter == hostConn
	host.mu.RUnlock()
	if stillWriter {
		t.Fatal("matching release did not clear the host writer")
	}
}
