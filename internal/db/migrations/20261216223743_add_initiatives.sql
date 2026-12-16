-- +goose Up
-- +goose StatementBegin

-- An initiative groups epics and work items from several projects into one effort of a team, department or
-- organization, with an owner, dates and a status. Its progress is the share of that work that is done.
CREATE TABLE thunderdome.initiative (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    owner_user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    status VARCHAR(10) NOT NULL DEFAULT 'planned',
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_initiative_scope CHECK (num_nonnulls(team_id, department_id, organization_id) = 1),
    CONSTRAINT check_initiative_dates CHECK (end_date >= start_date),
    CONSTRAINT check_initiative_status CHECK (status IN ('planned', 'on_track', 'at_risk', 'off_track', 'done'))
);

CREATE INDEX initiative_team_idx ON thunderdome.initiative (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX initiative_department_idx ON thunderdome.initiative (department_id) WHERE department_id IS NOT NULL;
CREATE INDEX initiative_organization_idx ON thunderdome.initiative (organization_id) WHERE organization_id IS NOT NULL;
CREATE INDEX initiative_owner_idx ON thunderdome.initiative (owner_user_id) WHERE owner_user_id IS NOT NULL;

-- the epics and work items of an initiative, and the team whose column of the planning board each is placed in
CREATE TABLE thunderdome.initiative_item (
    initiative_id UUID NOT NULL REFERENCES thunderdome.initiative(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE SET NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (initiative_id, item_id)
);

CREATE INDEX initiative_item_item_idx ON thunderdome.initiative_item (item_id);
CREATE INDEX initiative_item_team_idx ON thunderdome.initiative_item (team_id) WHERE team_id IS NOT NULL;

-- the teams whose column of the planning board an initiative is placed in
CREATE TABLE thunderdome.initiative_team (
    initiative_id UUID NOT NULL REFERENCES thunderdome.initiative(id) ON DELETE CASCADE,
    team_id UUID NOT NULL REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (initiative_id, team_id)
);

CREATE INDEX initiative_team_team_idx ON thunderdome.initiative_team (team_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.initiative_team;
DROP TABLE IF EXISTS thunderdome.initiative_item;
DROP TABLE IF EXISTS thunderdome.initiative;

-- +goose StatementEnd
