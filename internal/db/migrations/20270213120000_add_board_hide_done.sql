-- +goose Up
-- +goose StatementBegin
-- how long a done card stays on the board when it isn't in a sprint that is running, 0 for always
ALTER TABLE thunderdome.project_setting
    ADD COLUMN board_hide_done_after_days INTEGER NOT NULL DEFAULT 14
        CHECK (board_hide_done_after_days BETWEEN 0 AND 365);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_setting DROP COLUMN board_hide_done_after_days;
-- +goose StatementEnd
