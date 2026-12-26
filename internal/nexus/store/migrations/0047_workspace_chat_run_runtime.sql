-- The async chat bridge records the delegated runtime id so a cancelled or
-- finished turn can be traced back to the exact provider process that ran it.
-- 0046 is already applied in released databases, so this lands as an additive
-- migration instead of editing it.
ALTER TABLE workspace_chat_runs ADD COLUMN runtime_id TEXT NOT NULL DEFAULT '';
