package nexus

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// After a manual account handoff the agent runs in a process that no
// generation records. Stopping the agent must end that one too.
func TestStopAgentAlsoStopsTheProcessOfAManualHandoff(t *testing.T) {
	n := openTestNexus(t)
	st, _ := n.OpenProject()
	project, _ := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	agent, _ := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev"})
	other, _ := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Outro"})
	first, err := n.StartAgent(context.Background(), agent.ID, "fake", "default")
	if err != nil {
		t.Fatal(err)
	}
	neighbour, err := n.StartAgent(context.Background(), other.ID, "fake", "default")
	if err != nil {
		t.Fatal(err)
	}
	if err := n.stopRuntime(first.RuntimeID); err != nil {
		t.Fatal(err)
	}
	moved := registry.RuntimeSession{
		RuntimeID: "runtime-after-handoff", AgentID: agent.ID, ProviderID: "fake", ProfileID: "other",
		State: registry.StateRunning, PID: os.Getpid(), StartedAt: time.Now(), Transport: "mock",
	}
	if err := n.runtimeRegistry().Register(moved); err != nil {
		t.Fatal(err)
	}
	if !n.runtimeAlive(moved.RuntimeID) {
		t.Fatal("the fixture process must be alive")
	}
	if err := n.StopAgent(context.Background(), agent.ID); err != nil {
		t.Fatal(err)
	}
	if n.runtimeAlive(moved.RuntimeID) {
		t.Fatal("StopAgent said stopped while the agent kept running after a handoff")
	}
	if !n.runtimeAlive(neighbour.RuntimeID) {
		t.Fatal("StopAgent ended another agent")
	}
}
