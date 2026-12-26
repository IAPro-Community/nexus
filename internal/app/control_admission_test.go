package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

func TestControlAdmissionCLIListAndClearDryRun(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-cli","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	admission, err := profilepolicy.AdmitExecutionWithOptions("codex", "work", profilepolicy.AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	id := admission.ID()

	out, err := captureStdout(func() error {
		return controlCmd([]string{"admission", "--list", "--json"})
	})
	if err != nil {
		t.Fatalf("admission --list --json: %v", err)
	}
	if !strings.Contains(out, id) || !strings.Contains(out, "proven_empty") {
		t.Fatalf("admission list must report the pending opaque reservation and its live verdict: %s", out)
	}

	// Dry run: no --confirm must not clear, even when a proof exists.
	_ = id
	out, err = captureStdout(func() error {
		return controlCmd([]string{"admission", "--clear", id})
	})
	if err != nil {
		t.Fatalf("admission --clear dry-run: %v", err)
	}
	if !strings.Contains(out, "dry-run") {
		t.Fatalf("clear without --confirm must be a dry-run, got %q", out)
	}
	pending, err := profilepolicy.PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a dry-run must never clear the reservation")
	}

	// Confirmed clear of an unproven opaque reservation must be refused.
	if err := controlCmd([]string{"admission", "--clear", id, "--confirm"}); err == nil {
		t.Fatal("a blocked opaque reservation must not clear without verified proof")
	}
	pending, err = profilepolicy.PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending after refused clear: %v", err)
	}
	if !pending {
		t.Fatal("a refused clear must keep the reservation")
	}
}

// The reservation id is the token after `--clear` (or the value of
// `--clear=<id>`), never a stray positional word. The command surface is
// strict: flags may appear around the id, but an unexpected positional is a
// usage error, and a malformed id never reaches durable state as a
// "not found" lookup.
func TestControlAdmissionClearParsesIdAfterFlag(t *testing.T) {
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
	admission, err := profilepolicy.AdmitExecutionWithOptions("codex", "work", profilepolicy.AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	id := admission.ID()

	// Flags around the id are part of the command; the id is still resolved.
	out, err := captureStdout(func() error {
		return controlCmd([]string{"admission", "--json", "--clear", id})
	})
	if err != nil {
		t.Fatalf("clear with flags before the id: %v", err)
	}
	if !strings.Contains(out, id) || !strings.Contains(out, "dry-run") {
		t.Fatalf("the token after --clear must be the reservation, got %q", out)
	}
	out, err = captureStdout(func() error {
		return controlCmd([]string{"admission", "--clear=" + id})
	})
	if err != nil {
		t.Fatalf("clear in --clear=<id> form: %v", err)
	}
	if !strings.Contains(out, id) {
		t.Fatalf("--clear=<id> must resolve the reservation, got %q", out)
	}

	for _, args := range [][]string{
		// A stray positional is never a reservation id.
		{"admission", "extra-positional", "--clear", id},
		{"admission", "--clear", id, "extra-positional"},
		{"admission", "--clear=" + id, "extra-positional"},
		// An empty --clear= is an explicit usage error, not a silent id.
		{"admission", "--clear="},
		{"admission", "--clear"},
		// A malformed id is a usage error before touching durable state.
		{"admission", "--clear", "not-a-reservation"},
		{"admission", "--clear", "not-a-reservation", "--confirm"},
		{"admission", "--clear=" + strings.Repeat("Z", 32), "--confirm"},
		{"admission", "--clear", "ADMISSION"},
	} {
		err := controlCmd(args)
		if err == nil || !strings.Contains(err.Error(), "usage") {
			t.Fatalf("%v must be a usage error, got %v", args, err)
		}
	}
	// A well-formed but unknown id reaches the live check and reports not
	// found; a confirmed clear of the unproven reservation is refused for its
	// reason, never for a usage error.
	if err := controlCmd([]string{"admission", "--clear", strings.Repeat("a", 32), "--confirm"}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("a well-formed but unknown id must report not found, got %v", err)
	}
	if err := controlCmd([]string{"admission", "--clear", id, "--confirm"}); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("a confirmed clear of an unproven reservation must be refused with its reason, got %v", err)
	}
}
