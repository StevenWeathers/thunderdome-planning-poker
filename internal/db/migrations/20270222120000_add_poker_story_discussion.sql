-- +goose Up
-- +goose StatementBegin

-- Why a round went the way it did: discussion notes on a story, and the reason for the points it was given. A vote's own
-- reason is kept in the vote.
ALTER TABLE thunderdome.poker_story
    ADD COLUMN notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN final_rationale TEXT NOT NULL DEFAULT '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.poker_story
    DROP COLUMN notes,
    DROP COLUMN final_rationale;

-- +goose StatementEnd
