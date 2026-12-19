-- +goose Up
-- +goose StatementBegin
-- the catalog skills a work item needs
CREATE TABLE thunderdome.project_item_skill (
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES thunderdome.organization_skill(id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, skill_id)
);
CREATE INDEX project_item_skill_skill_idx ON thunderdome.project_item_skill (skill_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_item_skill;
-- +goose StatementEnd
