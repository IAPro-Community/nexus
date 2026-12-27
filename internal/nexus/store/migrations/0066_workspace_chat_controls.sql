-- Per-conversation execution controls: provider, account profile, model and
-- execution mode live on each chat session and are pinned onto each admitted
-- run so the account displayed before a turn never diverges from the one used.
ALTER TABLE workspace_chat_sessions ADD COLUMN profile TEXT NOT NULL DEFAULT '';
ALTER TABLE workspace_chat_sessions ADD COLUMN model TEXT NOT NULL DEFAULT '';
ALTER TABLE workspace_chat_sessions ADD COLUMN execution_mode TEXT NOT NULL DEFAULT 'SAFE';
ALTER TABLE workspace_chat_runs ADD COLUMN model TEXT NOT NULL DEFAULT '';
ALTER TABLE workspace_chat_runs ADD COLUMN execution_mode TEXT NOT NULL DEFAULT 'SAFE';
