-- ─────────────────────────────────────────────────────────────────────────────
--  Auto-update trigger
-- ─────────────────────────────────────────────────────────────────────────────
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

-- ─────────────────────────────────────────────────────────────────────────────
--  Invoice number generator   →   INV-2024-0001
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS invoice_counters (
    year    INTEGER PRIMARY KEY,
    counter INTEGER NOT NULL DEFAULT 0
);

CREATE OR REPLACE FUNCTION next_invoice_number(p_year INTEGER) RETURNS TEXT AS $$
DECLARE v_counter INTEGER;
BEGIN
    INSERT INTO invoice_counters (year, counter) VALUES (p_year, 1)
    ON CONFLICT (year) DO UPDATE SET counter = invoice_counters.counter + 1
    RETURNING counter INTO v_counter;
    RETURN 'INV-' || p_year || '-' || LPAD(v_counter::TEXT, 4, '0');
END;
$$ LANGUAGE plpgsql;

-- ─────────────────────────────────────────────────────────────────────────────
--  ENUMs
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TYPE invoice_status  AS ENUM ('unpaid','partial','paid','overdue','cancelled');
CREATE TYPE payment_method  AS ENUM ('cash','bkash','bank_transfer','stripe','card');
CREATE TYPE payment_status  AS ENUM ('pending','completed','failed','refunded');
CREATE TYPE sub_plan        AS ENUM ('starter','pro','enterprise');
CREATE TYPE sub_status      AS ENUM ('active','expired','suspended','cancelled');
CREATE TYPE billing_cycle   AS ENUM ('monthly','yearly');

-- ─────────────────────────────────────────────────────────────────────────────
--  Invoices
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS invoices (
    id             VARCHAR(36)      PRIMARY KEY,
    invoice_number VARCHAR(20)      NOT NULL UNIQUE,
    case_id        VARCHAR(36),                         -- nullable (non-case invoices)
    client_id      VARCHAR(36)      NOT NULL,
    chamber_id     VARCHAR(36)      NOT NULL,
    amount         NUMERIC(12,2)    NOT NULL CHECK (amount > 0),
    paid           NUMERIC(12,2)    NOT NULL DEFAULT 0  CHECK (paid >= 0),
    status         invoice_status   NOT NULL DEFAULT 'unpaid',
    currency       VARCHAR(5)       NOT NULL DEFAULT 'BDT',
    due_date       DATE,
    paid_date      TIMESTAMPTZ,
    description    TEXT             NOT NULL DEFAULT '',
    items          JSONB            NOT NULL DEFAULT '[]',
    notes          TEXT             NOT NULL DEFAULT '',
    created_by     VARCHAR(36)      NOT NULL,
    created_at     TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ      NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_paid_lte_amount CHECK (paid <= amount + 0.01)
);

CREATE INDEX IF NOT EXISTS idx_invoices_chamber_id  ON invoices (chamber_id);
CREATE INDEX IF NOT EXISTS idx_invoices_client_id   ON invoices (client_id);
CREATE INDEX IF NOT EXISTS idx_invoices_case_id     ON invoices (case_id) WHERE case_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_status      ON invoices (status);
CREATE INDEX IF NOT EXISTS idx_invoices_due_date    ON invoices (due_date);
-- Partial index: unpaid/partial invoices (most-queried subset)
CREATE INDEX IF NOT EXISTS idx_invoices_outstanding ON invoices (chamber_id, due_date)
    WHERE status IN ('unpaid', 'partial', 'overdue');

CREATE TRIGGER trg_invoices_updated_at
    BEFORE UPDATE ON invoices
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ─────────────────────────────────────────────────────────────────────────────
--  Payments  (one invoice can have many partial payments)
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS payments (
    id          VARCHAR(36)      PRIMARY KEY,
    invoice_id  VARCHAR(36)      NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    chamber_id  VARCHAR(36)      NOT NULL,
    amount      NUMERIC(12,2)    NOT NULL CHECK (amount > 0),
    method      payment_method   NOT NULL,
    reference   TEXT             NOT NULL DEFAULT '',   -- bKash TrxID, bank ref, etc.
    intent_id   TEXT             NOT NULL DEFAULT '',   -- Stripe PaymentIntent ID
    status      payment_status   NOT NULL DEFAULT 'completed',
    notes       TEXT             NOT NULL DEFAULT '',
    paid_at     TIMESTAMPTZ      NOT NULL,
    recorded_by VARCHAR(36)      NOT NULL,
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payments_invoice_id  ON payments (invoice_id);
CREATE INDEX IF NOT EXISTS idx_payments_chamber_id  ON payments (chamber_id);
CREATE INDEX IF NOT EXISTS idx_payments_intent_id   ON payments (intent_id) WHERE intent_id <> '';
CREATE INDEX IF NOT EXISTS idx_payments_status      ON payments (status);

-- ─────────────────────────────────────────────────────────────────────────────
--  Subscriptions
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS subscriptions (
    id            VARCHAR(36)    PRIMARY KEY,
    chamber_id    VARCHAR(36)    NOT NULL,
    plan          sub_plan       NOT NULL,
    status        sub_status     NOT NULL DEFAULT 'active',
    amount        NUMERIC(12,2)  NOT NULL,
    currency      VARCHAR(5)     NOT NULL DEFAULT 'BDT',
    billing_cycle billing_cycle  NOT NULL,
    started_at    TIMESTAMPTZ    NOT NULL,
    expires_at    TIMESTAMPTZ    NOT NULL,
    auto_renew    BOOLEAN        NOT NULL DEFAULT TRUE,
    created_by    VARCHAR(36)    NOT NULL,
    created_at    TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_chamber_id ON subscriptions (chamber_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_status     ON subscriptions (status);
CREATE INDEX IF NOT EXISTS idx_subscriptions_expires_at ON subscriptions (expires_at);
-- Only one active sub per chamber enforced at application layer; add unique if desired:
-- CREATE UNIQUE INDEX idx_subscriptions_active ON subscriptions (chamber_id) WHERE status='active';

CREATE TRIGGER trg_subscriptions_updated_at
    BEFORE UPDATE ON subscriptions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- ─────────────────────────────────────────────────────────────────────────────
--  Subscription payments  (renewal history)
-- ─────────────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS subscription_payments (
    id              VARCHAR(36)    PRIMARY KEY,
    subscription_id VARCHAR(36)    NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    chamber_id      VARCHAR(36)    NOT NULL,
    amount          NUMERIC(12,2)  NOT NULL,
    plan            sub_plan       NOT NULL,
    months          INTEGER        NOT NULL CHECK (months BETWEEN 1 AND 12),
    method          payment_method NOT NULL,
    reference       TEXT           NOT NULL DEFAULT '',
    valid_from      TIMESTAMPTZ    NOT NULL,
    valid_until     TIMESTAMPTZ    NOT NULL,
    recorded_by     VARCHAR(36)    NOT NULL,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sub_payments_sub_id ON subscription_payments (subscription_id);
