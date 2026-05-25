-- ─────────────────────────────────────────────────────────────────────────────
--  Auto-update trigger
-- ─────────────────────────────────────────────────────────────────────────────
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

-- ─────────────────────────────────────────────────────────────────────────────
--  ENUMs
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TYPE chat_language AS ENUM ('en', 'bn');

-- ─────────────────────────────────────────────────────────────────────────────
--  Conversations
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS conversations (
    id         VARCHAR(36)   PRIMARY KEY,
    chamber_id VARCHAR(36)   NOT NULL,
    user_id    VARCHAR(36)   NOT NULL,
    title      TEXT          NOT NULL DEFAULT '',
    language   chat_language NOT NULL DEFAULT 'en',
    created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_conversations_user_id    ON conversations (user_id);
CREATE INDEX IF NOT EXISTS idx_conversations_chamber_id ON conversations (chamber_id);
CREATE INDEX IF NOT EXISTS idx_conversations_updated_at ON conversations (user_id, updated_at DESC);

CREATE TRIGGER trg_conversations_updated_at
    BEFORE UPDATE ON conversations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ─────────────────────────────────────────────────────────────────────────────
--  Messages
-- ─────────────────────────────────────────────────────────────────────────────
-- role is stored as TEXT to remain compatible with any future roles (e.g. tool, function).
CREATE TABLE IF NOT EXISTS messages (
    id              VARCHAR(36)   PRIMARY KEY,
    conversation_id VARCHAR(36)   NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role            TEXT          NOT NULL CHECK (role IN ('user', 'assistant', 'system')),
    content         TEXT          NOT NULL,
    language        chat_language NOT NULL DEFAULT 'en',
    tokens          INTEGER       NOT NULL DEFAULT 0 CHECK (tokens >= 0),
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_conversation_id ON messages (conversation_id);
CREATE INDEX IF NOT EXISTS idx_messages_created_at      ON messages (conversation_id, created_at ASC);
-- Partial index: fetch only the context window quickly
CREATE INDEX IF NOT EXISTS idx_messages_recent          ON messages (conversation_id, created_at DESC);
