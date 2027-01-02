package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrWorkspaceChatAttachmentQuota: the conversation already holds as many files
// as it may.
var ErrWorkspaceChatAttachmentQuota = errors.New("attachment quota for this conversation is exhausted")

// Workspace chat attachment kinds.
const (
	WorkspaceChatAttachmentImage    = "image"
	WorkspaceChatAttachmentText     = "text"
	WorkspaceChatAttachmentDocument = "document"
	WorkspaceChatAttachmentAudio    = "audio"
)

// WorkspaceChatAttachment is one file sent in a conversation.
type WorkspaceChatAttachment struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	MimeType  string `json:"mime_type"`
	Size      int64  `json:"size_bytes"`
	// StorageName is the file name inside the conversation's own directory.
	StorageName string `json:"-"`
	// Transcript is what a transcription service heard in an audio file, and
	// Transcriber names that service. Agents read text; none of them listens.
	Transcript  string    `json:"transcript,omitempty"`
	Transcriber string    `json:"transcriber,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

const workspaceChatAttachmentColumns = `id,session_id,name,kind,mime_type,size_bytes,storage_name,transcript,transcriber,created_at`

// AddWorkspaceChatAttachment records a stored file within the limits of its
// conversation. Counting and inserting share a transaction, so two uploads at
// once cannot both take the last place.
func (s *Store) AddWorkspaceChatAttachment(in WorkspaceChatAttachment, maxFiles int, maxBytes int64) (*WorkspaceChatAttachment, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("add chat attachment: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE workspace_chat_sessions SET updated_at=updated_at WHERE id=?`, in.SessionID); err != nil {
		return nil, fmt.Errorf("reserve chat session: %w", err)
	}
	var count int
	var total int64
	if err := tx.QueryRow(`SELECT COUNT(*),COALESCE(SUM(size_bytes),0) FROM workspace_chat_attachments WHERE session_id=?`,
		in.SessionID).Scan(&count, &total); err != nil {
		return nil, fmt.Errorf("count chat attachments: %w", err)
	}
	if count >= maxFiles || total+in.Size > maxBytes {
		return nil, ErrWorkspaceChatAttachmentQuota
	}
	in.CreatedAt = time.Now().UTC()
	if _, err := tx.Exec(`INSERT INTO workspace_chat_attachments(`+workspaceChatAttachmentColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		in.ID, in.SessionID, in.Name, in.Kind, in.MimeType, in.Size, in.StorageName, in.Transcript, in.Transcriber,
		in.CreatedAt.Format(time.RFC3339Nano)); err != nil {
		return nil, fmt.Errorf("insert chat attachment: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit chat attachment: %w", err)
	}
	return &in, nil
}

// ListWorkspaceChatAttachments returns the files of a conversation, oldest first.
func (s *Store) ListWorkspaceChatAttachments(sessionID string) ([]WorkspaceChatAttachment, error) {
	rows, err := s.db.Query(`SELECT `+workspaceChatAttachmentColumns+` FROM workspace_chat_attachments WHERE session_id=? ORDER BY created_at, id`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list chat attachments: %w", err)
	}
	defer rows.Close()
	out := []WorkspaceChatAttachment{}
	for rows.Next() {
		var item WorkspaceChatAttachment
		var created string
		if err := rows.Scan(&item.ID, &item.SessionID, &item.Name, &item.Kind, &item.MimeType, &item.Size,
			&item.StorageName, &item.Transcript, &item.Transcriber, &created); err != nil {
			return nil, fmt.Errorf("scan chat attachment: %w", err)
		}
		if item.CreatedAt, err = parseWorkspaceChatTime(created, "attachment created_at"); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// ErrWorkspaceChatAttachmentSent refuses to remove a file of a sent message.
var ErrWorkspaceChatAttachmentSent = errors.New("the file is part of a message already sent")

// DeleteUnsentWorkspaceChatAttachment removes the record of a file that no
// message carries and returns it, so its bytes can go too.
func (s *Store) DeleteUnsentWorkspaceChatAttachment(sessionID, id string) (*WorkspaceChatAttachment, error) {
	files, err := s.ListWorkspaceChatAttachments(sessionID)
	if err != nil {
		return nil, err
	}
	for i := range files {
		if files[i].ID != id {
			continue
		}
		// One statement: a message recorded meanwhile keeps its file.
		result, err := s.db.Exec(`DELETE FROM workspace_chat_attachments WHERE id=? AND session_id=? AND NOT EXISTS (
			SELECT 1 FROM workspace_chat_turns WHERE session_id=? AND instr(payload_json, ?) > 0)`, id, sessionID, sessionID, `"`+id+`"`)
		if err != nil {
			return nil, fmt.Errorf("delete chat attachment: %w", err)
		}
		if count, err := result.RowsAffected(); err != nil || count == 0 {
			if err != nil {
				return nil, fmt.Errorf("delete chat attachment: %w", err)
			}
			return nil, ErrWorkspaceChatAttachmentSent
		}
		return &files[i], nil
	}
	return nil, ErrNotFound
}

// WorkspaceChatSessionExists distinguishes a removed conversation from a
// failed read, so nothing is cleaned up on a database error.
func (s *Store) WorkspaceChatSessionExists(id string) (bool, error) {
	var found int
	err := s.db.QueryRow(`SELECT 1 FROM workspace_chat_sessions WHERE id=?`, id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
