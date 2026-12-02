-- +goose Up
-- +goose StatementBegin
-- the work item made from a retro action item or a storyboard story, one for each. Removing the item removes the link.
CREATE TABLE thunderdome.session_work_item (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    retro_action_id UUID UNIQUE REFERENCES thunderdome.retro_action(id) ON DELETE CASCADE,
    storyboard_story_id UUID UNIQUE REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT session_work_item_one_record CHECK ((retro_action_id IS NULL) <> (storyboard_story_id IS NULL))
);

CREATE INDEX idx_session_work_item_item_id ON thunderdome.session_work_item(item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.session_work_item;
-- +goose StatementEnd
