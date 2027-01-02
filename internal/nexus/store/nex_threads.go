package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

type NexThreadInfo struct {
	ID       string `json:"conversation_id"`
	Title    string `json:"title"`
	Archived bool   `json:"archived"`
}

type NexThread struct {
	db                   *sql.DB
	projectID, scope, id string
}

func (s *Store) initialThread(projectID string) *NexThread {
	return &NexThread{db: s.db, projectID: projectID, scope: nexConversationScope(projectID)}
}

// OpenNexThread resolves the host owner's thread inside the requested project.
// Empty id preserves the original history, without copying or renumbering it.
func (s *Store) OpenNexThread(projectID, id string, write bool) (*NexThread, error) {
	thread := s.initialThread(projectID)
	if id == "" {
		return thread, nil
	}
	var archived bool
	err := s.db.QueryRow("SELECT archived FROM nex_threads WHERE project_scope=? AND id=?", thread.scope, id).Scan(&archived)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if write && archived {
		return nil, ErrNexConversationConflict
	}
	thread.id = id
	thread.scope = "thread:" + id
	return thread, nil
}

func (t *NexThread) checkWritable(tx *sql.Tx) error {
	if t.id == "" {
		return nil
	}
	var count int
	if err := tx.QueryRow("SELECT count(*) FROM nex_threads WHERE id=? AND project_scope=? AND archived=0", t.id, nexConversationScope(t.projectID)).Scan(&count); err != nil {
		return err
	}
	if count != 1 {
		return ErrNexConversationConflict
	}
	return nil
}

// A partial restore can leave an orphan turn. Cutting the history by row
// count would then split another pair. Check the order within this thread
// only, since sequence numbers are shared by all projects and conversations.
func (t *NexThread) checkExchangePairs(tx *sql.Tx) error {
	var invalid bool
	err := tx.QueryRow(`WITH turns AS (
		SELECT request_id, role, row_number() OVER (ORDER BY seq) AS pos
		FROM nex_conversation_turns WHERE project_scope=?
	)
	SELECT EXISTS (
		SELECT 1 FROM turns GROUP BY request_id
		HAVING COUNT(*) <> 2 OR
			MAX(CASE WHEN role='user' THEN pos END) + 1 <>
			MAX(CASE WHEN role='assistant' THEN pos END)
	)`, t.scope).Scan(&invalid)
	if err != nil {
		return err
	}
	if invalid {
		return ErrNexConversationConflict
	}
	return nil
}

func (s *Store) ListNexThreads(projectID, search string) ([]NexThreadInfo, error) {
	scope := nexConversationScope(projectID)
	rows, err := s.db.Query(`SELECT id,title,archived FROM (
 SELECT id,title,archived,created_at,'thread:'||id AS scope FROM nex_threads WHERE project_scope=?1
 UNION ALL SELECT '','',0,'',?1
 ) WHERE ?2='' OR instr(lower(title),lower(?2))>0 OR EXISTS (
 SELECT 1 FROM nex_conversation_turns t WHERE t.project_scope=scope AND instr(lower(t.content),lower(?2))>0)
 ORDER BY archived,created_at DESC,id`, scope, strings.TrimSpace(search))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []NexThreadInfo{}
	for rows.Next() {
		var info NexThreadInfo
		if err := rows.Scan(&info.ID, &info.Title, &info.Archived); err != nil {
			return nil, err
		}
		out = append(out, info)
	}
	return out, rows.Err()
}

func (s *Store) ChangeNexThread(projectID, operation, id, title string) (string, error) {
	title = strings.TrimSpace(security.Redact(title))
	scope := nexConversationScope(projectID)
	if (operation == "create" || operation == "rename") && (title == "" || utf8.RuneCountInString(title) > 120) {
		return "", ErrNexConversationConflict
	}
	if operation == "create" {
		id = ids.NewRuntimeID()
		_, err := s.db.Exec(`INSERT INTO nex_threads(id,project_scope,project_id,title,created_at) VALUES(?,?,NULLIF(?,''),?,?)`, id, scope, projectID, title, formatStoreTime(time.Now()))
		return id, err
	}
	if id == "" {
		return "", ErrNexConversationConflict
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var result sql.Result
	switch operation {
	case "rename":
		result, err = tx.Exec("UPDATE nex_threads SET title=? WHERE id=? AND project_scope=?", title, id, scope)
	case "archive", "restore":
		result, err = tx.Exec("UPDATE nex_threads SET archived=? WHERE id=? AND project_scope=?", operation == "archive", id, scope)
	case "delete":
		result, err = tx.Exec("DELETE FROM nex_threads WHERE id=? AND project_scope=?", id, scope)
	default:
		return "", ErrNexConversationConflict
	}
	if err != nil {
		return "", err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if count != 1 {
		return "", ErrNotFound
	}
	if operation == "delete" {
		if _, err := tx.Exec("DELETE FROM nex_conversation_turns WHERE project_scope=?", "thread:"+id); err != nil {
			return "", err
		}
	}
	return id, tx.Commit()
}
