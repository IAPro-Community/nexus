package handoff

import (
	"os"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestMain(m *testing.M) {
	// Isolate the registry singleton: tests must never touch the user's real
	// ~/.local/share/ai-manager/runtimes.json, even before any test-level
	// fixture sets its own data dir.
	testDir := os.Getenv("NEXUS_TEST_DATA_DIR")
	ownedDir := false
	if testDir == "" {
		if dir, err := os.MkdirTemp("", "ai-control-handoff-test-*"); err == nil {
			testDir = dir
			ownedDir = true
			_ = os.Setenv("NEXUS_TEST_DATA_DIR", testDir)
		}
	}
	if testDir != "" {
		_ = os.Setenv("NEXUS_DATA_DIR", testDir)
		_ = os.Setenv("AI_MANAGER_DATA_DIR", testDir)
		_ = os.Setenv("AI_CLI_DATA_DIR", testDir)
	}
	registry.ResetDefaultRegistryForTest()
	code := m.Run()
	registry.ResetDefaultRegistryForTest()
	if ownedDir {
		_ = os.RemoveAll(testDir)
	}
	os.Exit(code)
}
