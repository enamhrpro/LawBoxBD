-- notif_db: Notification templates, delivery queue, logs

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ── Notification channels ─────────────────────────────────────────────────────

CREATE TYPE notif_channel AS ENUM ('email', 'sms', 'push', 'whatsapp', 'in_app');
CREATE TYPE notif_status  AS ENUM ('queued', 'sending', 'sent', 'failed', 'bounced');

-- ── Notification templates ────────────────────────────────────────────────────

CREATE TABLE notif_templates (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id   UUID,                    -- NULL = system-wide
    event_type   VARCHAR(60) NOT NULL,    -- hearing.reminder | invoice.overdue | case.updated | subscription.expiring | task.deadline
    channel      notif_channel NOT NULL,
    language     VARCHAR(5) NOT NULL DEFAULT 'en',
    name         VARCHAR(200) NOT NULL,
    subject      VARCHAR(300),            -- email subject / push title
    body         TEXT NOT NULL,           -- Handlebars-style {{variable}} templates
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(chamber_id, event_type, channel, language)
);

-- Default system templates
INSERT INTO notif_templates (event_type, channel, language, name, subject, body) VALUES
    ('hearing.reminder', 'email', 'en', 'Hearing Reminder Email',
     'Hearing Reminder: {{case_title}} on {{hearing_date}}',
     'Dear {{user_name}},\n\nYou have a hearing scheduled for case {{case_number}} ({{case_title}}) on {{hearing_date}} at {{hearing_time}} in {{court_name}}.\n\nBest regards,\nLawBox'),
    ('hearing.reminder', 'sms', 'en', 'Hearing Reminder SMS',
     NULL,
     'LawBox: Hearing for {{case_number}} on {{hearing_date}} at {{hearing_time}}, {{court_name}}. Reply STOP to unsubscribe.'),
    ('hearing.reminder', 'email', 'bn', 'শুনানির স্মারক ইমেইল',
     'শুনানির স্মারক: {{case_title}} তারিখ {{hearing_date}}',
     'প্রিয় {{user_name}},\n\nআপনার মামলা {{case_number}} ({{case_title}})-এর শুনানি {{hearing_date}} তারিখ {{hearing_time}} টায় {{court_name}}-এ নির্ধারিত হয়েছে।\n\nধন্যবাদ,\nLawBox'),
    ('invoice.overdue', 'email', 'en', 'Invoice Overdue Notice',
     'Invoice {{invoice_number}} is Overdue',
     'Dear {{user_name}},\n\nInvoice {{invoice_number}} for {{amount}} is {{days_overdue}} days overdue. Please arrange payment at your earliest convenience.\n\nLawBox Billing'),
    ('subscription.expiring', 'email', 'en', 'Subscription Expiry Warning',
     'Your LawBox subscription expires in {{days_left}} days',
     'Dear {{chamber_name}},\n\nYour {{plan_name}} subscription expires on {{expiry_date}}. Renew now to avoid service interruption.\n\nLawBox Team'),
    ('task.deadline', 'push', 'en', 'Task Deadline Push',
     'Task Due: {{task_title}}',
     '{{task_title}} is due {{deadline_text}}. Tap to view.'),
    ('case.updated', 'in_app', 'en', 'Case Update In-App',
     'Case {{case_number}} Updated',
     'Case {{case_number}} has been updated: {{update_summary}}');

-- ── User notification preferences ─────────────────────────────────────────────

CREATE TABLE notif_preferences (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id        UUID UNIQUE NOT NULL,
    chamber_id     UUID NOT NULL,
    email_enabled  BOOLEAN NOT NULL DEFAULT true,
    sms_enabled    BOOLEAN NOT NULL DEFAULT true,
    push_enabled   BOOLEAN NOT NULL DEFAULT true,
    whatsapp_enabled BOOLEAN NOT NULL DEFAULT false,
    in_app_enabled BOOLEAN NOT NULL DEFAULT true,
    -- Per-event overrides (JSONB map of event_type → {channel: bool})
    event_overrides JSONB,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notif_pref_user ON notif_preferences(user_id);

-- ── Device tokens for push notifications ─────────────────────────────────────

CREATE TABLE device_tokens (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL,
    token       VARCHAR(500) NOT NULL,
    platform    VARCHAR(20) NOT NULL, -- ios | android | web
    is_active   BOOLEAN NOT NULL DEFAULT true,
    last_seen   TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(user_id, token)
);

CREATE INDEX idx_device_user ON device_tokens(user_id);

-- ── Notification queue / delivery log ─────────────────────────────────────────

CREATE TABLE notifications (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id       UUID,
    user_id          UUID NOT NULL,
    template_id      UUID REFERENCES notif_templates(id),
    event_type       VARCHAR(60) NOT NULL,
    channel          notif_channel NOT NULL,
    recipient        VARCHAR(300) NOT NULL,   -- email addr | phone | device token
    subject          VARCHAR(300),
    body             TEXT NOT NULL,
    status           notif_status NOT NULL DEFAULT 'queued',
    provider         VARCHAR(30),             -- sendgrid | twilio | firebase | meta
    provider_msg_id  VARCHAR(200),
    error_msg        TEXT,
    attempt_count    INTEGER NOT NULL DEFAULT 0,
    next_attempt_at  TIMESTAMPTZ,
    sent_at          TIMESTAMPTZ,
    opened_at        TIMESTAMPTZ,
    metadata         JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notif_user      ON notifications(user_id);
CREATE INDEX idx_notif_status    ON notifications(status, next_attempt_at);
CREATE INDEX idx_notif_chamber   ON notifications(chamber_id);
CREATE INDEX idx_notif_event     ON notifications(event_type);
CREATE INDEX idx_notif_created   ON notifications(created_at);

-- ── Scheduled notifications (for reminders) ───────────────────────────────────

CREATE TABLE scheduled_notifications (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id    UUID,
    user_id       UUID NOT NULL,
    event_type    VARCHAR(60) NOT NULL,
    entity_id     UUID,
    template_vars JSONB NOT NULL DEFAULT '{}',
    channels      notif_channel[] NOT NULL DEFAULT '{email}',
    scheduled_at  TIMESTAMPTZ NOT NULL,
    sent          BOOLEAN NOT NULL DEFAULT false,
    sent_at       TIMESTAMPTZ,
    cancelled     BOOLEAN NOT NULL DEFAULT false,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_sched_pending ON scheduled_notifications(scheduled_at) WHERE sent = false AND cancelled = false;
CREATE INDEX idx_sched_entity  ON scheduled_notifications(entity_id);
