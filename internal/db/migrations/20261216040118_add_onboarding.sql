-- +goose Up
-- Reusable onboarding checklists. A template belongs to one organization, department or team, and its steps are kept
-- as they were written in steps, a list of {id, text, link, dueOffsetDays}.
CREATE TABLE thunderdome.onboarding_template (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    steps JSONB NOT NULL DEFAULT '[]',
    -- start a checklist for each member who joins a team the template applies to
    auto_start BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (num_nonnulls(organization_id, department_id, team_id) = 1)
);

CREATE INDEX onboarding_template_organization_idx ON thunderdome.onboarding_template (organization_id) WHERE organization_id IS NOT NULL;
CREATE INDEX onboarding_template_department_idx ON thunderdome.onboarding_template (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX onboarding_template_team_idx ON thunderdome.onboarding_template (team_id) WHERE team_id IS NOT NULL;

-- A checklist started for a member of a team. Its title and steps are copied from the template, so that changing the
-- template leaves the ones in progress as they are. buddy_id is who follows it along with the member.
CREATE TABLE thunderdome.onboarding (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id UUID NOT NULL REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    buddy_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    template_id UUID REFERENCES thunderdome.onboarding_template(id) ON DELETE SET NULL,
    title VARCHAR(100) NOT NULL,
    started_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ
);

CREATE INDEX onboarding_team_idx ON thunderdome.onboarding (team_id, started_at DESC);
CREATE INDEX onboarding_user_idx ON thunderdome.onboarding (user_id) WHERE completed_at IS NULL;
CREATE INDEX onboarding_buddy_idx ON thunderdome.onboarding (buddy_id) WHERE completed_at IS NULL;
-- a template is started once for a member while it is in progress
CREATE UNIQUE INDEX onboarding_open_template_idx ON thunderdome.onboarding (team_id, user_id, template_id)
    WHERE completed_at IS NULL AND template_id IS NOT NULL;

CREATE TABLE thunderdome.onboarding_step (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    onboarding_id UUID NOT NULL REFERENCES thunderdome.onboarding(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    text VARCHAR(255) NOT NULL,
    link VARCHAR(2048) NOT NULL DEFAULT '',
    due_on DATE,
    done_at TIMESTAMPTZ,
    done_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    -- the work item made for the step, when the checklist was started with a project
    work_item_id UUID,
    project_id UUID
);

CREATE INDEX onboarding_step_onboarding_idx ON thunderdome.onboarding_step (onboarding_id, position);

-- +goose Down
DROP TABLE thunderdome.onboarding_step;
DROP TABLE thunderdome.onboarding;
DROP TABLE thunderdome.onboarding_template;
