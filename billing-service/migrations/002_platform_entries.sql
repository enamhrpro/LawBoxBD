-- Platform-level financial tracking (masteradmin only)
DO $$ BEGIN
  CREATE TYPE entry_type AS ENUM ('income', 'expense', 'deposit', 'receivable', 'payable');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE IF NOT EXISTS platform_entries (
    id          VARCHAR(36)    PRIMARY KEY,
    type        entry_type     NOT NULL,
    category    VARCHAR(100)   NOT NULL,
    amount      NUMERIC(14,2)  NOT NULL CHECK (amount > 0),
    description TEXT           NOT NULL DEFAULT '',
    reference   VARCHAR(100)   NOT NULL DEFAULT '',
    entry_date  DATE           NOT NULL,
    created_by  VARCHAR(36)    NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_platform_entries_type ON platform_entries (type);
CREATE INDEX IF NOT EXISTS idx_platform_entries_date ON platform_entries (entry_date DESC);

CREATE TRIGGER trg_platform_entries_updated_at
    BEFORE UPDATE ON platform_entries
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
