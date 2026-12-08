package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/agentwire"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/workspacechat"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// Installed by handoff.init using the official external Maestro CLI. No fallback
// to direct provider execution when the dependency is missing.
var PrepareWorkspaceChatTurn workspacechat.PrepareFunc

type chatNativeRuntime struct {
	host        *SessionHost
	projectID   string
	request     maestro.TurnRequest
	generation  int64
	account     model.AccountScope
	ledger      *store.Store
}

func (r *chatNativeRuntime) Verify(ctx context.Context, projectID string, request maestro.TurnRequest) (store.WorkspaceChatBinding, error) {
	sh := r.host
	sh.mu.RLock()
	sess := sh.session
	backend, ok := sh.termBackend.(*structuredBackend)
	sh.mu.RUnlock()
	if !ok || projectID != r.projectID || request != r.request ||
		sess.ProjectID != projectID || sess.Workspace != request.CWD ||
		sess.ProviderID != "opencode" || sess.Labels["nexus.workspace_chat"] != "true" ||
		sess.Labels["nexus.workspace_chat_id"] != request.SessionID ||
		sess.ProviderGeneration == 0 || sess.ProviderGeneration != r.generation ||
		sess.AccountScope != r.account || !r.account.Verifiable() ||
		sess.State != registry.StateRunning {
		return store.WorkspaceChatBinding{}, workspacechat.ErrAdmission
	}
	backend.mu.Lock()
	bridge := backend.bridge
	ready := backend.chatOnly && backend.chatReady && backend.started && backend.ctx != nil && backend.ctx.Err() == nil
	backend.mu.Unlock()
	if !ready || bridge == nil || bridge.SessionID() == "" {
		return store.WorkspaceChatBinding{}, workspacechat.ErrAdmission
	}
	// Reuse existing account scope inspection. OpenCode's current adapter
	// identifies configured provider/profile scope, not a verified cloud user.
	// No automatic rotation or claim of cross-account continuity.
	registered, err := profile.Get(sess.ProviderID, sess.ProfileID)
	if err != nil || registered.Disabled {
		return store.WorkspaceChatBinding{}, workspacechat.ErrAdmission
	}
	info, err := profile.GetAccountInfoContext(ctx, sess.ProviderID, sess.ProfileID)
	if err != nil || !info.Authenticated || info.Email == "" || info.Health != model.HealthHealthy ||
		info.AccountScope != r.account {
		return store.WorkspaceChatBinding{}, workspacechat.ErrAdmission
	}
	usage := profile.GetSanitizedUsageSnapshot(sess.ProviderID, sess.ProfileID, info.Email)
	if usage.Status == model.UsageRateLimited {
		return store.WorkspaceChatBinding{}, workspacechat.ErrAdmission
	}
	for _, window := range usage.Windows {
		if (window.RemainingPercent != nil && *window.RemainingPercent <= 0) ||
			(window.Remaining != nil && *window.Remaining <= 0) {
			return store.WorkspaceChatBinding{}, workspacechat.ErrAdmission
		}
	}
	return store.WorkspaceChatBinding{
		AccountID: r.account.AccountID, RuntimeID: sess.RuntimeID, NativeSessionID: bridge.SessionID(),
	}, nil
}

func (r *chatNativeRuntime) Prompt(ctx context.Context, expected store.WorkspaceChatBinding, turnID, prompt string, observe func(agentwire.ACPConversationEvent)) error {
	if turnID != r.request.TurnID || prompt != r.request.Prompt {
		return workspacechat.ErrAdmission
	}
	binding, err := r.Verify(ctx, r.projectID, r.request)
	if err != nil || binding != expected {
		return workspacechat.ErrAdmission
	}
	r.host.mu.RLock()
	backend, ok := r.host.termBackend.(*structuredBackend)
	r.host.mu.RUnlock()
	if !ok {
		return workspacechat.ErrAdmission
	}
	// The native boundary reads the exact durable, pending preparation rather
	// than accepting a route from the browser or reconstructing one locally.
	if r.ledger == nil {
		return workspacechat.ErrAdmission
	}
	turn, err := r.ledger.GetWorkspaceChatTurn(ctx, r.projectID, r.request.SessionID, turnID)
	if err != nil || turn.Outcome != "pending" || turn.AccountID != expected.AccountID ||
		turn.RuntimeID != expected.RuntimeID || turn.NativeSessionID != expected.NativeSessionID {
		return workspacechat.ErrAdmission
	}
	prepared, err := maestro.DecodePrepared([]byte(turn.PreparedJSON), r.request)
	if err != nil || prepared.EstimatedContextOverBudget {
		return workspacechat.ErrAdmission
	}
	return backend.promptWorkspaceChat(ctx, expected.NativeSessionID, r.request, prepared, observe)
}

func parseChatTurn(payload json.RawMessage) (protocol.WorkspaceChatTurnPayload, error) {
	var p protocol.WorkspaceChatTurnPayload
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil {
		return p, workspacechat.ErrAdmission
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return p, workspacechat.ErrAdmission
	}
	if p.ProjectID == "" || p.SessionID == "" || p.TurnID == "" ||
		strings.TrimSpace(p.Prompt) == "" || len(p.Prompt) > protocol.MaxWorkspaceChatPromptBytes {
		return p, workspacechat.ErrAdmission
	}
	return p, nil
}

