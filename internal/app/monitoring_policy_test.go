package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// TestMonitoringExecutionMatrix covers the app entrypoints that resolve a
// profile themselves before a process exists: the detached host daemon and the
// explicit `start --profile` selection.
func TestMonitoringExecutionMatrix(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	registry.ResetDefaultRegistryForTest()
	t.Cleanup(registry.ResetDefaultRegistryForTest)

	writeProfile := func(provider, name string) {
		t.Helper()
		root := filepath.Join(dataDir, "profiles", provider, name)
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		body := `{"provider":"` + provider + `","name":"` + name + `"}`
		if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("detached host rejects monitoring profile", func(t *testing.T) {
		writeProfile("codex", "work")
		if err := profilepolicy.SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatal(err)
		}
		reg := registry.DefaultRegistry()
		if err := reg.Register(registry.RuntimeSession{
			RuntimeID:  "rt-monitoring",
			ProviderID: "codex",
			ProfileID:  "work",
			State:      registry.StateStarting,
		}); err != nil {
			t.Fatal(err)
		}
		// The row is a real in-flight launch of codex:work, so it legitimately
		// blocks activation for as long as it exists. Subtests share the default
		// registry, so it must be removed when this subtest ends; otherwise the
		// later activation subtest observes a STARTING session that this fixture
		// created and never ended.
		t.Cleanup(func() { _ = reg.Delete("rt-monitoring") })
		err := controlHostCmd([]string{"--runtime", "rt-monitoring"})
		if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("daemon must reject the monitoring profile, got %v", err)
		}
	})

	t.Run("detached host keeps common execution without marker", func(t *testing.T) {
		reg := registry.DefaultRegistry()
		if err := reg.Register(registry.RuntimeSession{
			RuntimeID:  "rt-unmarked",
			ProviderID: "unknown-provider",
			ProfileID:  "work",
			State:      registry.StateStarting,
		}); err != nil {
			t.Fatal(err)
		}
		err := controlHostCmd([]string{"--runtime", "rt-unmarked"})
		if err == nil {
			t.Fatal("unknown provider must still fail")
		}
		if errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("unmarked profile must not be rejected by monitoring policy: %v", err)
		}
	})

	t.Run("explicit start selection is revalidated", func(t *testing.T) {
		// The command resolves the profile and delegates to the shared helper;
		// the check must reject an explicitly selected monitoring profile and
		// stay a no-op for automatic selection.
		writeProfile("codex", "work")
		if err := profilepolicy.SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatal(err)
		}
		if err := ensureLaunchProfileExecutable("codex", "work"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("explicit selection must be rejected, got %v", err)
		}
		if err := ensureLaunchProfileExecutable("codex", ""); err != nil {
			t.Fatalf("automatic selection must stay a no-op: %v", err)
		}
		if err := ensureLaunchProfileExecutable("codex", "other"); err != nil {
			t.Fatalf("unmarked profile must pass: %v", err)
		}
		if err := profilepolicy.SetMonitoringOnly("codex", "work", false); err != nil {
			t.Fatal(err)
		}
		if err := ensureLaunchProfileExecutable("codex", "work"); err != nil {
			t.Fatalf("cleared marker must restore execution: %v", err)
		}
	})

	t.Run("quality of profile selection helper stays policy agnostic", func(t *testing.T) {
		// Selection itself must not silently drop the explicit profile: the
		// policy rejection has to be attributable instead of looking like a
		// missing profile.
		candidates, err := launchableProfiles("codex", "work", []model.Profile{{Provider: "codex", Name: "work"}})
		if err != nil {
			t.Fatalf("explicit profile must resolve: %v", err)
		}
		if len(candidates) != 1 || candidates[0].Name != "work" {
			t.Fatalf("explicit selection = %+v, want codex:work", candidates)
		}
	})
}
