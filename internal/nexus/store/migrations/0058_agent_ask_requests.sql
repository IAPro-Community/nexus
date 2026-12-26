-- At-most-once admission of requests sent to an agent by a client that may lose
-- the response. Only a hash of the request is kept, never its text.
CREATE TABLE IF NOT EXISTS agent_ask_requests (
    agent_id     TEXT NOT NULL,
    request_id   TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    result_json  TEXT NOT NULL DEFAULT '',
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (agent_id, request_id)
);
