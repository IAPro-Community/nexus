package sandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The online read-only box is for a CLI that must reach its model itself: the
// files stay locked by the operating system, only the network is open.
func TestReadOnlyOnlineKeepsFilesLocked(t *testing.T) {
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnlyOnline) {
		t.Skip("needs bubblewrap on Linux")
	}
	workspace := t.TempDir()
	home := t.TempDir()
	spec, args, env, err := BuildSandbox(SandboxReadOnlyOnline, workspace, "/bin/sh",
		[]string{"-c", "echo changed > " + filepath.Join(workspace, "written") + " || echo refused"},
		[]string{"HOME=" + home})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(args, "--unshare-net") {
		t.Fatalf("the network must stay open: %v", args)
	}
	for _, entry := range env {
		if strings.HasPrefix(strings.ToUpper(entry), "HTTP_PROXY=") {
			t.Fatalf("no proxy in front of the model: %s", entry)
		}
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Skipf("bubblewrap cannot run here: %v %s", err, out)
	}
	if !strings.Contains(string(out), "refused") {
		t.Fatalf("the write was not refused: %s", out)
	}
	if _, err := os.Stat(filepath.Join(workspace, "written")); !os.IsNotExist(err) {
		t.Fatalf("the workspace changed: %v", err)
	}
	if SandboxReadOnlyOnline.NetworkDenied() || !SandboxReadOnlyOnline.WorkspaceReadOnly() {
		t.Fatal("the mode misreports what it guarantees")
	}
}

// With the network open there are no helpers to start, so none to kill: the
// cleanup of a question must not take down the ones of a mission beside it.
func TestReadOnlyOnlineStartsAndStopsNoHelpers(t *testing.T) {
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnlyOnline) {
		t.Skip("needs bubblewrap on Linux")
	}
	spec, args, _, err := BuildSandboxWithOptions(SandboxReadOnlyOnline, t.TempDir(), "/bin/true", nil,
		[]string{"HOME=" + t.TempDir()},
		SandboxOptions{Forward: &LoopbackForward{Ports: []int{18080}}, BridgeSocket: "/nonexistent/bridge"})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Cleanup != nil || strings.Contains(strings.Join(args, " "), "setsid") {
		t.Fatalf("helpers set up for an online box: %v", args)
	}
}

// The model is reached by name, and the list of name servers is usually a link
// into a folder that the sandbox hides.
func TestReadOnlyOnlineFindsTheNameServers(t *testing.T) {
	servers, err := os.ReadFile("/etc/resolv.conf")
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnlyOnline) || err != nil {
		t.Skip("needs bubblewrap and name servers on Linux")
	}
	spec, args, env, err := BuildSandbox(SandboxReadOnlyOnline, t.TempDir(), "/bin/cat", []string{"/etc/resolv.conf"}, []string{"HOME=" + t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != string(servers) {
		t.Fatalf("the name servers are out of reach: %v\n%s", err, out)
	}
}
