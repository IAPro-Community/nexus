package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A viewer grant is read-only everywhere: project and agent routes must refuse
// mutations before the handler runs (shell, git, agent lifecycle).
func TestViewerCannotMutateProjectsOrAgents(t *testing.T) {
	testDir := t.TempDir()
	t.Setenv("AI_MANAGER_DATA_DIR", testDir)
	t.Setenv("AI_CLI_DATA_DIR", testDir)

	srv, err := NewServer(ServerOptions{Host: "127.0.0.1", Port: 0, NoOpen: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Shutdown(context.Background()) }()

	sess, err := srv.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	srv.auth.mu.Lock()
	if stored := srv.auth.sessions[sess.ID]; stored != nil {
		stored.Role = RoleViewer
		stored.Remote = true
	}
	srv.auth.mu.Unlock()

	handler := srv.Handler()
	call := func(method, path string) int {
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Host = strings.TrimPrefix(srv.URL(), "http://")
		req.Header.Set("Origin", "wails://wails")
		req.Header.Set("Authorization", "Bearer "+sess.ID)
		req.Header.Set(csrfHeaderName, sess.CSRFToken)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	for _, path := range []string{
		"/api/v1/projects/proj/shell",
		"/api/v1/projects/proj/git/checkout",
		"/api/v1/projects/proj/agents",
		"/api/v1/agents/agent-1/start",
		"/api/v1/agents/agent-1/stop",
	} {
		if code := call(http.MethodPost, path); code != http.StatusForbidden {
			t.Fatalf("viewer mutation %s returned %d, want 403", path, code)
		}
	}
	// Read-only methods must keep working for a viewer.
	if code := call(http.MethodGet, "/api/v1/projects/proj"); code == http.StatusForbidden {
		t.Fatal("viewer GET was refused as a mutation")
	}
}

// Host-wide filesystem actions are local-only even when the API is reached
// through a tunnel on a loopback bind.
func TestHostFilesystemBlockedWhileRemotelyExposed(t *testing.T) {
	testDir := t.TempDir()
	t.Setenv("AI_MANAGER_DATA_DIR", testDir)
	t.Setenv("AI_CLI_DATA_DIR", testDir)

	srv, err := NewServer(ServerOptions{Host: "127.0.0.1", Port: 0, NoOpen: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Shutdown(context.Background()) }()

	sess, err := srv.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	handler := srv.Handler()
	browse := func() int {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/fs/browse", nil)
		req.Host = strings.TrimPrefix(srv.URL(), "http://")
		req.Header.Set("Origin", "wails://wails")
		req.Header.Set("Authorization", "Bearer "+sess.ID)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := browse(); code == http.StatusForbidden {
		t.Fatal("loopback without remote exposure must allow host filesystem browsing")
	}
	srv.auth.SetTunnelActive(true)
	if code := browse(); code != http.StatusForbidden {
		t.Fatalf("host filesystem browsing returned %d with an active tunnel, want 403", code)
	}
	srv.auth.SetTunnelActive(false)
}

// A durable loopback device token must never be minted for an installation
// published through a remote origin, where the proxy makes every client look
// like 127.0.0.1.
func TestLoopbackDeviceTokenRefusedWithRemoteOrigin(t *testing.T) {
	t.Setenv("NEXUS_REMOTE_ORIGIN", "https://nexus.example.ts.net")

	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.IssueLoopbackDeviceToken(); err == nil {
		t.Fatal("remote-origin installation must not issue a loopback device token")
	}
}
