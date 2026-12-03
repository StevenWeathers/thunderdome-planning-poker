-- +goose Up
-- +goose StatementBegin

-- What was done to a roadmap, to show who changed it and when. Subjects are kept as text, so they outlive what they name.
CREATE TABLE thunderdome.roadmap_event (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    roadmap_id UUID NOT NULL REFERENCES thunderdome.roadmap(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    subject TEXT NOT NULL DEFAULT '',
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX roadmap_event_roadmap_idx ON thunderdome.roadmap_event (roadmap_id, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.roadmap_event;

-- +goose StatementEnd
