//go:build !linux

package launcher

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

const (
	uncontainedCaptureHelperEnv = "NEXUS_UNCONTAINED_CAPTURE_HELPER"
	uncontainedCaptureChildEnv  = "NEXUS_UNCONTAINED_CAPTURE_CHILD"
	uncontainedCaptureMarkerEnv = "NEXUS_UNCONTAINED_CAPTURE_MARKER"
)

func TestUncontainedCaptureHelper(t *testing.T) {
	if os.Getenv(uncontainedCaptureChildEnv) == "1" {
		time.Sleep(300 * time.Millisecond)
		_ = os.WriteFile(os.Getenv(uncontainedCaptureMarkerEnv), []byte("detached descendant wrote\n"), 0600)
		os.Exit(0)
	}
	if os.Getenv(uncontainedCaptureHelperEnv) != "1" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	child := exec.Command(exe, "-test.run=^TestUncontainedCaptureHelper$")
	child.Env = append(os.Environ(), uncontainedCaptureChildEnv+"=1")
	if err := child.Start(); err != nil {
		os.Exit(3)
	}
	_ = child.Process.Release()
	os.Exit(0)
}

func TestUnsupportedCaptureRefusesBeforeDetachedDescendantCanStart(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	profileRoot := filepath.Join(data, "profiles", "codex", "uncontained")
	if err := os.MkdirAll(profileRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileRoot, "profile.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(data, "detached-descendant-wrote")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), uncontainedCaptureHelperEnv+"=1", uncontainedCaptureMarkerEnv+"="+marker)
	output, err := runContainedCapture(context.Background(), exe, []string{"-test.run=^TestUncontainedCaptureHelper$"}, env, t.TempDir(), model.Profile{Provider: "codex", Name: "uncontained"})
	if err == nil {
		t.Fatal("capture must refuse when it cannot verify the whole provider process tree")
	}
	if output != "" {
		t.Fatalf("refused capture returned provider output %q", output)
	}
	if pending, err := profilepolicy.PendingAdmission("codex", "uncontained"); err != nil || pending {
		t.Fatalf("refusal must not leave a launch reservation, pending=%v err=%v", pending, err)
	}
	time.Sleep(400 * time.Millisecond)
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("detached descendant side effect must not occur after fail-closed refusal, stat err=%v", err)
	}
}
