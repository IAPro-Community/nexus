package workspacechat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/agentwire"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type fakeRuntime struct {
	binding store.WorkspaceChatBinding
	verify  func() error
	prompt  func(context.Context, func(agentwire.ACPConversationEvent)) error
	calls   int
}

func (f *fakeRuntime) Verify(context.Context, string, maestro.TurnRequest) (store.WorkspaceChatBinding, error) {
	if f.verify != nil {
		return f.binding, f.verify()
	}
	return f.binding, nil
}

func (f *fakeRuntime) Prompt(ctx context.Context, binding store.WorkspaceChatBinding, id, prompt string, emit func(agentwire.ACPConversationEvent)) error {
	f.calls++
	if binding != f.binding || id != "turn-1" || prompt != "review code" {
		return errors.New("binding mismatch")
	}
	return f.prompt(ctx, emit)
}

func fixture(t *testing.T) (*store.Store, string, maestro.TurnRequest, *fakeRuntime) {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	p, err := s.CreateProject(store.Project{Name: "Demo", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	chat, err := s.CreateWorkspaceChat(context.Background(), p.ID, "Development")
	if err != nil {
		t.Fatal(err)
	}
	r := maestro.TurnRequest{
		SchemaVersion: maestro.SchemaVersion, TurnID: "turn-1", SessionID: chat.ID,
		Provider: "opencode", CWD: p.CanonicalPath, Prompt: "review code",
	}
	return s, p.ID, r, &fakeRuntime{
		binding: store.WorkspaceChatBinding{AccountID: "account", RuntimeID: "runtime", NativeSessionID: "native"},
	}
}

func prepareFixture(_ context.Context, r maestro.TurnRequest) (maestro.PreparedTurn, error) {
	digest := sha256.Sum256([]byte(r.Prompt))
	return maestro.PreparedTurn{
		SchemaVersion: maestro.SchemaVersion, SessionID: r.SessionID, TurnID: r.TurnID, Provider: r.Provider,
		PromptDigest: hex.EncodeToString(digest[:]), RoutingVersion: 3, Complexity: "MICRO", ContextBudget: 1500,
		Skills: []string{}, ContinuationOwner: "native-provider",
	}, nil
}

func event(sequence uint64, kind, text, outcome, reason string) agentwire.ACPConversationEvent {
	return agentwire.ACPConversationEvent{
		TurnID: "turn-1", SessionID: "native", Sequence: sequence,
		Kind: kind, Text: text, Outcome: outcome, Reason: reason,
	}
}

func TestExecuteReservesBeforePromptAndPersistsNativeResult(t *testing.T) {
	ctx := context.Background()
	s, p, r, runtime := fixture(t)
	runtime.prompt = func(ctx context.Context, emit func(agentwire.ACPConversationEvent)) error {
		turns, err := s.ListWorkspaceChatTurns(ctx, p, r.SessionID, 0)
		if err != nil || len(turns) != 1 || turns[0].Outcome != "pending" {
			t.Fatalf("dispatch before durable reservation: %+v %v", turns, err)
		}
		emit(event(1, "start", "", "", ""))
		emit(event(2, "text_delta", "token=split-", "", ""))
		emit(event(3, "text_delta", "secret-123", "", ""))
		emit(event(4, "terminal", "", "completed", "end_turn"))
		return nil
	}
	if err := execute(ctx, s, p, r, runtime, prepareFixture); err != nil {
		t.Fatal(err)
	}
	if err := execute(ctx, s, p, r, runtime, prepareFixture); !errors.Is(err, store.ErrWorkspaceChatConflict) {
		t.Fatalf("duplicate was not rejected: %v", err)
	}
	turns, err := s.ListWorkspaceChatTurns(ctx, p, r.SessionID, 0)
	if err != nil || len(turns) != 1 || turns[0].Outcome != "completed" ||
		strings.Contains(turns[0].Response, "split-secret-123") || runtime.calls != 1 {
		t.Fatalf("unexpected outcome: %+v %v calls=%d", turns, err, runtime.calls)
	}
}

func TestExecuteFailsBeforeDispatchWithoutMaestroOrAdmission(t *testing.T) {
	for _, tc := range []string{"missing", "budget", "binding", "unauthorized"} {
		t.Run(tc, func(t *testing.T) {
			s, p, r, runtime := fixture(t)
			prepare := func(ctx context.Context, r maestro.TurnRequest) (maestro.PreparedTurn, error) {
				if tc == "missing" {
					return maestro.PreparedTurn{}, errors.New("Maestro missing")
				}
				v, err := prepareFixture(ctx, r)
				if tc == "budget" {
					v.EstimatedContextOverBudget = true
				}
				if tc == "binding" {
					runtime.binding.AccountID = "changed"
				}
				return v, err
			}
			if tc == "unauthorized" {
				runtime.verify = func() error { return errors.New("unverified harness") }
			}
			err := execute(context.Background(), s, p, r, runtime, prepare)
			turns, readErr := s.ListWorkspaceChatTurns(context.Background(), p, r.SessionID, 0)
			if !errors.Is(err, ErrAdmission) || runtime.calls != 0 || readErr != nil || len(turns) != 0 {
				t.Fatalf("unsafe dispatch: %v %+v %v calls=%d", err, turns, readErr, runtime.calls)
			}
			if tc == "missing" && !errors.Is(err, ErrMaestroPreparation) {
				t.Fatal("missing Maestro preparation classification")
			}
			if tc == "budget" && !errors.Is(err, ErrMaestroBudget) {
				t.Fatal("missing Maestro budget classification")
			}
		})
	}
}

func TestExecuteUncertainTurnSurvivesCancellationAndCannotReplay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, p, r, runtime := fixture(t)
	runtime.prompt = func(_ context.Context, emit func(agentwire.ACPConversationEvent)) error {
		emit(event(1, "start", "", "", ""))
		emit(event(2, "text_delta", "partial response", "", ""))
		cancel()
		return context.Canceled
	}
	if err := execute(ctx, s, p, r, runtime, prepareFixture); !errors.Is(err, ErrUnverified) {
		t.Fatalf("unexpected error: %v", err)
	}
	turns, err := s.ListWorkspaceChatTurns(context.Background(), p, r.SessionID, 0)
	if err != nil || len(turns) != 1 || turns[0].Outcome != "unverified" || turns[0].Response != "partial response" {
		t.Fatalf("uncertain outcome not persisted: %+v %v", turns, err)
	}
	if err := execute(context.Background(), s, p, r, runtime, prepareFixture); !errors.Is(err, store.ErrWorkspaceChatConflict) {
		t.Fatalf("uncertain turn replay accepted: %v", err)
	}
	if runtime.calls != 1 {
		t.Fatal("provider replayed")
	}
}

func TestCaptureRejectsWrongSessionGapOverflowAndInventedSuccess(t *testing.T) {
	for _, tc := range []struct {
		name   string
		events []agentwire.ACPConversationEvent
	}{
		{"wrong-session", []agentwire.ACPConversationEvent{{TurnID: "turn-1", SessionID: "other", Sequence: 2, Kind: "text_delta", Text: "foreign"}}},
		{"gap", []agentwire.ACPConversationEvent{event(3, "text_delta", "gap", "", "")}},
		{"overflow", []agentwire.ACPConversationEvent{event(2, "text_delta", strings.Repeat("x", maxResponseBytes+1), "", "")}},
		{"false-completion", []agentwire.ACPConversationEvent{event(2, "terminal", "", "completed", "max_tokens")}},
		{"late-event", []agentwire.ACPConversationEvent{event(2, "terminal", "", "completed", "end_turn"), event(3, "text_delta", "late", "", "")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &turnCapture{turnID: "turn-1", nativeSessionID: "native"}
			c.observe(event(1, "start", "", "", ""))
			for _, e := range tc.events {
				c.observe(e)
			}
			response, outcome, reason := c.result(nil)
			if response != "" || outcome != "unverified" || reason != "" {
				t.Fatalf("invalid capture was accepted: %q %q %q", response, outcome, reason)
			}
		})
	}
}

func TestReservationAcknowledgmentPrecedesNativeDispatch(t *testing.T) {
	ctx := context.Background()
	s, p, r, runtime := fixture(t)
	ack := false
	runtime.prompt = func(_ context.Context, emit func(agentwire.ACPConversationEvent)) error {
		if !ack {
			t.Fatal("native dispatch before reservation acknowledgement")
		}
		emit(event(1, "start", "", "", ""))
		emit(event(2, "terminal", "", "completed", "end_turn"))
		return nil
	}
	err := Execute(ctx, s, p, r, runtime, prepareFixture, func() {
		v, err := s.GetWorkspaceChatTurn(ctx, p, r.SessionID, r.TurnID)
		if err != nil || v.Outcome != "pending" {
			t.Fatalf("ack before durable reservation: %+v %v", v, err)
		}
		ack = true
	})
	if err != nil || !ack || runtime.calls != 1 {
		t.Fatalf("unexpected admission outcome: %v ack=%v calls=%d", err, ack, runtime.calls)
	}
}
