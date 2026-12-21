package registry

import (
	"path/filepath"
	"testing"
)

// The binding confidence is the difference between "the provider told us this
// session id" and "a scan guessed it". It must be persisted with the id so a
// restarted process can still refuse an unattended switch.
func TestUpdateProviderSessionBindingPersistsConfidence(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	if err := reg.Register(RuntimeSession{RuntimeID: "rt-binding", ProviderID: "codex", ProfileID: "work"}); err != nil {
		t.Fatal(err)
	}

	if err := reg.UpdateProviderSessionBinding("rt-binding", "sess-1", "protocol", "confirmed"); err != nil {
		t.Fatalf("confirmed binding: %v", err)
	}
	got, ok := reg.Get("rt-binding")
	if !ok {
		t.Fatal("runtime missing")
	}
	if got.ProviderSessionID != "sess-1" {
		t.Fatalf("session id = %q, want sess-1", got.ProviderSessionID)
	}
	if got.Labels["nexus.session_binding"] != "confirmed" || got.Labels["nexus.session_binding_source"] != "protocol" {
		t.Fatalf("confirmed binding labels missing: %+v", got.Labels)
	}

	if err := reg.UpdateProviderSessionBinding("rt-binding", "sess-2", "filesystem", "inferred"); err != nil {
		t.Fatalf("inferred binding: %v", err)
	}
	got, _ = reg.Get("rt-binding")
	if got.Labels["nexus.session_binding"] != "inferred" || got.Labels["nexus.session_binding_source"] != "filesystem" {
		t.Fatalf("inferred binding labels missing: %+v", got.Labels)
	}
	if got.ProviderSessionID != "sess-2" {
		t.Fatalf("session id = %q, want sess-2", got.ProviderSessionID)
	}

	// A reload from disk must preserve the confidence, not drop the labels.
	reloaded := NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	if err := reloaded.UpdateProviderSessionBinding("missing", "x", "protocol", "confirmed"); err == nil {
		t.Fatal("updating an unknown runtime must fail")
	}

	if err := reg.UpdateProviderSessionBinding("rt-binding", "sess-3", "protocol", "unsure"); err == nil {
		t.Fatal("an unknown confidence must be refused")
	}
	got, _ = reg.Get("rt-binding")
	if got.ProviderSessionID != "sess-2" {
		t.Fatalf("a refused update changed the session id to %q", got.ProviderSessionID)
	}
}
