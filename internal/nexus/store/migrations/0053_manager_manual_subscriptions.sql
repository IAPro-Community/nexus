CREATE TABLE manager_manual_subscriptions (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    provider TEXT NOT NULL DEFAULT '',
    assigned_to TEXT NOT NULL DEFAULT '',
    team TEXT NOT NULL DEFAULT '',
    plan_label TEXT NOT NULL DEFAULT '',
    ownership TEXT NOT NULL CHECK (ownership IN ('company','personal','unknown')),
    monthly_cost_minor INTEGER,
    currency TEXT NOT NULL DEFAULT '',
    renewal_date TEXT NOT NULL DEFAULT '',
    archived INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0,1)),
    linked_scope TEXT NOT NULL DEFAULT '',
    revision INTEGER NOT NULL CHECK (revision > 0),
    updated_at TEXT NOT NULL
);
CREATE TABLE manager_manual_subscription_history (
    id TEXT NOT NULL,
    revision INTEGER NOT NULL,
    changed_at TEXT NOT NULL,
    name TEXT NOT NULL,
    provider TEXT NOT NULL,
    assigned_to TEXT NOT NULL,
    team TEXT NOT NULL,
    plan_label TEXT NOT NULL,
    ownership TEXT NOT NULL,
    monthly_cost_minor INTEGER,
    currency TEXT NOT NULL,
    renewal_date TEXT NOT NULL,
    archived INTEGER NOT NULL,
    linked_scope TEXT NOT NULL,
    PRIMARY KEY (id, revision)
);
CREATE UNIQUE INDEX manager_manual_subscription_link ON manager_manual_subscriptions(linked_scope) WHERE linked_scope <> '';
