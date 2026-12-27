-- +goose Up
-- the work items that reduce a risk
CREATE TABLE thunderdome.risk_item (
    risk_id uuid NOT NULL REFERENCES thunderdome.risk(id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    PRIMARY KEY (risk_id, item_id)
);
CREATE INDEX risk_item_item_idx ON thunderdome.risk_item (item_id);

-- +goose Down
DROP TABLE thunderdome.risk_item;
