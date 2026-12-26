package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

const terminalControlResponseTimeout = 2 * time.Second

type terminalCommandRejectedError struct {
	code    string
	message string
}

func (e *terminalCommandRejectedError) Error() string {
	return e.message
}

func isTerminalCommandRejected(err error) bool {
	var rejected *terminalCommandRejectedError
	return errors.As(err, &rejected)
}

func terminalCommandRejectionCode(err error) string {
	var rejected *terminalCommandRejectedError
	if !errors.As(err, &rejected) {
		return ""
	}
	return rejected.code
}

type terminalControlUnavailableError struct {
	message string
}

func (e *terminalControlUnavailableError) Error() string {
	return e.message
}

func isTerminalControlUnavailable(err error) bool {
	var unavailable *terminalControlUnavailableError
	return errors.As(err, &unavailable)
}

// attachedTerminalControl correlates RPC responses received on the attached
// stream with commands sent on that same stream. A successful socket write is
// not proof that SessionHost accepted a lease or input command.
type attachedTerminalControl struct {
	conn net.Conn
	done <-chan struct{}

	mu      sync.Mutex
	pending map[string]chan protocol.Response
}

func newAttachedTerminalControl(conn net.Conn, done <-chan struct{}) *attachedTerminalControl {
	return &attachedTerminalControl{conn: conn, done: done, pending: make(map[string]chan protocol.Response)}
}

func (c *attachedTerminalControl) send(command protocol.CommandType, payload any) (protocol.Response, error) {
	return c.sendWithTimeout(command, payload, terminalControlResponseTimeout)
}

func (c *attachedTerminalControl) sendWithTimeout(
	command protocol.CommandType,
	payload any,
	timeout time.Duration,
) (protocol.Response, error) {
	if c == nil || c.conn == nil {
		return protocol.Response{}, errors.New("attached terminal stream is unavailable")
	}
	req, err := protocol.NewRequest(command, payload)
	if err != nil {
		return protocol.Response{}, err
	}
	frame, err := json.Marshal(req)
	if err != nil {
		return protocol.Response{}, err
	}
	if len(frame) > protocol.MaxFrameSize {
		return protocol.Response{}, &terminalCommandRejectedError{
			code:    "REQUEST_TOO_LARGE",
			message: "attached terminal command exceeds the IPC frame limit",
		}
	}
	frame = append(frame, '\n')

	responseCh := make(chan protocol.Response, 1)
	c.mu.Lock()
	c.pending[req.ID] = responseCh
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, req.ID)
		c.mu.Unlock()
	}()

	if c.done != nil {
		select {
		case <-c.done:
			return protocol.Response{}, &terminalControlUnavailableError{message: "attached terminal stream closed"}
		default:
		}
	}
	_ = c.conn.SetWriteDeadline(time.Now().Add(timeout))
	type writeResult struct {
		n   int
		err error
	}
	writeDone := make(chan writeResult, 1)
	go func() {
		n, writeErr := c.conn.Write(frame)
		writeDone <- writeResult{n: n, err: writeErr}
	}()
	writeTimer := time.NewTimer(timeout)
	select {
	case result := <-writeDone:
		writeTimer.Stop()
		_ = c.conn.SetWriteDeadline(time.Time{})
		if result.err != nil {
			_ = c.conn.Close()
			return protocol.Response{}, &terminalControlUnavailableError{message: "attached terminal command write failed: " + result.err.Error()}
		}
		if result.n != len(frame) {
			_ = c.conn.Close()
			return protocol.Response{}, &terminalControlUnavailableError{message: io.ErrShortWrite.Error()}
		}
	case <-writeTimer.C:
		_ = c.conn.Close() // Close interrupts a blocked pipe write on platforms without deadline support.
		return protocol.Response{}, &terminalControlUnavailableError{message: "timed out writing attached terminal command"}
	case <-c.done:
		writeTimer.Stop()
		_ = c.conn.Close()
		return protocol.Response{}, &terminalControlUnavailableError{message: "attached terminal stream closed"}
	}

	responseTimer := time.NewTimer(timeout)
	defer responseTimer.Stop()
	select {
	case response := <-responseCh:
		if !response.OK {
			message := response.Error
			if message == "" {
				message = response.Code
			}
			if message == "" {
				message = "host rejected terminal control command"
			}
			return response, &terminalCommandRejectedError{code: response.Code, message: message}
		}
		return response, nil
	case <-responseTimer.C:
		return protocol.Response{}, fmt.Errorf("timed out waiting for host response to %s", command)
	case <-c.done:
		return protocol.Response{}, &terminalControlUnavailableError{message: "attached terminal stream closed"}
	}
}

func (c *attachedTerminalControl) close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

// dispatchResponse consumes protocol frames from the attached output stream.
// Unmatched responses remain filtered from PTY output, as before.
func (c *attachedTerminalControl) dispatchResponse(frame []byte) {
	if c == nil || !protocol.IsWireControlFrame(frame) {
		return
	}
	var response protocol.Response
	if err := json.Unmarshal(frame, &response); err != nil {
		return
	}
	requestID := response.CorrelationID
	if requestID == "" {
		requestID = response.ID
	}
	if requestID == "" {
		return
	}
	c.mu.Lock()
	responseCh := c.pending[requestID]
	c.mu.Unlock()
	if responseCh != nil {
		select {
		case responseCh <- response:
		default:
		}
	}
}
