-- +goose Up
-- +goose StatementBegin

-- A status update on a roadmap: how it is going, and a note. The latest one is the roadmap's health.
CREATE TABLE thunderdome.roadmap_update (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    roadmap_id UUID NOT NULL REFERENCES thunderdome.roadmap(id) ON DELETE CASCADE,
    health TEXT NOT NULL CHECK (health IN ('on_track', 'at_risk', 'off_track')),
    body TEXT NOT NULL DEFAULT '',
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX roadmap_update_roadmap_idx ON thunderdome.roadmap_update (roadmap_id, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.roadmap_update;

-- +goose StatementEnd