// Only constant codes cross IPC; underlying CLI errors may contain secrets.
func workspaceChatAdmissionFailure(err error) protocol.Response {
	switch {
	case errors.Is(err, workspacechat.ErrUnverified):
		return protocol.NewErrorResponse("WORKSPACE_CHAT_ADMISSION_UNCERTAIN")
	case errors.Is(err, store.ErrWorkspaceChatConflict):
		return protocol.NewErrorResponse("WORKSPACE_CHAT_TURN_CONFLICT")
	case errors.Is(err, workspacechat.ErrMaestroPreparation):
		return protocol.NewErrorResponse("WORKSPACE_CHAT_MAESTRO_PREPARATION")
	case errors.Is(err, workspacechat.ErrMaestroBudget):
		return protocol.NewErrorResponse("WORKSPACE_CHAT_MAESTRO_BUDGET")
	default:
		return protocol.NewErrorResponse("WORKSPACE_CHAT_ADMISSION_REJECTED")
	}
}

func (sh *SessionHost) handleWorkspaceChatRPC(conn net.Conn, req protocol.Request) {
	resp := protocol.NewErrorResponse("WORKSPACE_CHAT_ADMISSION_REJECTED")
	if req.Version == protocol.ProtocolVersion {
		if payload, err := parseChatTurn(req.Payload); err == nil {
			admission, err := sh.admitWorkspaceChatTurn(payload)
			if err == nil {
				resp, _ = protocol.NewResponse(admission)
			} else {
				resp = workspaceChatAdmissionFailure(err)
			}
		}
	}
	resp.CorrelationID = req.ID
	data, _ := json.Marshal(resp)
	_, _ = conn.Write(append(data, '\n'))
}

// claimWorkspaceChatTurn distinguishes a duplicate in-flight turn from a
// competing turn. A duplicate may already be preparing or reserved, so its
// caller must reconcile the same ID instead of treating it as not dispatched.
func (sh *SessionHost) claimWorkspaceChatTurn(turnID string) error {
	sh.chatTurnMu.Lock()
	defer sh.chatTurnMu.Unlock()
	if turnID == "" {
		return workspacechat.ErrAdmission
	}
	if sh.chatTurnID == turnID {
		return workspacechat.ErrUnverified
	}
	if sh.chatTurnID != "" {
		return store.ErrWorkspaceChatConflict
	}
	sh.chatTurnID = turnID
	return nil
}

func (sh *SessionHost) releaseWorkspaceChatTurn(turnID string) {
	sh.chatTurnMu.Lock()
	defer sh.chatTurnMu.Unlock()
	if sh.chatTurnID == turnID {
		sh.chatTurnID = ""
	}
}

func (sh *SessionHost) admitWorkspaceChatTurn(p protocol.WorkspaceChatTurnPayload) (protocol.WorkspaceChatTurnAdmission, error) {
	prepare := PrepareWorkspaceChatTurn
	if prepare == nil {
		return protocol.WorkspaceChatTurnAdmission{}, workspacechat.ErrAdmission
	}
	sh.mu.RLock()
	sess := sh.session
	backend, ok := sh.termBackend.(*structuredBackend)
	sh.mu.RUnlock()
	if !ok || sess.Labels["nexus.workspace_chat"] != "true" ||
		sess.Labels["nexus.workspace_chat_id"] != p.SessionID ||
		sess.ProjectID != p.ProjectID || sess.ProviderID != "opencode" {
		return protocol.WorkspaceChatTurnAdmission{}, workspacechat.ErrAdmission
	}
	backend.mu.Lock()
	lifetime := backend.ctx
	backend.mu.Unlock()
	if lifetime == nil || lifetime.Err() != nil {
		return protocol.WorkspaceChatTurnAdmission{}, workspacechat.ErrAdmission
	}
	request := maestro.TurnRequest{
		SchemaVersion: maestro.SchemaVersion, TurnID: p.TurnID, SessionID: p.SessionID,
		Provider: "opencode", CWD: sess.Workspace, Prompt: p.Prompt,
	}
	if err := request.Validate(); err != nil {
		return protocol.WorkspaceChatTurnAdmission{}, err
	}
	if err := sh.claimWorkspaceChatTurn(p.TurnID); err != nil {
		return protocol.WorkspaceChatTurnAdmission{}, err
	}
	runtime := &chatNativeRuntime{host: sh, projectID: p.ProjectID, request: request,
		generation: sess.ProviderGeneration, account: sess.AccountScope}
	result := make(chan error, 1)
	// The SessionHost owns turn lifetime. A browser disconnect must not cause
	// another prompt or erase the reservation. The ACK is emitted only after
	// the SQLite transaction commits. A lost ACK requires history inspection.
	go func() {
		defer sh.releaseWorkspaceChatTurn(p.TurnID)
		ctx, cancel := context.WithTimeout(lifetime, 10*time.Minute)
		defer cancel()
		dir, err := config.DataDir()
		if err != nil {
			result <- err
			return
		}
		ledger, err := store.Open(filepath.Join(dir, "nexus.db"))
		if err != nil {
			result <- err
			return
		}
		defer ledger.Close()
		runtime.ledger = ledger
		// An existing transcript can only continue on its original native
		// session. Rehydration / account handoff is a separate Maestro contract.
		latest, err := ledger.LatestWorkspaceChatTurn(ctx, p.ProjectID, p.SessionID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			result <- err
			return
		}
		if err == nil {
			binding, verifyErr := runtime.Verify(ctx, p.ProjectID, request)
			if verifyErr != nil || latest.RuntimeID != binding.RuntimeID ||
				latest.NativeSessionID != binding.NativeSessionID || latest.AccountID != binding.AccountID ||
				latest.Outcome == "pending" || latest.Outcome == "unverified" {
				result <- store.ErrWorkspaceChatConflict
				return
			}
		}
		reserved := false
		err = workspacechat.Execute(ctx, ledger, p.ProjectID, request, runtime, prepare, func() {
			reserved = true
			result <- nil
		})
		if !reserved {
			result <- err
		}
	}()
	timer := time.NewTimer(40 * time.Second)
	defer timer.Stop()
	select {
	case err := <-result:
		if err != nil {
			return protocol.WorkspaceChatTurnAdmission{}, err
		}
		return protocol.WorkspaceChatTurnAdmission{SessionID: p.SessionID, TurnID: p.TurnID, RuntimeID: sess.RuntimeID, Reserved: true}, nil
	case <-timer.C:
		// Preparation may still finish; never report a safe retry.
		return protocol.WorkspaceChatTurnAdmission{}, workspacechat.ErrUnverified
	case <-lifetime.Done():
		return protocol.WorkspaceChatTurnAdmission{}, workspacechat.ErrUnverified
	}
}

