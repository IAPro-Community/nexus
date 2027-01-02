-- Workspace chat execution runs: one delegated CLI turn per row, with the
-- state machine the async bridge needs (queued/running/terminal), per-thread
-- ordering and a client idempotency key so retries never duplicate turns.
CREATE TABLE IF NOT EXISTS workspace_chat_runs (
    id              TEXT PRIMARY KEY,
    session_id      TEXT NOT NULL REFERENCES workspace_chat_sessions(id) ON DELETE CASCADE,
    user_turn_id    TEXT NOT NULL REFERENCES workspace_chat_turns(id) ON DELETE CASCADE,
    seq             INTEGER NOT NULL,
    idempotency_key TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'QUEUED',
    agent_id        TEXT NOT NULL DEFAULT '',
    provider        TEXT NOT NULL DEFAULT '',
    profile         TEXT NOT NULL DEFAULT '',
    error           TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL,
    UNIQUE(session_id, seq)
);
CREATE INDEX IF NOT EXISTS idx_workspace_chat_runs_session
    ON workspace_chat_runs(session_id, status, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_workspace_chat_runs_idempotency
    ON workspace_chat_runs(session_id, idempotency_key)
    WHERE idempotency_key != '';
