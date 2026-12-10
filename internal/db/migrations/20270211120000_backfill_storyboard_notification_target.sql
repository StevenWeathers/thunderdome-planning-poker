-- +goose Up
-- +goose StatementBegin
-- storyboard comment notifications now keep one per story, like retro and check-in ones, so those already made are
-- given the story their data names
UPDATE thunderdome.notification
SET target_id = (data->>'storyId')::uuid
WHERE type IN ('STORYBOARD_MENTIONED', 'STORYBOARD_REPLY')
    AND target_id = '00000000-0000-0000-0000-000000000000'
    AND data->>'storyId' ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- nothing to undo: notifications naming their story are kept apart either way
SELECT 1;
-- +goose StatementEnd
