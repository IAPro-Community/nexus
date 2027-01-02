package sandbox

import (
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestParseSandboxMode(t *testing.T) {
	for raw, want := range map[string]SandboxMode{
		"":                SandboxNone,
		"readonly":        SandboxReadOnly,
		"read-only":       SandboxReadOnly,
		"write":           SandboxWorkspaceWrite,
		"workspace-write": SandboxWorkspaceWrite,
	} {
		got, err := ParseSandboxMode(raw)
		if err != nil || got != want {
			t.Fatalf("ParseSandboxMode(%q)=%q,%v want %q", raw, got, err, want)
		}
	}
	if _, err := ParseSandboxMode("bogus"); err == nil {
		t.Fatal("unknown mode must fail closed")
	}
}

func TestSandboxOpaqueMode(t *testing.T) {
	if (SandboxReadOnly).WorkspaceReadOnly() != true || (SandboxWorkspaceWrite).WorkspaceReadOnly() != false {
		t.Fatal("readonly mode must report workspace read-only")
	}
	if !(SandboxReadOnly).NetworkDenied() || !(SandboxWorkspaceWrite).NetworkDenied() || (SandboxNone).NetworkDenied() {
		t.Fatal("write/readonly deny external network; none does not")
	}
}

func TestSeatbeltProfileRejectsUnrepresentablePaths(t *testing.T) {
	for _, path := range []string{
		`/tmp/work" (allow default) (deny file-write*) (allow file-write*) (subpath "/") (`,
		"/tmp/work\\escape",
		"/tmp/work\n(allow default)",
	} {
		if _, err := seatbeltProfile(SandboxWorkspaceWrite, path, "/tmp/profile"); err == nil {
			t.Fatalf("seatbeltProfile accepted policy-breaking path %q", path)
		}
	}
	profile, err := seatbeltProfile(SandboxWorkspaceWrite, "/tmp/work space", "/tmp/profile home")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(profile, `(subpath "/tmp/work space")`) || !strings.Contains(profile, `(subpath "/tmp/profile home")`) {
		t.Fatalf("valid path literals missing from profile:\n%s", profile)
	}
}

func TestSandboxAvailableFailsClosedWithoutBinary(t *testing.T) {
	original := sandboxBinaryLookup
	t.Cleanup(func() { sandboxBinaryLookup = original })
	sandboxBinaryLookup = func(string) (string, error) { return "", exec.ErrNotFound }
	if SandboxAvailable(SandboxReadOnly) || SandboxAvailable(SandboxWorkspaceWrite) {
		t.Fatal("missing sandbox binary must report the boundary unavailable")
	}
	if err := EnsureSandboxAvailable(SandboxReadOnly); err == nil {
		t.Fatal("EnsureSandboxAvailable must fail closed without the wrapper")
	}
	if !SandboxAvailable(SandboxNone) {
		t.Fatal("mode none never needs a wrapper")
	}
}

// Real enforcement probe on Linux: bwrap wraps a shell that tries to write in
// the mounted workspace and one outside it. Readonly blocks both; write allows
// only the workspace.
func TestBwrapSandboxEnforcesWorkspace(t *testing.T) {
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnly) {
		t.Skip("bwrap not available on this host")
	}
	workspace := physicalTempDir(t)
	profileHome := physicalTempDir(t)
	outside := physicalTempDir(t)
	insideFile := filepath.Join(workspace, "inside.txt")
	outsideFile := filepath.Join(outside, "outside.txt")
	script := []string{"-c", "touch " + insideFile + " 2>/dev/null && echo inside=ok || echo inside=deny; touch " + outsideFile + " 2>/dev/null && echo outside=ok || echo outside=deny; echo done"}
	env := []string{"HOME=" + profileHome, "PATH=" + os.Getenv("PATH")}

	spec, args, _, err := BuildSandbox(SandboxReadOnly, workspace, "/bin/sh", script, env)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bwrap readonly failed: %v output=%s", err, out)
	}
	if !strings.Contains(string(out), "inside=deny") || !strings.Contains(string(out), "outside=deny") {
		t.Fatalf("readonly must deny writes inside and outside the workspace: %s", out)
	}
	if _, statErr := os.Stat(insideFile); statErr == nil {
		t.Fatal("canary file was created despite readonly sandbox")
	}

	specW, argsW, _, err := BuildSandbox(SandboxWorkspaceWrite, workspace, "/bin/sh", script, env)
	if err != nil {
		t.Fatal(err)
	}
	cmdW := exec.Command(specW.Binary, argsW...)
	cmdW.Env = env
	outW, err := cmdW.CombinedOutput()
	if err != nil {
		t.Fatalf("bwrap write failed: %v output=%s", err, outW)
	}
	if !strings.Contains(string(outW), "inside=ok") {
		t.Fatalf("write mode must allow workspace writes: %s", outW)
	}
	if !strings.Contains(string(outW), "outside=deny") {
		t.Fatalf("write mode must still deny writes outside workspace: %s", outW)
	}
}

