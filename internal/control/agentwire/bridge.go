package agentwire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

// WireSignal is an observation emitted by a provider protocol. A command
// acknowledgement and a complete agent turn are deliberately separate.
type WireSignal struct {
	State         string
	Kind          string
	Summary       string
	InteractionID string
	Options       []PermissionChoice
}

const WireSignalResponseSubmitted = "response_submitted"

type PermissionChoice struct {
	ID   string `json:"option_id"`
	Name string `json:"name"`
}
type permissionWait struct {
	options   map[string]bool
	selected  chan string
	submitted bool
	nativeID  string
	method    string
}

// Bridge adapts bidirectional ACP and Pi's JSONL RPC to one session-scoped
// callback contract. The bridge does not own a terminal, permission policy,
// authentication, or shared Nexus runtime state.
type Bridge struct {
	mode               string
	acp                *ACP
	pi                 *PiRPC
	cwd                string
	sessionID          string
	ctx                context.Context
	cancel             context.CancelFunc
	signals            func(WireSignal)
	output             func(string)
	mu                 sync.Mutex
	pending            map[string]*permissionWait
	next               atomic.Uint64
	busy               bool
	promptID           string
	promptResultSeen   bool
	promptOutcome      string
	conversationTurn   *ACPConversationTurn
	conversationUnsafe bool
	// Serializes correlated cancellation with admission of a new prompt.
	conversationDispatchMu sync.Mutex
	ready              chan struct{}
	failed             chan struct{}
}

func NewBridge(mode string, input interface{ Read([]byte) (int, error) }, output interface{ Write([]byte) (int, error) }, cwd string, signals func(WireSignal), terminalOutput func(string)) (*Bridge, error) {
	if cwd == "" {
		return nil, errors.New("agentwire: workspace required")
	}
	b := &Bridge{mode: mode, cwd: cwd, signals: signals, output: terminalOutput, pending: make(map[string]*permissionWait), ready: make(chan struct{}), failed: make(chan struct{})}
	switch mode {
	case "acp":
		b.acp = NewACP(input, output)
	case "pi_rpc":
		b.pi = NewPiRPC(input, output)
	default:
		return nil, fmt.Errorf("agentwire: unsupported protocol %q", mode)
	}
	return b, nil
}
func (b *Bridge) emit(s WireSignal) {
	if b.signals != nil {
		b.signals(s)
	}
}
func (b *Bridge) print(s string) {
	if b.output != nil && s != "" {
		b.output(s)
	}
}

// Start must be called after the child process is running. ACP initialization
// is bounded by the caller's context; Pi has no initialization handshake.
func (b *Bridge) Start(ctx context.Context) error {
	b.ctx, b.cancel = context.WithCancel(ctx)
	if b.acp != nil {
		b.acp.OnRequest(b.request)
		b.acp.OnNotification(b.notification)
		go func() {
			if err := b.acp.Pump(b.ctx); err != nil && b.ctx.Err() == nil {
				b.emit(WireSignal{State: "error", Summary: "ACP stream terminated"})
			}
		}()
		handshake, cancelHandshake := context.WithTimeout(b.ctx, 20*time.Second)
		defer cancelHandshake()
		reply, err := b.acp.Initialize(handshake, 1)
		if err != nil {
			b.cancel()
			close(b.failed)
			return fmt.Errorf("ACP initialize: %w", err)
		}
		if reply.ProtocolVersion != 1 {
			b.cancel()
			close(b.failed)
			return fmt.Errorf("ACP version mismatch %d", reply.ProtocolVersion)
		}
		id, err := b.acp.NewSession(handshake, b.cwd)
		if err != nil {
			b.cancel()
			close(b.failed)
			return fmt.Errorf("ACP new session: %w", err)
		}
		b.mu.Lock()
		b.sessionID = id
		b.mu.Unlock()
	} else {
		b.pi.OnEvent(b.piEvent)
		go func() {
			if err := b.pi.Pump(b.ctx); err != nil && b.ctx.Err() == nil {
				b.emit(WireSignal{State: "error", Summary: "RPC stream terminated"})
			}
		}()
		verify, cancelVerify := context.WithTimeout(b.ctx, 10*time.Second)
		defer cancelVerify()
		var reply json.RawMessage
		if err := b.pi.Command(verify, "get_state", nil, &reply); err != nil {
			b.cancel()
			close(b.failed)
			return fmt.Errorf("pi RPC get_state handshake: %w", err)
		}
		var state struct {
			SessionID string `json:"sessionId"`
		}
		// get_state success without a usable session identity is not a
		// valid handshake. Never advertise READY for a phantom session.
		if err := json.Unmarshal(reply, &state); err != nil {
			b.cancel()
			close(b.failed)
			return errors.New("pi RPC get_state returned malformed session state")
		}
		sessionID := strings.TrimSpace(state.SessionID)
		if sessionID == "" || sessionID != state.SessionID || len(sessionID) > 256 ||
			strings.IndexFunc(sessionID, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
			b.cancel()
			close(b.failed)
			return errors.New("pi RPC get_state returned invalid session identity")
		}
		b.mu.Lock()
		b.sessionID = sessionID
		b.mu.Unlock()
	}
	close(b.ready)
	b.emit(WireSignal{State: "idle", Summary: "Ready for a prompt"})
	return nil
}
func (b *Bridge) SessionID() string { b.mu.Lock(); defer b.mu.Unlock(); return b.sessionID }
func (b *Bridge) Stop() {
	if b.cancel != nil {
		b.cancel()
	}
	b.mu.Lock()
	for _, p := range b.pending {
		select {
		case p.selected <- "":
		default:
		}
	}
	b.mu.Unlock()
	time.Sleep(10 * time.Millisecond)
	if b.acp != nil {
		b.acp.Close()
	}
	if b.pi != nil {
		b.pi.Close()
	}
}

