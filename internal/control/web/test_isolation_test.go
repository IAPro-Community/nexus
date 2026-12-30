package web

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// A test must never read the owner's configuration: with remote auto-connect
// enabled there, installing a Remote Connect host published port 13000.
func TestPackageTestsStayAwayFromTheOwnerInstallation(t *testing.T) {
	dir, err := config.ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if root := os.Getenv("NEXUS_TEST_DATA_DIR"); root == "" || !strings.HasPrefix(dir, root) {
		t.Fatalf("config dir %q is outside the test directory %q", dir, root)
	}
	// Checked only after the directory: before the guard this would launch.
	if _, err := startQuickTunnel(context.Background(), DefaultPort); err != errRealTunnelInTests {
		t.Fatalf("quick tunnel reached cloudflared: %v", err)
	}
}
