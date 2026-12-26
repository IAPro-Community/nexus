-- The end of an activity was never announced because this choice started off.
-- Turned on once; whoever turns it off afterwards keeps it off.
UPDATE capacity_preferences
SET notify_completion_recovery = 1
WHERE id = 1 AND native_notifications_enabled = 1;
