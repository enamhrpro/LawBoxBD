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
CREATE TYPE doc_source AS ENUM ('generated', 'uploaded');

-- ─────────────────────────────────────────────────────────────────────────────
--  Documents
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS documents (
    id            VARCHAR(36)  PRIMARY KEY,
    chamber_id    VARCHAR(36)  NOT NULL,
    case_id       VARCHAR(36),                         -- nullable
    name          TEXT         NOT NULL,
    template_name TEXT,                                -- null for uploads
    content       TEXT         NOT NULL DEFAULT '',    -- rendered text (generated docs)
    file_path     TEXT,                                -- storage key
    mime_type     TEXT         NOT NULL DEFAULT 'text/plain',
    size_bytes    BIGINT       NOT NULL DEFAULT 0,
    source        doc_source   NOT NULL DEFAULT 'generated',
    created_by    VARCHAR(36)  NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_documents_chamber_id ON documents (chamber_id);
CREATE INDEX IF NOT EXISTS idx_documents_case_id    ON documents (case_id) WHERE case_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_documents_source     ON documents (source);
CREATE INDEX IF NOT EXISTS idx_documents_created_at ON documents (chamber_id, created_at DESC);

-- Full-text search index on document name
CREATE INDEX IF NOT EXISTS idx_documents_name_lower ON documents (lower(name));

CREATE TRIGGER trg_documents_updated_at
    BEFORE UPDATE ON documents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ─────────────────────────────────────────────────────────────────────────────
--  Document blobs (used by DBStore backend — optional)
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS document_blobs (
    id         VARCHAR(36)  PRIMARY KEY,
    chamber_id VARCHAR(36)  NOT NULL,
    name       TEXT         NOT NULL,
    mime_type  TEXT         NOT NULL,
    data       BYTEA        NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_blobs_chamber_id ON document_blobs (chamber_id);
