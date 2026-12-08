-- +goose Up
-- +goose StatementBegin
-- what within the reference a notification is about, such as the retro item a comment is on, so each place a person is
-- mentioned keeps its own notification. The nil UUID is for notifications about the reference as a whole.
ALTER TABLE thunderdome.notification
    ADD COLUMN target_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

ALTER TABLE thunderdome.notification DROP CONSTRAINT notification_user_id_type_reference_id_key;
ALTER TABLE thunderdome.notification
    ADD CONSTRAINT notification_user_id_type_reference_id_target_id_key UNIQUE (user_id, type, reference_id, target_id);

-- notifications already made name the thing they are about in their data, so they keep one each
UPDATE thunderdome.notification
SET target_id = COALESCE(NULLIF(data->>'itemId', ''), NULLIF(data->>'actionId', ''), NULLIF(data->>'checkinId', ''))::uuid
WHERE type IN ('RETRO_MENTIONED', 'RETRO_REPLY', 'CHECKIN_MENTIONED', 'CHECKIN_REPLY')
    AND COALESCE(NULLIF(data->>'itemId', ''), NULLIF(data->>'actionId', ''), NULLIF(data->>'checkinId', '')) IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- one notification per reference again, keeping the newest of those that shared one
DELETE FROM thunderdome.notification n
USING thunderdome.notification newer
WHERE n.user_id = newer.user_id AND n.type = newer.type AND n.reference_id IS NOT DISTINCT FROM newer.reference_id
    AND n.id <> newer.id AND (n.created_date, n.id) < (newer.created_date, newer.id);

ALTER TABLE thunderdome.notification DROP CONSTRAINT notification_user_id_type_reference_id_target_id_key;
ALTER TABLE thunderdome.notification DROP COLUMN target_id;
ALTER TABLE thunderdome.notification ADD CONSTRAINT notification_user_id_type_reference_id_key UNIQUE (user_id, type, reference_id);
-- +goose StatementEnd
