package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestAgentObservationHonorsEvidenceAndNeverPromotesTurnToMission(t *testing.T) {
	gen := &store.RuntimeGeneration{ID: "gen-1", RuntimeID: "runtime-1", Provider: "opencode"}
	sess := &registry.RuntimeSession{
		RuntimeID: "runtime-1", AgentID: "agent-1", ProviderID: "opencode",
		State: registry.StateRunning, ControlLevel: registry.ControlLevelEvents,
		AttentionKind: "completed", AttentionRevision: 8, AttentionSource: "AUTHORITATIVE",
		AttentionContext: "PRIVATE_PROMPT", Env: []string{"SECRET=PRIVATE_KEY"},
		UpdatedAt: time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC),
	}
	view := projectAgentObservation("agent-1", "project-1", gen, sess, true)
	if view.AgentState != "done" || view.ReasonCode != "OBSERVED_TURN_SETTLED_NOT_VERIFIED" ||
		view.SignalSource != "AUTHORITATIVE" || view.AttentionRevision != 8 {
		t.Fatalf("unexpected observed turn: %+v", view)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	for _, sensitive := range []string{"PRIVATE_PROMPT", "PRIVATE_KEY", "account_scope", "COMPLETED_VERIFIED"} {
		if strings.Contains(string(encoded), sensitive) {
			t.Fatalf("sensitive or unverified claim: %s", encoded)
		}
	}
	sess.AttentionKind = "needs_user"
	sess.AttentionSource = ""
	if got := projectAgentObservation("agent-1", "project-1", gen, sess, true); got.SignalSource != "UNKNOWN" {
		t.Fatalf("control level does not prove event provenance: %+v", got)
	}
	// What was only read on the terminal screen is not a state of the agent.
	for _, source := range []string{"", "INFERRED"} {
		sess.AttentionSource = source
		for _, kind := range []string{"needs_user", "working", "error", "completed", "idle"} {
			sess.AttentionKind = kind
			got := projectAgentObservation("agent-1", "project-1", gen, sess, true)
			if got.AgentState != "unknown" || got.ReasonCode != "NO_REPORT_FROM_CLI" {
				t.Fatalf("%q read as %q from %q: %+v", got.AgentState, kind, source, got)
			}
		}
	}
	sess.AttentionKind, sess.AttentionSource = "needs_user", "SIGNALLED" //nolint:misspell // persisted protocol enum
	if got := projectAgentObservation("agent-1", "project-1", gen, sess, true); got.AgentState != "blocked" {
		t.Fatalf("expected exact blocked state, got %+v", got)
	}
	if got := projectAgentObservation("agent-1", "project-1", gen, sess, false); got.AgentState != "unknown" || got.ProcessState != "NOT_LIVE" {
		t.Fatalf("dead host cannot advertise blocked agent: %+v", got)
	}
	sess.State = registry.StateDetached
	if got := projectAgentObservation("agent-1", "project-1", gen, sess, true); got.AgentState != "unknown" {
		t.Fatalf("detached runtime is not proof of fresh turn: %+v", got)
	}
	sess.State = registry.StateRunning
	sess.AttentionGeneration = "old-host:old-provider"
	if got := projectAgentObservation("agent-1", "project-1", gen, sess, true); got.ReasonCode != "STALE_ATTENTION_GENERATION" || got.AgentState != "unknown" {
		t.Fatalf("stale attention must not be trusted: %+v", got)
	}
}

func TestAgentObservationMissingGenerationIsUnknown(t *testing.T) {
	view := projectAgentObservation("agent-a", "project-a", nil, nil, false)
	if view.AgentState != "unknown" || view.ProcessState != "UNKNOWN" || view.RuntimeID != "" {
		t.Fatalf("missing generation must remain unknown: %+v", view)
	}
}