func (b *Bridge) Prompt(ctx context.Context, text string) error {
	return b.prompt(ctx, text, nil)
}

func (b *Bridge) prompt(ctx context.Context, text string, turn *ACPConversationTurn) error {
	select {
	case <-b.ready:
	case <-ctx.Done():
		return ctx.Err()
	case <-b.failed:
		return errors.New("agent protocol handshake failed")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("empty prompt")
	}
	if turn != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if !b.conversationDispatchMu.TryLock() {
		return errors.New("provider conversation control busy")
	}
	b.mu.Lock()
	if b.busy {
		b.mu.Unlock()
		b.conversationDispatchMu.Unlock()
		return errors.New("provider turn already running")
	}
	if b.conversationUnsafe {
		b.mu.Unlock()
		b.conversationDispatchMu.Unlock()
		return errors.New("ACP session requires reconciliation before another prompt")
	}
	b.busy = true
	b.promptID = ""
	b.promptResultSeen = false
	b.promptOutcome = ""
	id := b.sessionID
	b.conversationTurn = turn
	b.mu.Unlock()
	b.conversationDispatchMu.Unlock()
	if turn != nil {
		turn.start(id)
	}
	defer func() {
		if b.acp != nil {
			b.mu.Lock()
			b.conversationTurn = nil
			b.busy = false
			b.mu.Unlock()
		}
	}()
	b.emit(WireSignal{State: "working", Summary: "Agent is working"})
	if b.acp != nil {
		var written func()
		if turn != nil {
			written = turn.markWritten
		}
		result, err := b.acp.prompt(ctx, id, text, written)
		if err != nil {
			if turn != nil {
				b.markConversationUnsafe()
				turn.finish("unverified", "")
			}
			b.emit(WireSignal{State: "error", Summary: "Agent prompt failed"})
			return err
		}
		var response struct {
			StopReason string `json:"stopReason"`
		}
		decodeErr := json.Unmarshal(result, &response)
		if turn != nil {
			state := acpConversationOutcome(response.StopReason)
			if decodeErr != nil || state == "unverified" {
				b.markConversationUnsafe()
				turn.finish("unverified", "")
				b.emit(WireSignal{State: "error", Summary: "Unverified ACP turn outcome"})
				return errors.New("unverified ACP turn outcome")
			}
			turn.finish(state, response.StopReason)
			switch state {
			case "completed":
				b.emit(WireSignal{State: "done", Kind: "prompt_result", Summary: "Agent turn finished"})
			case "cancelled":
				b.emit(WireSignal{State: "cancelled", Kind: "prompt_result", Summary: "Agent turn cancelled"})
			case "incomplete":
				b.emit(WireSignal{State: "error", Kind: "prompt_result", Summary: "Agent turn ended incomplete"})
			}
			return nil
		}
		switch response.StopReason {
		case "cancelled":
			b.emit(WireSignal{State: "cancelled", Summary: "Agent turn cancelled"})
		case "":
			b.emit(WireSignal{State: "idle", Summary: "Agent response received"})
		default:
			b.emit(WireSignal{State: "done", Summary: "Agent turn finished"})
		}
		return nil
	}
	// RPC acknowledges admission, not a completed provider turn. The
	// outbound command ID must be recorded before the provider can reply.
	var reply json.RawMessage
	if err := b.pi.command(ctx, "prompt", map[string]any{"message": text}, &reply, func(requestID string) {
		b.mu.Lock()
		b.promptID = requestID
		b.mu.Unlock()
	}); err != nil {
		b.mu.Lock()
		b.busy = false
		b.promptID = ""
		b.promptOutcome = ""
		b.promptResultSeen = false
		b.mu.Unlock()
		b.emit(WireSignal{State: "error", Summary: "Agent prompt rejected"})
		return err
	}
	var accepted struct {
		Disposition  string `json:"disposition"`
		AgentInvoked *bool  `json:"agentInvoked"`
	}
	_ = json.Unmarshal(reply, &accepted)
	// A local command can complete without invoking a provider turn.
	// Do not leave the session stuck busy when no settled event will follow.
	if accepted.Disposition == "handled" || (accepted.AgentInvoked != nil && !*accepted.AgentInvoked) {
		b.mu.Lock()
		wasBusy := b.busy
		b.busy = false
		b.promptID = ""
		b.promptResultSeen = false
		b.promptOutcome = ""
		b.mu.Unlock()
		if wasBusy {
			b.emit(WireSignal{State: "idle", Summary: "Prompt handled without starting a run"})
		}
	}
	return nil
}
func (b *Bridge) request(ctx context.Context, method string, raw json.RawMessage) (any, error) {
	if method != "session/request_permission" {
		return nil, errors.New("ACP operation denied")
	}
	var req struct {
		SessionID string `json:"sessionId"`
		Title     string `json:"title"`
		Options   []struct {
			OptionID string `json:"optionId"`
			Name     string `json:"name"`
		} `json:"options"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, err
	}
	b.mu.Lock()
	if req.SessionID == "" || req.SessionID != b.sessionID || len(req.Options) == 0 {
		b.mu.Unlock()
		return nil, errors.New("unauthorized permission request")
	}
	id := fmt.Sprintf("req-%d", b.next.Add(1))
	p := &permissionWait{options: make(map[string]bool), selected: make(chan string, 1)}
	choices := make([]PermissionChoice, 0, len(req.Options))
	for _, o := range req.Options {
		if !validOptionID(o.OptionID) || len(choices) >= 32 {
			continue
		}
		p.options[o.OptionID] = true
		choices = append(choices, PermissionChoice{ID: o.OptionID, Name: safeOptionName(o.Name, o.OptionID)})
	}
	if len(choices) == 0 {
		b.mu.Unlock()
		return nil, errors.New("no permission choices")
	}
	b.pending[id] = p
	b.mu.Unlock()
	defer func() { b.mu.Lock(); delete(b.pending, id); b.mu.Unlock() }()
	summary := strings.TrimSpace(req.Title)
	if summary == "" {
		summary = "The agent requests permission"
	}
	b.emit(WireSignal{State: "blocked", Kind: "permission", Summary: summary, InteractionID: id, Options: choices})
	b.print("Permission " + id + ": " + summary + "\n")
	for _, c := range choices {
		b.print("  " + c.ID + " — " + c.Name + "\n")
	}
	b.print("Use /permit " + id + " <option-id> to answer.\n")
	select {
	case option := <-p.selected:
		if option == "" {
			return map[string]any{"outcome": map[string]string{"outcome": "cancelled"}}, nil
		}
		b.emit(WireSignal{
			State: "working", Kind: WireSignalResponseSubmitted, Summary: "",
			InteractionID: id,
		})
		return map[string]any{"outcome": map[string]string{"outcome": "selected", "optionId": option}}, nil
	case <-ctx.Done():
		return map[string]any{"outcome": map[string]string{"outcome": "cancelled"}}, nil
	}
}

// Choose is an explicit, correlated action; raw y/Enter is never an approval.
// CancelTurn forwards a scoped cancellation; it does not terminate the host.
func (b *Bridge) CancelTurn(ctx context.Context) error {
	if b.acp != nil {
		id := b.SessionID()
		if id == "" {
			return errors.New("no ACP session to cancel")
		}
		return b.acp.Cancel(id)
	}
	if b.pi != nil {
		return b.pi.Command(ctx, "abort", nil, nil)
	}
	return errors.New("agent protocol not initialized")
}
func (b *Bridge) Choose(interactionID, option string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.pending[interactionID]
	if p == nil {
		return errors.New("stale or unknown permission request")
	}
	if !p.options[option] {
		return errors.New("invalid permission option")
	}
	if p.submitted {
		return errors.New("permission already submitted")
	}
	p.submitted = true
	p.selected <- option
	return nil
}
func (b *Bridge) notification(method string, raw json.RawMessage) {
	if method != "session/update" {
		return
	}
	var p struct {
		SessionID string `json:"sessionId"`
		Update    struct {
			Kind    string `json:"sessionUpdate"`
			Content struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"update"`
	}
	if json.Unmarshal(raw, &p) != nil {
		return
	}
	if p.SessionID != b.SessionID() {
		return
	}
	switch p.Update.Kind {
	case "agent_message_chunk":
		if p.Update.Content.Text != "" {
			b.mu.Lock()
			turn := b.conversationTurn
			b.mu.Unlock()
			if turn != nil {
				turn.delta(p.SessionID, p.Update.Content.Text)
			}
			b.print(p.Update.Content.Text)
		}
	case "tool_call", "tool_call_update":
		b.emit(WireSignal{State: "working", Summary: "Agent is using tools"})
	}
}

