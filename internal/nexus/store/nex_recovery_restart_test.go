package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestNexRecoveryRestartAndRevocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			_ = s.Close()
		}
	}()
	reopen := func() {
		t.Helper()
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		s, err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	project, err := s.CreateProject(Project{Name: "first", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateProject(Project{Name: "second", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	source := s.initialThread(project.ID)
	if err := source.SetRecovery(true, 80); err != nil {
		t.Fatal(err)
	}
	if _, err := source.SaveExchange("first-request", "question", "answer", "nexus_snapshot", NexExchangeOptions{EvidenceIDs: []string{"first-reference"}}); err != nil {
		t.Fatal(err)
	}
	reopen()
	source = s.initialThread(project.ID)
	state, err := source.RecoveryState(80)
	if err != nil || !state.Enabled || len(state.Points) != 1 {
		t.Fatalf("reopened state %#v, err %v", state, err)
	}
	seq := state.Points[0].Sequence
	if _, err := s.initialThread(other.ID).RestoreRecoveryPoint(seq, "cross project", 80); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-project restore: %v", err)
	}
	id, err := source.RestoreRecoveryPoint(seq, "copy", 80)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.SetRecovery(false, 80); err != nil {
		t.Fatal(err)
	}
	reopen()
	source = s.initialThread(project.ID)
	state, err = source.RecoveryState(80)
	if err != nil || state.Enabled || len(state.Points) != 0 {
		t.Fatalf("revoked state %#v, err %v", state, err)
	}
	if _, err := source.RestoreRecoveryPoint(seq, "revoked", 80); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoked restore: %v", err)
	}
	restored, err := s.OpenNexThread(project.ID, id, true)
	if err != nil {
		t.Fatal(err)
	}
	turns, err := restored.ListNexConversation(160)
	if err != nil || len(turns) != 2 || turns[0].Content != "question" || turns[1].Content != "answer" || len(turns[1].EvidenceIDs) != 1 || turns[1].EvidenceIDs[0] != "first-reference" {
		t.Fatalf("restored content or references lost: %v", err)
	}
	state, err = restored.RecoveryState(80)
	if err != nil || state.Enabled {
		t.Fatalf("copy inherited consent after restart: %#v, %v", state, err)
	}
}
