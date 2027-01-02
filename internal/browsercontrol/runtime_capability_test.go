package browsercontrol

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeCapabilityLifecycleAndScoping(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	token, err := IssueRuntimeCapability("runtime-test-01", "project-A")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(token, "nbr_runtime-test-01.") {
		t.Fatal("unexpected token format")
	}
	if _, ok := ResolveRuntimeCapability(token); ok {
		t.Fatal("capability must require a registered live runtime")
	}
	path, err := capFile("runtime-test-01")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), token) {
		t.Fatal("capability token was persisted in plain text")
	}
	var cap RuntimeCapability
	if err := json.Unmarshal(b, &cap); err != nil || cap.ProjectID != "project-A" {
		t.Fatal("capability not scoped to project")
	}
	RevokeRuntimeCapability("runtime-test-01")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("revocation failed")
	}
	for _, invalid := range []string{"../other", "a/b", "", "one:two"} {
		if _, err := IssueRuntimeCapability(invalid, "project-A"); err == nil {
			t.Fatalf("unsafe runtime ID accepted: %q", invalid)
		}
	}
}
func TestBrowserEndpointIsLocalAndEphemeral(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/health" {
			w.WriteHeader(http.StatusOK)
		} else {
			http.NotFound(w, r)
		}
	})}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()
	if err := PublishBrowserEndpoint(listener.Addr().(*net.TCPAddr).Port, os.Getpid()); err != nil {
		t.Fatal(err)
	}
	if url := DiscoverBrowserEndpoint(); !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatalf("local discovery failed: %q", url)
	}
	UnpublishBrowserEndpoint(os.Getpid())
	if DiscoverBrowserEndpoint() != "" {
		t.Fatal("endpoint remained after shutdown")
	}
}
func TestBrowserEndpointSurvivesAnotherInstanceStop(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/health" {
			w.WriteHeader(http.StatusOK)
		} else {
			http.NotFound(w, r)
		}
	})}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()
	port := listener.Addr().(*net.TCPAddr).Port

	// Instance A owns the live broker.
	if err := PublishBrowserEndpoint(port, os.Getpid()); err != nil {
		t.Fatal(err)
	}
	first := DiscoverBrowserEndpoint()
	if first == "" {
		t.Fatal("instance A is not discoverable")
	}

	// Instance B starts and publishes its own record while A keeps serving.
	otherPID := os.Getppid()
	if otherPID <= 1 {
		otherPID = os.Getpid()
	}
	if err := PublishBrowserEndpoint(port, otherPID); err != nil {
		t.Fatal(err)
	}
	// B stops: A must stay discoverable.
	UnpublishBrowserEndpoint(otherPID)
	if got := DiscoverBrowserEndpoint(); got != first {
		t.Fatalf("live instance lost discovery after another instance stopped: %q != %q", got, first)
	}
	UnpublishBrowserEndpoint(os.Getpid())
	if got := DiscoverBrowserEndpoint(); got != "" {
		t.Fatalf("endpoint remained after owner shutdown: %q", got)
	}
}

func TestBrowserEndpointIgnoresDeadOwner(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	dir, err := browserDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	stale := []byte(`{"url":"http://127.0.0.1:59999/api/v1/browser/mcp","pid":999999}`)
	if err := os.WriteFile(filepath.Join(dir, "core-endpoint-999999.json"), stale, 0600); err != nil {
		t.Fatal(err)
	}
	if got := DiscoverBrowserEndpoint(); got != "" {
		t.Fatalf("dead owner endpoint was discovered: %q", got)
	}
}
func TestBrowserRuntimeRejectsEmptyScope(t *testing.T) {
	m := NewManager()
	if _, err := m.OpenRuntimeBrowser(context.Background(), RuntimeCapability{}, ""); err == nil {
		t.Fatal("unscoped browser provisioning accepted")
	}
}

func TestRuntimeCapabilityReissuePublishesFreshPrivateFile(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	const runtimeID = "runtime-reissue"
	if _, err := IssueRuntimeCapability(runtimeID, "first"); err != nil {
		t.Fatal(err)
	}
	path, err := capFile(runtimeID)
	if err != nil {
		t.Fatal(err)
	}
	// On Windows os.Stat(path) may defer reading the file ID until SameFile,
	// when both paths already name the replacement. Snapshot the ID through
	// the handle, then close it before the rename so Windows permits deletion.
	identity := func() os.FileInfo {
		t.Helper()
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			t.Fatal(err)
		}
		return info
	}
	first := identity()
	if _, err := IssueRuntimeCapability(runtimeID, "second"); err != nil {
		t.Fatal(err)
	}
	second := identity()
	if os.SameFile(first, second) {
		t.Fatal("reissue must replace the capability atomically")
	}
	RevokeRuntimeCapability(runtimeID)
}

func capFile(id string) (string, error) {
	dir, err := browserDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, capabilityName(id)), nil
}