// ReplyText handles free-text Pi extension dialogs. It is deliberately
// distinct from permission-option selection and validates the request type.
func (b *Bridge) ReplyText(interactionID, text string) error {
	if len(text) > 4096 {
		return errors.New("response exceeds 4096 bytes")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.pending[interactionID]
	if p == nil || p.method != "input" && p.method != "editor" {
		return errors.New("unknown or non-text dialog")
	}
	if p.submitted {
		return errors.New("response already submitted")
	}
	p.submitted = true
	p.selected <- text
	return nil
}
func (b *Bridge) handlePiUI(raw json.RawMessage) {
	var req struct {
		ID      string   `json:"id"`
		Method  string   `json:"method"`
		Title   string   `json:"title"`
		Message string   `json:"message"`
		Options []string `json:"options"`
		Timeout int      `json:"timeout"`
		Secret  bool     `json:"secret"`
	}
	if json.Unmarshal(raw, &req) != nil || len(req.ID) > 128 || req.ID == "" {
		return
	}
	switch req.Method {
	case "select", "confirm", "input", "editor":
	default:
		return
	}
	// OMP's secret flag is only a hint; Nexus's terminal-shaped RPC
	// interface cannot mask or isolate typed answers from attached viewers.
	// Reject the dialog without exposing untrusted titles/messages or
	// registering a reply token that could accept secrets via /answer.
	if req.Secret {
		b.print("Protected input cancelled: this RPC interface cannot mask secrets. Use the provider's secure native login flow.\n")
		if err := b.pi.RespondUI(req.ID, map[string]any{"cancelled": true}); err != nil {
			b.emit(WireSignal{State: "error", Summary: "Protected RPC input cancellation failed"})
		}
		return
	}
	id := fmt.Sprintf("ui-%d", b.next.Add(1))
	p := &permissionWait{options: make(map[string]bool), selected: make(chan string, 1), nativeID: req.ID, method: req.Method}
	choices := []PermissionChoice{}
	if req.Method == "confirm" {
		p.options["yes"] = true
		p.options["no"] = true
		choices = []PermissionChoice{{ID: "yes", Name: "Yes"}, {ID: "no", Name: "No"}}
	} else if req.Method == "select" {
		for _, v := range req.Options {
			if !validOptionID(v) || len(choices) >= 32 {
				continue
			}
			p.options[v] = true
			choices = append(choices, PermissionChoice{ID: v, Name: v})
		}
		if len(choices) == 0 {
			return
		}
	}
	b.mu.Lock()
	b.pending[id] = p
	b.mu.Unlock()
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Agent asks for input"
	}
	b.emit(WireSignal{State: "blocked", Kind: "question", Summary: title, InteractionID: id, Options: choices})
	b.print("Question " + id + ": " + title + "\n")
	if req.Message != "" {
		b.print(req.Message + "\n")
	}
	for _, c := range choices {
		b.print("  " + c.ID + " — " + c.Name + "\n")
	}
	if req.Method == "input" || req.Method == "editor" {
		b.print("Use /answer " + id + " <text> to respond.\n")
	} else {
		b.print("Use /permit " + id + " <option-id> to respond.\n")
	}
	go func() {
		defer func() { b.mu.Lock(); delete(b.pending, id); b.mu.Unlock() }()
		deadline := req.Timeout
		var expiry <-chan time.Time
		if deadline > 0 {
			timer := time.NewTimer(time.Duration(deadline) * time.Millisecond)
			defer timer.Stop()
			expiry = timer.C
		}
		select {
		case value := <-p.selected:
			if value == "" {
				_ = b.pi.RespondUI(req.ID, map[string]any{"cancelled": true})
				return
			}
			var response map[string]any
			if req.Method == "confirm" {
				response = map[string]any{"confirmed": value == "yes"}
			} else {
				response = map[string]any{"value": value}
			}
			if err := b.pi.RespondUI(req.ID, response); err != nil {
				b.emit(WireSignal{State: "error", Summary: "Provider interaction response failed"})
				return
			}
			b.emit(WireSignal{
				State: "working", Kind: WireSignalResponseSubmitted, InteractionID: id,
			})
		case <-expiry: // Pi itself expires dialogs; do not send a late reply.
		case <-b.ctx.Done():
			_ = b.pi.RespondUI(req.ID, map[string]any{"cancelled": true})
		}
	}()
}

