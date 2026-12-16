-- +goose Up
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item
    -- flags work that pays down tech debt, so reports can count it over time
    ADD COLUMN tech_debt BOOLEAN NOT NULL DEFAULT FALSE,
    -- when the item was flagged, which is where the age of open debt starts
    ADD COLUMN tech_debt_at TIMESTAMPTZ,
    -- how much the debt hurts and how much work it takes to pay down, empty when not rated
    ADD COLUMN debt_impact TEXT NOT NULL DEFAULT '' CHECK (debt_impact IN ('', 'low', 'medium', 'high')),
    ADD COLUMN debt_effort TEXT NOT NULL DEFAULT '' CHECK (debt_effort IN ('', 'low', 'medium', 'high'));

CREATE INDEX idx_project_item_tech_debt ON thunderdome.project_item (project_id) WHERE tech_debt;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_project_item_tech_debt;
ALTER TABLE thunderdome.project_item
    DROP COLUMN debt_effort,
    DROP COLUMN debt_impact,
    DROP COLUMN tech_debt_at,
    DROP COLUMN tech_debt;
-- +goose StatementEnd
