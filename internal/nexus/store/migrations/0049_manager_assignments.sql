-- Administrative allocation is independent of credentials and execution.
CREATE TABLE IF NOT EXISTS manager_assignments (
    scope_key TEXT PRIMARY KEY,
    ownership TEXT NOT NULL CHECK (ownership IN ('company','personal','unknown')),
    assigned_to TEXT NOT NULL DEFAULT '',
    team TEXT NOT NULL DEFAULT '',
    plan_label TEXT NOT NULL DEFAULT '',
    revision INTEGER NOT NULL CHECK (revision > 0),
    updated_at TEXT NOT NULL
);
