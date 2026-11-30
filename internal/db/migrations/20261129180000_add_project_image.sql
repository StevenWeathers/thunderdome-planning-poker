-- +goose Up
-- +goose StatementBegin
-- images uploaded into a project's rich text, readable by those with access to the project
CREATE TABLE thunderdome.project_image (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    content_type VARCHAR(32) NOT NULL,
    size INTEGER NOT NULL,
    data BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_project_image_project_id ON thunderdome.project_image(project_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_image;
-- +goose StatementEnd
