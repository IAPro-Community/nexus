package agentwire

import (
	"context"
	"encoding/json"
	"io"
	"sync"
	"testing"
	"time"
)

func TestACPConversationTurnNativeEvidence(t *testing.T) {
	providerRead, clientWrite := io.Pipe()
	clientRead, providerWrite := io.Pipe()
	defer providerRead.Close()
	defer clientWrite.Close()
	defer clientRead.Close()
	defer providerWrite.Close()
	var signalMu sync.Mutex
	var signals []WireSignal
	bridge, err := NewBridge("acp", clientRead, clientWrite, "/workspace/demo", func(s WireSignal) {
		signalMu.Lock()
		defer signalMu.Unlock()
		signals = append(signals, s)
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		wire := NewJSONLines(providerRead, providerWrite)
		turn := 0
		for {
			raw, err := wire.Read()
			if err != nil {
				return
			}
			var req struct {
				ID     string `json:"id"`
				Method string `json:"method"`
			}
			if json.Unmarshal(raw, &req) != nil {
				return
			}
			var result any
			switch req.Method {
			case "initialize":
				result = map[string]any{"protocolVersion": 1}
			case "session/new":
				result = map[string]string{"sessionId": "session-1"}
			case "session/prompt":
				turn++
				for _, item := range []struct{ session, kind, text string }{
					{"other-session", "agent_message_chunk", "foreign"},
					{"session-1", "agent_thought_chunk", "private reasoning"},
					{"session-1", "agent_message_chunk", "hello "},
					{"session-1", "agent_message_chunk", "world"},
				} {
					_ = wire.Write(map[string]any{
						"jsonrpc": "2.0", "method": "session/update",
						"params": map[string]any{
							"sessionId": item.session,
							"update": map[string]any{
								"sessionUpdate": item.kind,
								"content":       map[string]string{"text": item.text},
							},
						},
					})
				}
				switch turn {
				case 1:
					result = map[string]string{"stopReason": "end_turn"}
				case 2:
					result = map[string]string{"stopReason": "max_tokens"}
				default:
					result = map[string]string{"stopReason": "unknown"}
				}
			default:
				return
			}
			if wire.Write(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result}) != nil {
				return
			}
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := bridge.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer bridge.Stop()
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if err := bridge.PromptACPConversation(cancelled, "cancelled-before-start", "no dispatch", func(ACPConversationEvent) {
		t.Error("cancelled request emitted event")
	}); err == nil {
		t.Fatal("cancelled request accepted")
	}
	for _, tc := range []struct {
		id, outcome string
		fail        bool
	}{{"turn-1", "completed", false}, {"turn-2", "incomplete", false}, {"turn-3", "unverified", true}} {
		var mu sync.Mutex
		var events []ACPConversationEvent
		err := bridge.PromptACPConversation(ctx, tc.id, "test", func(e ACPConversationEvent) {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, e)
		})
		if (err != nil) != tc.fail {
			t.Fatalf("%s: %v", tc.id, err)
		}
		mu.Lock()
		got := append([]ACPConversationEvent(nil), events...)
		mu.Unlock()
		if len(got) != 4 || got[0].Kind != "start" || got[1].Text != "hello " ||
			got[2].Text != "world" || got[3].Kind != "terminal" || got[3].Outcome != tc.outcome {
			t.Fatalf("invalid events: %+v", got)
		}
		signalMu.Lock()
		last := signals[len(signals)-1]
		signalMu.Unlock()
		if tc.outcome != "completed" && last.State == "done" {
			t.Fatalf("false success from native result: %+v", last)
		}
		for i, event := range got {
			if event.TurnID != tc.id || event.SessionID != "session-1" || event.Sequence != uint64(i+1) {
				t.Fatalf("invalid correlation: %+v", event)
			}
		}
	}
	if err := bridge.PromptACPConversation(ctx, "turn-4", "do not replay", func(ACPConversationEvent) {
		t.Error("unsafe session emitted event")
	}); err == nil {
		t.Fatal("ambiguous native outcome did not fence session")
	}
}

func TestACPConversationOutcomeDoesNotInventSuccess(t *testing.T) {
	for reason, want := range map[string]string{
		"": "unverified", "unexpected": "unverified", "end_turn": "completed",
		"cancelled": "cancelled", "max_tokens": "incomplete", "max_turn_requests": "incomplete", "refusal": "incomplete",
	} {
		if got := acpConversationOutcome(reason); got != want {
			t.Fatalf("reason %q = %q, want %q", reason, got, want)
		}
	}
}

func TestACPConversationDropsSealedAndForeignChunks(t *testing.T) {
	var events []ACPConversationEvent
	turn := &ACPConversationTurn{id: "turn-1", observe: func(e ACPConversationEvent) { events = append(events, e) }}
	turn.delta("s", "before start")
	turn.start("s")
	turn.delta("other", "foreign")
	turn.delta("s", "valid")
	turn.finish("cancelled", "cancelled")
	turn.delta("s", "late")
	turn.finish("completed", "end_turn")
	if len(events) != 3 || events[1].Text != "valid" || events[2].Outcome != "cancelled" {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestACPConversationCancelRequiresWrittenMatchingLiveTurn(t *testing.T) {
	var events []ACPConversationEvent
	turn := &ACPConversationTurn{id: "turn-1", observe: func(e ACPConversationEvent) { events = append(events, e) }}
	turn.start("session-1")
	if turn.cancellable("session-1", "turn-1") {
		t.Fatal("cancel admitted before prompt frame was written")
	}
	turn.markWritten()
	if !turn.cancellable("session-1", "turn-1") || turn.cancellable("session-2", "turn-1") ||
		turn.cancellable("session-1", "turn-2") {
		t.Fatal("cancellation correlation invalid")
	}
	turn.finish("cancelled", "cancelled")
	if turn.cancellable("session-1", "turn-1") {
		t.Fatal("terminal turn accepted cancellation")
	}
	if len(events) != 2 || events[1].Outcome != "cancelled" {
		t.Fatalf("unexpected native evidence: %+v", events)
	}
}
