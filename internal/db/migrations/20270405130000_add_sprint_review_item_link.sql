-- +goose Up
-- where an item imported from a file or another tool came from
ALTER TABLE thunderdome.sprint_review_item ADD COLUMN link text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE thunderdome.sprint_review_item DROP COLUMN link;
