-- +goose Up
-- a person's own objectives in an organization. They are kept apart from the objectives of teams, departments and
-- organizations, whose lists and progress they must never enter.
CREATE TABLE IF NOT EXISTS thunderdome.goal (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    -- the objective this one rolls up to
    objective_id UUID REFERENCES thunderdome.objective(id) ON DELETE SET NULL,
    period_kind VARCHAR(10) NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    status VARCHAR(10) NOT NULL DEFAULT 'on_track',
    status_note TEXT NOT NULL DEFAULT '',
    -- who besides the person and those they report to can see it
    visibility VARCHAR(12) NOT NULL DEFAULT 'leads',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (period_kind IN ('quarter', 'custom')),
    CHECK (period_end >= period_start),
    CHECK (status IN ('on_track', 'at_risk', 'off_track')),
    CHECK (visibility IN ('leads', 'team', 'organization'))
);
CREATE INDEX IF NOT EXISTS goal_user_idx ON thunderdome.goal (user_id, organization_id);
CREATE INDEX IF NOT EXISTS goal_objective_idx ON thunderdome.goal (objective_id) WHERE objective_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS thunderdome.goal_key_result (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    goal_id UUID NOT NULL REFERENCES thunderdome.goal(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    unit VARCHAR(20) NOT NULL DEFAULT '',
    start_value DOUBLE PRECISION NOT NULL DEFAULT 0,
    target_value DOUBLE PRECISION NOT NULL DEFAULT 100,
    current_value DOUBLE PRECISION NOT NULL DEFAULT 0,
    position INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS goal_key_result_goal_idx ON thunderdome.goal_key_result (goal_id, position);

CREATE TABLE IF NOT EXISTS thunderdome.goal_update (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    goal_id UUID NOT NULL REFERENCES thunderdome.goal(id) ON DELETE CASCADE,
    status VARCHAR(10) NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    progress DOUBLE PRECISION NOT NULL DEFAULT 0,
    key_results JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (status IN ('on_track', 'at_risk', 'off_track'))
);
CREATE INDEX IF NOT EXISTS goal_update_goal_idx ON thunderdome.goal_update (goal_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.goal_update;
DROP TABLE IF EXISTS thunderdome.goal_key_result;
DROP TABLE IF EXISTS thunderdome.goal;
