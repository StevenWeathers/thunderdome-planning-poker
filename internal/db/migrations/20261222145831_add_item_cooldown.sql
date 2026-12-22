-- +goose Up
-- +goose StatementBegin
-- the cooldown a work item is in, named by the sprint it follows. Such an item is in no sprint, so it counts in none.
ALTER TABLE thunderdome.project_item
    ADD COLUMN cooldown_sprint_id UUID REFERENCES thunderdome.project_sprint (id) ON DELETE SET NULL,
    ADD CONSTRAINT project_item_sprint_or_cooldown CHECK (sprint_id IS NULL OR cooldown_sprint_id IS NULL);
CREATE INDEX project_item_cooldown_sprint_idx ON thunderdome.project_item (cooldown_sprint_id)
    WHERE cooldown_sprint_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item
    DROP CONSTRAINT project_item_sprint_or_cooldown,
    DROP COLUMN cooldown_sprint_id;
-- +goose StatementEnd
