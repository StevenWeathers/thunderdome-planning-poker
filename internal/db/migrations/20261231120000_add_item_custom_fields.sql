-- +goose Up
-- +goose StatementBegin
-- fields an organization adds to the work items of its projects, with the values kept on each item by field ID
CREATE TABLE thunderdome.item_custom_field (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    field_type VARCHAR(20) NOT NULL CHECK (field_type IN ('text', 'number', 'date', 'select', 'checkbox')),
    options JSONB NOT NULL DEFAULT '[]',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX item_custom_field_name_unique ON thunderdome.item_custom_field(organization_id, LOWER(name));

ALTER TABLE thunderdome.project_item ADD COLUMN custom_fields JSONB NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item DROP COLUMN custom_fields;
DROP TABLE thunderdome.item_custom_field;
-- +goose StatementEnd
