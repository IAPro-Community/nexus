package web

import (
	"strings"
	"sync"
	"time"
)

// terminalOutputQueueMaxBytes bounds terminal output retained while a browser
// WebSocket is backpressured. Pending frames are coalesced so tiny PTY reads do
// not exhaust a frame-count limit before using the byte budget.
const terminalOutputQueueMaxBytes = 2 * 1024 * 1024
const terminalOutputDrainTimeout = 10 * time.Second

type terminalOutputQueue struct {
	done      <-chan struct{}
	wake      chan struct{}
	onFailure func()
	write     func(string) error

	mu            sync.Mutex
	pending       []string
	pendingBytes  int
	inFlightBytes int
	drainWaiters  []chan struct{}
	failed        bool
}

func newTerminalOutputQueue(done <-chan struct{}, write func(string) error, onFailure func()) *terminalOutputQueue {
	queue := &terminalOutputQueue{
		done:      done,
		wake:      make(chan struct{}, 1),
		onFailure: onFailure,
		write:     write,
	}
	go queue.run()
	return queue
}

func (q *terminalOutputQueue) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *terminalOutputQueue) fail() {
	if q == nil {
		return
	}
	q.mu.Lock()
	if q.failed {
		q.mu.Unlock()
		return
	}
	q.failed = true
	onFailure := q.onFailure
	q.mu.Unlock()
	if onFailure != nil {
		onFailure()
	}
}

func (q *terminalOutputQueue) run() {
	for {
		select {
		case <-q.done:
			return
		case <-q.wake:
		}
		for {
			q.mu.Lock()
			if q.failed {
				q.mu.Unlock()
				return
			}
			if len(q.pending) == 0 {
				q.closeDrainWaitersLocked()
				q.mu.Unlock()
				break
			}
			data := strings.Join(q.pending, "")
			q.pending = nil
			q.pendingBytes = 0
			q.inFlightBytes = len(data)
			q.mu.Unlock()

			if q.write(data) != nil {
				q.fail()
				return
			}

			q.mu.Lock()
			q.inFlightBytes = 0
			q.closeDrainWaitersLocked()
			q.mu.Unlock()
		}
	}
}

func (q *terminalOutputQueue) closeDrainWaitersLocked() {
	if q.pendingBytes != 0 || q.inFlightBytes != 0 {
		return
	}
	for _, waiter := range q.drainWaiters {
		close(waiter)
	}
	q.drainWaiters = nil
}

// enqueue never waits for the browser. It coalesces queued PTY output and
// closes the attached stream only after the bounded byte budget is exhausted.
func (q *terminalOutputQueue) enqueue(data string) bool {
	if q == nil || data == "" {
		return true
	}
	select {
	case <-q.done:
		return false
	default:
	}

	q.mu.Lock()
	if q.failed {
		q.mu.Unlock()
		return false
	}
	if q.pendingBytes+q.inFlightBytes+len(data) > terminalOutputQueueMaxBytes {
		q.mu.Unlock()
		q.fail()
		return false
	}
	q.pending = append(q.pending, data)
	q.pendingBytes += len(data)
	q.mu.Unlock()
	q.signal()
	return true
}

// flush appends the final parser/UTF-8 tail and waits until all earlier output
// has reached the WebSocket before a normal EOF closes the connection.
func (q *terminalOutputQueue) flush(finalOutput string, timeout time.Duration) bool {
	if q == nil {
		return true
	}
	if finalOutput != "" && !q.enqueue(finalOutput) {
		return false
	}
	barrier := make(chan struct{})
	q.mu.Lock()
	if q.failed {
		q.mu.Unlock()
		return false
	}
	if q.pendingBytes == 0 && q.inFlightBytes == 0 {
		close(barrier)
	} else {
		q.drainWaiters = append(q.drainWaiters, barrier)
	}
	q.mu.Unlock()
	q.signal()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-barrier:
		return true
	case <-q.done:
		return false
	case <-timer.C:
		q.fail()
		return false
	}
}
