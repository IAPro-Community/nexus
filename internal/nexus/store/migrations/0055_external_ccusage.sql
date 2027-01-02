-- Manually imported ccusage daily aggregates. Kept outside the canonical cost
-- ledger: these rows are user-supplied tool reports, not provider-metered
-- charges, and they carry no account identity. A NULL counter means the source
-- omitted the metric; an explicit zero is a measured zero.
CREATE TABLE IF NOT EXISTS external_ccusage_daily (
    source_scope TEXT NOT NULL,
    agent TEXT NOT NULL CHECK (length(agent) > 0),
    day TEXT NOT NULL CHECK (length(day) = 10),
    input_tokens INTEGER CHECK (input_tokens IS NULL OR input_tokens >= 0),
    output_tokens INTEGER CHECK (output_tokens IS NULL OR output_tokens >= 0),
    cache_read_tokens INTEGER CHECK (cache_read_tokens IS NULL OR cache_read_tokens >= 0),
    cache_creation_tokens INTEGER CHECK (cache_creation_tokens IS NULL OR cache_creation_tokens >= 0),
    reasoning_tokens INTEGER CHECK (reasoning_tokens IS NULL OR reasoning_tokens >= 0),
    total_tokens INTEGER CHECK (total_tokens IS NULL OR total_tokens >= 0),
    imported_at TEXT NOT NULL,
    PRIMARY KEY (source_scope, agent, day)
);
CREATE INDEX IF NOT EXISTS external_ccusage_day ON external_ccusage_daily(source_scope, day);