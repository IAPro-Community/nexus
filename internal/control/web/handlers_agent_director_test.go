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
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestDirectorProjectionIsStrictlyReadOnlyAndCapabilitiesAreHonest(t *testing.T) {
	agent := store.Agent{ID: "agent-one", ProjectID: "project-one", Status: "WORKING"}
	view := projectDirectorAgent(agent, nil, false)
	if view.ProcessState != "UNKNOWN" || view.ProcessEvidence != "NO_LIVE_RUNTIME_OBSERVED" {
		t.Fatalf("missing generation must never imply liveness: %+v", view)
	}
	if view.RuntimeID != "" || view.ExecutionOwner != "NEXUS" || len(view.Actions) != 6 {
		t.Fatalf("unexpected baseline: %+v", view)
	}
	seen := map[string]bool{}
	for _, action := range view.Actions {
		if seen[action.Kind] {
			t.Fatalf("duplicate directive: %s", action.Kind)
		}
		seen[action.Kind] = true
		switch action.Kind {
		case "INSPECT":
			if action.Availability != "SUPPORTED" {
				t.Fatal("inspect must remain available")
			}
		case "DIRECTIVE":
			if action.Availability != "PREPARE_ONLY" {
				t.Fatal("directive must not claim steering")
			}
		case "WAIT":
			if action.Availability != "OBSERVE_ONLY" {
				t.Fatal("wait cannot promise a job wait")
			}
		case "QUEUE_NEXT", "STEER", "CANCEL":
			if action.Availability == "SUPPORTED" {
				t.Fatalf("%s has no verified control API", action.Kind)
			}
		default:
			t.Fatalf("unknown directive: %s", action.Kind)
		}
	}
	gen := store.RuntimeGeneration{ID: "generation-two", RuntimeID: "runtime-two", Provider: "opencode", Profile: "work"}
	live := projectDirectorAgent(agent, &gen, true)
	if live.ProcessState != "LIVE" || live.GenerationID != gen.ID || live.RuntimeID != gen.RuntimeID {
		t.Fatalf("live generation projection mismatch: %+v", live)
	}
	stale := projectDirectorAgent(agent, &gen, false)
	if stale.ProcessState != "NOT_LIVE" || stale.ProcessEvidence != "GENERATION_NOT_IN_LIVE_REGISTRY" {
		t.Fatalf("stale generation cannot be shown as live: %+v", stale)
	}
	if stale.AgentStatus != "WORKING" {
		t.Fatal("persisted status must be displayed as recorded, not silently overwritten")
	}
}

func TestDirectorHandlerRejectsMutationAndUnscopedLookup(t *testing.T) {
	h := &NexusHandler{}
	write := func(method, path string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		h.handleAgentDirector(rr, httptest.NewRequest(method, path, strings.NewReader("{}")))
		return rr
	}
	// POST on a handler without the nexus stack cannot resolve the store:
	// service-unavailable (not method-not-allowed — CANCEL is now a real,
	// verified mutation; see handleAgentDirectorAction).
	if r := write(http.MethodPost, "/api/v1/agents/agent-one/director?project_id=project-one"); r.Code == http.StatusMethodNotAllowed {
		t.Fatalf("CANCEL must be routed to the action handler, got %d", r.Code)
	}
	if r := write(http.MethodGet, "/api/v1/agents/agent-one/director"); r.Code != http.StatusBadRequest {
		t.Fatalf("unscoped read returned %d", r.Code)
	}
}

