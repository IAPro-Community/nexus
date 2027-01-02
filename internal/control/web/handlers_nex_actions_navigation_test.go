package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/desktopcmd"
	"github.com/gorilla/websocket"
)

func newNexDesktopFixture(t *testing.T) (*NexusHandler, *Session, string) {
	t.Helper()
	t.Setenv("NEXUS_REMOTE_ORIGIN", "")
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	h := &NexusHandler{auth: auth}
	s := &Server{auth: auth}
	mux := http.NewServeMux()
	mux.HandleFunc(desktopcmd.NavigationPath, s.authMiddleware(h.handleDesktopNavigation))
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return h, sess, ts.URL
}

func TestDesktopNavigationRejectsNonNativeRequests(t *testing.T) {
	_, sess, base := newNexDesktopFixture(t)
	for _, tc := range []struct{ name, header, value string }{
		{"no CSRF", csrfHeaderName, ""},
		{"browser cookie", "Authorization", ""},
		{"proxy", "X-Forwarded-For", "127.0.0.1"},
		{"foreign origin", "Origin", "http://example.org"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := http.Header{}
			header.Set("Origin", base)
			header.Set("Authorization", "Bearer "+sess.ID)
			header.Set("Cookie", sessionCookieName+"="+sess.ID)
			header.Set(csrfHeaderName, sess.CSRFToken)
			header.Set(tc.header, tc.value)
			endpoint := "ws" + strings.TrimPrefix(base, "http") + desktopcmd.NavigationPath
			conn, resp, err := websocket.DefaultDialer.DialContext(t.Context(), endpoint, header)
			if conn != nil {
				_ = conn.Close()
			}
			if resp != nil {
				_ = resp.Body.Close()
			}
			if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
				t.Fatalf("unexpected handshake: %v %v", resp, err)
			}
		})
	}
}

func TestDesktopNavigationLoopbackAcknowledgementAndRevocation(t *testing.T) {
	h, sess, base := newNexDesktopFixture(t)
	received := make(chan desktopcmd.Command, 4)
	desktopcmd.SetHandler(func(cmd desktopcmd.Command) bool {
		received <- cmd
		return true
	})
	t.Cleanup(func() { desktopcmd.SetHandler(nil) })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- desktopcmd.FollowNavigation(ctx, strings.Replace(base, "127.0.0.1", "nexus.localhost", 1), sess.ID, sess.CSRFToken)
	}()
	for {
		accepted, err := h.desktopBridge.Navigate(ctx, desktopcmd.Command{Action: desktopcmd.ActionAgents})
		if err != nil {
			t.Fatal(err)
		}
		if accepted {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("Desktop attachment failed: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if cmd := <-received; cmd != (desktopcmd.Command{Action: desktopcmd.ActionAgents}) {
		t.Fatalf("invalid command: %+v", cmd)
	}
	session := desktopcmd.Command{Action: desktopcmd.ActionOpenRuntime, RuntimeID: "rt-0a1b"}
	if ok, err := h.desktopBridge.Navigate(ctx, session); !ok || err != nil {
		t.Fatal("session not opened", ok, err)
	}
	if cmd := <-received; cmd != session {
		t.Fatalf("invalid session command: %+v", cmd)
	}
	for _, command := range []desktopcmd.Command{
		{Action: desktopcmd.ActionOpenChat},
		{Action: "agents?project=private"},
		{Action: "other"},
		{Action: desktopcmd.ActionOpenRuntime},
		{Action: desktopcmd.ActionOpenRuntime, RuntimeID: "../private path"},
		{Action: desktopcmd.ActionAgents, RuntimeID: "rt-0a1b"},
	} {
		if ok, err := h.desktopBridge.Navigate(ctx, command); ok || err != nil {
			t.Fatal("unsupported navigation", ok, err)
		}
	}
	if len(received) != 0 {
		t.Fatal("unexpected command delivered to Desktop")
	}
	h.auth.RevokeSession(sess.ID)
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("connection did not close after revocation")
	}
	if ok, err := h.desktopBridge.Navigate(ctx, desktopcmd.Command{Action: desktopcmd.ActionOverview}); ok || err != nil {
		t.Fatal("sent after revocation", ok, err)
	}
}
