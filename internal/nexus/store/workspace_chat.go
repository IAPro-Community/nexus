package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

const workspaceChatResponseLimit = 256 * 1024
const workspaceChatHistoryLimit = 100

var (
	ErrWorkspaceChatConflict = errors.New("workspace chat turn already reserved or unresolved")
	ErrWorkspaceChatInvalid  = errors.New("invalid workspace chat record")
	workspaceChatID          = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)
)

// WorkspaceChatSession is local operational history. Semantic memory and
// orchestration remain exclusively with Maestro.
type WorkspaceChatSession struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Title     string `json:"title"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type WorkspaceChatTurn struct {
	Sequence        int64  `json:"sequence"`
	SessionID       string `json:"session_id"`
	TurnID          string `json:"turn_id"`
	Provider        string `json:"provider"`
	AccountID       string `json:"account_id"`
	RuntimeID       string `json:"runtime_id"`
	NativeSessionID string `json:"native_session_id"`
	PromptDigest    string `json:"prompt_digest"`
	Prompt          string `json:"prompt"`
	PreparedJSON    string `json:"prepared_json"`
	Response        string `json:"response"`
	Outcome         string `json:"outcome"`
	StopReason      string `json:"stop_reason"`
	CreatedAt       int64  `json:"created_at"`
	FinishedAt      int64  `json:"finished_at"`
}

type WorkspaceChatBinding struct {
	AccountID       string
	RuntimeID       string
	NativeSessionID string
}

func (s *Store) CreateWorkspaceChat(ctx context.Context, projectID, title string) (WorkspaceChatSession, error) {
	title = strings.TrimSpace(title)
	if !workspaceChatID.MatchString(projectID) || title == "" || len(title) > 256 || !utf8.ValidString(title) {
		return WorkspaceChatSession{}, ErrWorkspaceChatInvalid
	}
	now := time.Now().UnixMilli()
	chat := WorkspaceChatSession{
		ID: "chat_" + ids.NewRuntimeID(), ProjectID: projectID, Title: security.Redact(title),
		CreatedAt: now, UpdatedAt: now,
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO workspace_chat_sessions(id,project_id,title,created_at,updated_at)
		SELECT ?,id,?,?,? FROM projects WHERE id=?`, chat.ID, chat.Title, now, now, projectID)
	if err != nil {
		return WorkspaceChatSession{}, err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return WorkspaceChatSession{}, ErrNotFound
	}
	return chat, nil
}

func (s *Store) GetWorkspaceChat(ctx context.Context, projectID, sessionID string) (WorkspaceChatSession, error) {
	var chat WorkspaceChatSession
	err := s.db.QueryRowContext(ctx, `SELECT id,project_id,title,created_at,updated_at
		FROM workspace_chat_sessions WHERE id=? AND project_id=?`, sessionID, projectID).
		Scan(&chat.ID, &chat.ProjectID, &chat.Title, &chat.CreatedAt, &chat.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return WorkspaceChatSession{}, ErrNotFound
	}
	return chat, err
}