func TestDirectorEndpointKeepsProjectScopeAndReadOnlyAuthentication(t *testing.T) {
	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	projectBody, _ := json.Marshal(map[string]string{"name": "Director test project", "path": t.TempDir()})
	req, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects", bytes.NewReader(projectBody))
	req.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create project status=%d", response.StatusCode)
	}
	var project store.Project
	if err := json.NewDecoder(response.Body).Decode(&project); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	agentBody, _ := json.Marshal(map[string]string{"name": "Director agent", "role": "developer"})
	req, _ = http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/agents", bytes.NewReader(agentBody))
	req.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create agent status=%d", response.StatusCode)
	}
	var agent store.Agent
	if err := json.NewDecoder(response.Body).Decode(&agent); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.RecordEventMetadata(store.EventMetadata{
		AgentID: agent.ID, ProjectID: project.ID,
		Kind: "agent.director.test", CorrelationID: "test-run-001",
		Source: "runtime", RuntimeID: "runtime-director", RuntimeGenerationID: "generation-director",
		Summary:   "PRIVATE_PROMPT_MUST_NOT_LEAK",
		Timestamp: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := st.AddLineage(store.LineageEntry{
		ID: "lineage-director", AgentID: agent.ID, Relation: "ACCOUNT_HANDOFF",
		SourceRuntime: "runtime-source", SourceSession: "provider-secret-source",
		TargetRuntime: "runtime-target", TargetSession: "provider-secret-target",
		CheckpointID: "checkpoint-director", CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	url := base + "/api/v1/agents/" + agent.ID + "/director?project_id=" + project.ID
	response, err = client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("director read status=%d", response.StatusCode)
	}
	var view directorProjection
	if err := json.NewDecoder(response.Body).Decode(&view); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if view.AgentID != agent.ID || view.ProjectID != project.ID || view.ProcessState != "UNKNOWN" {
		t.Fatalf("unexpected director projection: %+v", view)
	}
	found := false
	for _, event := range view.RecentEvents {
		if event.Kind == "agent.director.test" && event.CorrelationID == "test-run-001" {
			found = true
			if event.Source != "runtime" || event.RuntimeGenerationID != "generation-director" {
				t.Fatalf("timeline metadata missing from Agent projection: %+v", event)
			}
		}
	}
	if !found {
		t.Fatalf("durable activity missing from Agent projection: %+v", view.RecentEvents)
	}
	if len(view.Lineage) != 1 || view.Lineage[0].ID != "lineage-director" ||
		view.Lineage[0].Relation != "ACCOUNT_HANDOFF" ||
		view.Lineage[0].SourceRuntime != "runtime-source" ||
		view.Lineage[0].TargetRuntime != "runtime-target" ||
		view.Lineage[0].CheckpointID != "checkpoint-director" {
		t.Fatalf("lineage missing from Agent projection: %+v", view.Lineage)
	}
	if view.Quota.Status != "UNKNOWN" || view.Quota.Source != "UNKNOWN" {
		t.Fatalf("quota without provider evidence must stay unknown: %+v", view.Quota)
	}
	encodedView, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encodedView), "PRIVATE_PROMPT_MUST_NOT_LEAK") ||
		strings.Contains(string(encodedView), "account_scope") {
		t.Fatal("Director must not return activity summaries or account scopes")
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("live runtime projection must not be cached")
	}

	fleetResponse, err := client.Get(base + "/api/v1/projects/" + project.ID + "/director")
	if err != nil {
		t.Fatal(err)
	}
	if fleetResponse.StatusCode != http.StatusOK {
		t.Fatalf("fleet read status=%d", fleetResponse.StatusCode)
	}
	var fleet projectDirectorView
	if err := json.NewDecoder(fleetResponse.Body).Decode(&fleet); err != nil {
		t.Fatal(err)
	}
	fleetResponse.Body.Close()
	if fleet.ProjectID != project.ID || fleet.Total != 1 || len(fleet.Agents) != 1 ||
		fleet.Agents[0].AgentID != agent.ID || fleet.Agents[0].ProcessState != "UNKNOWN" {
		t.Fatalf("fleet must project only the current project's persistent Agent: %+v", fleet)
	}
	if fleetResponse.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("fleet liveness must not be cached")
	}
	fleetResponse, err = client.Get(base + "/api/v1/projects/other-project/director")
	if err != nil {
		t.Fatal(err)
	}
	fleetResponse.Body.Close()
	if fleetResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown fleet must not leak agents, status=%d", fleetResponse.StatusCode)
	}

	response, err = client.Get(base + "/api/v1/agents/" + agent.ID + "/director?project_id=not-this-project")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-project read must fail, status=%d", response.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodPost, url, strings.NewReader("{}"))
	response, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("mutation without CSRF must fail before routing, status=%d", response.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodPost, url, strings.NewReader("{}"))
	req.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	// CANCEL now has a verified implementation (item 6): a valid POST with an
	// unknown/unroutable action must answer 422 honestly, not 405.
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("authenticated Director POST with empty action must be 422, got status=%d", response.StatusCode)
	}
}

