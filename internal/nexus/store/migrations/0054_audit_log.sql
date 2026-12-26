-- Governance audit ledger: append-only decision records with a hash chain.
-- Prompt, token and transcript content never belong here; only who decided
-- what about which subject, and why. Update/delete are refused by triggers
-- installed with the structural repair, not by convention.
CREATE TABLE IF NOT EXISTS audit_log (
    sequence INTEGER PRIMARY KEY,
    recorded_at TEXT NOT NULL,
    actor TEXT NOT NULL CHECK (length(actor) > 0),
    action TEXT NOT NULL CHECK (length(action) > 0),
    subject TEXT NOT NULL CHECK (length(subject) > 0),
    decision TEXT NOT NULL CHECK (length(decision) > 0),
    reason TEXT NOT NULL DEFAULT '',
    previous_hash TEXT NOT NULL DEFAULT '',
    entry_hash TEXT NOT NULL CHECK (length(entry_hash) = 64)
);
CREATE UNIQUE INDEX IF NOT EXISTS audit_log_entry_hash ON audit_log(entry_hash);
