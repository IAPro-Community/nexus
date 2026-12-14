package store

import (
	"testing"
)

func TestWorkspaceChatSessionLifecycle(t *testing.T) {
	st := openTestStore(t)
	project, err := st.CreateProject(Project{Name: "WChat Lifecycle", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}

	session, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{
		ProjectID: project.ID,
		Title:     "Investigar falha de build",
		Provider:  "agy",
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if session.ID == "" || session.Status != WorkspaceChatReady {
		t.Fatalf("unexpected session: %+v", session)
	}

	loaded, err := st.GetWorkspaceChatSession(session.ID)
	if err != nil || loaded == nil {
		t.Fatalf("load session: err=%v nil=%v", err, loaded == nil)
	}
	if loaded.Title != "Investigar falha de build" {
		t.Fatalf("title mismatch: %q", loaded.Title)
	}

	if err := st.UpdateWorkspaceChatSessionTitle(session.ID, "Investigar falha de build (revisado)"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	renamed, _ := st.GetWorkspaceChatSession(session.ID)
	if renamed == nil || renamed.Title != "Investigar falha de build (revisado)" {
		t.Fatalf("rename did not persist: %+v", renamed)
	}

	list, err := st.ListWorkspaceChatSessions(project.ID, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != session.ID {
		t.Fatalf("list mismatch: %+v", list)
	}

	if err := st.DeleteWorkspaceChatSession(session.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	deleted, _ := st.GetWorkspaceChatSession(session.ID)
	if deleted != nil {
		t.Fatalf("session survived delete: %+v", deleted)
	}
}

func TestWorkspaceChatTurnsAppendAndList(t *testing.T) {
	st := openTestStore(t)
	project, _ := st.CreateProject(Project{Name: "WChat Turns", CanonicalPath: t.TempDir()})
	session, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}

	roles := []string{WorkspaceChatUser, WorkspaceChatAssistant, WorkspaceChatUser}
	for i, role := range roles {
		turn, err := st.AppendWorkspaceChatTurn(WorkspaceChatTurn{
			SessionID: session.ID,
			Role:      role,
			Content:   rolesContent[i],
			Kind:      "",
		})
		if err != nil {
			t.Fatalf("append turn %d: %v", i, err)
		}
		if turn.Sequence != i+1 {
			t.Fatalf("turn %d sequence=%d, want %d", i, turn.Sequence, i+1)
		}
	}

	turns, err := st.ListWorkspaceChatTurns(session.ID, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(turns) != 3 {
		t.Fatalf("turn count=%d, want 3", len(turns))
	}
	for i, turn := range turns {
		if turn.Sequence != i+1 || turn.Role != roles[i] {
			t.Fatalf("turn %d mismatch: seq=%d role=%s", i, turn.Sequence, turn.Role)
		}
	}

	if err := st.DeleteWorkspaceChatSession(session.ID); err != nil {
		t.Fatal(err)
	}
	remaining, _ := st.ListWorkspaceChatTurns(session.ID, 100)
	if len(remaining) != 0 {
		t.Fatalf("turns survived session delete: %d", len(remaining))
	}
}

func TestWorkspaceChatRejectsForeignProject(t *testing.T) {
	st := openTestStore(t)
	if _, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: "proj_missing"}); err == nil {
		t.Fatal("expected error for unknown project")
	}
}

func TestWorkspaceChatSessionIsolationFromComposer(t *testing.T) {
	st := openTestStore(t)
	project, _ := st.CreateProject(Project{Name: "WChat Isolation", CanonicalPath: t.TempDir()})
	chat, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: project.ID, Title: "chat"})
	if err != nil {
		t.Fatal(err)
	}
	composer, err := st.CreateComposerSession(ComposerSession{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteWorkspaceChatSession(chat.ID); err != nil {
		t.Fatalf("delete chat: %v", err)
	}
	if _, err := st.GetComposerSession(composer.ID); err != nil {
		t.Fatalf("composer session must survive chat delete: %v", err)
	}
}

var rolesContent = []string{
	"Por que o build falhou no SHA 7e110c64?",
	"A suíte -race estourou o timeout padrão; com -timeout=30m passa.",
	"Reexecutar com o timeout da CI.",
}
