package agentwire

import (
	"context"
	"errors"
	"regexp"
	"sync"
)

var conversationTurnID = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)

// ACPConversationEvent carries native message chunks and terminal evidence.
// The local turn ID belongs to the host; ACP v1 updates are session-scoped,
// not independently correlated by a native turn ID. Only one turn is
// admitted at a time. Text is untrusted provider output: the host must
// redact before persistence or remote delivery.
type ACPConversationEvent struct {
	TurnID    string `json:"turn_id"`
	SessionID string `json:"session_id"`
	Sequence  uint64 `json:"sequence"`
	Kind      string `json:"kind"`
	Text      string `json:"text,omitempty"`
	Outcome   string `json:"outcome,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// ACPConversationTurn serializes the callback and seals the stream on its
// terminal event. The observer must be bounded and return promptly; it must
// not call back into the bridge. It is not a second reader of provider stdout.
type ACPConversationTurn struct {
	mu        sync.Mutex
	id        string
	sessionID string
	sequence  uint64
	closed    bool
	written   bool
	observe   func(ACPConversationEvent)
}

func (t *ACPConversationTurn) send(kind, text, outcome, reason string) {
	t.sequence++
	t.observe(ACPConversationEvent{
		TurnID: t.id, SessionID: t.sessionID, Sequence: t.sequence,
		Kind: kind, Text: text, Outcome: outcome, Reason: reason,
	})
}

func (t *ACPConversationTurn) start(sessionID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sessionID = sessionID
	t.send("start", "", "", "")
}

func (t *ACPConversationTurn) markWritten() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.written = true
}

func (t *ACPConversationTurn) cancellable(sessionID, turnID string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.id == turnID && t.sessionID == sessionID && t.written && !t.closed
}

func (t *ACPConversationTurn) delta(sessionID, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.sessionID == "" || t.sessionID != sessionID || text == "" {
		return
	}
	t.send("text_delta", text, "", "")
}

func (t *ACPConversationTurn) finish(outcome, reason string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	t.closed = true
	t.send("terminal", "", outcome, reason)
}

func acpConversationOutcome(reason string) string {
	switch reason {
	case "end_turn":
		return "completed"
	case "cancelled":
		return "cancelled"
	case "max_tokens", "max_turn_requests", "refusal":
		return "incomplete"
	default:
		return "unverified"
	}
}

func (b *Bridge) markConversationUnsafe() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.conversationUnsafe = true
}

// PromptACPConversation runs one typed turn through the existing ACP reader.
// This is a transport primitive, NOT a permission or Maestro admission
// boundary. Only a host with verified account, workspace and Maestro
// admission may use it. No HTTP route exposes this method yet.
// On ambiguous failure the native session is fenced against further prompts;
// callers must reconcile/replace it rather than replay an uncertain turn.
func (b *Bridge) PromptACPConversation(ctx context.Context, turnID, prompt string, observe func(ACPConversationEvent)) error {
	if b == nil || b.acp == nil || observe == nil || !conversationTurnID.MatchString(turnID) {
		return errors.New("invalid ACP conversation turn")
	}
	return b.prompt(ctx, prompt, &ACPConversationTurn{id: turnID, observe: observe})
}

// CancelACPConversation sends native cancellation for one exact dispatched
// turn. It does not synthesize completion; session/prompt remains authoritative.
// Serialize against new prompt admission so a delayed cancel cannot hit the
// next turn of the same native ACP session.
func (b *Bridge) CancelACPConversation(sessionID, turnID string) error {
	if b == nil || b.acp == nil || sessionID == "" || !conversationTurnID.MatchString(turnID) {
		return errors.New("invalid ACP conversation cancellation")
	}
	if !b.conversationDispatchMu.TryLock() {
		return errors.New("ACP conversation control busy")
	}
	defer b.conversationDispatchMu.Unlock()
	b.mu.Lock()
	turn := b.conversationTurn
	active := b.busy && b.sessionID == sessionID && turn != nil
	b.mu.Unlock()
	if !active || !turn.cancellable(sessionID, turnID) {
		return errors.New("ACP conversation turn not cancellable")
	}
	return b.acp.Cancel(sessionID)
}
