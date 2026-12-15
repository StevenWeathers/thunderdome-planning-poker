-- +goose Up
-- +goose StatementBegin
-- how a team's digest is scheduled, set by its admins. weekdays is a bitmask with Sunday as 1, Monday as 2 and so on.
CREATE TABLE thunderdome.team_digest_setting (
    team_id UUID PRIMARY KEY REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    weekdays SMALLINT NOT NULL DEFAULT 62 CHECK (weekdays BETWEEN 1 AND 127),
    send_hour SMALLINT NOT NULL DEFAULT 8 CHECK (send_hour BETWEEN 0 AND 23),
    timezone TEXT NOT NULL DEFAULT '',
    last_sent_date DATE,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- what a member chose about their team's digest, and when they were last sent one
CREATE TABLE thunderdome.team_digest_member (
    team_id UUID NOT NULL REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    frequency TEXT NOT NULL DEFAULT 'every' CHECK (frequency IN ('every', 'weekly', 'off')),
    last_sent_at TIMESTAMPTZ,
    PRIMARY KEY (team_id, user_id)
);

-- whether a person is emailed the digests of their teams at all, kept apart from the other email choices as this
-- migration is numbered before the table they are in
CREATE TABLE thunderdome.user_digest_preference (
    user_id UUID PRIMARY KEY REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    digests BOOLEAN NOT NULL DEFAULT TRUE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.user_digest_preference;
DROP TABLE thunderdome.team_digest_member;
DROP TABLE thunderdome.team_digest_setting;
-- +goose StatementEnd
