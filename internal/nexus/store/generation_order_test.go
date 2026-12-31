package store

import (
	"path/filepath"
	"testing"
	"time"
)

// The newest generation must win when the clock is too coarse to tell two apart
// (Windows) and when their text stamps sort the wrong way (".12Z" before ".1Z").
func TestCurrentGenerationIsTheNewestOne(t *testing.T) {
	base := time.Date(2026, 12, 31, 5, 0, 0, 100_000_000, time.UTC)
	for name, second := range map[string]time.Time{
		"same stamp":       base,
		"shorter text":     base.Add(20 * time.Millisecond),
		"one second later": base.Add(time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			s, err := Open(filepath.Join(t.TempDir(), "nexus.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			project, err := s.CreateProject(Project{Name: "P", CanonicalPath: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			agent, err := s.CreateAgent(Agent{ProjectID: project.ID, Name: "Dev", Status: AgentRecoverable})
			if err != nil {
				t.Fatal(err)
			}
			revision, err := s.AddRevision(agent.ID, `{}`)
			if err != nil {
				t.Fatal(err)
			}
			addTestGeneration(t, s, agent.ID, revision.ID, "old", base)
			addTestGeneration(t, s, agent.ID, revision.ID, "new", second)

			current, err := s.CurrentGeneration(agent.ID)
			if err != nil || current.RuntimeID != "new" {
				t.Fatalf("current=%q err=%v, want new", current.RuntimeID, err)
			}
			all, err := s.ListGenerations(agent.ID)
			if err != nil || len(all) != 2 || all[0].RuntimeID != "new" {
				t.Fatalf("list=%+v err=%v, want new first", all, err)
			}
		})
	}
}

func addTestGeneration(t *testing.T, s *Store, agentID, revisionID, runtimeID string, at time.Time) {
	t.Helper()
	_, err := s.AddGeneration(RuntimeGeneration{AgentID: agentID, RevisionID: revisionID,
		RuntimeID: runtimeID, Provider: "fake", Profile: "default", StartedAt: at})
	if err != nil {
		t.Fatal(err)
	}
}
