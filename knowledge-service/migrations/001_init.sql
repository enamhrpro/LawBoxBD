-- knowledge_db: Legal document knowledge base
-- Stores ingested legal documents, acts, judgments, and their metadata.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm"; -- for BM25-style full-text search

-- ── Jurisdiction taxonomy ────────────────────────────────────────────────────

CREATE TABLE jurisdictions (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code        VARCHAR(10)  UNIQUE NOT NULL,  -- BD, IN, UK
    name        VARCHAR(100) NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

INSERT INTO jurisdictions (code, name) VALUES
    ('BD', 'Bangladesh'),
    ('IN', 'India'),
    ('UK', 'United Kingdom');

-- ── Court taxonomy ───────────────────────────────────────────────────────────

CREATE TABLE courts (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    jurisdiction_id UUID NOT NULL REFERENCES jurisdictions(id),
    code            VARCHAR(30)  UNIQUE NOT NULL,
    name            VARCHAR(200) NOT NULL,
    level           INTEGER NOT NULL DEFAULT 1, -- 1=Supreme, 2=High, 3=District, ...
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

INSERT INTO courts (jurisdiction_id, code, name, level) VALUES
    ((SELECT id FROM jurisdictions WHERE code='BD'), 'BD_SC',   'Supreme Court of Bangladesh',          1),
    ((SELECT id FROM jurisdictions WHERE code='BD'), 'BD_HCD',  'High Court Division',                  2),
    ((SELECT id FROM jurisdictions WHERE code='BD'), 'BD_AD',   'Appellate Division',                   2),
    ((SELECT id FROM jurisdictions WHERE code='BD'), 'BD_DC',   'District Court',                       3),
    ((SELECT id FROM jurisdictions WHERE code='BD'), 'BD_CMC',  'Chief Metropolitan Magistrate Court',  3);

-- ── Law categories ───────────────────────────────────────────────────────────

CREATE TABLE law_categories (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug        VARCHAR(50)  UNIQUE NOT NULL,
    name        VARCHAR(100) NOT NULL,
    parent_id   UUID REFERENCES law_categories(id)
);

INSERT INTO law_categories (slug, name) VALUES
    ('civil',       'Civil Law'),
    ('criminal',    'Criminal Law'),
    ('commercial',  'Commercial Law'),
    ('family',      'Family Law'),
    ('constitutional','Constitutional Law'),
    ('administrative','Administrative Law'),
    ('labor',       'Labor Law'),
    ('tax',         'Tax Law'),
    ('land',        'Land & Property Law');

-- ── Legal documents (master catalog) ─────────────────────────────────────────

CREATE TABLE legal_documents (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id       UUID,                        -- NULL = platform-wide (public)
    document_type    VARCHAR(30)  NOT NULL,        -- act | judgment | regulation | circular | treaty | ordinance
    jurisdiction_id  UUID REFERENCES jurisdictions(id),
    court_id         UUID REFERENCES courts(id),
    category_id      UUID REFERENCES law_categories(id),

    -- Core metadata
    title            VARCHAR(500) NOT NULL,
    law_name         VARCHAR(300),
    act_number       VARCHAR(50),
    section_no       VARCHAR(100),
    issue_date       DATE,
    effective_date   DATE,
    language         VARCHAR(5)   NOT NULL DEFAULT 'en',  -- en | bn | bi
    status           VARCHAR(20)  NOT NULL DEFAULT 'active', -- active | repealed | amended

    -- Content
    full_text        TEXT,
    summary          TEXT,
    keywords         TEXT[],

    -- File reference (from document-service)
    source_file_path VARCHAR(500),
    source_filename  VARCHAR(300),
    checksum         VARCHAR(64),

    -- Indexing state
    is_indexed       BOOLEAN NOT NULL DEFAULT false,
    indexed_at       TIMESTAMPTZ,
    chunk_count      INTEGER NOT NULL DEFAULT 0,
    embedding_model  VARCHAR(50),

    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_legal_docs_chamber    ON legal_documents(chamber_id);
CREATE INDEX idx_legal_docs_type       ON legal_documents(document_type);
CREATE INDEX idx_legal_docs_jurisdiction ON legal_documents(jurisdiction_id);
CREATE INDEX idx_legal_docs_language   ON legal_documents(language);
CREATE INDEX idx_legal_docs_indexed    ON legal_documents(is_indexed);
CREATE INDEX idx_legal_docs_fts        ON legal_documents USING gin(to_tsvector('english', title || ' ' || COALESCE(law_name,'') || ' ' || COALESCE(full_text,'')));

-- ── Document chunks (for RAG, mirrors what lives in Qdrant) ──────────────────

CREATE TABLE document_chunks (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id     UUID NOT NULL REFERENCES legal_documents(id) ON DELETE CASCADE,
    chunk_index     INTEGER NOT NULL,
    parent_chunk_id UUID REFERENCES document_chunks(id),  -- parent-child retrieval

    -- Chunk content
    content         TEXT NOT NULL,
    content_tokens  INTEGER,

    -- Chunk metadata (mirrors Qdrant payload)
    source          VARCHAR(100),
    section_no      VARCHAR(100),
    page_number     INTEGER,
    char_start      INTEGER,
    char_end        INTEGER,

    -- Qdrant reference
    qdrant_point_id UUID,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_chunks_document    ON document_chunks(document_id);
CREATE INDEX idx_chunks_qdrant      ON document_chunks(qdrant_point_id);
CREATE INDEX idx_chunks_parent      ON document_chunks(parent_chunk_id);
CREATE INDEX idx_chunks_fts         ON document_chunks USING gin(to_tsvector('english', content));

-- ── Citations / cross-references ─────────────────────────────────────────────

CREATE TABLE citations (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_document   UUID NOT NULL REFERENCES legal_documents(id) ON DELETE CASCADE,
    to_document     UUID REFERENCES legal_documents(id) ON DELETE SET NULL,
    raw_citation    TEXT NOT NULL,       -- original citation text
    normalized      VARCHAR(300),        -- normalized form
    citation_type   VARCHAR(30),         -- refers | overrules | affirms | distinguishes
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_citations_from ON citations(from_document);
CREATE INDEX idx_citations_to   ON citations(to_document);

-- ── Ingestion jobs ────────────────────────────────────────────────────────────

CREATE TABLE ingestion_jobs (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id   UUID REFERENCES legal_documents(id),
    status        VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending | running | done | failed
    source_type   VARCHAR(20) NOT NULL,                     -- pdf | docx | markdown | url
    source_path   VARCHAR(500) NOT NULL,
    error_msg     TEXT,
    started_at    TIMESTAMPTZ,
    completed_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Named entities extracted from documents ───────────────────────────────────

CREATE TABLE legal_entities (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id  UUID NOT NULL REFERENCES legal_documents(id) ON DELETE CASCADE,
    entity_type  VARCHAR(30) NOT NULL,  -- JUDGE | COURT | ACT | SECTION | PARTY | ADVOCATE | DATE | CASE_NO
    value        TEXT NOT NULL,
    context      TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_entities_doc    ON legal_entities(document_id);
CREATE INDEX idx_entities_type   ON legal_entities(entity_type);
CREATE INDEX idx_entities_value  ON legal_entities USING gin(to_tsvector('english', value));
