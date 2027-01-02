package store

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"unicode"

	"modernc.org/sqlite"
)

// SQLite's own lower() and LIKE fold only ASCII, so "ação" would miss "AÇÃO".
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("nexus_lower", 1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			text, _ := args[0].(string)
			return strings.ToLower(text), nil
		})
}

// chatSnippetRunes is how much of a message is shown around what was searched.
const chatSnippetRunes = 120

// WorkspaceChatMatch is a conversation a search found; Snippet is set when the
// words are in a message and not in the title.
type WorkspaceChatMatch struct {
	WorkspaceChatSession
	Snippet string `json:"snippet,omitempty"`
}

// SearchWorkspaceChatSessions finds the conversations of a project whose title
// or messages contain the words, most recent first.
func (s *Store) SearchWorkspaceChatSessions(projectID, words string, limit int) ([]WorkspaceChatMatch, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT id,project_id,title,provider,COALESCE(profile,''),COALESCE(model,''),COALESCE(execution_mode,'SAFE'),via_maestro,status,created_at,updated_at,
		   CASE WHEN instr(nexus_lower(title), nexus_lower(?2)) > 0 THEN '' ELSE COALESCE((
		     SELECT content FROM workspace_chat_turns t WHERE t.session_id=s.id AND instr(nexus_lower(t.content), nexus_lower(?2)) > 0
		     ORDER BY t.sequence DESC LIMIT 1), '') END AS found
		 FROM workspace_chat_sessions s
		 WHERE project_id=?1 AND (instr(nexus_lower(title), nexus_lower(?2)) > 0 OR EXISTS (
		   SELECT 1 FROM workspace_chat_turns t WHERE t.session_id=s.id AND instr(nexus_lower(t.content), nexus_lower(?2)) > 0))
		 ORDER BY updated_at DESC LIMIT ?3`,
		projectID, words, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("search workspace chat sessions: %w", err)
	}
	defer rows.Close()
	out := []WorkspaceChatMatch{}
	for rows.Next() {
		var item WorkspaceChatMatch
		var createdAt, updatedAt, found string
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Title, &item.Provider, &item.Profile, &item.Model, &item.ExecutionMode, &item.ViaMaestro, &item.Status, &createdAt, &updatedAt, &found); err != nil {
			return nil, fmt.Errorf("scan workspace chat match: %w", err)
		}
		if item.CreatedAt, err = parseWorkspaceChatTime(createdAt, "created_at"); err != nil {
			return nil, err
		}
		if item.UpdatedAt, err = parseWorkspaceChatTime(updatedAt, "updated_at"); err != nil {
			return nil, err
		}
		item.Snippet = chatSnippet(found, words)
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search workspace chat sessions: %w", err)
	}
	return out, nil
}

// chatSnippet cuts the part of a message around the first occurrence.
func chatSnippet(content, words string) string {
	plain := strings.NewReplacer("```", " ", "`", "", "**", "").Replace(content)
	text := []rune(strings.Join(strings.Fields(plain), " "))
	if len(text) <= chatSnippetRunes {
		return string(text)
	}
	lower := func(value []rune) string {
		out := make([]rune, len(value))
		for i, r := range value {
			out[i] = unicode.ToLower(r)
		}
		return string(out)
	}
	whole := lower(text)
	at := strings.Index(whole, lower([]rune(words)))
	if at < 0 {
		at = 0
	}
	start := max(0, len([]rune(whole[:at]))-chatSnippetRunes/3)
	start = min(start, len(text)-chatSnippetRunes)
	cut := string(text[start : start+chatSnippetRunes])
	if start > 0 {
		cut = "…" + cut
	}
	if start+chatSnippetRunes < len(text) {
		cut += "…"
	}
	return cut
}
