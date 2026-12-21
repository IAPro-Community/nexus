-- Capture the current state as the first known record. Earlier history is unknown.
CREATE TABLE manager_assignment_history (
    scope_key TEXT NOT NULL,
    revision INTEGER NOT NULL,
    changed_at TEXT NOT NULL,
    ownership TEXT NOT NULL,
    assigned_to TEXT NOT NULL,
    team TEXT NOT NULL,
    plan_label TEXT NOT NULL,
    assigned_at TEXT NOT NULL,
    target_percent INTEGER,
    monthly_cost_minor INTEGER,
    currency TEXT NOT NULL,
    renewal_date TEXT NOT NULL,
    PRIMARY KEY (scope_key, revision)
);
INSERT INTO manager_assignment_history
SELECT scope_key, revision, updated_at, ownership, assigned_to, team, plan_label,
       assigned_at, target_percent, monthly_cost_minor, currency, renewal_date
FROM manager_assignments;
