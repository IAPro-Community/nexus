-- The absence of a row means that local recovery is disabled for this thread.
CREATE TABLE IF NOT EXISTS nex_recovery_settings (
    scope TEXT PRIMARY KEY,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    thread_id TEXT REFERENCES nex_threads(id) ON DELETE CASCADE
);

-- Keep one copy per opted-in turn, shared by the three recent checkpoints.
-- Deletion, editing and retention must remove that turn from every checkpoint.
CREATE TABLE IF NOT EXISTS nex_recovery_turns (
    seq INTEGER PRIMARY KEY REFERENCES nex_conversation_turns(seq) ON DELETE CASCADE,
    scope TEXT NOT NULL REFERENCES nex_recovery_settings(scope) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    source TEXT NOT NULL,
    created_at TEXT NOT NULL,
    evidence_ids TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS nex_recovery_turns_scope ON nex_recovery_turns(scope,seq);
CREATE TABLE IF NOT EXISTS nex_recovery_points (
    last_seq INTEGER PRIMARY KEY REFERENCES nex_recovery_turns(seq) ON DELETE CASCADE,
    scope TEXT NOT NULL REFERENCES nex_recovery_settings(scope) ON DELETE CASCADE,
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS nex_recovery_points_scope ON nex_recovery_points(scope,last_seq DESC);
