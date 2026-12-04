-- +goose Up
-- +goose StatementBegin

-- who follows the status updates of a roadmap
CREATE TABLE thunderdome.roadmap_watcher (
    roadmap_id UUID NOT NULL REFERENCES thunderdome.roadmap(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (roadmap_id, user_id)
);

CREATE INDEX roadmap_watcher_user_idx ON thunderdome.roadmap_watcher (user_id);

-- whether a person wants roadmap updates emailed, like the other choices about work items
ALTER TABLE thunderdome.user_item_email_preference ADD COLUMN roadmaps boolean NOT NULL DEFAULT true;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.user_item_email_preference DROP COLUMN IF EXISTS roadmaps;
DROP TABLE IF EXISTS thunderdome.roadmap_watcher;

-- +goose StatementEnd
