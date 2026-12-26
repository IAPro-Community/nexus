package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestRuntimeListHidesProviderScopeUnlessRequested(t *testing.T) {
	reg := registry.NewRegistry("")
	for _, sess := range []registry.RuntimeSession{
		{RuntimeID: "provider-plumbing", State: registry.StateRunning,
			Labels: map[string]string{registry.LabelScope: registry.ScopeProvider}},
		{RuntimeID: "project-work", State: registry.StateRunning, ProjectID: "p1",
			Labels: map[string]string{registry.LabelScope: registry.ScopeProject}},
		{RuntimeID: "legacy", State: registry.StateRunning},
	} {
		if err := reg.Register(sess); err != nil {
			t.Fatal(err)
		}
	}
	h := &APIHandler{reg: reg, runtimes: nexus.NewRuntimeApplicationService(reg, nil, nil)}

	ids := func(target string) map[string]bool {
		rec := httptest.NewRecorder()
		h.handleRuntimes(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%s", target, rec.Code, rec.Body.String())
		}
		var list []registry.RuntimeSession
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, s := range list {
			out[s.RuntimeID] = true
		}
		return out
	}

	visible := ids("/api/v1/runtimes")
	if visible["provider-plumbing"] || !visible["project-work"] || !visible["legacy"] {
		t.Fatalf("default list must hide provider scope only: %v", visible)
	}
	all := ids("/api/v1/runtimes?scope=all")
	if !all["provider-plumbing"] {
		t.Fatalf("scope=all must include provider plumbing: %v", all)
	}
}
