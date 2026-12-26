package launcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

type monitoringWorkerDriver struct{ *driver.FakeDriver }

func (d *monitoringWorkerDriver) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	exe, err := os.Executable()
	return exe, []string{"-test.run=^TestMonitoringWorkerProcessHelper$"}, os.Environ(), err
}

func TestMonitoringWorkerProcessHelper(t *testing.T) {
	path := os.Getenv("NEXUS_MONITOR_TEST_COUNTER")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		os.Exit(2)
	}
	_, _ = f.WriteString("started\n")
	_ = f.Close()
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

func TestMonitoringExecutionProcessCounter(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	counter := filepath.Join(t.TempDir(), "starts")
	t.Setenv("NEXUS_MONITOR_TEST_COUNTER", counter)
	registry.ResetDefaultRegistryForTest()
	t.Cleanup(registry.ResetDefaultRegistryForTest)
	drivers := driver.NewRegistry()
	drivers.Register(&monitoringWorkerDriver{driver.NewFakeDriver()})
	l := NewLauncher()
	l.drivers = drivers
	root := filepath.Join(data, "profiles", "fake", "sample")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sample", true); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	base := LaunchOptions{ProviderID: "fake", ProfileID: "sample", Workspace: t.TempDir(), Standalone: true, Timeout: 3 * time.Second}
	for _, custom := range []bool{false, true} {
		opts := base
		if custom {
			opts.Options = map[string]any{"command_template": fmt.Sprintf("%q -test.run=^TestMonitoringWorkerProcessHelper$ {args}", filepath.ToSlash(exe))}
		}
		if session, err := l.Launch(context.Background(), opts); !errors.Is(err, profilepolicy.ErrMonitoringOnly) || session != nil {
			t.Fatalf("custom=%t: session=%v err=%v", custom, session, err)
		}
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sample", false); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(root, "monitoring-only")); err != nil {
		t.Fatal(err)
	}
	if session, err := l.Launch(context.Background(), base); !errors.Is(err, profilepolicy.ErrMonitoringOnly) || session != nil {
		t.Fatalf("dangling marker: session=%v err=%v", session, err)
	}
	if _, err := os.Stat(counter); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("blocked launch started worker: %v", err)
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sample", false); err != nil {
		t.Fatal(err)
	}
	session, err := l.Launch(context.Background(), base)
	if err != nil {
		t.Fatalf("unmarked launch: %v", err)
	}
	defer func() {
		_ = l.Stop(session.RuntimeID)
		// The host writes its final state after the process ends; wait for it so
		// TempDir cleanup does not race with those files.
		if err := waitForAdmissionSessionEnd(l.reg, session.RuntimeID, 10*time.Second); err != nil {
			t.Error(err)
		}
	}()
	deadline := time.Now().Add(3 * time.Second)
	for {
		contents, err := os.ReadFile(counter)
		// The worker creates the file before writing to it; empty means not yet.
		if err == nil && len(contents) > 0 {
			if strings.Count(string(contents), "started\n") != 1 {
				t.Fatalf("unexpected worker starts: %q", contents)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("worker did not start: contents=%q err=%v", contents, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type sandboxNoneTestBuilder struct{}

func (sandboxNoneTestBuilder) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	exe, err := os.Executable()
	return exe, []string{"-test.run=^TestSandboxNoneWorkerHelper$"}, append(os.Environ(), "NEXUS_SANDBOX_NONE_WORKER=1"), err
}

func TestSandboxNoneWorkerHelper(t *testing.T) {
	if os.Getenv("NEXUS_SANDBOX_NONE_WORKER") != "1" {
		return
	}
	fmt.Print("sandbox-none-worker")
	os.Exit(0)
}

func TestMonitoringUnmarkedSandboxNoneRunsWorker(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	result, cleanup, err := RunSandboxedProvider(context.Background(), sandboxNoneTestBuilder{}, model.Profile{Provider: "fake", Name: "plain"}, nil, t.TempDir(), SandboxNone, nil)
	if cleanup != nil {
		defer cleanup()
	}
	if runtime.GOOS != "linux" {
		// Without a verified process-tree primitive the run must be refused.
		if err == nil || !strings.Contains(err.Error(), "containment is unavailable on this platform") {
			t.Fatalf("uncontained run must be refused: result=%+v err=%v", result, err)
		}
		return
	}
	if err != nil || result == nil || !strings.Contains(result.Output, "sandbox-none-worker") {
		t.Fatalf("unwrapped worker: result=%+v err=%v", result, err)
	}
}
