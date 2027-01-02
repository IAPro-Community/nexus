package nexus

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/nexus/intelligence"
	"github.com/IAPro-Community/nexus/internal/testutil"
)

// Record even a retry that a canceled context prevents from starting.
type nexCodexCancelDriver struct {
	*driver.CodexDriver
	attempts []string
}

func (d *nexCodexCancelDriver) BuildCommand(ctx context.Context, p model.Profile, args []string) (string, []string, []string, error) {
	d.attempts = append(d.attempts, p.Name)
	return d.CodexDriver.BuildCommand(ctx, p, args)
}

func TestNexCodexReadOnlyCancellationStopsCLIWithoutRetry(t *testing.T) {
	binDir := t.TempDir()
	fixture := testutil.WriteSpecBinary(t, binDir, "codex")
	setupIsolatedNexIntelligenceEnv(t, binDir)
	t.Setenv("PATH", binDir)
	if bin, err := spec.MustGet("codex").ResolveBinary(); err != nil || bin != fixture {
		t.Fatalf("expected isolated Codex fixture, got %q: %v", bin, err)
	}
	argsFile := filepath.Join(t.TempDir(), "args")
	// The fixture writes stdout before sleeping. A canceled command must
	// discard its output even when it already looks like a complete answer.
	t.Setenv("FIXTURE_CLI_SPEC", fmt.Sprintf(
		`{"version":"codex-cli 0.99.0","args_file":%q,"responses":[{"when_args_contains":["exec"],"stdout":["partial fixture answer"],"sleep_ms":30000}]}`, argsFile))
	seedAuthenticatedCodexProfile(t, "primary")
	seedAuthenticatedCodexProfile(t, "backup")
	n := NewWithStoreAndExecutor(nil, nil)
	recorder := &nexCodexCancelDriver{CodexDriver: driver.NewCodexDriver()}
	n.drivers = driver.NewRegistry()
	n.drivers.Register(recorder)
	if err := n.SetIntelligenceConfig(coreconfig.IntelligenceConfig{
		Mode: coreconfig.IntelligenceCLI, Provider: "codex", Profile: "primary",
		NexFallbackProfiles: []string{"backup"},
	}); err != nil {
		t.Fatal(err)
	}
	provider, _, _, err := n.ResolveNexChatProvider(t.Context(), "")
	cli, ok := provider.(*intelligence.CLIProvider)
	if err != nil || !ok || !cli.SupportsNexReadOnly() {
		t.Fatalf("expected read-only fixture, got %T: %v", provider, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	type result struct {
		answer string
		err    error
	}
	done := make(chan result, 1)
	go func() {
		answer, err := cli.NexReply(ctx, "system", "interrupt this fixture")
		done <- result{answer, err}
	}()

	// Wait for the actual exec invocation, not a profile or version probe.
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	startDeadline := time.After(10 * time.Second)
	for {
		select {
		case early := <-done:
			t.Fatalf("fixture ended before cancellation: %+v", early)
		case <-startDeadline:
			t.Fatal("fixture did not start")
		case <-ticker.C:
			raw, err := os.ReadFile(argsFile)
			if err != nil || !strings.Contains(string(raw), "interrupt this fixture\x00") {
				continue
			}
			if !strings.Contains(string(raw), "--sandbox\x00read-only\x00--ask-for-approval\x00never\x00exec\x00") {
				t.Fatalf("missing read-only flags: %q", raw)
			}
		}
		break
	}
	cancel()
	select {
	case got := <-done:
		var exited *exec.ExitError
		if got.answer != "" || (!errors.Is(got.err, context.Canceled) && !errors.As(got.err, &exited)) {
			t.Fatalf("expected interrupted CLI with no reply, got %+v", got)
		}
		if !slices.Equal(recorder.attempts, []string{"primary"}) {
			t.Fatalf("unexpected CLI attempts: %v", recorder.attempts)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Codex fixture did not stop after cancellation")
	}
}
