-- +goose Up
-- +goose StatementBegin
-- the sprints and releases an import made, or joined, by the ID each has in the other tool, so that a run that is
-- picked up again doesn't make them twice
ALTER TABLE thunderdome.project_import ADD COLUMN structures jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_import DROP COLUMN structures;
-- +goose StatementEnd
