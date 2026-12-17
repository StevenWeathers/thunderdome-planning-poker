-- +goose Up
-- +goose StatementBegin
-- the features an organization, department or team has hidden from its navigation and pages. Only presentation, so
-- nothing of a feature is removed and it comes back when its row is.
CREATE TABLE IF NOT EXISTS thunderdome.organization_hidden_feature (
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    feature VARCHAR(40) NOT NULL,
    PRIMARY KEY (organization_id, feature)
);
CREATE TABLE IF NOT EXISTS thunderdome.department_hidden_feature (
    department_id UUID NOT NULL REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    feature VARCHAR(40) NOT NULL,
    PRIMARY KEY (department_id, feature)
);
CREATE TABLE IF NOT EXISTS thunderdome.team_hidden_feature (
    team_id UUID NOT NULL REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    feature VARCHAR(40) NOT NULL,
    PRIMARY KEY (team_id, feature)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.team_hidden_feature;
DROP TABLE IF EXISTS thunderdome.department_hidden_feature;
DROP TABLE IF EXISTS thunderdome.organization_hidden_feature;
-- +goose StatementEnd
