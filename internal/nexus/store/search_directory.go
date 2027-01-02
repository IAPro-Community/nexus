package store

import "fmt"

// AgentDirectoryEntry names one agent of any project, for lists and searches
// that cross projects.
type AgentDirectoryEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role,omitempty"`
	Status      string `json:"status"`
	ProjectID   string `json:"project_id"`
	ProjectName string `json:"project_name"`
}

// ConversationDirectoryEntry names one conversation of any project.
type ConversationDirectoryEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ProjectID   string `json:"project_id"`
	ProjectName string `json:"project_name"`
	UpdatedAt   string `json:"updated_at"`
}

// ListAgentDirectory returns the agents people created, of every project.
// Ephemeral workers are Nexus plumbing and stay out.
func (s *Store) ListAgentDirectory(limit int) ([]AgentDirectoryEntry, error) {
	rows, err := s.db.Query(`SELECT a.id,a.name,COALESCE(a.role,''),COALESCE(a.status,''),p.id,p.name
		FROM agents a JOIN projects p ON p.id=a.project_id
		WHERE COALESCE(a.identity_kind,'PERSISTENT')!='EPHEMERAL_WORKER'
		ORDER BY a.updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list agent directory: %w", err)
	}
	defer rows.Close()
	out := []AgentDirectoryEntry{}
	for rows.Next() {
		var item AgentDirectoryEntry
		if err := rows.Scan(&item.ID, &item.Name, &item.Role, &item.Status, &item.ProjectID, &item.ProjectName); err != nil {
			return nil, fmt.Errorf("scan agent directory: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// ListConversationDirectory returns the conversations of every project, the
// most recent first.
func (s *Store) ListConversationDirectory(limit int) ([]ConversationDirectoryEntry, error) {
	rows, err := s.db.Query(`SELECT c.id,COALESCE(c.title,''),p.id,p.name,c.updated_at
		FROM workspace_chat_sessions c JOIN projects p ON p.id=c.project_id
		ORDER BY c.updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list conversation directory: %w", err)
	}
	defer rows.Close()
	out := []ConversationDirectoryEntry{}
	for rows.Next() {
		var item ConversationDirectoryEntry
		if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.ProjectName, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan conversation directory: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
