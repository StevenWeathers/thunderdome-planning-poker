-- +goose Up
-- +goose StatementBegin

-- An objective belongs to exactly one team, department or organization, and may roll up to one of a parent scope.
CREATE TABLE thunderdome.objective (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    -- the person accountable for it, empty when they leave
    owner_user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    -- the objective this one rolls up to, which is of the same scope or one above it
    parent_id UUID REFERENCES thunderdome.objective(id) ON DELETE SET NULL,
    period_kind VARCHAR(10) NOT NULL DEFAULT 'quarter',
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    status VARCHAR(10) NOT NULL DEFAULT 'on_track',
    status_note TEXT NOT NULL DEFAULT '',
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_objective_scope CHECK (num_nonnulls(team_id, department_id, organization_id) = 1),
    CONSTRAINT check_objective_period_kind CHECK (period_kind IN ('quarter', 'custom')),
    CONSTRAINT check_objective_period CHECK (period_end >= period_start),
    CONSTRAINT check_objective_status CHECK (status IN ('on_track', 'at_risk', 'off_track')),
    CONSTRAINT check_objective_parent_self CHECK (parent_id IS NULL OR parent_id <> id)
);

CREATE INDEX objective_team_idx ON thunderdome.objective (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX objective_department_idx ON thunderdome.objective (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX objective_organization_idx ON thunderdome.objective (organization_id) WHERE organization_id IS NOT NULL;
CREATE INDEX objective_parent_idx ON thunderdome.objective (parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX objective_owner_idx ON thunderdome.objective (owner_user_id) WHERE owner_user_id IS NOT NULL;

-- What an objective is measured by. A manual key result is moved from its start to its target by hand, the others are
-- the share of linked work that is done.
CREATE TABLE thunderdome.objective_key_result (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    objective_id UUID NOT NULL REFERENCES thunderdome.objective(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    unit VARCHAR(20) NOT NULL DEFAULT '',
    source VARCHAR(10) NOT NULL DEFAULT 'manual',
    start_value DOUBLE PRECISION NOT NULL DEFAULT 0,
    target_value DOUBLE PRECISION NOT NULL DEFAULT 100,
    current_value DOUBLE PRECISION NOT NULL DEFAULT 0,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_objective_key_result_source CHECK (source IN ('manual', 'items', 'epics', 'releases'))
);

CREATE INDEX objective_key_result_objective_idx ON thunderdome.objective_key_result (objective_id, position);

-- the work items and epics, and the releases, that a computed key result counts
CREATE TABLE thunderdome.objective_key_result_item (
    key_result_id UUID NOT NULL REFERENCES thunderdome.objective_key_result(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (key_result_id, item_id)
);

CREATE INDEX objective_key_result_item_item_idx ON thunderdome.objective_key_result_item (item_id);

CREATE TABLE thunderdome.objective_key_result_release (
    key_result_id UUID NOT NULL REFERENCES thunderdome.objective_key_result(id) ON DELETE CASCADE,
    release_id UUID NOT NULL REFERENCES thunderdome.project_release(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (key_result_id, release_id)
);

CREATE INDEX objective_key_result_release_release_idx ON thunderdome.objective_key_result_release (release_id);

-- the history of check-ins: the confidence, the note and the progress at the time, and the values that were set by hand
CREATE TABLE thunderdome.objective_update (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    objective_id UUID NOT NULL REFERENCES thunderdome.objective(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    status VARCHAR(10) NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    progress DOUBLE PRECISION NOT NULL DEFAULT 0,
    key_results JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_objective_update_status CHECK (status IN ('on_track', 'at_risk', 'off_track'))
);

CREATE INDEX objective_update_objective_idx ON thunderdome.objective_update (objective_id, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.objective_update;
DROP TABLE IF EXISTS thunderdome.objective_key_result_release;
DROP TABLE IF EXISTS thunderdome.objective_key_result_item;
DROP TABLE IF EXISTS thunderdome.objective_key_result;
DROP TABLE IF EXISTS thunderdome.objective;

-- +goose StatementEnd
