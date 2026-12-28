-- Integer nanosecond expiry comparison fixes RFC3339Nano lexicographical
-- ordering bugs (e.g. "...1Z" vs "...09Z") and adds a monotonic fencing counter.
-- Columns and index are ensured idempotently by Store.repairMissionLeaseSchema()
-- in store.go so partial-restore and backup-upgrade replays remain safe.
SELECT 1;