func validOptionID(value string) bool {
	if value == "" || len(value) > 200 {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func safeOptionName(value, fallback string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	value = strings.TrimSpace(value)
	if value == "" {
		value = fallback
	}
	runes := []rune(value)
	if len(runes) > 320 {
		value = string(runes[:320])
	}
	return value
}

// piPromptResultSignal preserves a verified provider result without copying
// provider error text (which may contain local paths or credentials).
func piPromptResultSignal(status string) WireSignal {
	switch status {
	case "error":
		return WireSignal{State: "error", Kind: "prompt_result", Summary: "Provider prompt failed"}
	case "aborted":
		return WireSignal{State: "cancelled", Kind: "prompt_result", Summary: "Provider prompt aborted"}
	default:
		return WireSignal{State: "done", Kind: "prompt_result", Summary: "Agent session settled"}
	}
}

func (b *Bridge) piEvent(kind string, raw json.RawMessage) {
	switch kind {
	case "extension_ui_request":
		b.handlePiUI(raw)
	case "agent_start":
		b.emit(WireSignal{State: "working", Summary: "Agent started"})
	case "prompt_result":
		var result struct {
			ID             string `json:"id"`
			AgentInvoked   *bool  `json:"agentInvoked"`
			Status         string `json:"status"`
			SessionSettled *bool  `json:"sessionSettled"`
		}
		if json.Unmarshal(raw, &result) != nil || result.ID == "" ||
			result.AgentInvoked == nil || result.SessionSettled == nil {
			return
		}
		switch result.Status {
		case "completed", "error", "aborted":
		default:
			return
		}
		b.mu.Lock()
		// RPC prompt_result must match the ID of the one admitted prompt.
		// A stale/foreign/duplicate result cannot change another turn.
		if !b.busy || b.promptID != result.ID || b.promptResultSeen {
			b.mu.Unlock()
			return
		}
		b.promptResultSeen = true
		b.promptOutcome = result.Status
		terminal := !*result.AgentInvoked || *result.SessionSettled
		if terminal {
			b.busy = false
			b.promptID = ""
			b.promptResultSeen = false
			b.promptOutcome = ""
		}
		b.mu.Unlock()
		if terminal {
			if result.Status == "completed" && !*result.AgentInvoked {
				b.emit(WireSignal{State: "idle", Kind: "prompt_result", Summary: "Prompt completed locally"})
			} else {
				b.emit(piPromptResultSignal(result.Status))
			}
		}
	case "session_settled", "agent_settled":
		// The OMP session is quiescent after background follow-ups. A
		// correlated prompt_result is still required to claim outcome.
		// Legacy Pi reports agent_settled directly.
		b.mu.Lock()
		wasBusy := b.busy
		status := b.promptOutcome
		verified := b.promptResultSeen
		b.busy = false
		b.promptID = ""
		b.promptOutcome = ""
		b.promptResultSeen = false
		b.mu.Unlock()
		if wasBusy {
			if verified {
				b.emit(piPromptResultSignal(status))
			} else if kind == "agent_settled" {
				b.emit(WireSignal{State: "done", Summary: "Legacy Pi agent settled"})
			} else {
				b.emit(WireSignal{State: "idle", Summary: "Session settled; prompt outcome unverified"})
			}
		}
	case "agent_end": // Yield is not settlement; async jobs may resume work.
	case "message_update":
		var data struct {
			AssistantMessageEvent struct {
				Type  string `json:"type"`
				Delta string `json:"delta"`
			} `json:"assistantMessageEvent"`
		}
		if json.Unmarshal(raw, &data) == nil && data.AssistantMessageEvent.Type == "text_delta" {
			b.print(data.AssistantMessageEvent.Delta)
		}
	}
}
