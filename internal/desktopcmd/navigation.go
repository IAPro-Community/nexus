package desktopcmd

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// NavigationPath shares the existing authenticated Core listener. The native
// Desktop opens the connection only when attached to a separate Core process.
const NavigationPath = "/api/v1/desktop/commands/navigation"

var ErrNavigationUnconfirmed = errors.New("desktop navigation outcome unknown")

// The cross-process protocol deliberately cannot transport drafts, project
// identifiers or arbitrary commands: only a fixed destination and, for
// open-runtime, a validated runtime id. There is no pending command queue.
type navigation struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	RuntimeID string `json:"runtime_id,omitempty"`
}

type acknowledgement struct {
	ID       string `json:"id"`
	Accepted bool   `json:"accepted"`
}

func allowedNavigation(command Command) bool {
	if !navigable[command.Action] {
		return false
	}
	_, err := Validate(command)
	return err == nil
}

// Bridge belongs to one Core instance. No remote peer may replace a live one.
type Bridge struct {
	mu   sync.Mutex
	peer *navigationPeer
}

type navigationPeer struct {
	conn    *websocket.Conn
	active  func() bool
	closed  chan struct{}
	acks    chan acknowledgement
	sending sync.Mutex
}

func (b *Bridge) Serve(conn *websocket.Conn, active func() bool) {
	defer conn.Close()
	p := &navigationPeer{conn: conn, active: active, closed: make(chan struct{}), acks: make(chan acknowledgement, 1)}
	b.mu.Lock()
	if b.peer != nil {
		b.mu.Unlock()
		return
	}
	b.peer = p
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		b.peer = nil
		close(p.closed)
		b.mu.Unlock()
	}()

	conn.SetReadLimit(512)
	for {
		var ack acknowledgement
		if conn.ReadJSON(&ack) != nil || ack.ID == "" {
			return
		}
		select {
		case p.acks <- ack:
		default:
			return
		}
	}
}

// Navigate sends a single fixed destination. A missing acknowledgement never
// causes an automatic retry because the Desktop may have received the action.
func (b *Bridge) Navigate(ctx context.Context, command Command) (bool, error) {
	if !allowedNavigation(command) || ctx.Err() != nil {
		return false, nil
	}
	b.mu.Lock()
	p := b.peer
	b.mu.Unlock()
	if p == nil || !p.sending.TryLock() {
		return false, nil
	}
	defer p.sending.Unlock()
	if !p.active() {
		return false, nil
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return false, nil
	}
	msg := navigation{ID: hex.EncodeToString(nonce[:]), Action: command.Action, RuntimeID: command.RuntimeID}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	if p.conn.SetWriteDeadline(deadline) != nil || p.conn.WriteJSON(msg) != nil {
		_ = p.conn.Close()
		return false, ErrNavigationUnconfirmed
	}
	select {
	case ack := <-p.acks:
		if ack.ID == msg.ID && p.active() {
			return ack.Accepted, nil
		}
	case <-ctx.Done():
	case <-p.closed:
	}
	_ = p.conn.Close()
	return false, ErrNavigationUnconfirmed
}

// FollowNavigation connects to the same loopback Core used for Desktop
// bootstrap. Never pass credentials in URLs, follow redirects or use a proxy.
func FollowNavigation(ctx context.Context, serverURL, session, csrf string) error {
	u, err := url.Parse(serverURL)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Port() == "" ||
		(u.Path != "" && u.Path != "/") ||
		u.RawQuery != "" || u.Fragment != "" || session == "" || csrf == "" {
		return errors.New("invalid local navigation endpoint")
	}
	// The Wails Core advertises nexus.localhost. Pin aliases to loopback
	// rather than allowing DNS to choose where the authorization goes.
	switch u.Hostname() {
	case "nexus.localhost", "localhost":
		u.Host = net.JoinHostPort("127.0.0.1", u.Port())
	default:
		if !net.ParseIP(u.Hostname()).IsLoopback() {
			return errors.New("invalid local navigation endpoint")
		}
	}
	headers := http.Header{}
	headers.Set("Origin", "http://"+u.Host)
	headers.Set("Authorization", "Bearer "+session)
	headers.Set("X-CSRF-Token", csrf)
	dialer := websocket.Dialer{HandshakeTimeout: 3 * time.Second}
	conn, resp, err := dialer.DialContext(ctx, "ws://"+u.Host+NavigationPath, headers)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return errors.New("desktop navigation connection unavailable")
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	conn.SetReadLimit(512)
	for {
		var msg navigation
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}
		command := Command{Action: msg.Action, RuntimeID: msg.RuntimeID}
		if !allowedNavigation(command) || len(msg.ID) != 32 || ctx.Err() != nil {
			return errors.New("invalid desktop navigation")
		}
		accepted := Dispatch(command)
		if err := conn.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
			return err
		}
		if err := conn.WriteJSON(acknowledgement{ID: msg.ID, Accepted: accepted}); err != nil {
			return err
		}
	}
}
