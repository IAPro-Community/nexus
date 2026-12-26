-- The SDK owns the sequence protocol. Nexus owns its database migrations.
-- Never delete enrolled identity sequences when a tunnel stops or expires.
CREATE TABLE IF NOT EXISTS remoteconnect_sequences (
    host_id TEXT PRIMARY KEY,
    sequence INTEGER NOT NULL DEFAULT 0 CHECK(sequence >= 0 AND sequence <= 9007199254740991)
);
