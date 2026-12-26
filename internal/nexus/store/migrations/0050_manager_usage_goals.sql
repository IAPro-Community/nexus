-- Existing rows have an unknown assignment start; establish it on next edit.
ALTER TABLE manager_assignments ADD COLUMN assigned_at TEXT NOT NULL DEFAULT '';
ALTER TABLE manager_assignments ADD COLUMN target_percent INTEGER CHECK (target_percent BETWEEN 1 AND 100);