func (s *Store) ListWorkspaceChats(ctx context.Context, projectID string) ([]WorkspaceChatSession, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,project_id,title,created_at,updated_at
		FROM workspace_chat_sessions WHERE project_id=? ORDER BY updated_at DESC,id LIMIT 100`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]WorkspaceChatSession, 0)
	for rows.Next() {
		var chat WorkspaceChatSession
		if err := rows.Scan(&chat.ID, &chat.ProjectID, &chat.Title, &chat.CreatedAt, &chat.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, chat)
	}
	return out, rows.Err()
}

// ReserveWorkspaceChatTurn records the exact prepared prompt and binding before
// any provider side effect. A duplicate ID is never permission to send again.
// Only trusted host code may call this after verifying Maestro harness and
// account/runtime ownership. Preparation is advisory, not dispatch authority.
// Initially only the project's canonical root is accepted; worktree support
// requires a separately verified binding. No recovery path auto-replays pending.
func (s *Store) ReserveWorkspaceChatTurn(ctx context.Context, projectID string, request maestro.TurnRequest, prepared maestro.PreparedTurn, binding WorkspaceChatBinding) error {
	if err := prepared.ValidateFor(request); err != nil {
		return ErrWorkspaceChatInvalid
	}
	if !workspaceChatID.MatchString(projectID) || !workspaceChatID.MatchString(binding.AccountID) ||
		!workspaceChatID.MatchString(binding.RuntimeID) || !workspaceChatID.MatchString(binding.NativeSessionID) ||
		!utf8.ValidString(request.Prompt) {
		return ErrWorkspaceChatInvalid
	}
	encoded, err := json.Marshal(prepared)
	if err != nil {
		return ErrWorkspaceChatInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var canonical string
	err = tx.QueryRowContext(ctx, `SELECT p.canonical_path FROM workspace_chat_sessions c
		JOIN projects p ON p.id=c.project_id WHERE c.id=? AND c.project_id=?`, request.SessionID, projectID).Scan(&canonical)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if canonical != request.CWD {
		return ErrWorkspaceChatInvalid
	}
	now := time.Now().UnixMilli()
	res, err := tx.ExecContext(ctx, `INSERT INTO workspace_chat_turns
		(session_id,turn_id,provider,account_id,runtime_id,native_session_id,prompt_digest,prompt,prepared_json,outcome,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,'pending',?) ON CONFLICT DO NOTHING`,
		request.SessionID, request.TurnID, request.Provider, binding.AccountID, binding.RuntimeID,
		binding.NativeSessionID, prepared.PromptDigest, security.Redact(request.Prompt), string(encoded), now)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrWorkspaceChatConflict
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workspace_chat_sessions SET updated_at=? WHERE id=?`, now, request.SessionID); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateWorkspaceChatProgress stores a provisional snapshot of the assembled
// response, never raw provider fragments. The exact binding and pending CAS
// prevent foreign or late writes. Terminal evidence is written separately.
func (s *Store) UpdateWorkspaceChatProgress(ctx context.Context, projectID, sessionID, turnID string, binding WorkspaceChatBinding, response string) error {
	if len(response) > workspaceChatResponseLimit || !utf8.ValidString(response) {
		return ErrWorkspaceChatInvalid
	}
	res, err := s.db.ExecContext(ctx, `UPDATE workspace_chat_turns SET response=?
		WHERE session_id=? AND turn_id=? AND account_id=? AND runtime_id=? AND native_session_id=? AND outcome='pending'
		AND EXISTS(SELECT 1 FROM workspace_chat_sessions WHERE id=? AND project_id=?)`,
		security.Redact(response), sessionID, turnID, binding.AccountID, binding.RuntimeID,
		binding.NativeSessionID, sessionID, projectID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrWorkspaceChatConflict
	}
	return nil
}

