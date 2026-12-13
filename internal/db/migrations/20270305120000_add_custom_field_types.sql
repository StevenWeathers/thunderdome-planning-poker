-- +goose Up
-- +goose StatementBegin
-- custom fields can also hold a person, several choices or a web address
ALTER TABLE thunderdome.item_custom_field DROP CONSTRAINT item_custom_field_field_type_check;
ALTER TABLE thunderdome.item_custom_field
    ADD CONSTRAINT item_custom_field_field_type_check
    CHECK (field_type IN ('text', 'number', 'date', 'select', 'checkbox', 'person', 'multiselect', 'url'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.item_custom_field WHERE field_type IN ('person', 'multiselect', 'url');
ALTER TABLE thunderdome.item_custom_field DROP CONSTRAINT item_custom_field_field_type_check;
ALTER TABLE thunderdome.item_custom_field
    ADD CONSTRAINT item_custom_field_field_type_check
    CHECK (field_type IN ('text', 'number', 'date', 'select', 'checkbox'));
-- +goose StatementEnd
