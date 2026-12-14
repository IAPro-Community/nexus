package store

import (
	"database/sql"
	"errors"
	"fmt"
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
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Title     string    `json:"title"`
	Provider  string    `json:"provider"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
	if in.ID == "" {
		in.ID = "wchat_" + ids.NewRuntimeID()
	}
	if in.Status == "" {
		in.Status = WorkspaceChatReady
	}
	now := time.Now().UTC()
	in.CreatedAt, in.UpdatedAt = now, now
	if _, err := s.db.Exec(
		`INSERT INTO workspace_chat_sessions(id,project_id,title,provider,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		in.ID, in.ProjectID, in.Title, in.Provider, in.Status,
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
		`SELECT id,project_id,title,provider,status,created_at,updated_at FROM workspace_chat_sessions WHERE id=?`, id,
	).Scan(&out.ID, &out.ProjectID, &out.Title, &out.Provider, &out.Status, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get workspace chat session: %w", err)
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
		`SELECT id,project_id,title,provider,status,created_at,updated_at FROM workspace_chat_sessions WHERE project_id=? ORDER BY updated_at DESC LIMIT ?`,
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
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Title, &item.Provider, &item.Status, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan workspace chat session: %w", err)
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

// DeleteWorkspaceChatSession removes one thread (turns cascade).
func (s *Store) DeleteWorkspaceChatSession(id string) error {
	res, err := s.db.Exec(`DELETE FROM workspace_chat_sessions WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete workspace chat session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// AppendWorkspaceChatTurn stores one conversation entry with the next sequence.
func (s *Store) AppendWorkspaceChatTurn(in WorkspaceChatTurn) (*WorkspaceChatTurn, error) {
	if in.ID == "" {
		in.ID = "wturn_" + ids.NewRuntimeID()
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("append workspace chat turn: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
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
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit workspace chat turn: %w", err)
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
