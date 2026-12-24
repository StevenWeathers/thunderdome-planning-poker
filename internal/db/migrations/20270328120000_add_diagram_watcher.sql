-- +goose Up
-- +goose StatementBegin
-- those told of new versions of a diagram
CREATE TABLE thunderdome.diagram_watcher (
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (diagram_id, user_id)
);

CREATE INDEX diagram_watcher_user_idx ON thunderdome.diagram_watcher (user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_watcher;
-- +goose StatementEnd
