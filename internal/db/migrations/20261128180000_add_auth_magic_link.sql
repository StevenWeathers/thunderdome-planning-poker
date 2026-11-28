-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS thunderdome.auth_magic_link (
    token_hash character varying(64) NOT NULL PRIMARY KEY,
    email character varying(320) NOT NULL,
    -- NULL when no account matched, the row then only throttles repeat requests
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    expire_date timestamp with time zone NOT NULL DEFAULT (now() + '00:15:00'::interval)
);
CREATE INDEX IF NOT EXISTS auth_magic_link_email_idx ON thunderdome.auth_magic_link USING btree (email);
CREATE INDEX IF NOT EXISTS auth_magic_link_user_id_idx ON thunderdome.auth_magic_link USING btree (user_id);
CREATE INDEX IF NOT EXISTS auth_identity_email_idx ON thunderdome.auth_identity USING btree (lower((email)::text));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS thunderdome.auth_identity_email_idx;
DROP TABLE IF EXISTS thunderdome.auth_magic_link;
-- +goose StatementEnd
