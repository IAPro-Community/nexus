-- Files a person sends in a project conversation. The bytes live in the data
-- directory; the row says what they are and which conversation owns them.
CREATE TABLE IF NOT EXISTS workspace_chat_attachments (
    id            TEXT PRIMARY KEY,
    session_id    TEXT NOT NULL REFERENCES workspace_chat_sessions(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    kind          TEXT NOT NULL CHECK (kind IN ('image', 'text', 'document', 'audio')),
    mime_type     TEXT NOT NULL,
    size_bytes    INTEGER NOT NULL,
    storage_name  TEXT NOT NULL,
    transcript    TEXT NOT NULL DEFAULT '',
    transcriber   TEXT NOT NULL DEFAULT '',
    created_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_workspace_chat_attachments_session
    ON workspace_chat_attachments(session_id, created_at);
