CREATE TABLE IF NOT EXISTS remote_resume_grants (
  grant_id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  host TEXT NOT NULL,
  role TEXT NOT NULL,
  device_id TEXT NOT NULL,
  device_label TEXT NOT NULL DEFAULT '',
  device_kind TEXT NOT NULL DEFAULT '',
  connect_device_id TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  last_used_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  revoked_at INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_remote_resume_grants_device ON remote_resume_grants(device_id);
CREATE INDEX IF NOT EXISTS idx_remote_resume_grants_connect ON remote_resume_grants(connect_device_id);
