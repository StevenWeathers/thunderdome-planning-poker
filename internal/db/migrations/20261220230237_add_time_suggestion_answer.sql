-- +goose Up
-- +goose StatementBegin
-- what a person did with a suggested time entry from a game, retro or storyboard, so it is offered once. The
-- suggestions themselves are worked out when they are read.
CREATE TABLE thunderdome.project_time_suggestion_answer (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    source_type VARCHAR(20) NOT NULL CHECK (source_type IN ('POKER', 'RETRO', 'STORYBOARD')),
    source_id UUID NOT NULL,
    status VARCHAR(10) NOT NULL CHECK (status IN ('CONFIRMED', 'DISMISSED')),
    -- the time logged, empty once that entry is deleted
    entry_id UUID REFERENCES thunderdome.project_time_entry(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (source_type, source_id, user_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_time_suggestion_answer;
-- +goose StatementEnd
