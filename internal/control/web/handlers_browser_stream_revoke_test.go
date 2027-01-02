package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type stillScreen struct{ frames chan []byte }

func (s stillScreen) SubscribeFrames() (<-chan []byte, func(), error) {
	return s.frames, func() {}, nil
}
func (s stillScreen) Screenshot(context.Context) ([]byte, error) { return nil, errors.New("none") }

// Revoking a device must stop what it is already watching.
func TestBrowserStreamClosesWhenTheSessionIsRevoked(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{auth: auth}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	screen := stillScreen{frames: make(chan []byte)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.handleBrowserStream(w, r, screen)
	}))
	defer server.Close()

	header := http.Header{"Origin": {server.URL}, "Cookie": {sessionCookieName + "=" + session.ID}}
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), header)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	auth.RevokeSession(session.ID)
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			if timeout, ok := err.(interface{ Timeout() bool }); ok && timeout.Timeout() {
				t.Fatal("the stream stayed open after the session was revoked")
			}
			return
		}
	}
}
