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

// The diagnosis the command line prints is also answered to the screen, and a
// signal nobody can observe stays UNKNOWN.
func TestRuntimeHealthAnswersEverySignal(t *testing.T) {
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID: "health-runtime", ProviderID: "codex", ProfileID: "primary",
		PID: 1 << 30, State: registry.StateRunning,
	}); err != nil {
		t.Fatal(err)
	}
	h := &APIHandler{reg: reg, runtimes: nexus.NewRuntimeApplicationService(reg, nil, nil)}

	rec := httptest.NewRecorder()
	h.handleRuntimeDetail(rec, httptest.NewRequest(http.MethodGet, "/api/v1/runtimes/health-runtime/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var health registry.RuntimeHealth
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.RuntimeID != "health-runtime" {
		t.Fatalf("health = %+v", health)
	}
	for name, signal := range map[string]registry.HealthSignal{
		"lease": health.Lease, "pty": health.PTY, "heartbeat": health.Heartbeat,
		"pid": health.PID, "provider": health.ProviderCapability,
	} {
		if signal.Status == "" || signal.Detail == "" {
			t.Fatalf("%s has no diagnosis: %+v", name, health)
		}
	}
	if health.PID.Status == registry.HealthOK {
		t.Fatalf("a process that does not exist is not healthy: %+v", health.PID)
	}

	missing := httptest.NewRecorder()
	h.handleRuntimeDetail(missing, httptest.NewRequest(http.MethodGet, "/api/v1/runtimes/none/health", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("unknown runtime status=%d", missing.Code)
	}
}
