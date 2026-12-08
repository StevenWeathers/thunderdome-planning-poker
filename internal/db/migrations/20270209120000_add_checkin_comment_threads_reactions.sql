-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.team_checkin_comment
    ADD COLUMN IF NOT EXISTS parent_id uuid REFERENCES thunderdome.team_checkin_comment(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS team_checkin_comment_parent_id_idx ON thunderdome.team_checkin_comment USING btree (parent_id);

CREATE TABLE IF NOT EXISTS thunderdome.team_checkin_comment_reaction (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    comment_id uuid NOT NULL REFERENCES thunderdome.team_checkin_comment(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction text NOT NULL,
    created_date timestamp with time zone DEFAULT now(),
    updated_date timestamp with time zone DEFAULT now(),
    UNIQUE (user_id, comment_id, reaction)
);

CREATE INDEX IF NOT EXISTS team_checkin_comment_reaction_comment_id_idx ON thunderdome.team_checkin_comment_reaction USING btree (comment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.team_checkin_comment_reaction;
DROP INDEX IF EXISTS thunderdome.team_checkin_comment_parent_id_idx;
ALTER TABLE thunderdome.team_checkin_comment DROP COLUMN IF EXISTS parent_id;
-- +goose StatementEnd
