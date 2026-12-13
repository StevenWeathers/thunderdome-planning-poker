-- +goose Up
-- +goose StatementBegin
-- a project can define fields of its own, besides those of the organization or team it belongs to, and a field can be
-- limited to some item types, none meaning all
ALTER TABLE thunderdome.item_custom_field
    ADD COLUMN project_id UUID REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    ADD COLUMN type_ids UUID[] NOT NULL DEFAULT '{}';
ALTER TABLE thunderdome.item_custom_field DROP CONSTRAINT item_custom_field_one_owner;
ALTER TABLE thunderdome.item_custom_field
    ADD CONSTRAINT item_custom_field_one_owner CHECK (num_nonnulls(organization_id, team_id, project_id) = 1);
CREATE UNIQUE INDEX item_custom_field_project_name_unique ON thunderdome.item_custom_field(project_id, LOWER(name))
    WHERE project_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.item_custom_field WHERE project_id IS NOT NULL;
DROP INDEX thunderdome.item_custom_field_project_name_unique;
ALTER TABLE thunderdome.item_custom_field DROP CONSTRAINT item_custom_field_one_owner;
ALTER TABLE thunderdome.item_custom_field
    ADD CONSTRAINT item_custom_field_one_owner CHECK ((organization_id IS NULL) <> (team_id IS NULL));
ALTER TABLE thunderdome.item_custom_field DROP COLUMN type_ids, DROP COLUMN project_id;
-- +goose StatementEnd
