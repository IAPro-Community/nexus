-- Operational Workspace Chat history, not semantic memory or execution authority.
CREATE TABLE IF NOT EXISTS workspace_chat_sessions (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_workspace_chat_project ON workspace_chat_sessions(project_id, updated_at DESC);
CREATE TABLE IF NOT EXISTS workspace_chat_turns (
    seq INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL REFERENCES workspace_chat_sessions(id) ON DELETE CASCADE,
    turn_id TEXT NOT NULL,
    provider TEXT NOT NULL,
    account_id TEXT NOT NULL,
    runtime_id TEXT NOT NULL,
    native_session_id TEXT NOT NULL,
    prompt_digest TEXT NOT NULL,
    prompt TEXT NOT NULL,
    prepared_json TEXT NOT NULL,
    response TEXT NOT NULL DEFAULT '',
    outcome TEXT NOT NULL CHECK(outcome IN ('pending','completed','incomplete','cancelled','unverified')),
    stop_reason TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    finished_at INTEGER NOT NULL DEFAULT 0,
    UNIQUE(session_id, turn_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_workspace_chat_one_unresolved ON workspace_chat_turns(session_id) WHERE outcome IN ('pending','unverified');
