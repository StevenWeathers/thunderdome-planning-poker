-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS thunderdome.team_checkin_help_offer (
    checkin_id uuid NOT NULL REFERENCES thunderdome.team_checkin(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_date timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (checkin_id, user_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.team_checkin_help_offer;
-- +goose StatementEnd
