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

// The run row is a first-writer-wins state machine: a cancellation that wins
// the terminal transition must not be overwritten by a late failure or a late
// success from the executor, and only in-flight runs are cancellable.
func TestWorkspaceChatRunTerminalTransitionIsFirstWriterWins(t *testing.T) {
	st := openTestStore(t)
	project, err := st.CreateProject(Project{Name: "WChat Runs", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	session, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: project.ID, Title: "Runs"})
	if err != nil {
		t.Fatal(err)
	}
	userTurn, err := st.AppendWorkspaceChatTurn(WorkspaceChatTurn{SessionID: session.ID, Role: WorkspaceChatUser, Content: "rode os testes"})
	if err != nil {
		t.Fatal(err)
	}
	run, replayed, err := st.CreateWorkspaceChatRun(WorkspaceChatRun{
		SessionID:      session.ID,
		UserTurnID:     userTurn.ID,
		IdempotencyKey: "msg-1",
		Status:         WorkspaceChatRunQueued,
	})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	if replayed {
		t.Fatal("first creation must not be a replay")
	}
	if run.Seq != 1 {
		t.Fatalf("first run seq=%d, want 1", run.Seq)
	}

	if active, err := st.ActiveWorkspaceChatRun(session.ID); err != nil || active == nil || active.ID != run.ID {
		t.Fatalf("queued run must be active: %+v err=%v", active, err)
	}

	won, err := st.FinishWorkspaceChatRun(run.ID, WorkspaceChatRunCancelled, "", "", "", "", "turn canceled by the user")
	if err != nil || !won {
		t.Fatalf("first terminal transition must win: won=%v err=%v", won, err)
	}
	lost, err := st.FinishWorkspaceChatRun(run.ID, WorkspaceChatRunFailed, "", "", "", "", "late failure")
	if err != nil {
		t.Fatalf("late transition error: %v", err)
	}
	if lost {
		t.Fatal("a terminal run must not accept a second terminal transition")
	}
	loaded, err := st.GetWorkspaceChatRun(run.ID)
	if err != nil || loaded == nil {
		t.Fatalf("reload run: %v", err)
	}
	if loaded.Status != WorkspaceChatRunCancelled {
		t.Fatalf("status=%s, want %s", loaded.Status, WorkspaceChatRunCancelled)
	}
	if loaded.Error != "turn canceled by the user" {
		t.Fatalf("error=%q, want the cancellation reason", loaded.Error)
	}
	if active, err := st.ActiveWorkspaceChatRun(session.ID); err != nil || active != nil {
		t.Fatalf("terminal run must not stay active: %+v err=%v", active, err)
	}

	// A repeated client key replays the original run instead of duplicating it.
	replay, replayed, err := st.CreateWorkspaceChatRun(WorkspaceChatRun{
		SessionID:      session.ID,
		UserTurnID:     userTurn.ID,
		IdempotencyKey: "msg-1",
	})
	if err != nil {
		t.Fatalf("idempotent create: %v", err)
	}
	if !replayed || replay.ID != run.ID {
		t.Fatalf("idempotent replay mismatch: replayed=%v id=%s", replayed, replay.ID)
	}
}

// Runtime id is recorded for traceability once the delegated process exists.
func TestWorkspaceChatRunRecordsRuntimeID(t *testing.T) {
	st := openTestStore(t)
	project, err := st.CreateProject(Project{Name: "WChat Runtime", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	session, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: project.ID, Title: "Runtime"})
	if err != nil {
		t.Fatal(err)
	}
	userTurn, err := st.AppendWorkspaceChatTurn(WorkspaceChatTurn{SessionID: session.ID, Role: WorkspaceChatUser, Content: "oi"})
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := st.CreateWorkspaceChatRun(WorkspaceChatRun{SessionID: session.ID, UserTurnID: userTurn.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.FinishWorkspaceChatRun(run.ID, WorkspaceChatRunCompleted, "agent-1", "claude", "default", "rt_123", ""); err != nil {
		t.Fatal(err)
	}
	loaded, _ := st.GetWorkspaceChatRun(run.ID)
	if loaded == nil || loaded.RuntimeID != "rt_123" || loaded.AgentID != "agent-1" || loaded.Provider != "claude" {
		t.Fatalf("attribution not persisted: %+v", loaded)
	}
}

func TestWorkspaceChatRunLateCallbacksCannotReviveCancellation(t *testing.T) {
	st := openTestStore(t)
	project, err := st.CreateProject(Project{Name: "Chat", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	session, err := st.CreateWorkspaceChatSession(WorkspaceChatSession{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	user, err := st.AppendWorkspaceChatTurn(WorkspaceChatTurn{SessionID: session.ID, Role: WorkspaceChatUser, Content: "test"})
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := st.CreateWorkspaceChatRun(WorkspaceChatRun{SessionID: session.ID, UserTurnID: user.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MarkWorkspaceChatRun(run.ID, WorkspaceChatRunRunning, "", "provider", "profile", ""); err != nil {
		t.Fatal(err)
	}
	if err := st.SetWorkspaceChatRunRuntime(run.ID, "original"); err != nil {
		t.Fatal(err)
	}
	if won, err := st.FinishWorkspaceChatRun(run.ID, WorkspaceChatRunCancelled, "", "provider", "profile", "original", "user canceled"); err != nil || !won {
		t.Fatal("expected cancellation")
	}
	_ = st.MarkWorkspaceChatRun(run.ID, WorkspaceChatRunRunning, "", "late", "late", "")
	_ = st.SetWorkspaceChatRunRuntime(run.ID, "late")
	got, err := st.GetWorkspaceChatRun(run.ID)
	if err != nil || got == nil || got.Status != WorkspaceChatRunCancelled || got.Provider != "provider" || got.RuntimeID != "original" || got.Error != "user canceled" {
		t.Fatalf("late callback overwrote cancellation: %+v %v", got, err)
	}
}
