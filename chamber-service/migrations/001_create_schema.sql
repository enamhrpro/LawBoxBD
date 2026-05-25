-- ─────────────────────────────────────────────────────────────
--  Chambers
-- ─────────────────────────────────────────────────────────────
CREATE TYPE chamber_plan   AS ENUM ('starter', 'pro', 'enterprise');
CREATE TYPE chamber_status AS ENUM ('active', 'suspended', 'expired');

CREATE TABLE IF NOT EXISTS chambers (
    id           VARCHAR(36)    PRIMARY KEY,
    name         VARCHAR(100)   NOT NULL,
    slug         VARCHAR(50)    NOT NULL UNIQUE,
    plan         chamber_plan   NOT NULL DEFAULT 'starter',
    status       chamber_status NOT NULL DEFAULT 'active',
    admin_email  VARCHAR(255)   NOT NULL,
    phone        VARCHAR(30)    NOT NULL DEFAULT '',
    address      TEXT           NOT NULL DEFAULT '',
    paid_until   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chambers_slug   ON chambers (slug);
CREATE INDEX IF NOT EXISTS idx_chambers_status ON chambers (status);

-- ─────────────────────────────────────────────────────────────
--  Users (tenant-scoped)
-- ─────────────────────────────────────────────────────────────
CREATE TYPE user_role AS ENUM ('admin', 'advocate', 'clerk', 'client');

CREATE TABLE IF NOT EXISTS users (
    id          VARCHAR(36)  PRIMARY KEY,
    chamber_id  VARCHAR(36)  NOT NULL REFERENCES chambers(id) ON DELETE CASCADE,
    name        VARCHAR(100) NOT NULL,
    email       VARCHAR(255) NOT NULL,
    password    TEXT         NOT NULL,
    role        user_role    NOT NULL DEFAULT 'clerk',
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    -- email unique per chamber (same email can exist in different chambers)
    CONSTRAINT uq_users_email_chamber UNIQUE (email, chamber_id)
);

CREATE INDEX IF NOT EXISTS idx_users_chamber_id ON users (chamber_id);
CREATE INDEX IF NOT EXISTS idx_users_email      ON users (email);
