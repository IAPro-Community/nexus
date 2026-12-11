// Package workspacechat connects the existing Maestro preparation, operational
// ledger and provider transport. It does not own provider processes, semantic
// memory, skill routing or continuation.
package workspacechat

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/agentwire"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const maxResponseBytes = 256 * 1024

var (
	ErrAdmission  = errors.New("workspace chat runtime admission unavailable")
	ErrUnverified = errors.New("workspace chat native turn outcome unverified")
	ErrMaestroPreparation = errors.New("workspace chat Maestro preparation unavailable or invalid")
	ErrMaestroBudget = errors.New("workspace chat Maestro context budget exceeded")
)

// NativeRuntime must be supplied by the trusted runtime controller, not the
// browser. Verify must prove exact project/workspace, eligible account,
// runtime generation, native session, and a dedicated ready transport in the
// isolated provider environment. Prompt must revalidate the binding at the
// native dispatch boundary and serialize with any other runtime input.
// The native dispatch must also validate and apply the exact durable Maestro
// preparation; transport readiness alone is not dispatch authority.
type NativeRuntime interface {
	Verify(context.Context, string, maestro.TurnRequest) (store.WorkspaceChatBinding, error)
	Prompt(context.Context, store.WorkspaceChatBinding, string, string, func(agentwire.ACPConversationEvent)) error
}

type PrepareFunc func(context.Context, maestro.TurnRequest) (maestro.PreparedTurn, error)

type prepareFunc = PrepareFunc

// Execute performs one turn, with the external Maestro CLI as the only
// preparation authority. No retries, provider fallback or other dispatch
// path. This internal function is not a browser route. NativeRuntime still
// is wired through SessionHost; authenticated provider certification remains pending.
func Execute(ctx context.Context, ledger *store.Store, projectID string, request maestro.TurnRequest, runtime NativeRuntime, prepare PrepareFunc, onReserved func()) error {
	return executeReserved(ctx, ledger, projectID, request, runtime, prepare, onReserved)
}

func execute(ctx context.Context, ledger *store.Store, projectID string, request maestro.TurnRequest, runtime NativeRuntime, prepare prepareFunc) error {
	return executeReserved(ctx, ledger, projectID, request, runtime, prepare, nil)
}

