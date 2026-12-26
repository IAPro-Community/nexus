package nexus

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Review item 6: chat-delegated specialist agents used to be created as
// PERSISTENT, polluting the Agents and Sessions surfaces with synthetic
// "Delegate · <role>" entries. They must be EPHEMERAL_WORKER — invisible in
// default listings, still reusable across turns via the filtered lookup.
func TestDelegateAgentsAreEphemeralAndReusable(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	n := &Nexus{st: st}

	project, err := st.CreateProject(store.Project{CanonicalPath: t.TempDir(), Name: "delegate-identity"})
	if err != nil {
		t.Fatal(err)
	}

	agent, err := n.ensureSingleTurnDelegateAgent(st, project, TaskRequirements{Role: "implementer"})
	if err != nil {
		t.Fatal(err)
	}
	if agent.IdentityKind != string(runner.ExecutionIdentityEphemeralWorker) {
		t.Fatalf("delegate agent identity = %q, want EPHEMERAL_WORKER", agent.IdentityKind)
	}
	if !strings.HasPrefix(agent.Name, "Delegate · ") {
		t.Fatalf("delegate agent name = %q", agent.Name)
	}

	// Default listing must not surface the synthetic agent (zombie surface).
	persistent, err := st.ListAgents(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, listed := range persistent {
		if listed.ID == agent.ID {
			t.Fatalf("ephemeral delegate agent %q leaked into the default agents list", agent.Name)
		}
	}

	// Reuse: a second ensure call returns the same agent (stopped delegates
	// are reused, not duplicated), and the filtered lookup finds it.
	agent.Status = store.AgentStopped
	if err := st.UpdateAgent(agent); err != nil {
		t.Fatal(err)
	}
	again, err := n.ensureSingleTurnDelegateAgent(st, project, TaskRequirements{Role: "implementer"})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != agent.ID {
		t.Fatalf("delegate agent not reused: created %s again instead of %s", again.ID, agent.ID)
	}
}
