-- Configurable feature limits per subscription plan (masteradmin editable)
CREATE TABLE IF NOT EXISTS plan_features (
    id                      VARCHAR(36)  PRIMARY KEY,
    plan                    VARCHAR(20)  NOT NULL UNIQUE,
    -- Capacity limits  (-1 = unlimited)
    max_users               INT          NOT NULL DEFAULT 5,
    max_cases               INT          NOT NULL DEFAULT 100,
    ai_messages_per_month   INT          NOT NULL DEFAULT 50,
    documents_per_month     INT          NOT NULL DEFAULT 10,
    -- Feature toggles
    ai_enabled              BOOLEAN      NOT NULL DEFAULT TRUE,
    billing_enabled         BOOLEAN      NOT NULL DEFAULT FALSE,
    documents_enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    advanced_reports        BOOLEAN      NOT NULL DEFAULT FALSE,
    api_access              BOOLEAN      NOT NULL DEFAULT FALSE,
    priority_support        BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE TRIGGER trg_plan_features_updated_at
    BEFORE UPDATE ON plan_features
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

INSERT INTO plan_features
    (id, plan, max_users, max_cases, ai_messages_per_month, documents_per_month,
     ai_enabled, billing_enabled, documents_enabled, advanced_reports, api_access, priority_support)
VALUES
    ('plf-starter-0000000000', 'starter',    5,   100,   50,   10, TRUE,  FALSE, TRUE,  FALSE, FALSE, FALSE),
    ('plf-pro-000000000000000', 'pro',       20,  1000,  500,  100, TRUE,  TRUE,  TRUE,  TRUE,  FALSE, TRUE),
    ('plf-enterprise-00000000', 'enterprise', -1,   -1,   -1,   -1, TRUE,  TRUE,  TRUE,  TRUE,  TRUE,  TRUE)
ON CONFLICT (plan) DO NOTHING;
