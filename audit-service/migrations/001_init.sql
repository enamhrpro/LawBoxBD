-- audit_db: Immutable audit log, security events, compliance reports
-- This table is APPEND-ONLY — no UPDATE or DELETE should ever run on audit_log.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ── Immutable audit log ───────────────────────────────────────────────────────

CREATE TABLE audit_log (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    -- Who
    actor_id        UUID,
    actor_email     VARCHAR(300),
    actor_role      VARCHAR(30),
    actor_ip        VARCHAR(45),
    actor_user_agent TEXT,
    -- Which tenant
    chamber_id      UUID,
    -- What
    action          VARCHAR(60) NOT NULL,   -- user.login | case.create | document.delete | role.change ...
    resource_type   VARCHAR(30),
    resource_id     VARCHAR(100),
    -- Context
    request_id      UUID,
    service         VARCHAR(30) NOT NULL,   -- auth | case | billing | document | ai | workflow ...
    method          VARCHAR(10),            -- GET | POST | PUT | DELETE
    path            VARCHAR(500),
    -- Outcome
    status          VARCHAR(10) NOT NULL,   -- success | failure | denied
    status_code     INTEGER,
    -- Payload (sanitized — no passwords, no PII beyond what's needed for compliance)
    old_values      JSONB,
    new_values      JSONB,
    metadata        JSONB,
    -- Integrity
    prev_hash       VARCHAR(64),  -- SHA-256 of previous row's hash (chain integrity)
    row_hash        VARCHAR(64),  -- SHA-256(id||actor_id||action||resource_id||created_at||prev_hash)
    -- Time
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
) PARTITION BY RANGE (created_at);

-- Monthly partitions
CREATE TABLE audit_log_y2025_m01 PARTITION OF audit_log FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE audit_log_y2025_m02 PARTITION OF audit_log FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
CREATE TABLE audit_log_y2025_m03 PARTITION OF audit_log FOR VALUES FROM ('2025-03-01') TO ('2025-04-01');
CREATE TABLE audit_log_y2025_m04 PARTITION OF audit_log FOR VALUES FROM ('2025-04-01') TO ('2025-05-01');
CREATE TABLE audit_log_y2025_m05 PARTITION OF audit_log FOR VALUES FROM ('2025-05-01') TO ('2025-06-01');
CREATE TABLE audit_log_y2025_m06 PARTITION OF audit_log FOR VALUES FROM ('2025-06-01') TO ('2025-07-01');
CREATE TABLE audit_log_y2025_m07 PARTITION OF audit_log FOR VALUES FROM ('2025-07-01') TO ('2025-08-01');
CREATE TABLE audit_log_y2025_m08 PARTITION OF audit_log FOR VALUES FROM ('2025-08-01') TO ('2025-09-01');
CREATE TABLE audit_log_y2025_m09 PARTITION OF audit_log FOR VALUES FROM ('2025-09-01') TO ('2025-10-01');
CREATE TABLE audit_log_y2025_m10 PARTITION OF audit_log FOR VALUES FROM ('2025-10-01') TO ('2025-11-01');
CREATE TABLE audit_log_y2025_m11 PARTITION OF audit_log FOR VALUES FROM ('2025-11-01') TO ('2025-12-01');
CREATE TABLE audit_log_y2025_m12 PARTITION OF audit_log FOR VALUES FROM ('2025-12-01') TO ('2026-01-01');
CREATE TABLE audit_log_y2026_m01 PARTITION OF audit_log FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');
CREATE TABLE audit_log_y2026_m02 PARTITION OF audit_log FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
CREATE TABLE audit_log_y2026_m03 PARTITION OF audit_log FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
CREATE TABLE audit_log_y2026_m04 PARTITION OF audit_log FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');
CREATE TABLE audit_log_y2026_m05 PARTITION OF audit_log FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');
CREATE TABLE audit_log_y2026_m06 PARTITION OF audit_log FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');

CREATE INDEX idx_audit_actor    ON audit_log(actor_id,    created_at);
CREATE INDEX idx_audit_chamber  ON audit_log(chamber_id,  created_at);
CREATE INDEX idx_audit_action   ON audit_log(action,      created_at);
CREATE INDEX idx_audit_resource ON audit_log(resource_type, resource_id);
CREATE INDEX idx_audit_service  ON audit_log(service,     created_at);
CREATE INDEX idx_audit_status   ON audit_log(status,      created_at);

-- ── Security events (elevated-risk subset of audit_log) ───────────────────────

CREATE TABLE security_events (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    audit_log_id    UUID,                     -- links back to audit_log
    event_class     VARCHAR(30) NOT NULL,      -- auth_failure | brute_force | privilege_escalation | data_exfil | anomaly
    severity        VARCHAR(10) NOT NULL,      -- info | low | medium | high | critical
    actor_id        UUID,
    actor_ip        VARCHAR(45),
    chamber_id      UUID,
    description     TEXT NOT NULL,
    context         JSONB,
    is_resolved     BOOLEAN NOT NULL DEFAULT false,
    resolved_by     UUID,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_sec_events_class    ON security_events(event_class);
CREATE INDEX idx_sec_events_severity ON security_events(severity, created_at);
CREATE INDEX idx_sec_events_actor    ON security_events(actor_id);
CREATE INDEX idx_sec_events_chamber  ON security_events(chamber_id);

-- ── MFA audit trail ───────────────────────────────────────────────────────────

CREATE TABLE mfa_events (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL,
    event_type  VARCHAR(20) NOT NULL, -- enrolled | verified | failed | disabled | reset
    method      VARCHAR(20),          -- totp | sms | email
    ip_address  VARCHAR(45),
    user_agent  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_mfa_user   ON mfa_events(user_id, created_at);

-- ── Compliance report requests ────────────────────────────────────────────────

CREATE TABLE compliance_reports (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id    UUID,
    requested_by  UUID NOT NULL,
    report_type   VARCHAR(30) NOT NULL, -- gdpr_export | access_log | change_history | security_summary
    date_from     DATE NOT NULL,
    date_to       DATE NOT NULL,
    filters       JSONB,
    status        VARCHAR(20) NOT NULL DEFAULT 'pending',
    file_path     VARCHAR(500),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at  TIMESTAMPTZ
);

-- ── ABAC policy store ─────────────────────────────────────────────────────────
-- Attribute-based access control policies used by the API Gateway ABAC middleware.

CREATE TABLE abac_policies (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id   UUID,                  -- NULL = system-wide
    name         VARCHAR(100) NOT NULL,
    description  TEXT,
    subject      JSONB NOT NULL,        -- {role: "advocate", plan: "pro"}
    resource     JSONB NOT NULL,        -- {type: "document", action: "delete"}
    conditions   JSONB,                 -- {time_of_day: "09:00-18:00", ip_range: "..."}
    effect       VARCHAR(10) NOT NULL DEFAULT 'allow', -- allow | deny
    priority     INTEGER NOT NULL DEFAULT 100,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_abac_chamber   ON abac_policies(chamber_id);
CREATE INDEX idx_abac_active    ON abac_policies(is_active, priority);