func TestAgentObservationRejectsMutationAndUnscopedWait(t *testing.T) {
	h := &NexusHandler{}
	call := func(method, path string) int {
		r := httptest.NewRecorder()
		h.handleAgentObservation(r, httptest.NewRequest(method, path, nil))
		return r.Code
	}
	if got := call(http.MethodPost, "/api/v1/agents/a/explain?project_id=p"); got != http.StatusMethodNotAllowed {
		t.Fatalf("mutation status = %d", got)
	}
	if got := call(http.MethodGet, "/api/v1/agents/a/explain"); got != http.StatusBadRequest {
		t.Fatalf("unscoped status = %d", got)
	}
	if got := call(http.MethodGet, "/api/v1/agents/a/wait?project_id=p&until=verified"); got != http.StatusBadRequest {
		t.Fatalf("unsupported completion claim = %d", got)
	}
	if got := call(http.MethodGet, "/api/v1/agents/a/wait?project_id=p&until=blocked&wait_ms=30000"); got != http.StatusBadRequest {
		t.Fatalf("unbounded wait status = %d", got)
	}
	if got := call(http.MethodGet, "/api/v1/agents/a/wait?project_id=p&until=blocked&after_revision=7"); got != http.StatusBadRequest {
		t.Fatalf("revision without generation could match an unrelated process, status = %d", got)
	}
}

func TestAgentObservationAPIScopesAgentAndDoesNotFabricateRuntime(t *testing.T) {
	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	projectBody, _ := json.Marshal(map[string]string{"name": "Observation test", "path": t.TempDir()})
	req, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects", bytes.NewReader(projectBody))
	req.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create project status %d", response.StatusCode)
	}
	var project store.Project
	if err := json.NewDecoder(response.Body).Decode(&project); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	req, _ = http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/agents",
		strings.NewReader(`{"name":"Observation agent","role":"developer"}`))
	req.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create agent status %d", response.StatusCode)
	}
	var agent store.Agent
	if err := json.NewDecoder(response.Body).Decode(&agent); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	path := base + "/api/v1/agents/" + agent.ID + "/explain?project_id=" + project.ID
	response, err = client.Get(path)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("explain status %d", response.StatusCode)
	}
	var view agentObservation
	if err := json.NewDecoder(response.Body).Decode(&view); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if view.AgentID != agent.ID || view.ProjectID != project.ID ||
		view.AgentState != "unknown" || view.ProcessState != "UNKNOWN" {
		t.Fatalf("new agent must not claim active or completed turn: %+v", view)
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("observation must not be cached")
	}

	response, err = client.Get(base + "/api/v1/agents/" + agent.ID +
		"/wait?project_id=" + project.ID + "&until=blocked&wait_ms=0")
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("wait status %d", response.StatusCode)
	}
	var result struct {
		Matched     bool             `json:"matched"`
		Observation agentObservation `json:"observation"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if result.Matched || result.Observation.AgentState != "unknown" {
		t.Fatalf("wait cannot complete without evidence: %+v", result)
	}

	response, err = client.Get(base + "/api/v1/agents/" + agent.ID + "/explain?project_id=foreign")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-project read status %d", response.StatusCode)
	}
}

func TestEvaluatedAgentWaitBindsCursorToGeneration(t *testing.T) {
	view := agentObservation{
		AgentID: "agent-a", GenerationID: "gen-2", ProcessState: "LIVE",
		AgentState: "blocked", AttentionRevision: 4,
	}
	if matched, changed := evaluatedAgentWait(view, "blocked", 3, "gen-1"); matched || !changed {
		t.Fatalf("different generation must invalidate cursor, matched=%v changed=%v", matched, changed)
	}
	if matched, changed := evaluatedAgentWait(view, "blocked", 3, "gen-2"); !matched || changed {
		t.Fatalf("same generation and higher revision must match, matched=%v changed=%v", matched, changed)
	}
	if matched, changed := evaluatedAgentWait(view, "blocked", 4, "gen-2"); matched || changed {
		t.Fatalf("unchanged revision must not satisfy wait, matched=%v changed=%v", matched, changed)
	}
	view.ProcessState = "NOT_LIVE"
	if matched, _ := evaluatedAgentWait(view, "blocked", 0, "gen-2"); matched {
		t.Fatal("stopped runtime cannot satisfy wait using an old blocked state")
	}
}
