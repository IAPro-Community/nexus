package desktopcmd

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

func TestDesktopNavigationRejectsMismatchedAcknowledgement(t *testing.T) {
	var bridge Bridge
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			bridge.Serve(conn, func() bool { return true })
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	conn, resp, err := websocket.DefaultDialer.DialContext(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	done := make(chan error, 1)
	go func() {
		var nav navigation
		if err := conn.ReadJSON(&nav); err != nil {
			done <- err
			return
		}
		done <- conn.WriteJSON(acknowledgement{ID: "another-id", Accepted: true})
	}()
	for {
		accepted, err := bridge.Navigate(ctx, Command{Action: ActionOverview})
		if accepted {
			t.Fatal("accepted an unrelated acknowledgement")
		}
		if errors.Is(err, ErrNavigationUnconfirmed) {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestDesktopNavigationRejectsNonLoopbackOrAmbiguousEndpoints(t *testing.T) {
	for _, base := range []string{"http://example.com:1200", "http://127.0.0.1:1808?x=1", "http://user@127.0.0.1:1808", "http://127.0.0.1:1808/path"} {
		if err := FollowNavigation(t.Context(), base, "session", "csrf"); err == nil || !strings.Contains(err.Error(), "invalid local") {
			t.Fatalf("invalid address accepted: %s, %v", base, err)
		}
	}
}
