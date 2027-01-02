package driver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// TestMonitoringExecutionMatrix covers every provider entrypoint that can turn
// a resolved profile into a provider process: command build, session resume and
// kickoff argument generation. A monitoring-only profile must fail closed in
// all three before the binary is resolved.
func TestMonitoringExecutionMatrix(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())

	// The fixture helper takes the subtest's *testing.T so failures are
	// attributed to the subtest that owns the marker.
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

	t.Run("all drivers reject command resume and kickoff", func(t *testing.T) {
		ctx := context.Background()
		for _, provider := range []string{"codex", "agy", "claude", "opencode", "cursor", "zcode"} {
			d, err := DefaultRegistry().Get(provider)
			if err != nil {
				t.Fatalf("driver %s: %v", provider, err)
			}
			mark(t, provider, "work")
			prof := model.Profile{Provider: provider, Name: "work"}
			if _, _, _, err := d.BuildCommand(ctx, prof, nil); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
				t.Errorf("%s BuildCommand must reject monitoring profile, got %v", provider, err)
			}
			if _, err := d.BuildResumeArgs(ctx, prof, "session-1"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
				t.Errorf("%s BuildResumeArgs must reject monitoring profile, got %v", provider, err)
			}
			if _, err := d.BuildKickoffArgs(ctx, prof, "continue"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
				t.Errorf("%s BuildKickoffArgs must reject monitoring profile, got %v", provider, err)
			}
		}
	})

	t.Run("unmarked profile keeps command construction", func(t *testing.T) {
		d, err := DefaultRegistry().Get("codex")
		if err != nil {
			t.Fatal(err)
		}
		prof := model.Profile{Provider: "codex", Name: "free"}
		if err := os.MkdirAll(filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "free"), 0o700); err != nil {
			t.Fatal(err)
		}
		// The provider binary may be absent on this host; the monitoring policy
		// must never be the rejection cause for an unmarked profile.
		if _, _, _, err := d.BuildCommand(context.Background(), prof, nil); errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("unmarked profile must not be rejected by monitoring policy: %v", err)
		}
	})

	t.Run("provider and profile identity are validated separately", func(t *testing.T) {
		mark(t, "codex", "identity")
		if err := ensureProfileExecution("codex", model.Profile{Provider: "codex", Name: "identity"}); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("expected monitoring rejection, got %v", err)
		}
		// The same profile name under another provider keeps its own policy.
		if err := ensureProfileExecution("claude", model.Profile{Provider: "claude", Name: "identity"}); err != nil {
			t.Fatalf("separate provider profile must stay usable: %v", err)
		}
		if err := ensureProfileExecution("codex", model.Profile{Provider: "codex", Name: "../escape"}); err == nil {
			t.Fatal("invalid profile identity must fail closed")
		}
	})

	t.Run("fresh isolated profile root stays executable", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("NEXUS_DATA_DIR", dir)
		if err := os.MkdirAll(filepath.Join(dir, "profiles", "opencode", "default"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := ensureProfileExecution("opencode", model.Profile{Provider: "opencode", Name: "default"}); err != nil {
			t.Fatalf("fresh isolated profile must be executable: %v", err)
		}
	})
}
