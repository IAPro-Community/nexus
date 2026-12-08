package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
)

func workspaceChatFixture(t *testing.T, project Project, chat WorkspaceChatSession, id string) (maestro.TurnRequest, maestro.PreparedTurn, WorkspaceChatBinding) {
	t.Helper()
	r := maestro.TurnRequest{
		SchemaVersion: maestro.SchemaVersion, SessionID: chat.ID, TurnID: id,
		Provider: "opencode", CWD: project.CanonicalPath, Prompt: "Review token=example-secret-123",
	}
	digest := sha256.Sum256([]byte(r.Prompt))
	p := maestro.PreparedTurn{
		SchemaVersion: maestro.SchemaVersion, SessionID: r.SessionID, TurnID: r.TurnID, Provider: r.Provider,
		PromptDigest: hex.EncodeToString(digest[:]), RoutingVersion: 3, Complexity: "MICRO", ContextBudget: 1500,
		Skills: []string{}, ContinuationOwner: "native-provider",
	}
	return r, p, WorkspaceChatBinding{AccountID: "account-a", RuntimeID: "runtime-a", NativeSessionID: "native-a"}
}

func TestWorkspaceChatDurabilityAndTurnFence(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateProject(Project{Name: "A", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateProject(Project{Name: "B", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	chat, err := s.CreateWorkspaceChat(ctx, a.ID, "Development")
	if err != nil {
		t.Fatal(err)
	}
	r, p, binding := workspaceChatFixture(t, a, chat, "turn-1")
	if err := s.ReserveWorkspaceChatTurn(ctx, a.ID, r, p, binding); err != nil {
		t.Fatal(err)
	}
	if err := s.ReserveWorkspaceChatTurn(ctx, a.ID, r, p, binding); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("duplicate reservation: %v", err)
	}
	if err := s.FinishWorkspaceChatTurn(ctx, a.ID, chat.ID, r.TurnID, binding, "partial", "completed", ""); !errors.Is(err, ErrWorkspaceChatInvalid) {
		t.Fatalf("invented success accepted: %v", err)
	}
	wrong := binding
	wrong.NativeSessionID = "other"
	if err := s.FinishWorkspaceChatTurn(ctx, a.ID, chat.ID, r.TurnID, wrong, "fake", "completed", "end_turn"); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("foreign native session accepted: %v", err)
	}
	if _, err := s.GetWorkspaceChatTurn(ctx, b.ID, chat.ID, r.TurnID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign exact turn accepted: %v", err)
	}
	if _, err := s.LatestWorkspaceChatTurn(ctx, b.ID, chat.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign chat head accepted: %v", err)
	}
	if v, err := s.GetWorkspaceChatTurn(ctx, a.ID, chat.ID, r.TurnID); err != nil || v.Outcome != "pending" {
		t.Fatalf("exact pending turn unavailable: %+v %v", v, err)
	}
	if _, err := s.ListWorkspaceChatTurns(ctx, b.ID, chat.ID, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-project transcript: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r2, p2, binding2 := workspaceChatFixture(t, a, chat, "turn-2")
	if err := s.ReserveWorkspaceChatTurn(ctx, a.ID, r2, p2, binding2); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("pending turn lost on restart: %v", err)
	}
	if err := s.FinishWorkspaceChatTurn(ctx, a.ID, chat.ID, r.TurnID, binding, "token=another-secret-123", "unverified", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.ReserveWorkspaceChatTurn(ctx, a.ID, r2, p2, binding2); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("unverified turn did not fence new dispatch: %v", err)
	}
	turns, err := s.ListWorkspaceChatTurns(ctx, a.ID, chat.ID, 0)
	if err != nil || len(turns) != 1 || turns[0].Outcome != "unverified" ||
		strings.Contains(turns[0].Prompt, "example-secret-123") || strings.Contains(turns[0].Response, "another-secret-123") {
		t.Fatalf("unexpected transcript: %+v %v", turns, err)
	}
}

func TestWorkspaceChatSequentialTurnsAndBinding(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	project, err := s.CreateProject(Project{Name: "A", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	chat, err := s.CreateWorkspaceChat(ctx, project.ID, "Development")
	if err != nil {
		t.Fatal(err)
	}
	r, p, binding := workspaceChatFixture(t, project, chat, "turn-1")
	r.CWD = t.TempDir()
	if err := s.ReserveWorkspaceChatTurn(ctx, project.ID, r, p, binding); !errors.Is(err, ErrWorkspaceChatInvalid) {
		t.Fatalf("foreign workspace accepted: %v", err)
	}
	r.CWD = project.CanonicalPath
	p.DispatchAllowed = true
	if err := s.ReserveWorkspaceChatTurn(ctx, project.ID, r, p, binding); !errors.Is(err, ErrWorkspaceChatInvalid) {
		t.Fatalf("forged preparation accepted: %v", err)
	}
	p.DispatchAllowed = false
	if err := s.ReserveWorkspaceChatTurn(ctx, project.ID, r, p, binding); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishWorkspaceChatTurn(ctx, project.ID, chat.ID, r.TurnID, binding, "first", "completed", "end_turn"); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishWorkspaceChatTurn(ctx, project.ID, chat.ID, r.TurnID, binding, "changed", "completed", "end_turn"); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("terminal history rewritten: %v", err)
	}
	r2, p2, binding2 := workspaceChatFixture(t, project, chat, "turn-2")
	binding2.AccountID, binding2.NativeSessionID = "account-b", "native-b"
	if err := s.ReserveWorkspaceChatTurn(ctx, project.ID, r2, p2, binding2); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishWorkspaceChatTurn(ctx, project.ID, chat.ID, r2.TurnID, binding2, "second", "incomplete", "max_tokens"); err != nil {
		t.Fatal(err)
	}
	turns, err := s.ListWorkspaceChatTurns(ctx, project.ID, chat.ID, 0)
	if err != nil || len(turns) != 2 || turns[0].Response != "first" || turns[1].Outcome != "incomplete" || turns[1].AccountID != "account-b" {
		t.Fatalf("unexpected turns: %+v %v", turns, err)
	}
	if latest, err := s.LatestWorkspaceChatTurn(ctx, project.ID, chat.ID); err != nil || latest.TurnID != r2.TurnID || latest.Outcome != "incomplete" {
		t.Fatalf("wrong durable head: %+v %v", latest, err)
	}
	page, err := s.ListWorkspaceChatTurns(ctx, project.ID, chat.ID, turns[0].Sequence)
	if err != nil || len(page) != 1 || page[0].TurnID != r2.TurnID {
		t.Fatalf("unexpected page: %+v %v", page, err)
	}
}

func TestWorkspaceChatProgressIsScopedAndCannotOverwriteTerminal(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p, err := s.CreateProject(Project{Name: "A", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	chat, err := s.CreateWorkspaceChat(ctx, p.ID, "Development")
	if err != nil {
		t.Fatal(err)
	}
	r, prepared, binding := workspaceChatFixture(t, p, chat, "turn-1")
	if err := s.ReserveWorkspaceChatTurn(ctx, p.ID, r, prepared, binding); err != nil {
		t.Fatal(err)
	}
	wrong := binding
	wrong.NativeSessionID = "other"
	if err := s.UpdateWorkspaceChatProgress(ctx, p.ID, chat.ID, r.TurnID, wrong, "foreign"); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("foreign progress accepted: %v", err)
	}
	if err := s.UpdateWorkspaceChatProgress(ctx, p.ID, chat.ID, r.TurnID, binding, "token=example-secret-123"); err != nil {
		t.Fatal(err)
	}
	v, err := s.GetWorkspaceChatTurn(ctx, p.ID, chat.ID, r.TurnID)
	if err != nil || v.Outcome != "pending" || v.FinishedAt != 0 || v.Response == "" || strings.Contains(v.Response, "example-secret-123") {
		t.Fatalf("unexpected provisional record: %+v %v", v, err)
	}
	if err := s.FinishWorkspaceChatTurn(ctx, p.ID, chat.ID, r.TurnID, binding, "final", "completed", "end_turn"); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateWorkspaceChatProgress(ctx, p.ID, chat.ID, r.TurnID, binding, "late"); !errors.Is(err, ErrWorkspaceChatConflict) {
		t.Fatalf("late progress accepted: %v", err)
	}
	v, err = s.GetWorkspaceChatTurn(ctx, p.ID, chat.ID, r.TurnID)
	if err != nil || v.Outcome != "completed" || v.Response != "final" {
		t.Fatalf("terminal overwritten: %+v %v", v, err)
	}
}
