package web

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTerminalOutputBackpressureDoesNotBlockControlResponseDispatch(t *testing.T) {
	done := make(chan struct{})
	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	controlDispatched := make(chan struct{}, 1)
	var stopOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(done) }) }
	queue := newTerminalOutputQueue(done, func(string) error {
		select {
		case <-writeStarted:
		default:
			close(writeStarted)
		}
		<-releaseWrite
		return nil
	}, stop)
	t.Cleanup(func() {
		stop()
		close(releaseWrite)
	})

	if !queue.enqueue("slow terminal output") {
		t.Fatal("first output was not queued")
	}
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		t.Fatal("WebSocket output writer did not start")
	}

	continuePump := dispatchTerminalStreamEvents(
		[]terminalStreamEvent{
			{data: []byte("more terminal output")},
			{control: true, data: []byte("host lease response")},
		},
		func(data []byte) bool { return queue.enqueue(string(data)) },
		func([]byte) { controlDispatched <- struct{}{} },
	)
	if !continuePump {
		t.Fatal("control response pump stopped before the bounded output queue filled")
	}
	select {
	case <-controlDispatched:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("control response was blocked by a slow WebSocket output write")
	}
}

func TestTerminalOutputQueueStopsWhenBackpressureExceedsBound(t *testing.T) {
	done := make(chan struct{})
	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	var stopOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(done) }) }
	queue := newTerminalOutputQueue(done, func(string) error {
		select {
		case <-writeStarted:
		default:
			close(writeStarted)
		}
		<-releaseWrite
		return nil
	}, stop)
	t.Cleanup(func() {
		stop()
		close(releaseWrite)
	})

	if !queue.enqueue("blocked") {
		t.Fatal("initial output was not queued")
	}
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		t.Fatal("WebSocket output writer did not start")
	}
	if !queue.enqueue(strings.Repeat("q", terminalOutputQueueMaxBytes-len("blocked"))) {
		t.Fatal("output queue rejected data within its byte budget")
	}
	if queue.enqueue("x") {
		t.Fatal("output queue accepted data beyond its byte budget")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("queue overflow did not close the attached stream")
	}
}

func TestTerminalOutputQueueFlushWaitsForRoomAndDrainsBeforeEOF(t *testing.T) {
	done := make(chan struct{})
	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	writes := make(chan string, 4)
	var stopOnce sync.Once
	var writeOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(done) }) }
	queue := newTerminalOutputQueue(done, func(data string) error {
		writeOnce.Do(func() {
			close(writeStarted)
			<-releaseWrite
		})
		writes <- data
		return nil
	}, stop)
	var releaseOnce sync.Once
	t.Cleanup(func() {
		stop()
		releaseOnce.Do(func() { close(releaseWrite) })
	})

	if !queue.enqueue("first output") {
		t.Fatal("first output was not queued")
	}
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		t.Fatal("WebSocket output writer did not start")
	}
	const queuedFrames = 128
	for i := 0; i < queuedFrames; i++ {
		if !queue.enqueue("queued output") {
			t.Fatalf("output queue filled early at item %d", i)
		}
	}

	flushed := make(chan bool, 1)
	go func() { flushed <- queue.flush("final parser tail", time.Second) }()
	time.Sleep(20 * time.Millisecond)
	releaseOnce.Do(func() { close(releaseWrite) })
	select {
	case ok := <-flushed:
		if !ok {
			t.Fatal("flush failed even though queued output drained before the deadline")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("flush did not complete after the output writer resumed")
	}

	if got, want := len(writes), 2; got != want {
		t.Fatalf("writer received %d coalesced frames before EOF, want %d", got, want)
	}
	if got := <-writes; got != "first output" {
		t.Fatalf("first output=%q, want original first frame", got)
	}
	if got, want := <-writes, strings.Repeat("queued output", queuedFrames)+"final parser tail"; got != want {
		t.Fatalf("coalesced output lost or reordered data: got %d bytes, want %d", len(got), len(want))
	}
}

func TestTerminalOutputQueueCoalescesOneMiBBurstWithoutDisconnect(t *testing.T) {
	done := make(chan struct{})
	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	writes := make(chan string, 4)
	var stopOnce sync.Once
	var releaseOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(done) }) }
	queue := newTerminalOutputQueue(done, func(data string) error {
		select {
		case <-writeStarted:
		default:
			close(writeStarted)
			<-releaseWrite
		}
		writes <- data
		return nil
	}, stop)
	t.Cleanup(func() {
		stop()
		releaseOnce.Do(func() { close(releaseWrite) })
	})

	if !queue.enqueue("blocked") {
		t.Fatal("initial output was not queued")
	}
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		t.Fatal("WebSocket output writer did not start")
	}
	const burstChunkBytes = 2048
	const burstChunks = (1024 * 1024) / burstChunkBytes
	chunk := strings.Repeat("x", burstChunkBytes)
	for i := 0; i < burstChunks; i++ {
		if !queue.enqueue(chunk) {
			t.Fatalf("queue disconnected during a 1 MiB burst at chunk %d", i)
		}
	}
	select {
	case <-done:
		t.Fatal("bounded 1 MiB output burst closed the attached stream")
	default:
	}

	flushed := make(chan bool, 1)
	go func() { flushed <- queue.flush("tail", 3*time.Second) }()
	releaseOnce.Do(func() { close(releaseWrite) })
	select {
	case ok := <-flushed:
		if !ok {
			t.Fatal("coalesced output did not drain")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("coalesced output drain timed out")
	}
	if first := <-writes; first != "blocked" {
		t.Fatalf("first frame=%q, want blocked", first)
	}
	want := chunk + strings.Repeat(chunk, burstChunks-1) + "tail"
	var drained strings.Builder
	for drained.Len() < len(want) {
		select {
		case frame := <-writes:
			drained.WriteString(frame)
		case <-time.After(time.Second):
			t.Fatal("coalesced burst output did not arrive")
		}
	}
	if got := drained.String(); got != want {
		t.Fatalf("coalesced burst changed output: got %d bytes, want %d", len(got), len(want))
	}
}
