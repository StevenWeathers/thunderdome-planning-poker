-- +goose Up
-- +goose StatementBegin

-- A person's named view of a roadmap: its filters, grouping and layout. Only they see it.
CREATE TABLE thunderdome.roadmap_view (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    roadmap_id UUID NOT NULL REFERENCES thunderdome.roadmap(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    view JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX roadmap_view_name_unique ON thunderdome.roadmap_view (roadmap_id, user_id, LOWER(name));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.roadmap_view;

-- +goose StatementEnd
