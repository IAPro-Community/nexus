//go:build linux

package runtime

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

const (
	directContainmentRoleEnv  = "NEXUS_DIRECT_CONTAINMENT_ROLE"
	directContainmentReadyEnv = "NEXUS_DIRECT_CONTAINMENT_READY"
	// The provider returns only after this file exists, so the test decides
	// when the subtree may drain instead of racing it.
	directContainmentFinishEnv = "NEXUS_DIRECT_CONTAINMENT_FINISH"
)

// TestDirectContainmentProviderHelper is the provider and detached descendant
// used by the end-to-end runner regression below. The subreaper must kill and
// reap the descendant after the provider returns, then attest the empty tree.
func TestDirectContainmentProviderHelper(t *testing.T) {
	role := os.Getenv(directContainmentRoleEnv)
	if role == "" {
		return
	}
	ready := os.Getenv(directContainmentReadyEnv)
	if role == "descendant" {
		if err := os.WriteFile(ready, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(2)
		}
		for {
			time.Sleep(time.Second)
		}
	}
	if role != "provider" {
		os.Exit(3)
	}

	exe, err := os.Executable()
	if err != nil {
		os.Exit(4)
	}
	child := exec.Command(exe, "-test.run=^TestDirectContainmentProviderHelper$")
	child.Env = append(os.Environ(),
		directContainmentRoleEnv+"=descendant",
		directContainmentReadyEnv+"="+ready,
	)
	if err := child.Start(); err != nil {
		os.Exit(5)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := os.Stat(os.Getenv(directContainmentFinishEnv)); err == nil {
			return
		}
		if time.Now().After(deadline) {
			os.Exit(6)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestDirectProfileRunUsesContainmentAndReleasesReservation(t *testing.T) {
	if !containment.Supported() {
		t.Skip("this build has no verified containment primitive")
	}
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	profileRoot := filepath.Join(data, "profiles", "codex", "direct")
	if err := os.MkdirAll(profileRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileRoot, "profile.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	admission, err := profilepolicy.AdmitExecution("codex", "direct")
	if err != nil {
		t.Fatalf("admit direct execution: %v", err)
	}
	ready := filepath.Join(t.TempDir(), "descendant-ready")
	finish := filepath.Join(t.TempDir(), "provider-finish")
	ctx := profilepolicy.WithAdmission(context.Background(), admission)
	env := append(os.Environ(),
		directContainmentRoleEnv+"=provider",
		directContainmentReadyEnv+"="+ready,
		directContainmentFinishEnv+"="+finish,
	)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	workingDir := t.TempDir()

	type result struct{ err error }
	done := make(chan result, 1)
	go func() {
		_, err := RunInteractiveWithProfileContext(ctx, exe, []string{"-test.run=^TestDirectContainmentProviderHelper$"}, env, workingDir, "codex", "direct")
		done <- result{err: err}
	}()

	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("contained provider did not start its descendant")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, ok := admission.ContainmentToken(); !ok {
		t.Fatal("the direct admission did not persist a containment token")
	}
	preview, err := profilepolicy.PreviewClearAdmission(admission.ID())
	if err != nil {
		t.Fatalf("preview live direct admission: %v", err)
	}
	if preview.ProvenEmpty || preview.Clearable {
		t.Fatalf("live contained subtree must not be clearable, got %+v", preview)
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("monitoring activation must refuse while the supervisor owns a live subtree, got %v", err)
	}
	if err := os.WriteFile(finish, nil, 0600); err != nil {
		t.Fatal(err)
	}

	select {
	case outcome := <-done:
		if outcome.err != nil {
			t.Fatalf("contained direct provider: %v", outcome.err)
		}
	case <-time.After(40 * time.Second):
		t.Fatal("contained direct provider did not finish after subtree drain")
	}
	preview, err = profilepolicy.PreviewClearAdmission(admission.ID())
	if err != nil {
		t.Fatalf("preview after verified subtree drain: %v", err)
	}
	if !preview.ProvenEmpty || preview.ActiveRuntime || !preview.Clearable {
		t.Fatalf("the drained direct admission should be recoverable by the clear command, got %+v", preview)
	}
	if err := profilepolicy.ClearAdmission(admission.ID(), true); err != nil {
		t.Fatalf("clear proven-empty direct admission: %v", err)
	}
	if pending, err := admission.Pending(); err != nil || pending {
		t.Fatalf("proven-empty direct admission must be removed, pending=%v err=%v", pending, err)
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("monitoring activation should recover after verified subtree drain: %v", err)
	}

	childPIDBytes, err := os.ReadFile(ready)
	if err != nil {
		t.Fatal(err)
	}
	childPID, err := strconv.Atoi(strings.TrimSpace(string(childPIDBytes)))
	if err != nil || childPID <= 0 {
		t.Fatalf("invalid descendant pid %q: %v", childPIDBytes, err)
	}
	if generation, err := profilepolicy.ProcessStartGeneration(childPID); err == nil && generation > 0 {
		t.Fatalf("contained descendant %d survived provider completion", childPID)
	}
}
