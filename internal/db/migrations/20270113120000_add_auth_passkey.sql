-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS thunderdome.auth_passkey (
    id uuid NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- the authenticator's credential id, looked up and kept unique across users
    credential_id bytea NOT NULL UNIQUE,
    -- the WebAuthn credential record, holding the public key and signature counter
    credential jsonb NOT NULL,
    name character varying(64) NOT NULL,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    last_used_date timestamp with time zone
);
CREATE INDEX IF NOT EXISTS auth_passkey_user_id_idx ON thunderdome.auth_passkey USING btree (user_id);

-- holds the state of a registration or login ceremony between its two requests, used once
CREATE TABLE IF NOT EXISTS thunderdome.auth_passkey_challenge (
    token_hash character varying(64) NOT NULL PRIMARY KEY,
    kind character varying(16) NOT NULL,
    -- NULL for a login, as the user isn't known until the passkey is presented
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    session_data jsonb NOT NULL,
    expire_date timestamp with time zone NOT NULL DEFAULT (now() + '00:05:00'::interval)
);
CREATE INDEX IF NOT EXISTS auth_passkey_challenge_expire_date_idx ON thunderdome.auth_passkey_challenge USING btree (expire_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.auth_passkey_challenge;
DROP TABLE IF EXISTS thunderdome.auth_passkey;
-- +goose StatementEnd
