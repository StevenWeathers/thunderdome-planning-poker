-- +goose Up
-- +goose StatementBegin

-- an archived story is hidden from the board and its exports until it is restored
ALTER TABLE thunderdome.storyboard_story ADD COLUMN IF NOT EXISTS archived_at timestamp with time zone;
ALTER TABLE thunderdome.storyboard_story ADD COLUMN IF NOT EXISTS archived_by uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL;

-- what happened on a storyboard, kept for a short while. story_id has no foreign key as the story may be deleted.
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_event (
    id bigserial PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    type varchar(64) NOT NULL,
    story_id uuid,
    subject varchar(255) DEFAULT '' NOT NULL,
    detail varchar(255) DEFAULT '' NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS storyboard_event_storyboard_idx
    ON thunderdome.storyboard_event (storyboard_id, created_at DESC);

-- named copies of a storyboard that a facilitator can go back to
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_snapshot (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    name varchar(255) NOT NULL,
    data jsonb NOT NULL,
    created_by uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS storyboard_snapshot_storyboard_idx
    ON thunderdome.storyboard_snapshot (storyboard_id, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.storyboard_snapshot;
DROP TABLE IF EXISTS thunderdome.storyboard_event;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN IF EXISTS archived_by;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN IF EXISTS archived_at;

-- +goose StatementEnd
