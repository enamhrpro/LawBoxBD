-- rag_db: RAG pipeline state, ingestion tracking, retrieval logs

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ── Embedding model registry ──────────────────────────────────────────────────

CREATE TABLE embedding_models (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name         VARCHAR(50) UNIQUE NOT NULL,   -- labse | bge-m3 | e5-large
    endpoint     VARCHAR(300) NOT NULL,
    dimensions   INTEGER NOT NULL,
    is_default   BOOLEAN NOT NULL DEFAULT false,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO embedding_models (name, endpoint, dimensions, is_default) VALUES
    ('labse',    'http://embedding-svc:8200/embed/labse',   768,  true),
    ('bge-m3',   'http://embedding-svc:8200/embed/bge-m3', 1024, false),
    ('e5-large', 'http://embedding-svc:8200/embed/e5-large', 1024, false);

-- ── Qdrant collection registry ────────────────────────────────────────────────

CREATE TABLE qdrant_collections (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name           VARCHAR(100) UNIQUE NOT NULL,
    model_id       UUID NOT NULL REFERENCES embedding_models(id),
    vector_size    INTEGER NOT NULL,
    distance       VARCHAR(20) NOT NULL DEFAULT 'Cosine',  -- Cosine | Dot | Euclid
    point_count    BIGINT NOT NULL DEFAULT 0,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO qdrant_collections (name, model_id, vector_size) VALUES
    ('legal_docs_labse', (SELECT id FROM embedding_models WHERE name='labse'), 768);

-- ── Retrieval sessions (tracks each RAG query for analytics) ─────────────────

CREATE TABLE retrieval_sessions (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID,
    user_id         UUID,
    query           TEXT NOT NULL,
    query_language  VARCHAR(5),
    model_used      VARCHAR(50),
    collection      VARCHAR(100),
    top_k           INTEGER NOT NULL DEFAULT 5,
    score_threshold FLOAT,
    rerank_enabled  BOOLEAN NOT NULL DEFAULT false,
    result_count    INTEGER,
    latency_ms      INTEGER,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_retrieval_chamber  ON retrieval_sessions(chamber_id);
CREATE INDEX idx_retrieval_user     ON retrieval_sessions(user_id);
CREATE INDEX idx_retrieval_created  ON retrieval_sessions(created_at);

-- ── Retrieved chunks per session ─────────────────────────────────────────────

CREATE TABLE retrieved_chunks (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id      UUID NOT NULL REFERENCES retrieval_sessions(id) ON DELETE CASCADE,
    qdrant_point_id UUID NOT NULL,
    document_id     UUID,
    chunk_index     INTEGER,
    score           FLOAT NOT NULL,
    rerank_score    FLOAT,
    rank_position   INTEGER NOT NULL,
    content_preview TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ret_chunks_session ON retrieved_chunks(session_id);

-- ── BM25 keyword index (stored for hybrid search) ────────────────────────────

CREATE TABLE bm25_index (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id   UUID NOT NULL,
    chunk_id      UUID,
    chunk_index   INTEGER,
    content       TEXT NOT NULL,
    tsvector_col  TSVECTOR GENERATED ALWAYS AS (to_tsvector('english', content)) STORED,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_bm25_tsvec    ON bm25_index USING gin(tsvector_col);
CREATE INDEX idx_bm25_document ON bm25_index(document_id);

-- ── Context compression log ───────────────────────────────────────────────────

CREATE TABLE compressed_contexts (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id     UUID REFERENCES retrieval_sessions(id),
    original_tokens INTEGER,
    compressed_tokens INTEGER,
    compression_ratio FLOAT,
    strategy       VARCHAR(30),   -- truncate | summarize | rerank
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Ingestion pipeline queue ──────────────────────────────────────────────────

CREATE TABLE pipeline_queue (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id     UUID NOT NULL,
    knowledge_doc_id UUID,
    priority        INTEGER NOT NULL DEFAULT 5,   -- 1=highest
    status          VARCHAR(20) NOT NULL DEFAULT 'queued',
    stage           VARCHAR(30),                  -- parse | chunk | embed | index
    attempt_count   INTEGER NOT NULL DEFAULT 0,
    max_attempts    INTEGER NOT NULL DEFAULT 3,
    error_msg       TEXT,
    scheduled_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_queue_status   ON pipeline_queue(status, scheduled_at);
CREATE INDEX idx_queue_document ON pipeline_queue(document_id);
