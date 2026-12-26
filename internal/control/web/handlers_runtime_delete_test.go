package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// A DELETE that the registry refuses must not be reported as a successful
// deletion: the runtime row is still there, still protected by a nonterminal
// continuity journal, and the caller has to know recovery is required before
// it can retry.
func TestDeleteRuntimePropagatesContinuityRecoveryRequired(t *testing.T) {
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	session := registry.RuntimeSession{
		RuntimeID: "recovery-runtime", ProviderID: "codex", ProfileID: "primary",
		ProviderSessionID: "session-1", PID: 1 << 30, HostPID: 1 << 30,
		State: registry.StateRunning,
	}
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity(session.RuntimeID, "claim", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := reg.BeginContinuity(registry.ContinuityOperation{
		ID: "operation", Token: "claim", Stage: registry.ContinuityPrepared, Kind: "account",
		SourceRuntimeID: session.RuntimeID, SourceProvider: session.ProviderID,
		SourceProfile: session.ProfileID, SourcePID: session.PID, SourceHostPID: session.HostPID,
		TargetProvider: "codex", TargetProfile: "secondary",
	}); err != nil {
		t.Fatal(err)
	}
	if err := reg.UpdateState(session.RuntimeID, registry.StateStopped); err != nil {
		t.Fatal(err)
	}
	h := &APIHandler{reg: reg, runtimes: nexus.NewRuntimeApplicationService(reg, nil, nil)}

	rec := httptest.NewRecorder()
	h.handleRuntimeDetail(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/runtimes/"+session.RuntimeID, nil))
	if rec.Code == http.StatusOK {
		t.Fatalf("refused delete reported success: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("refused delete status=%d body=%s, want %d", rec.Code, rec.Body.String(), http.StatusConflict)
	}
	var body APIError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body is not the API error contract: %v (%s)", err, rec.Body.String())
	}
	if body.Code != "CONTINUITY_RECOVERY_REQUIRED" || body.Error == "" {
		t.Fatalf("error body must name the required recovery: %#v", body)
	}
	if _, found := reg.Get(session.RuntimeID); !found {
		t.Fatal("refused delete removed the protected runtime record")
	}

	// The same endpoint must still delete a plain runtime.
	plain := session
	plain.RuntimeID = "plain-runtime"
	plain.Labels = nil
	if err := reg.Register(plain); err != nil {
		t.Fatal(err)
	}
	ok := httptest.NewRecorder()
	h.handleRuntimeDetail(ok, httptest.NewRequest(http.MethodDelete, "/api/v1/runtimes/"+plain.RuntimeID, nil))
	if ok.Code != http.StatusOK {
		t.Fatalf("plain delete status=%d body=%s", ok.Code, ok.Body.String())
	}
	if _, found := reg.Get(plain.RuntimeID); found {
		t.Fatal("successful delete left the runtime record behind")
	}
}
