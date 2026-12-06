-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS thunderdome.retro_action_comment_reaction (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    comment_id uuid NOT NULL REFERENCES thunderdome.retro_action_comment(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction text NOT NULL,
    created_date timestamp with time zone DEFAULT now(),
    updated_date timestamp with time zone DEFAULT now(),
    UNIQUE (user_id, comment_id, reaction)
);

CREATE INDEX IF NOT EXISTS retro_action_comment_reaction_comment_id_idx ON thunderdome.retro_action_comment_reaction USING btree (comment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.retro_action_comment_reaction;
-- +goose StatementEnd
