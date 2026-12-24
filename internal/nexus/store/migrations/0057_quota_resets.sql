-- Free quota benefits only. No bearer tokens, raw account/grant IDs or provider payloads.
CREATE TABLE IF NOT EXISTS reset_policy (
  id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL, policy TEXT NOT NULL
);
INSERT OR IGNORE INTO reset_policy VALUES(1,0,'{}');
CREATE TABLE IF NOT EXISTS reset_snapshots (
  profile TEXT PRIMARY KEY, generation TEXT NOT NULL, observed INTEGER NOT NULL, snapshot TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reset_previews (
  digest TEXT PRIMARY KEY, expires INTEGER NOT NULL, selection TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reset_attempts (
  request TEXT PRIMARY KEY, identity TEXT NOT NULL, profile TEXT NOT NULL,
  balance TEXT NOT NULL, before_state TEXT NOT NULL, trigger_kind TEXT NOT NULL,
  started INTEGER NOT NULL, outcome TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS reset_in_flight ON reset_attempts(identity)
 WHERE outcome IN ('pending','uncertain','verifying');
CREATE UNIQUE INDEX IF NOT EXISTS reset_used_once ON reset_attempts(identity,balance)
 WHERE outcome IN ('used','pending','uncertain','verifying');
CREATE TABLE IF NOT EXISTS reset_events (
  id INTEGER PRIMARY KEY, fingerprint TEXT NOT NULL UNIQUE, profile TEXT NOT NULL,
  kind TEXT NOT NULL, occurred INTEGER NOT NULL, amount INTEGER NOT NULL DEFAULT 1,
  recovered REAL NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS reset_recent ON reset_events(occurred);
CREATE TABLE IF NOT EXISTS reset_plans (
  identity TEXT PRIMARY KEY, profile TEXT NOT NULL, balance TEXT NOT NULL,
  due INTEGER NOT NULL, state TEXT NOT NULL, revision INTEGER NOT NULL
);
