-- +goose Up
-- +goose StatementBegin
-- the projects a person marked as favorites, which only they see
CREATE TABLE thunderdome.project_favorite (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, user_id)
);

CREATE INDEX idx_project_favorite_user_id ON thunderdome.project_favorite(user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_favorite;
-- +goose StatementEnd
