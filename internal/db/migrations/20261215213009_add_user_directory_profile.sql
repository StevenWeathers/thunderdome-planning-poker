-- +goose Up
-- What a person chooses to share in the people directory of the teams, departments and organizations they belong to.
-- Every field is hidden until its show flag is set.
CREATE TABLE IF NOT EXISTS thunderdome.user_directory_profile (
    user_id UUID PRIMARY KEY REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    skills TEXT[] NOT NULL DEFAULT '{}',
    timezone VARCHAR(64) NOT NULL DEFAULT '',
    ask_me_about VARCHAR(200) NOT NULL DEFAULT '',
    show_title BOOLEAN NOT NULL DEFAULT FALSE,
    show_skills BOOLEAN NOT NULL DEFAULT FALSE,
    show_timezone BOOLEAN NOT NULL DEFAULT FALSE,
    show_ask_me_about BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.user_directory_profile;
