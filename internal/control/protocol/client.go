package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"sync"
	"time"
)

// Client provides an RPC client for communicating with a SessionHost.
type Client struct {
	runtimeID string
	conn      net.Conn
	reader    *bufio.Reader
	mu        sync.Mutex
}

// NewClient connects to the specified runtime ID.
func NewClient(runtimeID string) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultDialTimeout)
	defer cancel()
	return NewClientContext(ctx, runtimeID)
}

// NewClientContext connects to the specified runtime ID until ctx expires.
func NewClientContext(ctx context.Context, runtimeID string) (*Client, error) {
	conn, err := DialContext(ctx, runtimeID)
	if err != nil {
		return nil, err
	}
	return &Client{
		runtimeID: runtimeID,
		conn:      conn,
		reader:    bufio.NewReader(conn),
	}, nil
}

// Close closes the connection and is safe to call multiple times.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	return err
}

const MaxRPCResponseSize = 1024 * 1024

// maxAttachResponseSize bounds the CmdAttach reply. The SessionHost replays
// its retained terminal history as one JSON string, and JSON escaping can
// expand each historical byte up to six characters (for example an ANSI ESC
// becomes `\u001b`). A raw replay up to MaxTerminalHistoryBytes therefore
// needs a proportionally larger line budget; the frame allowance covers the
// response envelope and metadata.
const maxAttachResponseSize = 6*MaxTerminalHistoryBytes + 2 + MaxFrameSize

func readBounded(r *bufio.Reader, limit int) ([]byte, error) {
	var buf []byte
	for {
		chunk, isPrefix, err := r.ReadLine()
		if len(chunk) > limit-len(buf) {
			return nil, errors.New("response exceeded max size limit")
		}
		buf = append(buf, chunk...)
		if err != nil {
			return nil, err
		}
		if !isPrefix {
			break
		}
	}
	return buf, nil
}

// Send sends a request and awaits a response.
func (c *Client) Send(cmd CommandType, payload any) (Response, error) {
	return c.SendContext(context.Background(), cmd, payload)
}

// SendContext sends a request while allowing the caller to cancel a blocked
// local socket/pipe operation. The wire protocol remains unchanged.
func (c *Client) SendContext(ctx context.Context, cmd CommandType, payload any) (Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return Response{}, errors.New("protocol client is closed")
	}

	conn := c.conn
	closeDone := make(chan struct{})
	stopClose := context.AfterFunc(ctx, func() {
		// Closing is the only portable way to interrupt both socket and Windows
		// named-pipe I/O. go-winio deadlines do not reliably cancel an in-flight
		// ReadFile/WriteFile, so a canceled RPC consumes its connection.
		_ = conn.Close()
		close(closeDone)
	})
	defer func() {
		if !stopClose() {
			<-closeDone
			if c.conn == conn {
				c.conn = nil
			}
		}
	}()

	req, err := NewRequest(cmd, payload)
	if err != nil {
		return Response{}, err
	}

	data, err := json.Marshal(req)
	if err != nil {
		return Response{}, err
	}

	deadline := time.Now().Add(5 * time.Second)
	if cmd == CmdSwitchTypedAgent {
		// The agent has up to ten seconds to close what it was doing.
		deadline = deadline.Add(15 * time.Second)
	}
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetDeadline(deadline)
	if _, err := conn.Write(append(data, '\n')); err != nil {
		if ctx.Err() != nil {
			return Response{}, ctx.Err()
		}
		return Response{}, err
	}

	limit := MaxRPCResponseSize
	if cmd == CmdAttach {
		limit = maxAttachResponseSize
	}
	line, err := readBounded(c.reader, limit)
	_ = conn.SetDeadline(time.Time{}) // Disable deadline after RPC completes
	if err != nil {
		if ctx.Err() != nil {
			return Response{}, ctx.Err()
		}
		return Response{}, err
	}

	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return Response{}, err
	}

	if !resp.OK {
		return resp, errors.New(resp.Error)
	}

	return resp, nil
}

// ClearDeadline removes any read/write timeouts from the connection.
func (c *Client) ClearDeadline() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		return c.conn.SetDeadline(time.Time{})
	}
	return nil
}

// Reader returns the client's buffered reader.
func (c *Client) Reader() *bufio.Reader {
	return c.reader
}

// Ping checks if the SessionHost is alive.
func (c *Client) Ping() error {
	return c.PingContext(context.Background())
}

