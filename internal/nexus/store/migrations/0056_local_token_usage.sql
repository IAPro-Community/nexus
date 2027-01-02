-- Token counts read from the local Claude Code and Codex transcripts. Never
-- merged into the cost ledger. Only counters, model, project folder name and
-- hashed message/session identifiers are stored: no text, prompt, credential
-- or path. The account is not guessed: it is derived from Nexus runs that are
-- known to own the session, and everything else stays unattributed.
CREATE TABLE IF NOT EXISTS local_usage_events (
  provider TEXT NOT NULL,
  event_hash TEXT NOT NULL,
  model TEXT NOT NULL DEFAULT '',
  project TEXT NOT NULL DEFAULT '',
  session_hash TEXT NOT NULL DEFAULT '',
  input_tokens INTEGER NOT NULL CHECK (input_tokens >= 0),
  output_tokens INTEGER NOT NULL CHECK (output_tokens >= 0),
  cache_read_tokens INTEGER NOT NULL CHECK (cache_read_tokens >= 0),
  cache_write_tokens INTEGER NOT NULL CHECK (cache_write_tokens >= 0),
  observed_at INTEGER NOT NULL,
  PRIMARY KEY (provider, event_hash)
);
CREATE INDEX IF NOT EXISTS idx_local_usage_events_time ON local_usage_events(observed_at);
CREATE TABLE IF NOT EXISTS local_usage_files (
  provider TEXT NOT NULL,
  file_hash TEXT NOT NULL,
  offset_bytes INTEGER NOT NULL CHECK (offset_bytes >= 0),
  model TEXT NOT NULL DEFAULT '',
  project TEXT NOT NULL DEFAULT '',
  session_hash TEXT NOT NULL DEFAULT '',
  updated_at INTEGER NOT NULL,
  PRIMARY KEY (provider, file_hash)
);
CREATE TABLE IF NOT EXISTS local_usage_runs (
  runtime_id TEXT PRIMARY KEY,
  provider TEXT NOT NULL,
  session_hash TEXT NOT NULL,
  profile TEXT NOT NULL,
  started_at INTEGER NOT NULL,
  ended_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_local_usage_runs_session ON local_usage_runs(provider, session_hash, started_at);
CREATE TABLE IF NOT EXISTS local_usage_preferences (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  enabled INTEGER NOT NULL DEFAULT 1
);
INSERT OR IGNORE INTO local_usage_preferences(id, enabled) VALUES (1, 1);
INSERT OR IGNORE INTO local_usage_events(provider, event_hash, model, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens, observed_at)
  SELECT 'claude', message_hash, model, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens, CAST(strftime('%s', observed_at) AS INTEGER)
  FROM external_claude_messages WHERE strftime('%s', observed_at) IS NOT NULL;
DELETE FROM external_claude_messages;
DELETE FROM external_claude_offsets;
