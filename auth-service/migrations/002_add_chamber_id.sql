-- Add chamber_id to auth users so JWT can carry the correct tenant context.
-- masteradmin accounts keep the default '' (empty = no specific chamber).
ALTER TABLE users ADD COLUMN IF NOT EXISTS chamber_id VARCHAR(36) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_users_chamber_id ON users (chamber_id);
