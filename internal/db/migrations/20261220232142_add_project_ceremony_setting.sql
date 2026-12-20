-- +goose Up
-- +goose StatementBegin
-- how a project treats its ceremonies, a project without a row has the defaults
CREATE TABLE thunderdome.project_ceremony_setting (
    project_id UUID PRIMARY KEY REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    -- takes the time of scheduled ceremonies from what members give a sprint, off until an admin turns it on
    subtract_from_capacity BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_ceremony_setting;
-- +goose StatementEnd
