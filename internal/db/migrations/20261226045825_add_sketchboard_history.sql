-- +goose Up
-- +goose StatementBegin
-- who changed a board and when. An entry keeps only what its elements were before it, so how the board stood after one
-- is found by putting back what the later entries changed.
CREATE TABLE thunderdome.sketchboard_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- the order entries were made in, which times alone don't give
    seq BIGINT GENERATED ALWAYS AS IDENTITY,
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    -- by element ID, the element as it was, or null where it wasn't there
    previous JSONB NOT NULL DEFAULT '{}',
    -- the color the canvas had, null where the entry didn't change it
    background TEXT,
    changes JSONB NOT NULL DEFAULT '{}',
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX sketchboard_history_board_idx ON thunderdome.sketchboard_history (sketchboard_id, seq);

-- published copies of a board, which never change
CREATE TABLE thunderdome.sketchboard_version (
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    name TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    data JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (sketchboard_id, version)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.sketchboard_version;
DROP TABLE thunderdome.sketchboard_history;
-- +goose StatementEnd
