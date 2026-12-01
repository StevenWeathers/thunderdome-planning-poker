-- +goose Up
-- +goose StatementBegin
-- An import of another tool's issues into a project. The issues are read into the staging table first, so that the
-- person can look at what was found before anything is written, and so that the tool is only asked once.
CREATE TABLE thunderdome.project_import (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    connection_id uuid REFERENCES thunderdome.integration_connection(id) ON DELETE SET NULL,
    provider text NOT NULL,
    base_url text NOT NULL,
    container_key text NOT NULL,
    state text NOT NULL CHECK (state IN ('scanning', 'ready', 'running', 'done', 'failed', 'cancelled')),
    reason text NOT NULL DEFAULT '',
    cursor text NOT NULL DEFAULT '',
    scanned integer NOT NULL DEFAULT 0,
    summary jsonb,
    mapping jsonb,
    attempts integer NOT NULL DEFAULT 0,
    run_after timestamp with time zone NOT NULL DEFAULT now(),
    lease_until timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
-- a project has one import at a time
CREATE UNIQUE INDEX project_import_active_idx ON thunderdome.project_import (project_id)
    WHERE state IN ('scanning', 'ready', 'running');
CREATE INDEX project_import_due_idx ON thunderdome.project_import (run_after) WHERE state IN ('scanning', 'running');

CREATE TABLE thunderdome.project_import_item (
    import_id uuid NOT NULL REFERENCES thunderdome.project_import(id) ON DELETE CASCADE,
    position integer NOT NULL,
    source_key text NOT NULL,
    data jsonb NOT NULL,
    item_id uuid REFERENCES thunderdome.project_item(id) ON DELETE SET NULL,
    state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'created', 'skipped', 'failed')),
    reason text NOT NULL DEFAULT '',
    PRIMARY KEY (import_id, source_key)
);
CREATE INDEX project_import_item_position_idx ON thunderdome.project_import_item (import_id, position);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_import_item;
DROP TABLE thunderdome.project_import;
-- +goose StatementEnd
