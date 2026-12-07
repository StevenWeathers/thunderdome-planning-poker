-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item
    -- hours the work was first expected to take, 0 when nobody estimated it
    ADD COLUMN original_estimate_hours NUMERIC(6, 2) NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item DROP COLUMN original_estimate_hours;
-- +goose StatementEnd
