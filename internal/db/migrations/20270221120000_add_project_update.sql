-- +goose Up
-- +goose StatementBegin

-- Status updates on a project: how it is going, and a note. The latest one is the project's health. They share their
-- values with the roadmap's, which now also say a roadmap is completed, on hold or cancelled.
CREATE TABLE thunderdome.project_update (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    health TEXT NOT NULL CHECK (health IN ('on_track', 'at_risk', 'off_track', 'completed', 'on_hold', 'cancelled')),
    body TEXT NOT NULL DEFAULT '',
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX project_update_project_idx ON thunderdome.project_update (project_id, created_at DESC);

-- who follows the status updates of a project
CREATE TABLE thunderdome.project_watcher (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, user_id)
);

CREATE INDEX project_watcher_user_idx ON thunderdome.project_watcher (user_id);

ALTER TABLE thunderdome.roadmap_update DROP CONSTRAINT roadmap_update_health_check;
ALTER TABLE thunderdome.roadmap_update ADD CONSTRAINT roadmap_update_health_check
    CHECK (health IN ('on_track', 'at_risk', 'off_track', 'completed', 'on_hold', 'cancelled'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- roadmap updates with the new values can't stay under the old constraint, so they are given the nearest old one
UPDATE thunderdome.roadmap_update SET health = 'off_track' WHERE health IN ('on_hold', 'cancelled');
UPDATE thunderdome.roadmap_update SET health = 'on_track' WHERE health = 'completed';
ALTER TABLE thunderdome.roadmap_update DROP CONSTRAINT roadmap_update_health_check;
ALTER TABLE thunderdome.roadmap_update ADD CONSTRAINT roadmap_update_health_check
    CHECK (health IN ('on_track', 'at_risk', 'off_track'));

DROP TABLE IF EXISTS thunderdome.project_watcher;
DROP TABLE IF EXISTS thunderdome.project_update;

-- +goose StatementEnd