func TestDirectorRuntimeBindingRejectsForeignOrStaleSession(t *testing.T) {
	agent := store.Agent{ID: "agent-001", ProjectID: "project-001"}
	gen := store.RuntimeGeneration{AgentID: agent.ID, RuntimeID: "runtime-001", Provider: "opencode"}
	valid := registry.RuntimeSession{AgentID: agent.ID, RuntimeID: gen.RuntimeID, ProviderID: gen.Provider}
	if !directorRuntimeMatches(agent, gen, valid) {
		t.Fatal("matching Agent, runtime and provider must be recognized")
	}
	variants := []registry.RuntimeSession{
		{AgentID: "foreign-agent", RuntimeID: gen.RuntimeID, ProviderID: gen.Provider},
		{AgentID: "", RuntimeID: gen.RuntimeID, ProviderID: gen.Provider},
		{AgentID: agent.ID, RuntimeID: "older-runtime", ProviderID: gen.Provider},
		{AgentID: agent.ID, RuntimeID: gen.RuntimeID, ProviderID: "another-provider"},
	}
	for _, candidate := range variants {
		if directorRuntimeMatches(agent, gen, candidate) {
			t.Fatalf("untrusted registry binding incorrectly claims agent liveness: %+v", candidate)
		}
	}
}

func TestDirectorActivityExcludesSensitiveEventSummariesAndAccountScope(t *testing.T) {
	source := []store.EventMetadata{
		{
			ID: "evt-one", AgentID: "agent-one", ProjectID: "project-one",
			Kind: "agent.execution.accepted", CorrelationID: "mission-001",
			Timestamp: time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC),
			Summary:   "PRIVATE_PROMPT_DO_NOT_EXPOSE",
		},
	}
	projected := projectDirectorEvents(source)
	encoded, err := json.Marshal(projected)
	if err != nil {
		t.Fatal(err)
	}
	if len(projected) != 1 || projected[0].Kind != "agent.execution.accepted" ||
		projected[0].CorrelationID != "mission-001" {
		t.Fatalf("lost event kind or correlation: %+v", projected)
	}
	if strings.Contains(string(encoded), "PRIVATE_PROMPT") ||
		strings.Contains(string(encoded), "account_scope") ||
		strings.Contains(string(encoded), "Summary") {
		t.Fatalf("Director leaked event payload or account details: %s", encoded)
	}
	if projected[0].Timestamp != "2026-11-03T12:00:00Z" {
		t.Fatalf("event timestamp must be stable UTC: %+v", projected[0])
	}
}

// Review item 6: the Director's controls were hardcoded UNSUPPORTED. CANCEL
// now has a verified implementation (the same generation-validated StopAgent
// the Agents surface uses). The endpoint must: route POST, refuse unknown
// actions honestly (422), refuse unscoped agents (404) and refuse cancel of
// a non-running agent (409) — never pretend a mutation happened.
func TestDirectorCancelActionHonestRefusals(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())

	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateProject(store.Project{Name: "director-cancel", CanonicalPath: t.TempDir(), DefaultBranch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "cancel-me", Role: "developer"})
	if err != nil {
		t.Fatal(err)
	}
	handler := &NexusHandler{nexus: nexus.Default()}

	post := func(agentID, action string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		path := "/api/v1/agents/" + agentID + "/director?project_id=" + project.ID
		body := "{}"
		if action != "" {
			body = `{"action":"` + action + `"}`
		}
		handler.handleAgentDirector(rr, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		return rr
	}

	// Unknown action: honest 422, not a silent no-op.
	if r := post(agent.ID, "TELEPORT"); r.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown action status=%d, want 422", r.Code)
	}
	// Missing action: 422 too.
	if r := post(agent.ID, ""); r.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing action status=%d, want 422", r.Code)
	}
	// Foreign agent id: project scoping still enforced (IDOR guard).
	if r := post("agent-other", "CANCEL"); r.Code != http.StatusNotFound {
		t.Fatalf("foreign agent status=%d, want 404", r.Code)
	}
	// Cancel of a STOPPED agent: 409 conflict, honest nothing-to-cancel.
	if r := post(agent.ID, "CANCEL"); r.Code != http.StatusConflict {
		t.Fatalf("stopped agent cancel status=%d body=%s, want 409", r.Code, r.Body.String())
	}
}
