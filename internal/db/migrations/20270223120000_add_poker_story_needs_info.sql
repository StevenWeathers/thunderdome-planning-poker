-- +goose Up
-- +goose StatementBegin

-- A story the team can't point yet for want of information, with what is missing. It doesn't stop the story being pointed.
ALTER TABLE thunderdome.poker_story
    ADD COLUMN needs_info BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN needs_info_note TEXT NOT NULL DEFAULT '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.poker_story
    DROP COLUMN needs_info,
    DROP COLUMN needs_info_note;

-- +goose StatementEnd
