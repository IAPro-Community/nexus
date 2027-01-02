package nexus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// TestMonitoringExecutionMatrix covers the Nexus projections that either
// allocate a profile as an execution resource or start a provider process for
// it. Quota/selection reads must keep working while every execution path fails
// closed on an active or unreadable marker.
func TestMonitoringExecutionMatrix(t *testing.T) {
	// Policy roots resolve through NEXUS_DATA_DIR first; pin it to a temp dir so
	// the matrix can never read or write a developer installation.
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())

	mark := func(t *testing.T, provider, name string) {
		t.Helper()
		root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
		if err := os.MkdirAll(root, 0o700); err != nil {
			t.Fatalf("create profile root %s: %v", root, err)
		}
		if err := profilepolicy.SetMonitoringOnly(provider, name, true); err != nil {
			t.Fatalf("mark %s:%s: %v", provider, name, err)
		}
	}

	t.Run("resource allocation refuses monitoring profile", func(t *testing.T) {
		n := openTestNexus(t)
		st, err := n.OpenProject()
		if err != nil {
			t.Fatal(err)
		}
		project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev"})
		if err != nil {
			t.Fatal(err)
		}
		mark(t, "codex", "allocated")

		_, err = n.allocateResourceFromAccounts(context.Background(), agent.ID, "codex", "allocated", []ProviderAccount{{
			ID: "codex:allocated", Provider: "codex", Profile: "allocated", Authenticated: true, Available: true, Health: "healthy",
		}}, PolicyManual)
		if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("allocation must reject monitoring profile, got %v", err)
		}
		agent, err = st.GetAgent(agent.ID, "")
		if err != nil {
			t.Fatal(err)
		}
		if agent.CurrentRevisionID != "" {
			t.Fatalf("rejected allocation must not persist a revision, got %q", agent.CurrentRevisionID)
		}
	})

	t.Run("reserved start params refuse monitoring profile", func(t *testing.T) {
		n := openTestNexus(t)
		st, err := n.OpenProject()
		if err != nil {
			t.Fatal(err)
		}
		project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev"})
		if err != nil {
			t.Fatal(err)
		}
		cfg := AgentConfig{Provider: "codex", Profile: "reserved"}
		revision, err := st.AddRevision(agent.ID, cfg.ConfigJSON())
		if err != nil {
			t.Fatal(err)
		}
		agent.CurrentRevisionID = revision.ID
		if err := st.UpdateAgent(agent); err != nil {
			t.Fatal(err)
		}
		mark(t, "codex", "reserved")

		provider, profile, err := n.ResolveStartParams(agent.ID, "", "")
		if !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("start params must refuse monitoring profile, got provider=%q profile=%q err=%v", provider, profile, err)
		}
	})

	t.Run("unmarked profile resolves normally", func(t *testing.T) {
		n := openTestNexus(t)
		st, err := n.OpenProject()
		if err != nil {
			t.Fatal(err)
		}
		project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev"})
		if err != nil {
			t.Fatal(err)
		}
		cfg := AgentConfig{Provider: "codex", Profile: "free"}
		revision, err := st.AddRevision(agent.ID, cfg.ConfigJSON())
		if err != nil {
			t.Fatal(err)
		}
		agent.CurrentRevisionID = revision.ID
		if err := st.UpdateAgent(agent); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "free"), 0o700); err != nil {
			t.Fatal(err)
		}
		provider, profile, err := n.ResolveStartParams(agent.ID, "", "")
		if err != nil {
			t.Fatalf("unmarked profile must resolve: %v", err)
		}
		if provider != "codex" || profile != "free" {
			t.Fatalf("resolved %s:%s, want codex:free", provider, profile)
		}
	})

	t.Run("runtime projection refuses monitoring profile", func(t *testing.T) {
		n := openTestNexus(t)
		st, err := n.OpenProject()
		if err != nil {
			t.Fatal(err)
		}
		project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "Dev", Role: "reviewer"})
		if err != nil {
			t.Fatal(err)
		}
		cfg := AgentConfig{Provider: "opencode", Profile: "projected", Workspace: project.CanonicalPath}
		revision, err := st.AddRevision(agent.ID, cfg.ConfigJSON())
		if err != nil {
			t.Fatal(err)
		}
		agent.CurrentRevisionID = revision.ID
		if err := st.UpdateAgent(agent); err != nil {
			t.Fatal(err)
		}
		generation, err := st.AddGeneration(store.RuntimeGeneration{
			AgentID:    agent.ID,
			RevisionID: revision.ID,
			RuntimeID:  "rt_monitoring_projection",
			Provider:   "opencode",
			Profile:    "projected",
			StartedAt:  time.Now().UTC(),
			State:      "RUNNING",
		})
		if err != nil {
			t.Fatal(err)
		}
		mark(t, "opencode", "projected")

		if _, err := n.PlanRuntimeAgentProjection(context.Background(), generation.RuntimeID); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("projection plan must refuse monitoring profile, got %v", err)
		}
		if _, err := n.ApplyRuntimeAgentProjection(context.Background(), generation.RuntimeID, "test"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("projection apply must refuse monitoring profile, got %v", err)
		}
	})

	t.Run("read-only provider projection refuses monitoring profile", func(t *testing.T) {
		n := openTestNexus(t)
		mark(t, "opencode", "read-only")
		if _, err := n.EnsureProviderReadOnlyProjection(context.Background(), "opencode", "read-only", "1.18.30"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("read-only projection must refuse monitoring profile, got %v", err)
		}
	})

	t.Run("cli intelligence refuses monitoring profile", func(t *testing.T) {
		mark(t, "codex", "intel")
		if err := ensureIntelligenceExecution("codex", "intel"); !errors.Is(err, profilepolicy.ErrMonitoringOnly) {
			t.Fatalf("CLI intelligence must refuse monitoring profile, got %v", err)
		}
		if err := ensureIntelligenceExecution("codex", "intel-free"); err != nil {
			t.Fatalf("unmarked intelligence profile must pass: %v", err)
		}
		if !monitoringProfileExcluded(model.Profile{Provider: "codex", Name: "intel"}) {
			t.Fatal("monitoring profile must be excluded from intelligence candidates")
		}
		if monitoringProfileExcluded(model.Profile{Provider: "codex", Name: "intel-free"}) {
			t.Fatal("unmarked profile must stay a candidate")
		}
	})

	t.Run("policy reads stay available for monitoring profiles", func(t *testing.T) {
		// Selection reads must remain available: the eligibility projection of a
		// monitoring profile is a read, not an execution.
		mark(t, "codex", "query")
		active, err := profilepolicy.MonitoringOnly("codex", "query")
		if err != nil {
			t.Fatalf("policy read must stay available: %v", err)
		}
		if !active {
			t.Fatal("policy read must report the marker")
		}
	})
}