// The loopback network lock keeps a local gateway reachable while blocking
// every external destination, including raw TCP/IP and DNS (the network
// namespace has no external interface).
func TestBwrapSandboxLocksNetworkToLoopback(t *testing.T) {
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnly) {
		t.Skip("bwrap not available on this host")
	}
	workspace := physicalTempDir(t)
	// Serve the "gateway" from inside the sandbox: a host httptest listener is
	// not reachable from the private network namespace, so the probe proves the
	// namespace + proxy plumbing the way a provider gateway on loopback does.
	gateway := filepath.Join(workspace, "gateway.py")
	if err := os.WriteFile(gateway, []byte("import http.server\nclass H(http.server.BaseHTTPRequestHandler):\n    def do_GET(self):\n        self.send_response(200); self.end_headers(); self.wfile.write(b'pong')\n    def log_message(self,*a): pass\nhttp.server.HTTPServer(('127.0.0.1',48123),H).serve_forever()\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	profileHome := physicalTempDir(t)
	env := []string{"HOME=" + profileHome, "PATH=" + os.Getenv("PATH")}
	// A compound script (newline-joined) keeps backgrounding semantics explicit;
	// separate argv entries would each be its own shell command. The pid file
	// lives in the writable profile home (the workspace is read-only here) so
	// the host test can reap the detached gateway after the probe; bwrap does
	// not unshare the PID namespace.
	pidFile := filepath.Join(profileHome, "gateway.pid")
	t.Cleanup(func() {
		raw, err := os.ReadFile(pidFile)
		if err != nil {
			return
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
		if err != nil || pid <= 0 {
			return
		}
		if proc, findErr := os.FindProcess(pid); findErr == nil {
			_ = proc.Kill()
		}
	})
	script := []string{"-c", strings.Join([]string{
		"setsid python3 " + gateway + " >/dev/null 2>&1 </dev/null &",
		"echo $! > \"$HOME/gateway.pid\"",
		"sleep 1",
		"python3 -c \"import urllib.request; print(urllib.request.urlopen('http://127.0.0.1:48123/', timeout=5).read().decode())\" || echo gateway=fail",
		"python3 -c \"import socket; s=socket.socket(); s.settimeout(3); s.connect(('1.1.1.1',443))\" 2>/dev/null && echo external=open || echo external=deny",
	}, "\n")}
	spec, args, wrappedEnv, err := BuildSandbox(SandboxReadOnly, workspace, "/bin/sh", script, env)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = wrappedEnv
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bwrap network probe failed: %v output=%s", err, out)
	}
	if !strings.Contains(string(out), "pong") {
		t.Fatalf("loopback gateway must stay reachable: %s", out)
	}
	if !strings.Contains(string(out), "external=deny") {
		t.Fatalf("external destinations must be blocked: %s", out)
	}
	// A proxy-aware client pointing at the filter proxy must be refused for an
	// external destination instead of silently bypassing the lock.
	scriptProxy := []string{"-c", "python3 -c \"import urllib.request,os; urllib.request.urlopen('http://example.com/', timeout=5)\" 2>/dev/null && echo proxied=open || echo proxied=deny"}
	specP, argsP, envP, err := BuildSandbox(SandboxReadOnly, workspace, "/bin/sh", scriptProxy, env)
	if err != nil {
		t.Fatal(err)
	}
	cmdP := exec.Command(specP.Binary, argsP...)
	cmdP.Env = envP
	outP, _ := cmdP.CombinedOutput()
	if !strings.Contains(string(outP), "proxied=deny") {
		t.Fatalf("filter proxy must deny external HTTP through HTTP(S)_PROXY: %s", outP)
	}
}

// The loopback bridge forwards the explicitly allowed host port and refuses
// every other destination (the SOCKS control socket is the only egress).
func TestHostBridgeForwardsOnlyAllowedPort(t *testing.T) {
	hostSrv, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer hostSrv.Close()
	port := hostSrv.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			conn, err := hostSrv.Accept()
			if err != nil {
				return
			}
			_, _ = conn.Write([]byte("pong"))
			_ = conn.Close()
		}
	}()
	sockDir, err := os.MkdirTemp("", "nsbx-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(sockDir)
	bridge, err := StartHostBridge(sockDir, []int{port})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()

	allowed := socksConnect(t, bridge.SocketPath, port)
	if allowed != "pong" {
		t.Fatalf("allowed port must be relayed, got %q", allowed)
	}
	if blocked := socksConnect(t, bridge.SocketPath, port+1); blocked != "" {
		t.Fatalf("non-forwarded port must be refused, got %q", blocked)
	}
}

func socksConnect(t *testing.T, socketPath string, port int) string {
	t.Helper()
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte{0x05, 0x01, 0x00})
	greeting := make([]byte, 2)
	if _, err := io.ReadFull(conn, greeting); err != nil {
		t.Fatal(err)
	}
	_, _ = conn.Write([]byte{0x05, 0x01, 0x00, 0x01, 127, 0, 0, 1, byte(port >> 8), byte(port)})
	reply := make([]byte, 10)
	if _, err := io.ReadFull(conn, reply); err != nil {
		t.Fatal(err)
	}
	if reply[1] != 0x00 {
		return ""
	}
	payload := make([]byte, 4)
	n, _ := conn.Read(payload)
	return string(payload[:n])
}

// bwrap resolves mount targets in its new namespace, which may lack host symlinks.
func physicalTempDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}