// FinishWorkspaceChatTurn is a compare-and-set from pending and accepts only
// recognized ACP outcome/reason pairs. Never infer success from disconnect.
// Redact the assembled response, not individual deltas (a token can span them).
// The result is a bounded transcript; native tool output is not persisted here.
func (s *Store) FinishWorkspaceChatTurn(ctx context.Context, projectID, sessionID, turnID string, binding WorkspaceChatBinding, response, outcome, reason string) error {
	if !validWorkspaceChatOutcome(outcome, reason) || len(response) > workspaceChatResponseLimit || !utf8.ValidString(response) {
		return ErrWorkspaceChatInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	res, err := tx.ExecContext(ctx, `UPDATE workspace_chat_turns SET response=?,outcome=?,stop_reason=?,finished_at=?
		WHERE session_id=? AND turn_id=? AND account_id=? AND runtime_id=? AND native_session_id=? AND outcome='pending'
		AND EXISTS(SELECT 1 FROM workspace_chat_sessions WHERE id=? AND project_id=?)`,
		security.Redact(response), outcome, reason, now, sessionID, turnID, binding.AccountID, binding.RuntimeID,
		binding.NativeSessionID, sessionID, projectID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrWorkspaceChatConflict
	}
	if _, err := tx.ExecContext(ctx, `UPDATE workspace_chat_sessions SET updated_at=? WHERE id=?`, now, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

func validWorkspaceChatOutcome(outcome, reason string) bool {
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

// ListWorkspaceChatTurns returns chronological pages scoped to the project.
// Pending/unverified records survive restart and stay fenced until explicit
// recovery; absence of a live process cannot turn them into completed turns.
func (s *Store) ListWorkspaceChatTurns(ctx context.Context, projectID, sessionID string, after int64) ([]WorkspaceChatTurn, error) {
	if after < 0 {
		return nil, ErrWorkspaceChatInvalid
	}
	if _, err := s.GetWorkspaceChat(ctx, projectID, sessionID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT t.seq,t.session_id,t.turn_id,t.provider,t.account_id,t.runtime_id,t.native_session_id,
		t.prompt_digest,t.prompt,t.prepared_json,t.response,t.outcome,t.stop_reason,t.created_at,t.finished_at
		FROM workspace_chat_turns t JOIN workspace_chat_sessions c ON c.id=t.session_id
		WHERE c.project_id=? AND t.session_id=? AND t.seq>? ORDER BY t.seq LIMIT ?`, projectID, sessionID, after, workspaceChatHistoryLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]WorkspaceChatTurn, 0)
	for rows.Next() {
		var v WorkspaceChatTurn
		if err := rows.Scan(&v.Sequence, &v.SessionID, &v.TurnID, &v.Provider, &v.AccountID, &v.RuntimeID,
			&v.NativeSessionID, &v.PromptDigest, &v.Prompt, &v.PreparedJSON, &v.Response, &v.Outcome,
			&v.StopReason, &v.CreatedAt, &v.FinishedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

const workspaceChatTurnColumns = `t.seq,t.session_id,t.turn_id,t.provider,t.account_id,t.runtime_id,t.native_session_id,
	t.prompt_digest,t.prompt,t.prepared_json,t.response,t.outcome,t.stop_reason,t.created_at,t.finished_at`

func scanWorkspaceChatTurn(row *sql.Row) (WorkspaceChatTurn, error) {
	var v WorkspaceChatTurn
	err := row.Scan(&v.Sequence, &v.SessionID, &v.TurnID, &v.Provider, &v.AccountID, &v.RuntimeID,
		&v.NativeSessionID, &v.PromptDigest, &v.Prompt, &v.PreparedJSON, &v.Response, &v.Outcome,
		&v.StopReason, &v.CreatedAt, &v.FinishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return WorkspaceChatTurn{}, ErrNotFound
	}
	return v, err
}

// GetWorkspaceChatTurn reads a single durable turn, including pending state.
// The caller must not interpret a missing row after a lost ACK as safe retry.
func (s *Store) GetWorkspaceChatTurn(ctx context.Context, projectID, sessionID, turnID string) (WorkspaceChatTurn, error) {
	return scanWorkspaceChatTurn(s.db.QueryRowContext(ctx, `SELECT `+workspaceChatTurnColumns+`
		FROM workspace_chat_turns t JOIN workspace_chat_sessions c ON c.id=t.session_id
		WHERE c.project_id=? AND t.session_id=? AND t.turn_id=?`, projectID, sessionID, turnID))
}

func (s *Store) LatestWorkspaceChatTurn(ctx context.Context, projectID, sessionID string) (WorkspaceChatTurn, error) {
	return scanWorkspaceChatTurn(s.db.QueryRowContext(ctx, `SELECT `+workspaceChatTurnColumns+`
		FROM workspace_chat_turns t JOIN workspace_chat_sessions c ON c.id=t.session_id
		WHERE c.project_id=? AND t.session_id=? ORDER BY t.seq DESC LIMIT 1`, projectID, sessionID))
}
