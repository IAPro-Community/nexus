-- Existing @global and project:* turn scopes are the initial threads. Their
-- keys and sequence numbers stay unchanged for older Desktop clients.
CREATE TABLE IF NOT EXISTS nex_threads (
    id TEXT PRIMARY KEY,
    project_scope TEXT NOT NULL,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1)),
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS nex_threads_scope ON nex_threads(project_scope,archived,created_at DESC);

CREATE TABLE IF NOT EXISTS nex_turn_references (
    turn_seq INTEGER PRIMARY KEY REFERENCES nex_conversation_turns(seq) ON DELETE CASCADE,
    evidence_ids TEXT NOT NULL
);