func executeReserved(ctx context.Context, ledger *store.Store, projectID string, request maestro.TurnRequest, runtime NativeRuntime, prepare PrepareFunc, onReserved func()) error {
	if ledger == nil || runtime == nil || prepare == nil || request.Provider != "opencode" {
		return ErrAdmission
	}
	if err := request.Validate(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	project, err := ledger.GetProject(projectID)
	if err != nil {
		return err
	}
	if project.CanonicalPath != request.CWD {
		return ErrAdmission
	}
	if _, err := ledger.GetWorkspaceChat(ctx, projectID, request.SessionID); err != nil {
		return err
	}
	binding, err := runtime.Verify(ctx, projectID, request)
	if err != nil || binding.AccountID == "" || binding.RuntimeID == "" || binding.NativeSessionID == "" {
		return ErrAdmission
	}
	prepared, err := prepare(ctx, request)
	if err != nil {
		return errors.Join(ErrAdmission, ErrMaestroPreparation)
	}
	if err := prepared.ValidateFor(request); err != nil {
		return errors.Join(ErrAdmission, ErrMaestroPreparation)
	}
	// Reject a route that exceeded Maestro's context estimate rather than
	// silently dispatching an over-budget turn. The UI can ask for a smaller
	// prompt/context later; do not invent a second budget policy.
	if prepared.EstimatedContextOverBudget {
		return errors.Join(ErrAdmission, ErrMaestroBudget)
	}
	current, err := runtime.Verify(ctx, projectID, request)
	if err != nil || current != binding {
		return ErrAdmission
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ledger.ReserveWorkspaceChatTurn(ctx, projectID, request, prepared, binding); err != nil {
		return err
	}

	if onReserved != nil {
		onReserved()
	}

	// After reservation a failure is uncertain until native evidence proves
	// otherwise. Persist the terminal state even if the client disconnects.
	capture := &turnCapture{turnID: request.TurnID, nativeSessionID: binding.NativeSessionID}
	// Snapshot writes run outside the native event reader. The existing exact-turn
	// polling endpoint exposes only persisted, redacted progress.
	progressCtx, stopProgress := context.WithCancel(ctx)
	progressDone := make(chan struct{})
	go func() {
		defer close(progressDone)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		last := ""
		for {
			select {
			case <-progressCtx.Done():
				return
			case <-ticker.C:
				preview := capture.preview()
				if preview == "" || preview == last {
					continue
				}
				writeCtx, cancelWrite := context.WithTimeout(progressCtx, time.Second)
				err := ledger.UpdateWorkspaceChatProgress(writeCtx, projectID, request.SessionID, request.TurnID, binding, preview)
				cancelWrite()
				if err == nil {
					last = preview
				}
			}
		}
	}()
	// Stop and join before terminal CAS: no progress can overwrite a final result.
	runErr := runtime.Prompt(ctx, binding, request.TurnID, request.Prompt, capture.observe)
	stopProgress()
	<-progressDone
	response, outcome, reason := capture.result(runErr)
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := ledger.FinishWorkspaceChatTurn(finalCtx, projectID, request.SessionID, request.TurnID, binding, response, outcome, reason); err != nil {
		// A pending record remains fenced. Never retry the provider because
		// persistence failed after a possible side effect.
		return err
	}
	if outcome == "unverified" {
		return ErrUnverified
	}
	return nil
}

// turnCapture assembles native text before redaction in the existing store.
// Do not stream raw fragments to a remote client: credentials can cross chunk
// boundaries. This bounded capture is not a second reader of provider stdout.
type turnCapture struct {
	mu              sync.Mutex
	turnID          string
	nativeSessionID string
	sequence        uint64
	started         bool
	terminal        bool
	invalid         bool
	text            strings.Builder
	outcome         string
	reason          string
}

func (c *turnCapture) observe(event agentwire.ACPConversationEvent) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.invalid || c.terminal || event.TurnID != c.turnID ||
		event.SessionID != c.nativeSessionID || event.Sequence != c.sequence+1 {
		c.invalid = true
		return
	}
	c.sequence = event.Sequence
	switch event.Kind {
	case "start":
		if c.started || event.Text != "" || event.Outcome != "" || event.Reason != "" {
			c.invalid = true
			return
		}
		c.started = true
	case "text_delta":
		if !c.started || event.Outcome != "" || event.Reason != "" ||
			len(event.Text) > maxResponseBytes-c.text.Len() {
			c.invalid = true
			c.text.Reset()
			return
		}
		c.text.WriteString(event.Text)
	case "terminal":
		if !c.started || event.Text != "" || !nativeOutcome(event.Outcome, event.Reason) {
			c.invalid = true
			return
		}
		c.terminal = true
		c.outcome, c.reason = event.Outcome, event.Reason
	default:
		c.invalid = true
	}
}

func nativeOutcome(outcome, reason string) bool {
	switch outcome {
	case "completed":
		return reason == "end_turn"
	case "cancelled":
		return reason == "cancelled"
	case "incomplete":
		return reason == "max_tokens" || reason == "max_turn_requests" || reason == "refusal"
	case "unverified":
		return reason == ""
	default:
		return false
	}
}

func (c *turnCapture) result(runErr error) (string, string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	response := c.text.String()
	if !utf8.ValidString(response) || c.invalid {
		return "", "unverified", ""
	}
	if runErr != nil || !c.terminal {
		return response, "unverified", ""
	}
	return response, c.outcome, c.reason
}

func (c *turnCapture) preview() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.invalid || c.terminal || !c.started {
		return ""
	}
	return strings.Clone(safePreviewPrefix(c.text.String()))
}
