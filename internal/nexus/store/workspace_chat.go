package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/ids"
)

func parseWorkspaceChatTime(raw, field string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("workspace chat %s: %w", field, err)
	}
	return parsed, nil
}

// Workspace chat session states.
const (
	WorkspaceChatReady   = "READY"
	WorkspaceChatBlocked = "BLOCKED"
)

// Workspace chat turn roles.
const (
	WorkspaceChatUser      = "USER"
	WorkspaceChatAssistant = "ASSISTANT"
	WorkspaceChatSystem    = "SYSTEM"
)

// WorkspaceChatSession is one durable, project-scoped chat thread. It shares
// the turn shape with the Composer so the ConversationSurface runtime maps
// events 1:1, but the Composer never reads or writes these rows.
type WorkspaceChatSession struct {
	ID            string `json:"id"`
	ProjectID     string `json:"project_id"`
	Title         string `json:"title"`
	Provider      string `json:"provider"`
	Profile       string `json:"profile,omitempty"`
	Model         string `json:"model,omitempty"`
	ExecutionMode string `json:"execution_mode"`
	// ViaMaestro asks the external Maestro to classify each message first.
	ViaMaestro bool      `json:"via_maestro,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func normalizeWorkspaceChatMode(raw string) (string, error) {
	mode := strings.ToUpper(strings.TrimSpace(raw))
	if mode == "" {
		return "SAFE", nil
	}
	if mode != "SAFE" && mode != "YOLO" {
		return "", fmt.Errorf("execution_mode must be SAFE or YOLO")
	}
	return mode, nil
}

// WorkspaceChatTurn is one append-only conversation entry.
type WorkspaceChatTurn struct {
	ID          string    `json:"id"`
	SessionID   string    `json:"session_id"`
	Sequence    int       `json:"sequence"`
	Role        string    `json:"role"`
	Content     string    `json:"content"`
	Kind        string    `json:"kind,omitempty"`
	PayloadJSON string    `json:"payload_json,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateWorkspaceChatSession inserts a new chat thread for a project.
func (s *Store) CreateWorkspaceChatSession(in WorkspaceChatSession) (*WorkspaceChatSession, error) {
	if _, err := s.GetProject(in.ProjectID); err != nil {
		return nil, fmt.Errorf("workspace chat project: %w", err)
	}
	mode, err := normalizeWorkspaceChatMode(in.ExecutionMode)
	if err != nil {
		return nil, err
	}
	in.ExecutionMode = mode
	in.Provider = strings.TrimSpace(in.Provider)
	in.Profile = strings.TrimSpace(in.Profile)
	in.Model = strings.TrimSpace(in.Model)
	if in.ID == "" {
		in.ID = "wchat_" + ids.NewRuntimeID()
	}
	if in.Status == "" {
		in.Status = WorkspaceChatReady
	}
	now := time.Now().UTC()
	in.CreatedAt, in.UpdatedAt = now, now
	if _, err := s.db.Exec(
		`INSERT INTO workspace_chat_sessions(id,project_id,title,provider,profile,model,execution_mode,via_maestro,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		in.ID, in.ProjectID, in.Title, in.Provider, in.Profile, in.Model, in.ExecutionMode, in.ViaMaestro, in.Status,
		now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	); err != nil {
		return nil, fmt.Errorf("create workspace chat session: %w", err)
	}
	return &in, nil
}

// GetWorkspaceChatSession loads one chat thread.
func (s *Store) GetWorkspaceChatSession(id string) (*WorkspaceChatSession, error) {
	var out WorkspaceChatSession
	var createdAt, updatedAt string
	err := s.db.QueryRow(
		`SELECT id,project_id,title,provider,COALESCE(profile,''),COALESCE(model,''),COALESCE(execution_mode,'SAFE'),via_maestro,status,created_at,updated_at FROM workspace_chat_sessions WHERE id=?`, id,
	).Scan(&out.ID, &out.ProjectID, &out.Title, &out.Provider, &out.Profile, &out.Model, &out.ExecutionMode, &out.ViaMaestro, &out.Status, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get workspace chat session: %w", err)
	}
	if out.ExecutionMode == "" {
		out.ExecutionMode = "SAFE"
	}
	if out.CreatedAt, err = parseWorkspaceChatTime(createdAt, "created_at"); err != nil {
		return nil, err
	}
	if out.UpdatedAt, err = parseWorkspaceChatTime(updatedAt, "updated_at"); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListWorkspaceChatSessions returns the project's chat threads, newest first.
func (s *Store) ListWorkspaceChatSessions(projectID string, limit int) ([]WorkspaceChatSession, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT id,project_id,title,provider,COALESCE(profile,''),COALESCE(model,''),COALESCE(execution_mode,'SAFE'),via_maestro,status,created_at,updated_at FROM workspace_chat_sessions WHERE project_id=? ORDER BY updated_at DESC LIMIT ?`,
		projectID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list workspace chat sessions: %w", err)
	}
	defer rows.Close()
	out := []WorkspaceChatSession{}
	for rows.Next() {
		var item WorkspaceChatSession
		var createdAt, updatedAt string
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Title, &item.Provider, &item.Profile, &item.Model, &item.ExecutionMode, &item.ViaMaestro, &item.Status, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan workspace chat session: %w", err)
		}
		if item.ExecutionMode == "" {
			item.ExecutionMode = "SAFE"
		}
		if item.CreatedAt, err = parseWorkspaceChatTime(createdAt, "created_at"); err != nil {
			return nil, err
		}
		if item.UpdatedAt, err = parseWorkspaceChatTime(updatedAt, "updated_at"); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list workspace chat sessions: %w", err)
	}
	return out, nil
}

