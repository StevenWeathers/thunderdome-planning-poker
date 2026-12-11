-- +goose Up
-- +goose StatementBegin
-- a team that isn't in an organization owns its custom fields, which apply to all of its projects
ALTER TABLE thunderdome.item_custom_field ALTER COLUMN organization_id DROP NOT NULL;
ALTER TABLE thunderdome.item_custom_field
    ADD COLUMN team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE;
ALTER TABLE thunderdome.item_custom_field
    ADD CONSTRAINT item_custom_field_one_owner CHECK ((organization_id IS NULL) <> (team_id IS NULL));

DROP INDEX thunderdome.item_custom_field_name_unique;
CREATE UNIQUE INDEX item_custom_field_name_unique ON thunderdome.item_custom_field(organization_id, LOWER(name))
    WHERE organization_id IS NOT NULL;
CREATE UNIQUE INDEX item_custom_field_team_name_unique ON thunderdome.item_custom_field(team_id, LOWER(name))
    WHERE team_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.item_custom_field WHERE team_id IS NOT NULL;
DROP INDEX thunderdome.item_custom_field_team_name_unique;
DROP INDEX thunderdome.item_custom_field_name_unique;
CREATE UNIQUE INDEX item_custom_field_name_unique ON thunderdome.item_custom_field(organization_id, LOWER(name));
ALTER TABLE thunderdome.item_custom_field DROP CONSTRAINT item_custom_field_one_owner;
ALTER TABLE thunderdome.item_custom_field DROP COLUMN team_id;
ALTER TABLE thunderdome.item_custom_field ALTER COLUMN organization_id SET NOT NULL;
-- +goose StatementEnd
