-- +goose Up
-- +goose StatementBegin
-- the diagrams a person marked as favorites, which only they see
CREATE TABLE thunderdome.diagram_favorite (
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (diagram_id, user_id)
);

CREATE INDEX idx_diagram_favorite_user_id ON thunderdome.diagram_favorite(user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_favorite;
-- +goose StatementEnd
