-- ocr_db: OCR job tracking, extracted text, document intelligence results

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ── OCR jobs ──────────────────────────────────────────────────────────────────

CREATE TABLE ocr_jobs (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id       UUID,
    user_id          UUID,
    source_file_path VARCHAR(500) NOT NULL,
    source_filename  VARCHAR(300) NOT NULL,
    mime_type        VARCHAR(50)  NOT NULL,
    file_size_bytes  BIGINT,
    page_count       INTEGER,
    language_hint    VARCHAR(10),        -- 'eng' | 'ben' | 'eng+ben'
    engine           VARCHAR(20) NOT NULL DEFAULT 'tesseract', -- tesseract | google-vision | aws-textract
    status           VARCHAR(20) NOT NULL DEFAULT 'pending',   -- pending | processing | done | failed
    confidence_avg   FLOAT,
    error_msg        TEXT,
    started_at       TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ocr_chamber  ON ocr_jobs(chamber_id);
CREATE INDEX idx_ocr_status   ON ocr_jobs(status);
CREATE INDEX idx_ocr_created  ON ocr_jobs(created_at);

-- ── Extracted page text ───────────────────────────────────────────────────────

CREATE TABLE ocr_pages (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id       UUID NOT NULL REFERENCES ocr_jobs(id) ON DELETE CASCADE,
    page_number  INTEGER NOT NULL,
    raw_text     TEXT,
    confidence   FLOAT,
    word_count   INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ocrpages_job  ON ocr_pages(job_id);
CREATE UNIQUE INDEX idx_ocrpages_page ON ocr_pages(job_id, page_number);

-- ── Clause extraction results ─────────────────────────────────────────────────

CREATE TABLE extracted_clauses (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id        UUID NOT NULL REFERENCES ocr_jobs(id) ON DELETE CASCADE,
    clause_type   VARCHAR(50) NOT NULL,  -- liability | indemnity | termination | penalty | jurisdiction | arbitration
    clause_text   TEXT NOT NULL,
    page_number   INTEGER,
    position_start INTEGER,
    position_end   INTEGER,
    risk_level    VARCHAR(10),           -- low | medium | high | critical
    risk_notes    TEXT,
    confidence    FLOAT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_clauses_job       ON extracted_clauses(job_id);
CREATE INDEX idx_clauses_type      ON extracted_clauses(clause_type);
CREATE INDEX idx_clauses_risk      ON extracted_clauses(risk_level);

-- ── Named entity extraction ───────────────────────────────────────────────────

CREATE TABLE extracted_entities (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id       UUID NOT NULL REFERENCES ocr_jobs(id) ON DELETE CASCADE,
    entity_type  VARCHAR(30) NOT NULL, -- JUDGE | COURT | ACT | SECTION | PARTY | ADVOCATE | DATE | CASE_NO | AMOUNT
    value        TEXT NOT NULL,
    normalized   TEXT,
    page_number  INTEGER,
    confidence   FLOAT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_entities_job   ON extracted_entities(job_id);
CREATE INDEX idx_entities_type  ON extracted_entities(entity_type);

-- ── Document AI review ────────────────────────────────────────────────────────

CREATE TABLE document_reviews (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id          UUID NOT NULL REFERENCES ocr_jobs(id),
    document_id     UUID,               -- linked to knowledge-service doc
    review_type     VARCHAR(30) NOT NULL, -- risk_analysis | compliance | summary | comparison
    model_used      VARCHAR(50),
    result_summary  TEXT,
    result_detail   JSONB,
    risk_score      FLOAT,             -- 0.0 - 1.0
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_docrev_job  ON document_reviews(job_id);
CREATE INDEX idx_docrev_doc  ON document_reviews(document_id);

-- ── Version comparison log ────────────────────────────────────────────────────

CREATE TABLE version_comparisons (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id   UUID,
    user_id      UUID,
    doc_a_job    UUID REFERENCES ocr_jobs(id),
    doc_b_job    UUID REFERENCES ocr_jobs(id),
    diff_summary TEXT,
    additions    INTEGER,
    deletions    INTEGER,
    diff_json    JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
