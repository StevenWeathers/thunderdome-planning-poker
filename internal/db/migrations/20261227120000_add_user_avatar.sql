-- +goose Up
-- +goose StatementBegin
-- the picture a person uploaded to be their avatar. The bytes stay in the row unless the site keeps files elsewhere,
-- when the row says where. users.avatar says the picture is in use, as "upload-" and when it was made, which also
-- changes the address it is read from so that a new picture isn't hidden by a cached one.
CREATE TABLE thunderdome.user_avatar (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id uuid NOT NULL UNIQUE REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    content_type text NOT NULL,
    size integer NOT NULL,
    data bytea,
    storage text NOT NULL DEFAULT 'database',
    storage_key text,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    CONSTRAINT user_avatar_storage_check CHECK (
        (storage = 'database' AND data IS NOT NULL AND storage_key IS NULL)
        OR (storage <> 'database' AND data IS NULL AND storage_key IS NOT NULL))
);
CREATE INDEX user_avatar_storage_key_idx ON thunderdome.user_avatar (storage, storage_key)
    WHERE storage_key IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE thunderdome.users SET avatar = 'robohash' WHERE avatar LIKE 'upload-%';
DROP TABLE thunderdome.user_avatar;
-- +goose StatementEnd
