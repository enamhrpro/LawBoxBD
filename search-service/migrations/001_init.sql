-- search_db: Legal search indexes, saved searches, precedent links

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- ── Search query log ──────────────────────────────────────────────────────────

CREATE TABLE search_queries (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID,
    user_id         UUID,
    query_text      TEXT NOT NULL,
    query_type      VARCHAR(30) NOT NULL, -- semantic | keyword | citation | case_law
    language        VARCHAR(5)  NOT NULL DEFAULT 'en',
    filters         JSONB,
    result_count    INTEGER,
    latency_ms      INTEGER,
    clicked_ids     UUID[],
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_sq_chamber   ON search_queries(chamber_id);
CREATE INDEX idx_sq_user      ON search_queries(user_id);
CREATE INDEX idx_sq_type      ON search_queries(query_type);
CREATE INDEX idx_sq_created   ON search_queries(created_at);
CREATE INDEX idx_sq_query_fts ON search_queries USING gin(to_tsvector('english', query_text));

-- ── Saved searches ────────────────────────────────────────────────────────────

CREATE TABLE saved_searches (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id  UUID NOT NULL,
    user_id     UUID NOT NULL,
    name        VARCHAR(200) NOT NULL,
    query_text  TEXT NOT NULL,
    query_type  VARCHAR(30),
    filters     JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_saved_user ON saved_searches(user_id);

-- ── Precedent links ───────────────────────────────────────────────────────────

CREATE TABLE precedents (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    case_id          UUID,                                  -- from case-service
    cited_document_id UUID,                                 -- from knowledge-service
    cited_law        VARCHAR(300),
    cited_section    VARCHAR(100),
    relationship     VARCHAR(30) NOT NULL, -- supports | contradicts | distinguishes | follows
    strength         VARCHAR(20) NOT NULL DEFAULT 'medium', -- strong | medium | weak
    summary          TEXT,
    created_by       UUID,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_prec_case     ON precedents(case_id);
CREATE INDEX idx_prec_document ON precedents(cited_document_id);

-- ── Citation graph (cross-references between laws) ────────────────────────────

CREATE TABLE citation_graph (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_doc_id     UUID NOT NULL,
    to_doc_id       UUID NOT NULL,
    from_section    VARCHAR(100),
    to_section      VARCHAR(100),
    citation_text   TEXT,
    relation_type   VARCHAR(30),   -- amends | repeals | refers | supersedes
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(from_doc_id, to_doc_id, from_section, to_section)
);

CREATE INDEX idx_cg_from ON citation_graph(from_doc_id);
CREATE INDEX idx_cg_to   ON citation_graph(to_doc_id);

-- ── Law timeline entries ──────────────────────────────────────────────────────

CREATE TABLE law_timelines (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id  UUID NOT NULL,
    event_type   VARCHAR(30) NOT NULL, -- enacted | amended | repealed | challenged | upheld
    event_date   DATE NOT NULL,
    description  TEXT,
    source_url   VARCHAR(500),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_timeline_doc  ON law_timelines(document_id);
CREATE INDEX idx_timeline_date ON law_timelines(event_date);

-- ── Search result cache ───────────────────────────────────────────────────────

CREATE TABLE search_cache (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cache_key    VARCHAR(64) UNIQUE NOT NULL,  -- sha256(query+filters)
    results      JSONB NOT NULL,
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_cache_key     ON search_cache(cache_key);
CREATE INDEX idx_cache_expires ON search_cache(expires_at);

-- ── Judgment comparison ────────────────────────────────────────────────────────

CREATE TABLE judgment_comparisons (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID,
    user_id         UUID,
    doc_a_id        UUID NOT NULL,
    doc_b_id        UUID NOT NULL,
    comparison_text TEXT,
    differences     JSONB,
    similarities    JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_jcomp_chamber ON judgment_comparisons(chamber_id);