func parseChatCancel(raw json.RawMessage) (protocol.WorkspaceChatCancelPayload, error) {
	var p protocol.WorkspaceChatCancelPayload
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, err
	}
	var extra any
	if err := d.Decode(&extra); !errors.Is(err, io.EOF) {
		return p, workspacechat.ErrAdmission
	}
	if p.ProjectID == "" || p.SessionID == "" || p.TurnID == "" ||
		len(p.ProjectID) > 128 || len(p.SessionID) > 128 || len(p.TurnID) > 128 {
		return p, workspacechat.ErrAdmission
	}
	return p, nil
}

func (sh *SessionHost) handleWorkspaceChatCancelRPC(conn net.Conn, req protocol.Request) {
	resp := protocol.NewErrorResponse("WORKSPACE_CHAT_CANCEL_REJECTED")
	if req.Version == protocol.ProtocolVersion {
		if p, err := parseChatCancel(req.Payload); err == nil {
			if err := sh.cancelWorkspaceChatTurn(p); err == nil {
				resp, _ = protocol.NewResponse(map[string]any{"turn_id": p.TurnID, "cancel_requested": true})
			}
		}
	}
	resp.CorrelationID = req.ID
	data, _ := json.Marshal(resp)
	_, _ = conn.Write(append(data, '\n'))
}

func (sh *SessionHost) cancelWorkspaceChatTurn(p protocol.WorkspaceChatCancelPayload) error {
	sh.mu.RLock()
	sess := sh.session
	backend, ok := sh.termBackend.(*structuredBackend)
	sh.mu.RUnlock()
	if !ok || sess.ProjectID != p.ProjectID || sess.ProviderID != "opencode" ||
		sess.Labels["nexus.workspace_chat"] != "true" || sess.Labels["nexus.workspace_chat_id"] != p.SessionID {
		return workspacechat.ErrAdmission
	}
	sh.chatTurnMu.Lock()
	active := sh.chatTurnID == p.TurnID
	sh.chatTurnMu.Unlock()
	if !active {
		return workspacechat.ErrAdmission
	}
	backend.mu.Lock()
	bridge := backend.bridge
	ready := backend.chatOnly && backend.chatReady && backend.started && backend.ctx != nil && backend.ctx.Err() == nil
	backend.mu.Unlock()
	if !ready || bridge == nil {
		return workspacechat.ErrAdmission
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dir, err := config.DataDir()
	if err != nil {
		return err
	}
	ledger, err := store.Open(filepath.Join(dir, "nexus.db"))
	if err != nil {
		return err
	}
	defer ledger.Close()
	turn, err := ledger.GetWorkspaceChatTurn(ctx, p.ProjectID, p.SessionID, p.TurnID)
	if err != nil || turn.Outcome != "pending" || turn.RuntimeID != sess.RuntimeID ||
		turn.AccountID != sess.AccountScope.AccountID || turn.NativeSessionID != bridge.SessionID() {
		return workspacechat.ErrAdmission
	}
	return bridge.CancelACPConversation(turn.NativeSessionID, p.TurnID)
}
