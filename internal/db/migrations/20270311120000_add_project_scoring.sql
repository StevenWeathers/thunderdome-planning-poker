-- +goose Up
-- +goose StatementBegin
-- how a project scores its work items to rank them: one of the models, reading custom fields of the project
CREATE TABLE thunderdome.project_scoring_model (
    project_id UUID PRIMARY KEY REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    model VARCHAR(10) NOT NULL CHECK (model IN ('rice', 'ice', 'wsjf', 'moscow', 'custom')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- the fields a model reads. A field in use can't be deleted, as the scores would silently go.
CREATE TABLE thunderdome.project_scoring_input (
    project_id UUID NOT NULL REFERENCES thunderdome.project_scoring_model(project_id) ON DELETE CASCADE,
    field_id UUID NOT NULL REFERENCES thunderdome.item_custom_field(id) ,
    role VARCHAR(30) NOT NULL,
    weight NUMERIC(10, 3) NOT NULL DEFAULT 1,
    position INTEGER NOT NULL,
    PRIMARY KEY (project_id, field_id)
);

CREATE INDEX idx_project_scoring_input_field_id ON thunderdome.project_scoring_input(field_id);

-- the score of an item under its project's model, empty for an item the model can't score
ALTER TABLE thunderdome.project_item ADD COLUMN score NUMERIC(20, 2);

CREATE INDEX idx_project_item_score ON thunderdome.project_item(project_id, score DESC NULLS LAST)
    WHERE score IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_project_item_score;
ALTER TABLE thunderdome.project_item DROP COLUMN score;
DROP TABLE thunderdome.project_scoring_input;
DROP TABLE thunderdome.project_scoring_model;
-- +goose StatementEnd
