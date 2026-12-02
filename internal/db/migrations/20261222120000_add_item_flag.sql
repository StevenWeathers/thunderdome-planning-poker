-- +goose Up
-- +goose StatementBegin
-- a flag with the reason it was set, on a work item that needs attention
ALTER TABLE thunderdome.project_item
    ADD COLUMN flag_reason TEXT,
    ADD COLUMN flagged_at TIMESTAMPTZ,
    ADD COLUMN flagged_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD CONSTRAINT project_item_flag_complete CHECK ((flag_reason IS NULL) = (flagged_at IS NULL));

CREATE INDEX idx_project_item_flagged ON thunderdome.project_item(project_id) WHERE flagged_at IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX thunderdome.idx_project_item_flagged;
ALTER TABLE thunderdome.project_item
    DROP CONSTRAINT project_item_flag_complete,
    DROP COLUMN flagged_by,
    DROP COLUMN flagged_at,
    DROP COLUMN flag_reason;
DELETE FROM thunderdome.project_item_history WHERE field = 'flag';
-- +goose StatementEnd
