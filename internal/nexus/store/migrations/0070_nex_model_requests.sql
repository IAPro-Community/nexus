-- Short-lived duplicate protection independent of conversation retention.
-- No prompts, responses, project names, or raw request IDs.
CREATE TABLE IF NOT EXISTS nex_model_requests (
    digest BLOB PRIMARY KEY CHECK (length(digest) = 32),
    expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS nex_model_requests_expiry ON nex_model_requests(expires_at);