// UpdateWorkspaceChatSessionControls updates the per-conversation provider,
// account profile, model and execution mode without affecting other threads.
func (s *Store) UpdateWorkspaceChatSessionControls(id, provider, profile, model, executionMode string) error {
	mode, err := normalizeWorkspaceChatMode(executionMode)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(
		`UPDATE workspace_chat_sessions SET provider=?, profile=?, model=?, execution_mode=?, updated_at=? WHERE id=?`,
		strings.TrimSpace(provider), strings.TrimSpace(profile), strings.TrimSpace(model), mode,
		time.Now().UTC().Format(time.RFC3339Nano), id,
	)
	if err != nil {
		return fmt.Errorf("update workspace chat session controls: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SetWorkspaceChatSessionMaestro turns the Maestro step of one thread on or off.
func (s *Store) SetWorkspaceChatSessionMaestro(id string, on bool) error {
	res, err := s.db.Exec(`UPDATE workspace_chat_sessions SET via_maestro=?, updated_at=? WHERE id=?`,
		on, time.Now().UTC().Format(time.RFC3339Nano), id)
	if err != nil {
		return fmt.Errorf("update workspace chat Maestro choice: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// UpdateWorkspaceChatSessionTitle renames a thread and bumps updated_at.
func (s *Store) UpdateWorkspaceChatSessionTitle(id, title string) error {
	res, err := s.db.Exec(
		`UPDATE workspace_chat_sessions SET title=?, updated_at=? WHERE id=?`,
		title, time.Now().UTC().Format(time.RFC3339Nano), id,
	)
	if err != nil {
		return fmt.Errorf("rename workspace chat session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// DeleteWorkspaceChatSession removes one thread (turns cascade). A thread with
// a turn in flight is kept: its rows are the only way to reach that agent.
func (s *Store) DeleteWorkspaceChatSession(id string) error {
	res, err := s.db.Exec(`DELETE FROM workspace_chat_sessions WHERE id=? AND NOT EXISTS (
		SELECT 1 FROM workspace_chat_runs WHERE session_id=? AND status IN (?,?))`,
		id, id, WorkspaceChatRunQueued, WorkspaceChatRunRunning)
	if err != nil {
		return fmt.Errorf("delete workspace chat session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if active, activeErr := s.ActiveWorkspaceChatRun(id); activeErr == nil && active != nil {
			return ErrWorkspaceChatRunActive
		}
		return sql.ErrNoRows
	}
	return nil
}

// AppendWorkspaceChatTurn stores one conversation entry with the next sequence.
func (s *Store) AppendWorkspaceChatTurn(in WorkspaceChatTurn) (*WorkspaceChatTurn, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("append workspace chat turn: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	turn, err := appendWorkspaceChatTurnTx(tx, in)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit workspace chat turn: %w", err)
	}
	return turn, nil
}

func appendWorkspaceChatTurnTx(tx *sql.Tx, in WorkspaceChatTurn) (*WorkspaceChatTurn, error) {
	if in.ID == "" {
		in.ID = "wturn_" + ids.NewRuntimeID()
	}
	if err := tx.QueryRow(
		`SELECT COALESCE(MAX(sequence),0)+1 FROM workspace_chat_turns WHERE session_id=?`, in.SessionID,
	).Scan(&in.Sequence); err != nil {
		return nil, fmt.Errorf("next workspace chat sequence: %w", err)
	}
	now := time.Now().UTC()
	in.CreatedAt = now
	if _, err := tx.Exec(
		`INSERT INTO workspace_chat_turns(id,session_id,sequence,role,content,kind,payload_json,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		in.ID, in.SessionID, in.Sequence, in.Role, in.Content, in.Kind, in.PayloadJSON, now.Format(time.RFC3339Nano),
	); err != nil {
		return nil, fmt.Errorf("insert workspace chat turn: %w", err)
	}
	if _, err := tx.Exec(
		`UPDATE workspace_chat_sessions SET updated_at=? WHERE id=?`,
		now.Format(time.RFC3339Nano), in.SessionID,
	); err != nil {
		return nil, fmt.Errorf("touch workspace chat session: %w", err)
	}
	return &in, nil
}

// ListWorkspaceChatTurns returns the newest turns of a thread in ascending order.
func (s *Store) ListWorkspaceChatTurns(sessionID string, limit int) ([]WorkspaceChatTurn, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.Query(
		`SELECT id,session_id,sequence,role,content,COALESCE(kind,''),COALESCE(payload_json,''),created_at FROM workspace_chat_turns WHERE session_id=? ORDER BY sequence DESC LIMIT ?`,
		sessionID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list workspace chat turns: %w", err)
	}
	defer rows.Close()
	out := []WorkspaceChatTurn{}
	for rows.Next() {
		var item WorkspaceChatTurn
		var createdAt string
		if err := rows.Scan(&item.ID, &item.SessionID, &item.Sequence, &item.Role, &item.Content, &item.Kind, &item.PayloadJSON, &createdAt); err != nil {
			return nil, fmt.Errorf("scan workspace chat turn: %w", err)
		}
		if item.CreatedAt, err = parseWorkspaceChatTime(createdAt, "turn created_at"); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list workspace chat turns: %w", err)
	}
	// stored DESC; render ascending
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// Workspace chat run states (the async bridge state machine).
const (
	WorkspaceChatRunQueued    = "QUEUED"
	WorkspaceChatRunRunning   = "RUNNING"
	WorkspaceChatRunCompleted = "COMPLETED"
	WorkspaceChatRunFailed    = "FAILED"
	// WorkspaceChatRunCancelled is terminal: the user aborted the turn, or the
	// owner canceled it through the API. A canceled run never becomes FAILED
	// afterwards (the terminal transition is conditional).
	WorkspaceChatRunCancelled = "CANCELLED" //nolint:misspell // persisted workspace chat state token
)

// WorkspaceChatRun tracks one delegated CLI execution: the async bridge's
// state machine row. The user turn is persisted immediately; the run row
// carries the execution state so clients can poll and no turn is ever
// orphaned by an HTTP connection dropping mid-turn.
type WorkspaceChatRun struct {
	ID             string    `json:"id"`
	SessionID      string    `json:"session_id"`
	UserTurnID     string    `json:"user_turn_id"`
	Seq            int       `json:"seq"`
	IdempotencyKey string    `json:"idempotency_key"`
	Status         string    `json:"status"`
	AgentID        string    `json:"agent_id,omitempty"`
	Provider       string    `json:"provider,omitempty"`
	Profile        string    `json:"profile,omitempty"`
	Model          string    `json:"model,omitempty"`
	ExecutionMode  string    `json:"execution_mode,omitempty"`
	RuntimeID      string    `json:"runtime_id,omitempty"`
	Error          string    `json:"error,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ErrWorkspaceChatRunActive accompanies the active run for a competing key.
var ErrWorkspaceChatRunActive = errors.New("a turn is already running in this conversation")

// AdmitWorkspaceChatRun accepts a message and its queued run together.
// A retry returns the original run with replay=true, even if another run
// has since started. Only a successful new admission should be dispatched.
func (s *Store) AdmitWorkspaceChatRun(sessionID, key, content string) (*WorkspaceChatRun, bool, error) {
	return s.AdmitWorkspaceChatRunWithControls(sessionID, key, content, "", "", "", "SAFE", "")
}

// AdmitWorkspaceChatRunWithControls admits a turn with its resolved execution
// resource and optional user-turn payload metadata (e.g., attachments).
func (s *Store) AdmitWorkspaceChatRunWithControls(sessionID, key, content, provider, profile, model, executionMode, userPayloadJSON string) (*WorkspaceChatRun, bool, error) {
	mode, err := normalizeWorkspaceChatMode(executionMode)
	if err != nil {
		return nil, false, err
	}
	return s.createWorkspaceChatRun(WorkspaceChatRun{
		SessionID:      sessionID,
		IdempotencyKey: strings.TrimSpace(key),
		Provider:       strings.TrimSpace(provider),
		Profile:        strings.TrimSpace(profile),
		Model:          strings.TrimSpace(model),
		ExecutionMode:  mode,
	}, &WorkspaceChatTurn{
		SessionID:   sessionID,
		Role:        WorkspaceChatUser,
		Content:     content,
		PayloadJSON: userPayloadJSON,
	})
}

// CreateWorkspaceChatRun retains the existing API for an already stored turn.
func (s *Store) CreateWorkspaceChatRun(in WorkspaceChatRun) (*WorkspaceChatRun, bool, error) {
	if in.UserTurnID == "" {
		return nil, false, fmt.Errorf("user_turn_id is required")
	}
	return s.createWorkspaceChatRun(in, nil)
}

func (s *Store) createWorkspaceChatRun(in WorkspaceChatRun, user *WorkspaceChatTurn) (*WorkspaceChatRun, bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, false, fmt.Errorf("create workspace chat run: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// SQLite transactions are deferred. Reserve the writer before reading
	// the queue so a second connection also observes the winning admission.
	if _, err := tx.Exec(`UPDATE workspace_chat_sessions SET updated_at=updated_at WHERE id=?`, in.SessionID); err != nil {
		return nil, false, fmt.Errorf("reserve workspace chat session: %w", err)
	}
	existing, err := workspaceChatRunByKey(tx, in.SessionID, in.IdempotencyKey)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		return existing, true, nil
	}
	active, err := activeWorkspaceChatRun(tx, in.SessionID)
	if err != nil {
		return nil, false, err
	}
	if active != nil {
		return active, false, ErrWorkspaceChatRunActive
	}
	if user != nil {
		turn, err := appendWorkspaceChatTurnTx(tx, *user)
		if err != nil {
			return nil, false, err
		}
		in.UserTurnID = turn.ID
	}
	if in.ID == "" {
		in.ID = "wrun_" + ids.NewRuntimeID()
	}
	if in.Status == "" {
		in.Status = WorkspaceChatRunQueued
	}
	if err := tx.QueryRow(
		`SELECT COALESCE(MAX(seq),0)+1 FROM workspace_chat_runs WHERE session_id=?`, in.SessionID,
	).Scan(&in.Seq); err != nil {
		return nil, false, fmt.Errorf("next workspace chat run seq: %w", err)
	}
	if in.ExecutionMode == "" {
		in.ExecutionMode = "SAFE"
	}
	now := time.Now().UTC()
	in.CreatedAt, in.UpdatedAt = now, now
	_, err = tx.Exec(
		`INSERT INTO workspace_chat_runs(id,session_id,user_turn_id,seq,idempotency_key,status,agent_id,provider,profile,model,execution_mode,runtime_id,error,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		in.ID, in.SessionID, in.UserTurnID, in.Seq, in.IdempotencyKey, in.Status,
		in.AgentID, in.Provider, in.Profile, in.Model, in.ExecutionMode, in.RuntimeID, in.Error,
		now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, false, fmt.Errorf("insert workspace chat run: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, false, fmt.Errorf("commit workspace chat run: %w", err)
	}
	return &in, false, nil
}

type workspaceChatRunReader interface {
	QueryRow(string, ...any) *sql.Row
}

const workspaceChatRunSelect = `SELECT id,session_id,user_turn_id,seq,idempotency_key,status,agent_id,provider,profile,COALESCE(model,''),COALESCE(execution_mode,'SAFE'),runtime_id,error,created_at,updated_at FROM workspace_chat_runs `

func scanWorkspaceChatRun(row *sql.Row) (*WorkspaceChatRun, error) {
	var out WorkspaceChatRun
	var createdAt, updatedAt string
	err := row.Scan(&out.ID, &out.SessionID, &out.UserTurnID, &out.Seq, &out.IdempotencyKey, &out.Status,
		&out.AgentID, &out.Provider, &out.Profile, &out.Model, &out.ExecutionMode, &out.RuntimeID, &out.Error, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get workspace chat run: %w", err)
	}
	if out.ExecutionMode == "" {
		out.ExecutionMode = "SAFE"
	}
	if out.CreatedAt, err = parseWorkspaceChatTime(createdAt, "run created_at"); err != nil {
		return nil, err
	}
	if out.UpdatedAt, err = parseWorkspaceChatTime(updatedAt, "run updated_at"); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetWorkspaceChatRun loads one run row.
func (s *Store) GetWorkspaceChatRun(id string) (*WorkspaceChatRun, error) {
	return scanWorkspaceChatRun(s.db.QueryRow(workspaceChatRunSelect+"WHERE id=?", id))
}

// GetWorkspaceChatRunByIdempotencyKey finds an existing run for a retried request.
func (s *Store) GetWorkspaceChatRunByIdempotencyKey(sessionID, key string) (*WorkspaceChatRun, error) {
	return workspaceChatRunByKey(s.db, sessionID, key)
}

func workspaceChatRunByKey(q workspaceChatRunReader, sessionID, key string) (*WorkspaceChatRun, error) {
	if key == "" {
		return nil, nil
	}
	return scanWorkspaceChatRun(q.QueryRow(workspaceChatRunSelect+"WHERE session_id=? AND idempotency_key=?", sessionID, key))
}

// WorkspaceChatRunByKey returns the run a request already opened, or nil.
func (s *Store) WorkspaceChatRunByKey(sessionID, key string) (*WorkspaceChatRun, error) {
	return workspaceChatRunByKey(s.db, sessionID, strings.TrimSpace(key))
}

// ActiveWorkspaceChatRun returns the in-flight (QUEUED/RUNNING) run of a thread.
func (s *Store) ActiveWorkspaceChatRun(sessionID string) (*WorkspaceChatRun, error) {
	return activeWorkspaceChatRun(s.db, sessionID)
}

func activeWorkspaceChatRun(q workspaceChatRunReader, sessionID string) (*WorkspaceChatRun, error) {
	return scanWorkspaceChatRun(q.QueryRow(workspaceChatRunSelect+"WHERE session_id=? AND status IN (?,?) ORDER BY seq DESC LIMIT 1",
		sessionID, WorkspaceChatRunQueued, WorkspaceChatRunRunning))
}

const finishWorkspaceChatRunSQL = `UPDATE workspace_chat_runs SET status=?,agent_id=?,provider=?,profile=?,runtime_id=?,error=?,updated_at=? WHERE id=? AND status IN (?,?)`

// CompleteWorkspaceChatRun makes the answer and terminal state visible in a
// single commit. The conditional update competes with cancellation and yields
// the authoritative thread ID, so a lost race never appends a late answer.
func (s *Store) CompleteWorkspaceChatRun(run WorkspaceChatRun, content, payload string) (bool, error) {
	if strings.TrimSpace(content) == "" {
		return false, errors.New("workspace chat answer is empty")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, fmt.Errorf("begin chat completion: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var sessionID string
	err = tx.QueryRow(finishWorkspaceChatRunSQL+" RETURNING session_id",
		WorkspaceChatRunCompleted, run.AgentID, run.Provider, run.Profile, run.RuntimeID, "", time.Now().UTC().Format(time.RFC3339Nano),
		run.ID, WorkspaceChatRunQueued, WorkspaceChatRunRunning).Scan(&sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("complete workspace chat run: %w", err)
	}
	if _, err := appendWorkspaceChatTurnTx(tx, WorkspaceChatTurn{SessionID: sessionID, Role: WorkspaceChatAssistant, Content: content, PayloadJSON: payload}); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit workspace chat answer: %w", err)
	}
	return true, nil
}

// FinishWorkspaceChatRun moves an in-flight run to a terminal state. The
// conditional WHERE clause makes the transition first-writer-wins: a cancel
// that lands before the delegated turn unwinds is not overwritten by the
// executor, and a completed run is not degraded by a late error. It reports
// whether this call performed the transition.
func (s *Store) FinishWorkspaceChatRun(id, status, agentID, provider, profile, runtimeID, runError string) (bool, error) {
	res, err := s.db.Exec(
		finishWorkspaceChatRunSQL,
		status, agentID, provider, profile, runtimeID, runError, time.Now().UTC().Format(time.RFC3339Nano), id,
		WorkspaceChatRunQueued, WorkspaceChatRunRunning,
	)
	if err != nil {
		return false, fmt.Errorf("finish workspace chat run: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// MarkWorkspaceChatRun updates an in-flight run. Dispatch and resource
// callbacks may arrive after an explicit cancellation has already committed.
func (s *Store) MarkWorkspaceChatRun(id, status, agentID, provider, profile, runError string) error {
	res, err := s.db.Exec(
		`UPDATE workspace_chat_runs SET status=?,agent_id=?,provider=?,profile=?,error=?,updated_at=? WHERE id=? AND status IN (?,?)`,
		status, agentID, provider, profile, runError, time.Now().UTC().Format(time.RFC3339Nano), id, WorkspaceChatRunQueued, WorkspaceChatRunRunning,
	)
	if err != nil {
		return fmt.Errorf("mark workspace chat run: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SetWorkspaceChatRunRuntime persists the provider runtime id of a run while
// it is still RUNNING. Streaming surfaces and the cancel path read it before
// the turn completes; it never changes after a terminal state is written by
// the executor (this method is only called from OnRuntimeLaunched).
func (s *Store) SetWorkspaceChatRunRuntime(id, runtimeID string) error {
	res, err := s.db.Exec(
		`UPDATE workspace_chat_runs SET runtime_id=?,updated_at=? WHERE id=? AND status=?`,
		strings.TrimSpace(runtimeID), time.Now().UTC().Format(time.RFC3339Nano), id, WorkspaceChatRunRunning,
	)
	if err != nil {
		return fmt.Errorf("set workspace chat run runtime: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ListWorkspaceChatRuns returns recent runs of a thread for status polling.
func (s *Store) ListWorkspaceChatRuns(sessionID string, limit int) ([]WorkspaceChatRun, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(
		`SELECT id,session_id,user_turn_id,seq,idempotency_key,status,agent_id,provider,profile,COALESCE(model,''),COALESCE(execution_mode,'SAFE'),runtime_id,error,created_at,updated_at FROM workspace_chat_runs WHERE session_id=? ORDER BY seq DESC LIMIT ?`,
		sessionID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list workspace chat runs: %w", err)
	}
	defer rows.Close()
	out := []WorkspaceChatRun{}
	for rows.Next() {
		var item WorkspaceChatRun
		var createdAt, updatedAt string
		if err := rows.Scan(&item.ID, &item.SessionID, &item.UserTurnID, &item.Seq, &item.IdempotencyKey, &item.Status,
			&item.AgentID, &item.Provider, &item.Profile, &item.Model, &item.ExecutionMode, &item.RuntimeID, &item.Error, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan workspace chat run: %w", err)
		}
		if item.ExecutionMode == "" {
			item.ExecutionMode = "SAFE"
		}
		if item.CreatedAt, err = parseWorkspaceChatTime(createdAt, "run created_at"); err != nil {
			return nil, err
		}
		if item.UpdatedAt, err = parseWorkspaceChatTime(updatedAt, "run updated_at"); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// ListActiveWorkspaceChatRuns returns every run currently QUEUED/RUNNING
// across all threads. Startup reconciliation uses it to close runs orphaned by
// a previous process.
func (s *Store) ListActiveWorkspaceChatRuns() ([]WorkspaceChatRun, error) {
	rows, err := s.db.Query(
		`SELECT id,session_id,user_turn_id,seq,idempotency_key,status,agent_id,provider,profile,COALESCE(model,''),COALESCE(execution_mode,'SAFE'),runtime_id,error,created_at,updated_at FROM workspace_chat_runs WHERE status IN (?,?) ORDER BY created_at`,
		WorkspaceChatRunQueued, WorkspaceChatRunRunning,
	)
	if err != nil {
		return nil, fmt.Errorf("list active workspace chat runs: %w", err)
	}
	defer rows.Close()
	out := []WorkspaceChatRun{}
	for rows.Next() {
		var item WorkspaceChatRun
		var createdAt, updatedAt string
		if err := rows.Scan(&item.ID, &item.SessionID, &item.UserTurnID, &item.Seq, &item.IdempotencyKey, &item.Status,
			&item.AgentID, &item.Provider, &item.Profile, &item.Model, &item.ExecutionMode, &item.RuntimeID, &item.Error, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan active workspace chat run: %w", err)
		}
		if item.ExecutionMode == "" {
			item.ExecutionMode = "SAFE"
		}
		if item.CreatedAt, err = parseWorkspaceChatTime(createdAt, "run created_at"); err != nil {
			return nil, err
		}
		if item.UpdatedAt, err = parseWorkspaceChatTime(updatedAt, "run updated_at"); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
