-- +goose Up
-- +goose StatementBegin
-- the guided stand-up a team is stepping through, which everyone on its check-in page follows
CREATE TABLE thunderdome.team_standup (
    team_id UUID PRIMARY KEY REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    checkin_date DATE NOT NULL,
    user_ids JSONB NOT NULL,
    -- whose turn it is, as an index of user_ids. One past the last is the parking lot.
    position INT NOT NULL DEFAULT 0,
    timer_seconds INT NOT NULL DEFAULT 0,
    turn_started TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.team_standup;
-- +goose StatementEnd
