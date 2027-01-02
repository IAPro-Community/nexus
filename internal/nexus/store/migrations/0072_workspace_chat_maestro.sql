-- Opt-in per conversation: the external Maestro classifies each message before
-- the agent receives it. Off for every existing conversation.
ALTER TABLE workspace_chat_sessions ADD COLUMN via_maestro INTEGER NOT NULL DEFAULT 0;
