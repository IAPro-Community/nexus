//go:build linux

package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// TestAdmissionClearDryRunMatchesActiveRuntimeRefusal pins the dry-run and the
// confirmed clear to one verdict. A reservation whose containment proof
// verifies is still not clearable while an active runtime owns the profile, so
// the preview must report that refusal instead of only proven_empty.
func TestAdmissionClearDryRunMatchesActiveRuntimeRefusal(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "codex", "work")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"work"}`), 0600); err != nil {
		t.Fatal(err)
	}

	// The supervisor identity is a child this test started and reaped: it is
	// proven gone without ever signaling a PID the fixture did not start.
	cmd := exec.Command("/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start fixture child: %v", err)
	}
	pid := cmd.Process.Pid
	generation, err := profilepolicy.ProcessStartGeneration(pid)
	if err != nil {
		t.Fatalf("capture fixture identity: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("reap fixture child: %v", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		current, err := profilepolicy.ProcessStartGeneration(pid)
		if err != nil || current != generation {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("fixture child %d is still observable after reaping", pid)
		}
		time.Sleep(2 * time.Millisecond)
	}

	proofPath := filepath.Join(data, "containment", "proof.json")
	if err := os.MkdirAll(filepath.Dir(proofPath), 0700); err != nil {
		t.Fatal(err)
	}
	proof, err := json.Marshal(containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                "nonce-cli-preview",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("marshal proof: %v", err)
	}
	if err := os.WriteFile(proofPath, proof, 0600); err != nil {
		t.Fatalf("write proof: %v", err)
	}
	token := containment.Token{
		Kind:                 containment.Subreaper,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		ProofPath:            proofPath,
		Nonce:                "nonce-cli-preview",
	}
	if verdict := containment.Verify(&token); !verdict.Empty {
		t.Fatalf("fixture proof must verify empty before the preview is meaningful: %q", verdict.Reason)
	}
	admission, err := profilepolicy.AdmitExecutionWithOptions("codex", "work", profilepolicy.AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		t.Fatalf("admit with containment proof: %v", err)
	}
	id := admission.ID()

	// An active runtime blocks clearing even though the proof is valid.
	session := registry.RuntimeSession{
		RuntimeID:  "runtime-preview",
		ProviderID: "codex",
		ProfileID:  "work",
		PID:        os.Getpid(),
		State:      registry.StateRunning,
		StartedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	raw, err := json.Marshal([]registry.RuntimeSession{session})
	if err != nil {
		t.Fatalf("marshal runtime registry: %v", err)
	}
	if err := os.WriteFile(filepath.Join(data, "runtimes.json"), raw, 0600); err != nil {
		t.Fatalf("write runtime registry: %v", err)
	}

	preview, err := profilepolicy.PreviewClearAdmission(id)
	if err != nil {
		t.Fatalf("preview admission: %v", err)
	}
	if !preview.ProvenEmpty || !preview.ActiveRuntime || preview.Clearable {
		t.Fatalf("preview must report a proven reservation refused by an active runtime, got %+v", preview)
	}
	if !strings.Contains(preview.Reason, "active runtime") {
		t.Fatalf("preview reason must name the active runtime refusal, got %q", preview.Reason)
	}
	out, err := captureStdout(func() error {
		return controlCmd([]string{"admission", "--clear", id})
	})
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	for _, want := range []string{"proven_empty=true", "active_runtime=true", "clearable=false", "would be refused", "active runtime"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dry-run must report %q, got %q", want, out)
		}
	}
	if err := profilepolicy.ClearAdmission(id, true); err == nil {
		t.Fatal("confirmed clear must be refused while an active runtime owns the profile")
	} else if !strings.Contains(err.Error(), "active runtime") {
		t.Fatalf("confirmed clear must report the active runtime refusal, got %v", err)
	}
	pending, err := profilepolicy.PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending after refused clear: %v", err)
	}
	if !pending {
		t.Fatal("a refused clear must keep the reservation")
	}

	// Once the runtime is gone the dry-run must predict success and the
	// confirmed clear must apply the same verdict.
	if err := os.Remove(filepath.Join(data, "runtimes.json")); err != nil {
		t.Fatalf("remove runtime registry: %v", err)
	}
	preview, err = profilepolicy.PreviewClearAdmission(id)
	if err != nil {
		t.Fatalf("preview after runtime removal: %v", err)
	}
	if !preview.ProvenEmpty || preview.ActiveRuntime || !preview.Clearable {
		t.Fatalf("preview must report the reservation clearable after the runtime ended, got %+v", preview)
	}
	out, err = captureStdout(func() error {
		return controlCmd([]string{"admission", "--clear", id})
	})
	if err != nil {
		t.Fatalf("dry-run after runtime removal: %v", err)
	}
	if !strings.Contains(out, "clearable=true") || !strings.Contains(out, "releasable") {
		t.Fatalf("dry-run must predict the verified clear, got %q", out)
	}
	if err := profilepolicy.ClearAdmission(id, true); err != nil {
		t.Fatalf("confirmed clear after verified proof: %v", err)
	}
	pending, err = profilepolicy.PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending after clear: %v", err)
	}
	if pending {
		t.Fatal("a verified clear must remove the reservation")
	}
}