// PingContext checks if the SessionHost is alive with cancellation support.
func (c *Client) PingContext(ctx context.Context) error {
	_, err := c.SendContext(ctx, CmdPing, nil)
	return err
}

// Status fetches the runtime status.
func (c *Client) Status() (StatusData, error) {
	return c.StatusContext(context.Background())
}

// StatusContext fetches the runtime status with cancellation support.
func (c *Client) StatusContext(ctx context.Context) (StatusData, error) {
	resp, err := c.SendContext(ctx, CmdStatus, nil)
	if err != nil {
		return StatusData{}, err
	}
	var st StatusData
	if err := json.Unmarshal(resp.Data, &st); err != nil {
		return StatusData{}, err
	}
	return st, nil
}

// PingStatusContext checks readiness and returns the minimal process identity
// carried by the same ping response for startup registration. Hosts from
// before the readiness ping carried StatusData reply with the legacy "pong"
// string; in that case the identity comes from the same connection's CmdStatus.
func (c *Client) PingStatusContext(ctx context.Context) (StatusData, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := c.SendContext(ctx, CmdPing, nil)
	if err != nil {
		return StatusData{}, err
	}
	var status StatusData
	unmarshalErr := json.Unmarshal(resp.Data, &status)
	if unmarshalErr == nil {
		return status, nil
	}
	var legacyPong string
	if json.Unmarshal(resp.Data, &legacyPong) != nil || !strings.EqualFold(strings.TrimSpace(legacyPong), "pong") {
		return StatusData{}, unmarshalErr
	}
	if ctx.Err() != nil {
		return StatusData{}, ctx.Err()
	}
	return c.StatusContext(ctx)
}

// Events fetches a bounded, redacted event history without attaching to the
// interactive terminal or acquiring its writer lease.
func (c *Client) Events(limit int) ([]EventData, error) {
	resp, err := c.Send(CmdEvents, EventsPayload{Limit: limit})
	if err != nil {
		return nil, err
	}
	var events []EventData
	if err := json.Unmarshal(resp.Data, &events); err != nil {
		return nil, err
	}
	return events, nil
}

// Usage fetches an honest, read-only quota snapshot.
func (c *Client) Usage() (UsageData, error) {
	resp, err := c.Send(CmdUsage, nil)
	if err != nil {
		return UsageData{}, err
	}
	var usage UsageData
	if err := json.Unmarshal(resp.Data, &usage); err != nil {
		return UsageData{}, err
	}
	return usage, nil
}

// Stop requests a graceful stop.
func (c *Client) Stop() error {
	_, err := c.Send(CmdStop, nil)
	return err
}

// StopContext requests a graceful stop with cancellation support.
func (c *Client) StopContext(ctx context.Context) error {
	_, err := c.SendContext(ctx, CmdStop, nil)
	return err
}

// Detach requests a non-destructive detach. It never stops the runtime.
func (c *Client) Detach() error {
	_, err := c.Send(CmdDetach, nil)
	return err
}

// Handoff requests an explicit same-provider account handoff.
func (c *Client) Handoff(targetProfile string) error {
	_, err := c.Send(CmdHandoff, HandoffPayload{TargetProfile: targetProfile})
	return err
}

// Continue requests an explicit cross-provider context handoff.
func (c *Client) Continue(targetProvider, targetProfile string) error {
	_, err := c.Send(CmdContinue, ContinuePayload{TargetProvider: targetProvider, TargetProfile: targetProfile})
	return err
}

// Resize notifies the SessionHost of a window size change.
func (c *Client) Resize(rows, cols int) error {
	_, err := c.Send(CmdResize, ResizePayload{Rows: rows, Cols: cols})
	return err
}

// SubmitPrompt atomically sends a high-level prompt to an existing runtime.
// It intentionally does not acquire or steal an interactive terminal writer lease.
func (c *Client) SubmitPrompt(prompt string) error {
	_, err := c.Send(CmdSubmitPrompt, SubmitPromptPayload{Prompt: prompt})
	return err
}

// SubmitPromptContext sends a prompt with cancellation support.
func (c *Client) SubmitPromptContext(ctx context.Context, prompt string) error {
	_, err := c.SendContext(ctx, CmdSubmitPrompt, SubmitPromptPayload{Prompt: prompt})
	return err
}

// RawConn returns the underlying network connection for interactive streaming (attach).
func (c *Client) RawConn() net.Conn {
	return c.conn
}
