-- +goose Up
-- +goose StatementBegin
-- where the bytes of an image are kept. They stay in the row unless the site is set to keep files elsewhere, in a
-- directory or a bucket, in which case the row says where, and images kept either way are read side by side.
ALTER TABLE thunderdome.project_image
    ALTER COLUMN data DROP NOT NULL,
    ADD COLUMN storage text NOT NULL DEFAULT 'database',
    ADD COLUMN storage_key text,
    ADD CONSTRAINT project_image_storage_check CHECK (
        (storage = 'database' AND data IS NOT NULL AND storage_key IS NULL)
        OR (storage <> 'database' AND data IS NULL AND storage_key IS NOT NULL));
CREATE INDEX project_image_storage_key_idx ON thunderdome.project_image (storage, storage_key)
    WHERE storage_key IS NOT NULL;

ALTER TABLE thunderdome.poker_imported_image
    ALTER COLUMN data DROP NOT NULL,
    ADD COLUMN storage text NOT NULL DEFAULT 'database',
    ADD COLUMN storage_key text,
    ADD CONSTRAINT poker_imported_image_storage_check CHECK (
        (storage = 'database' AND data IS NOT NULL AND storage_key IS NULL)
        OR (storage <> 'database' AND data IS NULL AND storage_key IS NOT NULL));
CREATE INDEX poker_imported_image_storage_key_idx ON thunderdome.poker_imported_image (storage, storage_key)
    WHERE storage_key IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- an image kept elsewhere can't go back into the row, so it is removed
DELETE FROM thunderdome.project_image WHERE storage <> 'database';
DROP INDEX thunderdome.project_image_storage_key_idx;
ALTER TABLE thunderdome.project_image
    DROP CONSTRAINT project_image_storage_check,
    DROP COLUMN storage_key,
    DROP COLUMN storage,
    ALTER COLUMN data SET NOT NULL;

DELETE FROM thunderdome.poker_imported_image WHERE storage <> 'database';
DROP INDEX thunderdome.poker_imported_image_storage_key_idx;
ALTER TABLE thunderdome.poker_imported_image
    DROP CONSTRAINT poker_imported_image_storage_check,
    DROP COLUMN storage_key,
    DROP COLUMN storage,
    ALTER COLUMN data SET NOT NULL;
-- +goose StatementEnd
