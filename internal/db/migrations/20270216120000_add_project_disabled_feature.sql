-- +goose Up
-- +goose StatementBegin
-- the features a project's admins have turned off. Listing those turned off keeps new features on everywhere.
CREATE TABLE thunderdome.project_disabled_feature (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    feature VARCHAR(32) NOT NULL,
    PRIMARY KEY (project_id, feature)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_disabled_feature;
-- +goose StatementEnd
