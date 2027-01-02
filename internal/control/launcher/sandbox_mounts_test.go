package launcher

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
)

func TestBuildSandboxOptionsSkipsSharedBridgeForSandboxNone(t *testing.T) {
	CloseSharedHostBridges()
	t.Cleanup(CloseSharedHostBridges)

	options := buildSandboxOptions(sandbox.SandboxNone, []string{"HOME=" + t.TempDir()})
	if options.BridgeSocket != "" {
		t.Fatalf("sandbox none must not allocate a loopback bridge, got %q", options.BridgeSocket)
	}
	sharedHostBridgesMu.Lock()
	bridges := len(sharedHostBridges)
	sharedHostBridgesMu.Unlock()
	if bridges != 0 {
		t.Fatalf("sandbox none left %d shared bridge(s) behind", bridges)
	}
}

func TestCloseSharedHostBridgesReclaimsSocketDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix-socket bridge helper is validated on POSIX hosts")
	}
	CloseSharedHostBridges()
	t.Cleanup(CloseSharedHostBridges)

	options := buildSandboxOptions(sandbox.SandboxReadOnly, []string{"HOME=" + t.TempDir()})
	if options.BridgeSocket == "" {
		t.Fatal("sandboxed launch should expose a loopback bridge socket")
	}
	dir := filepath.Dir(options.BridgeSocket)
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("bridge socket dir missing before cleanup: %v", err)
	}
	CloseSharedHostBridges()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("bridge socket dir survived CloseSharedHostBridges: err=%v", err)
	}
}
