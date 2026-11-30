-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.poker
    ADD COLUMN vote_time_limit_sec INTEGER NOT NULL DEFAULT 0 CHECK (vote_time_limit_sec BETWEEN 0 AND 3600),
    ADD COLUMN vote_time_auto_end BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE thunderdome.poker_settings
    ADD COLUMN vote_time_limit_sec INTEGER NOT NULL DEFAULT 0 CHECK (vote_time_limit_sec BETWEEN 0 AND 3600),
    ADD COLUMN vote_time_auto_end BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE thunderdome.poker_story ADD COLUMN vote_time_extension_sec INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.poker_story DROP COLUMN vote_time_extension_sec;
ALTER TABLE thunderdome.poker_settings DROP COLUMN vote_time_limit_sec, DROP COLUMN vote_time_auto_end;
ALTER TABLE thunderdome.poker DROP COLUMN vote_time_limit_sec, DROP COLUMN vote_time_auto_end;
-- +goose StatementEnd
