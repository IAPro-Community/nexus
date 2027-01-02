package launcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// TestMonitoringExecutionMatrix proves that the launcher rejects a
// monitoring-only profile before allocating, spawning or registering anything,
// and that the same profile becomes launchable again once the marker is gone.
// Each subtest owns its marker so no subtest depends on another's fixture.
func TestMonitoringExecutionMatrix(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	registry.ResetDefaultRegistryForTest()
	t.Cleanup(registry.ResetDefaultRegistryForTest)

	drivers := driver.NewRegistry()
	drivers.Register(driver.NewFakeDriver())
	l := NewLauncher()
	l.drivers = drivers

	ctx := context.Background()

	mark := func(t *testing.T, provider, name string) {
		t.Helper()
		root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
		if err := os.MkdirAll(root, 0o700); err != nil {
			t.Fatalf("create profile root %s: %v", root, err)
		}
		if err := profilepolicy.SetMonitoringOnly(provider, name, true); err != nil {
			t.Fatalf("mark %s:%s: %v", provider, name, err)
		}
	}

	t.Run("active marker rejects launch before spawn", func(t *testing.T) {
		mark(t, "fake", "blocked")
		session, err := l.Launch(ctx, LaunchOptions{
			ProviderID: "fake",
			ProfileID:  "blocked",
			Workspace:  t.TempDir(),
		})
		if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("expected monitoring rejection, got session=%v err=%v", session, err)
		}
		if session != nil {
			t.Fatalf("rejected launch must not return a runtime session: %+v", session)
		}
		if got := len(registry.DefaultRegistry().List()); got != 0 {
			t.Fatalf("rejected launch must not register a runtime, got %d entries", got)
		}
	})

	t.Run("explicit helper rejects before any launch work", func(t *testing.T) {
		// The exported helper is the shared revalidation point for callers that
		// resolve a profile themselves (handoff targets, app entrypoints).
		mark(t, "fake", "helper")
		if err := EnsureProfileExecutable("fake", "helper"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("helper must reject the monitoring profile, got %v", err)
		}
		if err := EnsureProfileExecutable("fake", "helper-free"); err != nil {
			t.Fatalf("unmarked profile must pass, got %v", err)
		}
		if err := EnsureProfileExecutable("", ""); err != nil {
			t.Fatalf("empty identity must stay a no-op, got %v", err)
		}
	})

	t.Run("clearing the marker restores launch", func(t *testing.T) {
		mark(t, "fake", "restore")
		if err := EnsureProfileExecutable("fake", "restore"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("marked profile must be rejected, got %v", err)
		}
		if err := profilepolicy.SetMonitoringOnly("fake", "restore", false); err != nil {
			t.Fatal(err)
		}
		if err := EnsureProfileExecutable("fake", "restore"); err != nil {
			t.Fatalf("cleared marker must allow launch: %v", err)
		}
	})

	t.Run("sandboxed command honors the same policy", func(t *testing.T) {
		builder := driver.NewFakeDriver()
		profile := model.Profile{Provider: "fake", Name: "sandboxed"}
		workspace := t.TempDir()
		mark(t, "fake", "sandboxed")
		if _, _, _, _, err := BuildSandboxedCommandWithOptions(ctx, builder, profile, nil, workspace, SandboxNone, sandbox.SandboxOptions{}); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("sandboxed build must reject monitoring profile, got %v", err)
		}
		if err := profilepolicy.SetMonitoringOnly("fake", "sandboxed", false); err != nil {
			t.Fatal(err)
		}
		spec, args, _, cleanup, err := BuildSandboxedCommandWithOptions(ctx, builder, profile, nil, workspace, SandboxNone, sandbox.SandboxOptions{})
		if err != nil {
			t.Fatalf("unmarked profile must build: %v", err)
		}
		if spec != nil || len(args) == 0 {
			t.Fatalf("unwrapped launch must return its command without a sandbox spec: spec=%v args=%v", spec, args)
		}
		if cleanup != nil {
			cleanup()
		}
	})

	t.Run("marker stays inside the isolated data dir", func(t *testing.T) {
		root, err := config.ProfileRoot("fake", "isolated")
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(root) != filepath.Join(dataDir, "profiles", "fake") {
			t.Fatalf("profile root %q escaped the isolated data dir %q", root, dataDir)
		}
	})
}
