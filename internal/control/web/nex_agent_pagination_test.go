package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func nexAgentPageFixture(t *testing.T) (*NexusHandler, nexus.HUDState) {
	t.Helper()
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")
	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	project, err := st.CreateProject(store.Project{Name: "Agent pages", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	n := nexus.NewWithStoreAndExecutor(st, nil)
	h := &NexusHandler{nexus: n, hud: nexus.NewHUDApplicationService(n)}
	state := nexus.HUDState{ProjectID: project.ID}
	for i := range 12 {
		state.Agents = append(state.Agents, nexus.HUDAgent{
			ID: fmt.Sprintf("agent-%02d", i+1), ProjectID: project.ID, Status: "RUNNING",
		})
	}
	state.Agents = append(state.Agents,
		nexus.HUDAgent{ID: "paused", ProjectID: project.ID, Status: "IDLE"},
		nexus.HUDAgent{ID: "private", ProjectID: "different", Status: "WORKING"},
	)
	return h, state
}

func nexAgentPageHistory(question string, result nexAssistantCoreQueryResult) []nexAssistantTurn {
	var ids []string
	for _, evidence := range result.Evidence {
		ids = append(ids, evidence.ID)
	}
	return []nexAssistantTurn{
		{Role: "user", Content: question},
		{Role: "assistant", Content: "no markdown", EvidenceIDs: ids},
	}
}

func TestNexAgentPageFollowsIDsAcrossReordering(t *testing.T) {
	h, state := nexAgentPageFixture(t)
	for _, tc := range []struct{ language, first, next, last, direct, ordinal, page string }{
		{"pt-BR", "Nex, resumo dos agentes ativos", "mais agentes", "próximos", "agentes página 2", "o segundo", "Página 2 de 3"},
		{"en", "list agents", "more agents", "next page", "please show me page 2 of active agents", "the second", "Page 2 of 3"},
		{"es", "agentes activos", "¿Más agentes?", "siguientes", "página 2 de los agentes", "el segundo", "Página 2 de 3"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			ask := func(message string, history []nexAssistantTurn) nexAssistantCoreQueryResult {
				t.Helper()
				r, ok := h.resolveNexAssistantReference(context.Background(), state.ProjectID, message, tc.language, "UTC", history, state)
				if !ok {
					var err error
					r, ok, err = h.runNexAssistantCoreQuery(context.Background(), state.ProjectID, message, tc.language, "UTC", state)
					if err != nil || !ok {
						t.Fatalf("%q not handled locally: %v", message, err)
					}
				}
				if strings.Contains(r.Answer, "private") || strings.Contains(r.Answer, "paused") {
					t.Fatal("unexpected agent", r)
				}
				return r
			}
			first := ask(tc.first, nil)
			if len(first.Evidence) != 5 || first.Evidence[0].ID != "agent-01" || !strings.Contains(first.Answer, "13") {
				t.Fatal(first)
			}
			slices.Reverse(state.Agents)
			before := slices.Clone(state.Agents)
			second := ask(tc.next, nexAgentPageHistory(tc.first, first))
			if !slices.Equal(before, state.Agents) {
				t.Fatal("query modified the shared HUD snapshot")
			}
			if len(second.Evidence) != 5 || second.Evidence[0].ID != "agent-06" || !strings.Contains(second.Answer, tc.page) {
				t.Fatal(second)
			}
			if direct := ask(tc.direct, nil); direct.Answer != second.Answer {
				t.Fatalf("numbered page differs from follow-up: %s", direct.Answer)
			}
			history := nexAgentPageHistory(tc.next, second)
			if ref := ask(tc.ordinal, history); len(ref.Evidence) != 1 || ref.Evidence[0].ID != "agent-07" {
				t.Fatal(ref)
			}
			last := ask(tc.last, history)
			if len(last.Evidence) != 2 || last.Evidence[0].ID != "agent-11" || last.Evidence[1].ID != "agent-12" {
				t.Fatal(last)
			}
			if end := ask(tc.next, nexAgentPageHistory(tc.last, last)); end.Status != "NO_RECORDS" || len(end.Evidence) != 0 {
				t.Fatal(end)
			}
		})
	}
}

func TestNexAgentPaginationRejectsStaleAndUnrelatedEvidence(t *testing.T) {
	h, state := nexAgentPageFixture(t)
	first := formatNexAgentsQuery(state, "en")
	ask := func(history []nexAssistantTurn, project, expectedReason string) {
		t.Helper()
		got, ok := h.resolveNexAssistantReference(context.Background(), project, "next page", "en", "UTC", history, state)
		if !ok || got.Reason != expectedReason || got.Status != "UNAVAILABLE" || len(got.Evidence) > 0 {
			t.Fatal(ok, got)
		}
	}
	ask(nil, state.ProjectID, "REFERENCE_CONTEXT_MISSING")
	ask(nexAgentPageHistory("my quotas", first), state.ProjectID, "REFERENCE_CONTEXT_UNSUPPORTED")
	history := nexAgentPageHistory("active agents", first)
	ask(history, "another-project", "REFERENCE_REVALIDATION_FAILED")
	history[1].EvidenceIDs[1] = "private"
	ask(history, state.ProjectID, "REFERENCE_CHANGED")
	history = nexAgentPageHistory("active agents", first)
	state.Agents[2].Status = "IDLE"
	ask(history, state.ProjectID, "REFERENCE_CHANGED")
	second := formatNexAgentPage(state, "en", 2, nil)
	state.Agents[2].Status = "RUNNING"
	// The fifth agent on page two is now on the third page. An ordinal
	// still points to the cited agent, whereas a continuation must stop.
	secondHistory := nexAgentPageHistory("agents page 2", second)
	ask(secondHistory, state.ProjectID, "REFERENCE_CHANGED")
	ref, ok := h.resolveNexAssistantReference(context.Background(), state.ProjectID, "the fifth", "en", "UTC", secondHistory, state)
	if !ok || len(ref.Evidence) != 1 || ref.Evidence[0].ID != "agent-11" {
		t.Fatal(ref)
	}
	state.System.Agents = "UNAVAILABLE"
	ask(history, state.ProjectID, "AGENT_SNAPSHOT_UNAVAILABLE")
	for _, message := range []string{"agents page 0", "agentes página 9999999999999999999999"} {
		if page, ok := nexAgentPageNumber(message); !ok || page != 0 {
			t.Fatal(message, page, ok)
		}
	}
	if _, ok := nexAgentPageNumber("agents page 2 and delete a project"); ok || nexNextAgentPage("more agents and restart") {
		t.Fatal("unrecognized instructions must not be treated as a page request")
	}
}

func TestNexAgentPaginationUsesStoredConversationWithoutModel(t *testing.T) {
	h, state := nexAgentPageFixture(t)
	st := h.nexus.Store()
	for _, agent := range state.Agents[:7] {
		if _, err := st.CreateAgent(store.Agent{ID: agent.ID, ProjectID: agent.ProjectID, Name: agent.ID, Status: agent.Status}); err != nil {
			t.Fatal(err)
		}
	}
	for i, tc := range []struct {
		prompt, firstID string
		count           int
	}{
		{"agentes ativos", "agent-01", 5},
		{"mais agentes", "agent-06", 2},
		{"o segundo", "agent-07", 1},
	} {
		body := fmt.Sprintf(`{"message":%q,"project_id":%q,"language":"pt-BR","request_id":"nex-agent-page-%d","persist":true}`, tc.prompt, state.ProjectID, i)
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(body)))
		var reply struct {
			Source string
			IDs    []string `json:"evidence_ids"`
		}
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Source != "nexus_snapshot" || len(reply.IDs) != tc.count || reply.IDs[0] != tc.firstID {
			t.Fatalf("%q: %d %s", tc.prompt, w.Code, w.Body.String())
		}
	}
}
