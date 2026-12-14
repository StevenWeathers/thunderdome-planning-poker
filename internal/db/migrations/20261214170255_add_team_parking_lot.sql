-- +goose Up
-- +goose StatementBegin
-- topics a team's standup parks to deal with after it, until they are resolved or dropped
CREATE TABLE thunderdome.team_parking_lot_item (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    team_id UUID NOT NULL REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    reporter_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    owner_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    severity TEXT NOT NULL DEFAULT 'medium' CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'dropped')),
    resolution TEXT NOT NULL DEFAULT '',
    resolved_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    resolved_date TIMESTAMPTZ,
    checkin_id UUID REFERENCES thunderdome.team_checkin(id) ON DELETE SET NULL,
    work_item_id UUID REFERENCES thunderdome.project_item(id) ON DELETE SET NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_team_parking_lot_item_team_status ON thunderdome.team_parking_lot_item(team_id, status);
CREATE INDEX idx_team_parking_lot_item_owner_id ON thunderdome.team_parking_lot_item(owner_id);
CREATE INDEX idx_team_parking_lot_item_work_item_id ON thunderdome.team_parking_lot_item(work_item_id);
CREATE INDEX idx_team_parking_lot_item_checkin_id ON thunderdome.team_parking_lot_item(checkin_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.team_parking_lot_item;
-- +goose StatementEnd
