-- +goose Up
-- +goose StatementBegin
-- the work items a check-in names under yesterday, today and blockers
CREATE TABLE thunderdome.team_checkin_work_item (
    checkin_id UUID NOT NULL REFERENCES thunderdome.team_checkin(id) ON DELETE CASCADE,
    field TEXT NOT NULL CHECK (field IN ('yesterday', 'today', 'blockers')),
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (checkin_id, field, item_id)
);

CREATE INDEX idx_team_checkin_work_item_item_id ON thunderdome.team_checkin_work_item(item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.team_checkin_work_item;
-- +goose StatementEnd
