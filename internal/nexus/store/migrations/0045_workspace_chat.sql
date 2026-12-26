-- Workspace Chat sessions: durable multi-turn chat threads next to the
-- Composer sessions, with the same turn shape (role/content/kind/payload) so
-- the ConversationSurface runtime can map them 1:1. Chat is a WorkspaceSurface,
-- not a Composer mode: states stay independent and no Composer code reads or
-- writes these rows.
CREATE TABLE IF NOT EXISTS workspace_chat_sessions (
    id          TEXT PRIMARY KEY,
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title       TEXT NOT NULL DEFAULT '',
    provider    TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'READY',
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_workspace_chat_sessions_project
    ON workspace_chat_sessions(project_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS workspace_chat_turns (
    id           TEXT PRIMARY KEY,
    session_id   TEXT NOT NULL REFERENCES workspace_chat_sessions(id) ON DELETE CASCADE,
    sequence     INTEGER NOT NULL,
    role         TEXT NOT NULL,
    content      TEXT NOT NULL,
    kind         TEXT NOT NULL DEFAULT '',
    payload_json TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    UNIQUE(session_id, sequence)
);
CREATE INDEX IF NOT EXISTS idx_workspace_chat_turns_session
    ON workspace_chat_turns(session_id, sequence DESC);
