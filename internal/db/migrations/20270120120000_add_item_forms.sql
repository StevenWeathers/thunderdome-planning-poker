-- +goose Up
-- +goose StatementBegin
-- a template can be offered as an intake form, asking for the title and the fields named here
ALTER TABLE thunderdome.project_item_template
    ADD COLUMN is_form BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN form_intro TEXT NOT NULL DEFAULT '',
    ADD COLUMN form_fields TEXT[] NOT NULL DEFAULT '{}';

-- one row for each work item made through a form, which keeps people to so many an hour
CREATE TABLE thunderdome.project_item_form_submission (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_item_form_submission_user ON thunderdome.project_item_form_submission(project_id, user_id, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_form_submission;
ALTER TABLE thunderdome.project_item_template DROP COLUMN form_fields, DROP COLUMN form_intro, DROP COLUMN is_form;
-- +goose StatementEnd
