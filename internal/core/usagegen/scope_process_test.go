package usagegen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

// The child helpers re-execute this test binary, so every child really is a
// separate OS process sharing one data directory: an in-process mutex cannot
// hide a missing file lock.
const (
	childModeEnv     = "USAGEGEN_CHILD_MODE"
	childProviderEnv = "USAGEGEN_CHILD_PROVIDER"
	childProfileEnv  = "USAGEGEN_CHILD_PROFILE"
	childCallsEnv    = "USAGEGEN_CHILD_CALLS"
	childPrefixEnv   = "USAGEGEN_CHILD_PREFIX"
	childScopeEnv    = "USAGEGEN_CHILD_SCOPE"
	childReadyEnv    = "USAGEGEN_CHILD_READY"
	childGoEnv       = "USAGEGEN_CHILD_GO"
)

// TestUsagegenHelperProcess is the multi-process body. It only runs when the
// parent spawns it with childModeEnv set.
func TestUsagegenHelperProcess(t *testing.T) {
	mode := os.Getenv(childModeEnv)
	if mode == "" {
		t.Skip("helper process for the cross-process tests")
	}
	provider := os.Getenv(childProviderEnv)
	name := os.Getenv(childProfileEnv)
	dataDir := os.Getenv("NEXUS_DATA_DIR")
	if dataDir == "" {
		t.Fatal("NEXUS_DATA_DIR is required")
	}
	root := filepath.Join(dataDir, "profiles", provider, name)
	switch mode {
	case "scope":
		calls, err := strconv.Atoi(os.Getenv(childCallsEnv))
		if err != nil {
			t.Fatalf("calls: %v", err)
		}
		prefix := os.Getenv(childPrefixEnv)
		awaitGate(os.Getenv(childReadyEnv), os.Getenv(childGoEnv))
		for i := 0; i < calls; i++ {
			if _, err := Scope(provider, name, fmt.Sprintf("%s-%d@example.test", prefix, i)); err != nil {
				t.Fatalf("scope: %v", err)
			}
		}
	case "persist":
		scope := parseScope(os.Getenv(childScopeEnv))
		if !scope.Verifiable() {
			t.Fatal("invalid scope payload")
		}
		awaitGate(os.Getenv(childReadyEnv), os.Getenv(childGoEnv))
		payload := fmt.Sprintf(`{"account_scope":{"provider_id":%q,"profile_id":%q,"account_id":%q,"identity_version":%q},"status":"LIVE"}`, scope.ProviderID, scope.ProfileID, scope.AccountID, scope.IdentityVersion)
		for i := 0; i < 20; i++ {
			_ = Persist(scope, func() error {
				return os.WriteFile(filepath.Join(root, "usage.json"), []byte(payload), 0600)
			})
		}
	default:
		t.Fatalf("unknown helper mode %q", mode)
	}
}

