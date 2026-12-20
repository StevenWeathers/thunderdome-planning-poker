-- +goose Up
-- +goose StatementBegin
-- when a team is reminded to check in, set by its admins, in the team's check-in time zone
CREATE TABLE thunderdome.team_checkin_reminder (
    team_id UUID PRIMARY KEY REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    send_time TIME NOT NULL DEFAULT '09:00',
    last_sent_date DATE,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- whether a person is reminded to check in at all, those without a row are
CREATE TABLE thunderdome.user_checkin_reminder_preference (
    user_id UUID PRIMARY KEY REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reminders BOOLEAN NOT NULL DEFAULT TRUE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.user_checkin_reminder_preference;
DROP TABLE thunderdome.team_checkin_reminder;
-- +goose StatementEnd
