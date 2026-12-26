-- +goose Up
-- +goose StatementBegin
-- those told of new versions of a board and of comments on it
CREATE TABLE thunderdome.sketchboard_watcher (
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (sketchboard_id, user_id)
);

CREATE INDEX sketchboard_watcher_user_idx ON thunderdome.sketchboard_watcher (user_id);

-- what people say about a board, kept apart from what is drawn on it
CREATE TABLE thunderdome.sketchboard_comment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sketchboard_id UUID NOT NULL REFERENCES thunderdome.sketchboard(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES thunderdome.sketchboard_comment(id) ON DELETE CASCADE,
    comment TEXT NOT NULL,
    -- the element a thread is about, empty for the board, with what it was when commented on
    target_id VARCHAR(40) NOT NULL DEFAULT '',
    target_type VARCHAR(40) NOT NULL DEFAULT '',
    target_text TEXT NOT NULL DEFAULT '',
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX sketchboard_comment_board_idx ON thunderdome.sketchboard_comment (sketchboard_id, created_date);
CREATE INDEX sketchboard_comment_parent_idx ON thunderdome.sketchboard_comment (parent_id);

CREATE TABLE thunderdome.sketchboard_comment_reaction (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id UUID NOT NULL REFERENCES thunderdome.sketchboard_comment(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction TEXT NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, comment_id, reaction)
);

CREATE INDEX sketchboard_comment_reaction_comment_idx ON thunderdome.sketchboard_comment_reaction (comment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.sketchboard_comment_reaction;
DROP TABLE thunderdome.sketchboard_comment;
DROP TABLE thunderdome.sketchboard_watcher;
-- +goose StatementEnd
