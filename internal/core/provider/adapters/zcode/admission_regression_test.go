//go:build !windows

package zcode

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

// TestZCodeAdapterAdmissionCrashHelper runs Adapter.Run (the real
// RunInteractive path) inside a child process so the parent can SIGKILL it
// while the provider process keeps running.
func TestZCodeAdapterAdmissionCrashHelper(t *testing.T) {
	if os.Getenv("NEXUS_ZCODE_CRASH_HELPER") != "1" {
		return
	}
	fakeBin := os.Getenv("NEXUS_ZCODE_FAKE_BIN")
	spec.BinaryLookPath = func(name string) (string, error) {
		if name == "zcode" {
			return fakeBin, nil
		}
		return "", errors.New("unexpected lookup " + name)
	}
	admission, err := profilepolicy.AdmitExecution("zcode", "direct")
	if err != nil {
		os.Exit(20)
	}
	_ = admission
	if ready := os.Getenv("NEXUS_ZCODE_READY"); ready != "" {
		if err := os.WriteFile(ready, []byte("ready\n"), 0600); err != nil {
			os.Exit(21)
		}
	}
	adapter := New()
	_, _ = adapter.Run(context.Background(), model.Profile{Provider: "zcode", Name: "direct"}, nil)
	os.Exit(22)
}

func waitForZCodePath(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("timed out waiting for " + path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForRecordedProvider(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		entries, err := profilepolicy.ListAdmissions()
		if err == nil {
			for _, entry := range entries {
				for _, process := range entry.Processes {
					if process.PID == pid {
						return nil
					}
				}
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("provider %d never reached the reservation: %v", pid, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Finding 10, real path: Adapter.Run → runtime.RunInteractive executes a bad
// fake provider whose PID can be registered. Killing the admitting parent must
// not free the reservation while that provider process is still alive; once
// the provider is proven dead, reconciliation releases it.
func TestZCodeAdapterRunCrashKeepsBlockUntilProviderDies(t *testing.T) {
	data := t.TempDir()
	home := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("NEXUS_REAL_HOME", home)
	t.Setenv("AI_REAL_HOME", home)
	root := filepath.Join(data, "profiles", "zcode", "direct")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"zcode","name":"direct"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-zcode","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(t.TempDir(), "provider.pid")
	gate := filepath.Join(t.TempDir(), "gate")
	ready := filepath.Join(t.TempDir(), "ready")
	fakeBin := filepath.Join(t.TempDir(), "zcode")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' $$ > \"" + pidFile + ".tmp\" && mv \"" + pidFile + ".tmp\" \"" + pidFile + "\"\n" +
		"while [ ! -f \"" + gate + "\" ]; do sleep 0.01; done\n" +
		"exit 0\n"
	if err := os.WriteFile(fakeBin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	helper := exec.Command(os.Args[0], "-test.run=^TestZCodeAdapterAdmissionCrashHelper$")
	helper.Env = append(os.Environ(),
		"NEXUS_ZCODE_CRASH_HELPER=1",
		"NEXUS_ZCODE_FAKE_BIN="+fakeBin,
		"NEXUS_ZCODE_READY="+ready,
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
		"HOME="+home,
		"USERPROFILE="+home,
		"NEXUS_REAL_HOME="+home,
		"AI_REAL_HOME="+home,
	)
	if err := helper.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() {
		_ = helper.Process.Kill()
		_ = helper.Wait()
	})
	if err := waitForZCodePath(ready, 15*time.Second); err != nil {
		t.Fatalf("helper never acquired admission: %v", err)
	}
	if err := waitForZCodePath(pidFile, 15*time.Second); err != nil {
		t.Fatalf("provider never started: %v", err)
	}
	rawPID, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read provider pid: %v", err)
	}
	providerPID, err := strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if err != nil || providerPID <= 0 {
		t.Fatalf("invalid provider pid %q: %v", rawPID, err)
	}
	providerGen, err := profilepolicy.ProcessStartGeneration(providerPID)
	if err != nil {
		t.Fatalf("capture provider identity: %v", err)
	}
	t.Cleanup(func() {
		current, err := profilepolicy.ProcessStartGeneration(providerPID)
		if err != nil || current != providerGen {
			return
		}
		_ = syscall.Kill(providerPID, syscall.SIGKILL)
		deadline := time.Now().Add(3 * time.Second)
		for {
			if err := syscall.Kill(providerPID, 0); errors.Is(err, syscall.ESRCH) {
				return
			}
			if time.Now().After(deadline) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
	// The provider can run before its PID reaches the durable reservation. This
	// test covers a recorded provider, so the parent must die only after that.
	if err := waitForRecordedProvider(providerPID, 15*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := helper.Process.Kill(); err != nil {
		t.Fatalf("kill helper: %v", err)
	}
	_ = helper.Wait()
	if err := syscall.Kill(providerPID, 0); err != nil {
		t.Fatalf("provider %d must survive parent SIGKILL: %v", providerPID, err)
	}
	if err := profilepolicy.ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if err := profilepolicy.SetMonitoringOnly("zcode", "direct", true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must stay blocked while the provider process lives, got %v", err)
	}
	if err := syscall.Kill(providerPID, syscall.SIGKILL); err != nil {
		t.Fatalf("kill provider: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := syscall.Kill(providerPID, 0); errors.Is(err, syscall.ESRCH) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("provider %d did not exit", providerPID)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := profilepolicy.ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile after provider death: %v", err)
	}
	if err := profilepolicy.SetMonitoringOnly("zcode", "direct", true); err != nil {
		t.Fatalf("activation must succeed once the provider is proven dead: %v", err)
	}
}
