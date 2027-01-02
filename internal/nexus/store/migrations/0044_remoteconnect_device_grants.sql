-- Canonical SDK DeviceGrantSchema; no raw credentials or private keys.
CREATE TABLE IF NOT EXISTS remoteconnect_device_grants (
    host_id TEXT NOT NULL,
    device_id TEXT NOT NULL,
    public_key TEXT NOT NULL,
    reader_hash TEXT NOT NULL,
    scope TEXT NOT NULL,
    label TEXT NOT NULL,
    created_at INTEGER NOT NULL CHECK(created_at > 0),
    revoked_at INTEGER NOT NULL DEFAULT 0 CHECK(revoked_at >= 0),
    registry_revoked INTEGER NOT NULL DEFAULT 0 CHECK(registry_revoked IN (0, 1)),
    PRIMARY KEY(host_id, device_id),
    UNIQUE(host_id, reader_hash)
);
