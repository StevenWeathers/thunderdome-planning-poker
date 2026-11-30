-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item
    -- labels are typed freely and stored on the item
    ADD COLUMN labels TEXT[] NOT NULL DEFAULT '{}',
    -- who raised the item, which need not be who entered it
    ADD COLUMN reporter_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL;

UPDATE thunderdome.project_item SET reporter_id = created_by;

CREATE INDEX idx_project_item_reporter_id ON thunderdome.project_item(reporter_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item DROP COLUMN labels, DROP COLUMN reporter_id;
-- +goose StatementEnd
