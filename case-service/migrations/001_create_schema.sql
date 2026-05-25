-- ─────────────────────────────────────────────────────────────────────────────
--  Shared trigger: keep updated_at current
-- ─────────────────────────────────────────────────────────────────────────────
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ─────────────────────────────────────────────────────────────────────────────
--  Atomic case-number generator
--  Produces:  LB-2024-0001, LB-2024-0002 …  (resets per year)
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS case_counters (
    year    INTEGER PRIMARY KEY,
    counter INTEGER NOT NULL DEFAULT 0
);

CREATE OR REPLACE FUNCTION next_case_number(p_year INTEGER) RETURNS TEXT AS $$
DECLARE
    v_counter INTEGER;
BEGIN
    INSERT INTO case_counters (year, counter)
        VALUES (p_year, 1)
    ON CONFLICT (year)
        DO UPDATE SET counter = case_counters.counter + 1
    RETURNING counter INTO v_counter;

    RETURN 'LB-' || p_year || '-' || LPAD(v_counter::TEXT, 4, '0');
END;
$$ LANGUAGE plpgsql;

-- ─────────────────────────────────────────────────────────────────────────────
--  Cases
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TYPE case_type     AS ENUM ('Civil','Criminal','Commercial','Family','Writ');
CREATE TYPE case_status   AS ENUM ('active','pending','closed','adjourned');
CREATE TYPE case_priority AS ENUM ('low','medium','high');

CREATE TABLE IF NOT EXISTS cases (
    id               VARCHAR(36)    PRIMARY KEY,
    case_number      VARCHAR(20)    NOT NULL UNIQUE,
    title            VARCHAR(255)   NOT NULL,
    type             case_type      NOT NULL,
    status           case_status    NOT NULL DEFAULT 'pending',
    priority         case_priority  NOT NULL DEFAULT 'medium',
    client_id        VARCHAR(36)    NOT NULL,
    chamber_id       VARCHAR(36)    NOT NULL,
    lead_lawyer_id   VARCHAR(36),
    court            VARCHAR(255)   NOT NULL DEFAULT '',
    judge            VARCHAR(255)   NOT NULL DEFAULT '',
    filed_date       DATE,
    next_hearing_date DATE,
    description      TEXT           NOT NULL DEFAULT '',
    created_by       VARCHAR(36)    NOT NULL,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cases_chamber_id      ON cases (chamber_id);
CREATE INDEX IF NOT EXISTS idx_cases_client_id       ON cases (client_id);
CREATE INDEX IF NOT EXISTS idx_cases_status          ON cases (status);
CREATE INDEX IF NOT EXISTS idx_cases_type            ON cases (type);
CREATE INDEX IF NOT EXISTS idx_cases_priority        ON cases (priority);
CREATE INDEX IF NOT EXISTS idx_cases_filed_date      ON cases (filed_date);
CREATE INDEX IF NOT EXISTS idx_cases_next_hearing    ON cases (next_hearing_date);
-- Full-text search on title + case_number
CREATE INDEX IF NOT EXISTS idx_cases_title_fts       ON cases USING gin(to_tsvector('english', title));

CREATE TRIGGER trg_cases_updated_at
    BEFORE UPDATE ON cases
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ─────────────────────────────────────────────────────────────────────────────
--  Hearings
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TYPE hearing_type   AS ENUM ('Mention','Trial','Arguments','Judgment','Bail','Injunction','Other');
CREATE TYPE hearing_status AS ENUM ('scheduled','completed','adjourned','cancelled');

CREATE TABLE IF NOT EXISTS hearings (
    id           VARCHAR(36)     PRIMARY KEY,
    case_id      VARCHAR(36)     NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
    chamber_id   VARCHAR(36)     NOT NULL,
    title        VARCHAR(255)    NOT NULL,
    scheduled_at TIMESTAMPTZ     NOT NULL,
    court        VARCHAR(255)    NOT NULL,
    room         VARCHAR(100)    NOT NULL DEFAULT '',
    type         hearing_type    NOT NULL,
    purpose      TEXT            NOT NULL DEFAULT '',
    status       hearing_status  NOT NULL DEFAULT 'scheduled',
    notes        TEXT            NOT NULL DEFAULT '',
    created_by   VARCHAR(36)     NOT NULL,
    created_at   TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_hearings_case_id      ON hearings (case_id);
CREATE INDEX IF NOT EXISTS idx_hearings_chamber_id   ON hearings (chamber_id);
CREATE INDEX IF NOT EXISTS idx_hearings_scheduled_at ON hearings (scheduled_at);
CREATE INDEX IF NOT EXISTS idx_hearings_status       ON hearings (status);
CREATE INDEX IF NOT EXISTS idx_hearings_court        ON hearings (court);
-- Composite: upcoming hearings query
CREATE INDEX IF NOT EXISTS idx_hearings_upcoming     ON hearings (case_id, scheduled_at)
    WHERE status = 'scheduled';

CREATE TRIGGER trg_hearings_updated_at
    BEFORE UPDATE ON hearings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
