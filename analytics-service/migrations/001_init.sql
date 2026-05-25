-- analytics_db: Aggregated metrics, time-series events, dashboards

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- ── Raw event stream ─────────────────────────────────────────────────────────
-- Append-only event log used as the analytics source of truth.

CREATE TABLE events (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id    UUID,
    user_id       UUID,
    event_type    VARCHAR(60) NOT NULL,
    entity_type   VARCHAR(30),
    entity_id     UUID,
    properties    JSONB,
    session_id    UUID,
    ip_address    VARCHAR(45),
    user_agent    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
) PARTITION BY RANGE (created_at);

-- Monthly partitions — add new ones per month in production
CREATE TABLE events_y2025_m01 PARTITION OF events FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE events_y2025_m02 PARTITION OF events FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
CREATE TABLE events_y2025_m03 PARTITION OF events FOR VALUES FROM ('2025-03-01') TO ('2025-04-01');
CREATE TABLE events_y2025_m04 PARTITION OF events FOR VALUES FROM ('2025-04-01') TO ('2025-05-01');
CREATE TABLE events_y2025_m05 PARTITION OF events FOR VALUES FROM ('2025-05-01') TO ('2025-06-01');
CREATE TABLE events_y2025_m06 PARTITION OF events FOR VALUES FROM ('2025-06-01') TO ('2025-07-01');
CREATE TABLE events_y2025_m07 PARTITION OF events FOR VALUES FROM ('2025-07-01') TO ('2025-08-01');
CREATE TABLE events_y2025_m08 PARTITION OF events FOR VALUES FROM ('2025-08-01') TO ('2025-09-01');
CREATE TABLE events_y2025_m09 PARTITION OF events FOR VALUES FROM ('2025-09-01') TO ('2025-10-01');
CREATE TABLE events_y2025_m10 PARTITION OF events FOR VALUES FROM ('2025-10-01') TO ('2025-11-01');
CREATE TABLE events_y2025_m11 PARTITION OF events FOR VALUES FROM ('2025-11-01') TO ('2025-12-01');
CREATE TABLE events_y2025_m12 PARTITION OF events FOR VALUES FROM ('2025-12-01') TO ('2026-01-01');
CREATE TABLE events_y2026_m01 PARTITION OF events FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');
CREATE TABLE events_y2026_m02 PARTITION OF events FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
CREATE TABLE events_y2026_m03 PARTITION OF events FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
CREATE TABLE events_y2026_m04 PARTITION OF events FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');
CREATE TABLE events_y2026_m05 PARTITION OF events FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');
CREATE TABLE events_y2026_m06 PARTITION OF events FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');

CREATE INDEX idx_events_chamber ON events(chamber_id, created_at);
CREATE INDEX idx_events_user    ON events(user_id,    created_at);
CREATE INDEX idx_events_type    ON events(event_type, created_at);

-- ── Pre-aggregated daily metrics ──────────────────────────────────────────────

CREATE TABLE daily_metrics (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID NOT NULL,
    metric_date     DATE NOT NULL,
    metric_type     VARCHAR(60) NOT NULL,
    dimension       VARCHAR(60),         -- breakdown dimension (role, plan, language...)
    dimension_value VARCHAR(100),
    value           NUMERIC NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(chamber_id, metric_date, metric_type, COALESCE(dimension,''), COALESCE(dimension_value,''))
);

CREATE INDEX idx_daily_chamber ON daily_metrics(chamber_id, metric_date);
CREATE INDEX idx_daily_type    ON daily_metrics(metric_type, metric_date);

-- ── Case analytics snapshot ───────────────────────────────────────────────────

CREATE TABLE case_analytics (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID NOT NULL,
    snapshot_date   DATE NOT NULL,
    total_cases     INTEGER NOT NULL DEFAULT 0,
    active_cases    INTEGER NOT NULL DEFAULT 0,
    closed_cases    INTEGER NOT NULL DEFAULT 0,
    pending_cases   INTEGER NOT NULL DEFAULT 0,
    hearings_count  INTEGER NOT NULL DEFAULT 0,
    avg_case_days   FLOAT,
    by_type         JSONB,   -- {civil:10, criminal:5, ...}
    by_court        JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(chamber_id, snapshot_date)
);

-- ── Revenue analytics ─────────────────────────────────────────────────────────

CREATE TABLE revenue_analytics (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id        UUID NOT NULL,
    snapshot_date     DATE NOT NULL,
    total_invoiced    NUMERIC(12,2) NOT NULL DEFAULT 0,
    total_paid        NUMERIC(12,2) NOT NULL DEFAULT 0,
    total_overdue     NUMERIC(12,2) NOT NULL DEFAULT 0,
    invoice_count     INTEGER NOT NULL DEFAULT 0,
    paid_count        INTEGER NOT NULL DEFAULT 0,
    collection_rate   FLOAT,
    by_payment_method JSONB,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(chamber_id, snapshot_date)
);

-- ── AI token analytics ────────────────────────────────────────────────────────

CREATE TABLE ai_token_analytics (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id        UUID NOT NULL,
    snapshot_date     DATE NOT NULL,
    model             VARCHAR(50) NOT NULL,
    prompt_tokens     BIGINT NOT NULL DEFAULT 0,
    completion_tokens BIGINT NOT NULL DEFAULT 0,
    total_tokens      BIGINT NOT NULL DEFAULT 0,
    request_count     INTEGER NOT NULL DEFAULT 0,
    estimated_cost_usd NUMERIC(10,4),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(chamber_id, snapshot_date, model)
);

-- ── User activity analytics ───────────────────────────────────────────────────

CREATE TABLE user_activity_analytics (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID NOT NULL,
    snapshot_date   DATE NOT NULL,
    active_users    INTEGER NOT NULL DEFAULT 0,
    new_users       INTEGER NOT NULL DEFAULT 0,
    sessions        INTEGER NOT NULL DEFAULT 0,
    avg_session_min FLOAT,
    top_features    JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(chamber_id, snapshot_date)
);

-- ── Dashboard widget configs ──────────────────────────────────────────────────

CREATE TABLE dashboard_widgets (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id   UUID,                       -- NULL = system default
    name         VARCHAR(100) NOT NULL,
    widget_type  VARCHAR(30) NOT NULL,       -- chart | kpi | table | map
    metric_type  VARCHAR(60) NOT NULL,
    config       JSONB NOT NULL DEFAULT '{}',
    position_x   INTEGER NOT NULL DEFAULT 0,
    position_y   INTEGER NOT NULL DEFAULT 0,
    width        INTEGER NOT NULL DEFAULT 4,
    height       INTEGER NOT NULL DEFAULT 3,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Platform-wide super-admin rollup (across all chambers) ────────────────────

CREATE TABLE platform_metrics (
    id                   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    snapshot_date        DATE NOT NULL UNIQUE,
    total_chambers       INTEGER NOT NULL DEFAULT 0,
    active_chambers      INTEGER NOT NULL DEFAULT 0,
    total_users          INTEGER NOT NULL DEFAULT 0,
    total_cases          INTEGER NOT NULL DEFAULT 0,
    total_revenue_usd    NUMERIC(14,2) NOT NULL DEFAULT 0,
    total_ai_tokens      BIGINT NOT NULL DEFAULT 0,
    mrr_usd              NUMERIC(12,2),
    arr_usd              NUMERIC(12,2),
    churn_rate           FLOAT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
