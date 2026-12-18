-- Declared subscription prices are separate from metered API cost.
ALTER TABLE manager_assignments ADD COLUMN monthly_cost_minor INTEGER
    CHECK (monthly_cost_minor BETWEEN 0 AND 1000000000);
ALTER TABLE manager_assignments ADD COLUMN currency TEXT NOT NULL DEFAULT '';
ALTER TABLE manager_assignments ADD COLUMN renewal_date TEXT NOT NULL DEFAULT '';
