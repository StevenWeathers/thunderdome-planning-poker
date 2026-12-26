-- +goose Up
-- +goose StatementBegin

-- Labels and templates belong to an owner, and are seen by the boards of the owners under it too.
CREATE TABLE thunderdome.sketchboard_label (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) NOT NULL,
    color VARCHAR(16) NOT NULL DEFAULT 'gray',
    project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    CONSTRAINT check_sketchboard_label_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    )
);

CREATE UNIQUE INDEX sketchboard_label_name_idx ON thunderdome.sketchboard_label
    (COALESCE(project_id, team_id, department_id, organization_id), lower(name));

CREATE TABLE thunderdome.sketchboard_board_label (
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES thunderdome.sketchboard_label(id) ON DELETE CASCADE,
    PRIMARY KEY (sketchboard_id, label_id)
);

CREATE INDEX sketchboard_board_label_label_idx ON thunderdome.sketchboard_board_label (label_id);

CREATE TABLE thunderdome.sketchboard_favorite (
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    PRIMARY KEY (sketchboard_id, user_id)
);

CREATE INDEX sketchboard_favorite_user_idx ON thunderdome.sketchboard_favorite (user_id);

CREATE TABLE thunderdome.sketchboard_template (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    -- the elements and canvas color, as they were on the board it was saved from
    data JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_sketchboard_template_owner CHECK (
        num_nonnulls(project_id, team_id, department_id, organization_id) = 1
    )
);

CREATE UNIQUE INDEX sketchboard_template_name_idx ON thunderdome.sketchboard_template
    (COALESCE(project_id, team_id, department_id, organization_id), lower(name));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.sketchboard_template;
DROP TABLE IF EXISTS thunderdome.sketchboard_favorite;
DROP TABLE IF EXISTS thunderdome.sketchboard_board_label;
DROP TABLE IF EXISTS thunderdome.sketchboard_label;

-- +goose StatementEnd