// awaitGate creates the ready file and waits for the go file so the parent can
// interleave a lifecycle mutation deterministically.
func awaitGate(readyPath, goPath string) {
	if readyPath != "" {
		_ = os.WriteFile(readyPath, []byte("ready\n"), 0600)
	}
	if goPath == "" {
		return
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(goPath); err == nil {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// parseScope decodes "provider|profile|account|version" from the parent.
func parseScope(payload string) model.AccountScope {
	parts := strings.Split(payload, "|")
	if len(parts) != 4 {
		return model.AccountScope{}
	}
	return model.AccountScope{
		ProviderID:      parts[0],
		ProfileID:       parts[1],
		AccountID:       parts[2],
		IdentityVersion: parts[3],
	}
}

// spawnChild starts the helper process for the given mode.
func spawnChild(t *testing.T, mode, provider, name string, extraEnv ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestUsagegenHelperProcess$")
	cmd.Env = append(os.Environ(),
		childModeEnv+"="+mode,
		childProviderEnv+"="+provider,
		childProfileEnv+"="+name,
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
	return cmd
}

// TestScopeCrossProcessNeverLosesAnUpdate runs the identity read-modify-write in
// three real processes at once. Every call carries a distinct identity, so a
// serialized version grows by exactly one per call; reading the record outside
// the file lock collapses increments.
func TestScopeCrossProcessNeverLosesAnUpdate(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "shared"
	createRoot(t, data, provider, name, true)
	if _, err := Scope(provider, name, "seed@example.test"); err != nil {
		t.Fatal(err)
	}

	const children, callsPerChild = 3, 5
	gateDir := t.TempDir()
	goPath := filepath.Join(gateDir, "go")
	var cmds []*exec.Cmd
	for i := 0; i < children; i++ {
		ready := filepath.Join(gateDir, fmt.Sprintf("ready-%d", i))
		cmds = append(cmds, spawnChild(t, "scope", provider, name,
			childCallsEnv+"="+strconv.Itoa(callsPerChild),
			childPrefixEnv+"=p"+strconv.Itoa(i),
			childReadyEnv+"="+ready,
			childGoEnv+"="+goPath,
		))
	}
	waitForFiles(t, gateDir, "ready-", children)
	if err := os.WriteFile(goPath, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("helper process failed: %v", err)
		}
	}

	record, found := readRecord(filepath.Join(data, "profiles", provider, name))
	if !found {
		t.Fatal("scope record missing")
	}
	want := strconv.Itoa(children*callsPerChild + 1)
	if record.IdentityVersion != want {
		t.Fatalf("identity version = %q, want %q: concurrent processes lost an update", record.IdentityVersion, want)
	}
	if len(record.IdentityHistory) != maxIdentityHistory {
		t.Fatalf("identity history = %v, want the newest %d identities", record.IdentityHistory, maxIdentityHistory)
	}
}

// TestGuardCrossProcessNeverResurrectsAProfile interleaves a guarded write in a
// child process with a delete+recreate in the parent: whatever the order, the
// cache and the durable record may only belong to the generation that owns the
// root afterwards.
func TestGuardCrossProcessNeverResurrectsAProfile(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "raced"
	root := createRoot(t, data, provider, name, true)
	oldScope, err := Scope(provider, name, "same@example.test")
	if err != nil {
		t.Fatal(err)
	}
	gateDir := t.TempDir()
	goPath := filepath.Join(gateDir, "go")
	ready := filepath.Join(gateDir, "ready-0")
	cmd := spawnChild(t, "persist", provider, name,
		childScopeEnv+"="+strings.Join([]string{oldScope.ProviderID, oldScope.ProfileID, oldScope.AccountID, oldScope.IdentityVersion}, "|"),
		childReadyEnv+"="+ready,
		childGoEnv+"="+goPath,
	)
	waitForFiles(t, gateDir, "ready-", 1)

	// Recreate the profile while the child is parked at the gate.
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	createRoot(t, data, provider, name, true)
	newScope, err := Scope(provider, name, "same@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if newScope.AccountID == oldScope.AccountID {
		t.Fatalf("recreated profile reused the account id: %+v", newScope)
	}

	if err := os.WriteFile(goPath, []byte("go\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper process failed: %v", err)
	}

	record, found := readRecord(root)
	if !found || record.AccountID != newScope.AccountID {
		t.Fatalf("durable record was overwritten by a superseded writer: %+v", record)
	}
	usagePath := filepath.Join(root, "usage.json")
	data2, err := os.ReadFile(usagePath)
	if err == nil && strings.Contains(string(data2), oldScope.AccountID) {
		t.Fatalf("superseded writer persisted usage for the old generation: %s", data2)
	}
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func waitForFiles(t *testing.T, dir, prefix string, count int) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		entries, err := os.ReadDir(dir)
		if err == nil {
			n := 0
			for _, entry := range entries {
				if strings.HasPrefix(entry.Name(), prefix) {
					n++
				}
			}
			if n >= count {
				return
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d %s files", count, prefix)
}
