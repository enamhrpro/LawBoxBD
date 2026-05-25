-- workflow_db: Approval workflows, tasks, SLA, escalations

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ── Workflow templates ────────────────────────────────────────────────────────

CREATE TABLE workflow_templates (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id    UUID,                         -- NULL = system-wide template
    name          VARCHAR(200) NOT NULL,
    description   TEXT,
    entity_type   VARCHAR(30) NOT NULL,          -- case | document | invoice | user
    steps         JSONB NOT NULL DEFAULT '[]',   -- ordered list of step definitions
    is_active     BOOLEAN NOT NULL DEFAULT true,
    created_by    UUID,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_wf_template_chamber ON workflow_templates(chamber_id);
CREATE INDEX idx_wf_template_entity  ON workflow_templates(entity_type);

-- ── Workflow instances ────────────────────────────────────────────────────────

CREATE TABLE workflow_instances (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    template_id    UUID NOT NULL REFERENCES workflow_templates(id),
    chamber_id     UUID NOT NULL,
    entity_type    VARCHAR(30) NOT NULL,
    entity_id      UUID NOT NULL,
    initiated_by   UUID NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'pending',
    -- pending | in_progress | approved | rejected | cancelled | escalated
    current_step   INTEGER NOT NULL DEFAULT 0,
    total_steps    INTEGER NOT NULL DEFAULT 0,
    due_date       TIMESTAMPTZ,
    completed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_wf_inst_chamber ON workflow_instances(chamber_id);
CREATE INDEX idx_wf_inst_entity  ON workflow_instances(entity_type, entity_id);
CREATE INDEX idx_wf_inst_status  ON workflow_instances(status);

-- ── Workflow steps ────────────────────────────────────────────────────────────

CREATE TABLE workflow_steps (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    instance_id     UUID NOT NULL REFERENCES workflow_instances(id) ON DELETE CASCADE,
    step_index      INTEGER NOT NULL,
    step_name       VARCHAR(100) NOT NULL,
    assignee_id     UUID,
    assignee_role   VARCHAR(30),
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    -- pending | in_progress | approved | rejected | skipped
    action          VARCHAR(30),       -- approve | reject | review | sign
    comment         TEXT,
    due_date        TIMESTAMPTZ,
    sla_hours       INTEGER,
    escalated_to    UUID,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_wf_steps_instance ON workflow_steps(instance_id);
CREATE INDEX idx_wf_steps_assignee ON workflow_steps(assignee_id);
CREATE INDEX idx_wf_steps_status   ON workflow_steps(status);

-- ── Tasks ─────────────────────────────────────────────────────────────────────

CREATE TABLE tasks (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id      UUID NOT NULL,
    case_id         UUID,
    workflow_step_id UUID REFERENCES workflow_steps(id),
    title           VARCHAR(300) NOT NULL,
    description     TEXT,
    assigned_to     UUID,
    assigned_by     UUID,
    priority        VARCHAR(10) NOT NULL DEFAULT 'medium',  -- low | medium | high | urgent
    status          VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending | in_progress | done | cancelled
    due_date        TIMESTAMPTZ,
    reminder_at     TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    labels          TEXT[],
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_tasks_chamber    ON tasks(chamber_id);
CREATE INDEX idx_tasks_case       ON tasks(case_id);
CREATE INDEX idx_tasks_assigned   ON tasks(assigned_to);
CREATE INDEX idx_tasks_status     ON tasks(status);
CREATE INDEX idx_tasks_due        ON tasks(due_date) WHERE status != 'done';

-- ── SLA tracking ──────────────────────────────────────────────────────────────

CREATE TABLE sla_rules (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chamber_id       UUID,
    name             VARCHAR(100) NOT NULL,
    entity_type      VARCHAR(30) NOT NULL,
    condition        JSONB,         -- JSON condition that triggers this SLA
    warning_hours    INTEGER NOT NULL,
    breach_hours     INTEGER NOT NULL,
    action_on_breach VARCHAR(30),   -- escalate | notify | auto_reject
    is_active        BOOLEAN NOT NULL DEFAULT true,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sla_events (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rule_id        UUID NOT NULL REFERENCES sla_rules(id),
    instance_id    UUID,
    task_id        UUID,
    event_type     VARCHAR(20) NOT NULL, -- warning | breach | resolved
    triggered_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Escalations ───────────────────────────────────────────────────────────────

CREATE TABLE escalations (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    instance_id     UUID REFERENCES workflow_instances(id),
    task_id         UUID REFERENCES tasks(id),
    from_user_id    UUID,
    to_user_id      UUID NOT NULL,
    reason          TEXT NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending | acknowledged | resolved
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_esc_instance ON escalations(instance_id);
CREATE INDEX idx_esc_to_user  ON escalations(to_user_id);
