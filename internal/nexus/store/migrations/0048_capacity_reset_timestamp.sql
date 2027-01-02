-- The repair phase ensures this nullable column exists, including on legacy
-- databases whose original capacity table was missing after a partial restore.
-- No reset timestamp is inferred from the expiry or human-readable text.
SELECT 1;
