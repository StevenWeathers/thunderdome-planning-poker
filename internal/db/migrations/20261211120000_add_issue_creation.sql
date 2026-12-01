-- +goose Up
-- +goose StatementBegin
-- a link is recorded before its issue is made, so that one is never made twice without anyone knowing
ALTER TABLE thunderdome.external_link
    ADD COLUMN state text NOT NULL DEFAULT 'linked' CHECK (state IN ('linked', 'pending', 'unknown')),
    ADD COLUMN title text NOT NULL DEFAULT '';
-- one issue at a time is being made from a record
CREATE UNIQUE INDEX external_link_retro_action_pending_idx ON thunderdome.external_link (retro_action_id)
    WHERE state = 'pending';
CREATE UNIQUE INDEX external_link_storyboard_story_pending_idx ON thunderdome.external_link (storyboard_story_id)
    WHERE state = 'pending';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.external_link WHERE state <> 'linked';
DROP INDEX thunderdome.external_link_retro_action_pending_idx;
DROP INDEX thunderdome.external_link_storyboard_story_pending_idx;
ALTER TABLE thunderdome.external_link DROP COLUMN state, DROP COLUMN title;
-- +goose StatementEnd
