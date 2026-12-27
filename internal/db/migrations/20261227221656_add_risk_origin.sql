-- +goose Up
-- the retro or storyboard a risk was raised in, and the item or story there. A risk outlives both, and the item has no
-- foreign key as it may be removed from a session that is kept.
ALTER TABLE thunderdome.risk
    ADD COLUMN origin_retro_id uuid REFERENCES thunderdome.retro(id) ON DELETE SET NULL,
    ADD COLUMN origin_storyboard_id uuid REFERENCES thunderdome.storyboard(id) ON DELETE SET NULL,
    ADD COLUMN origin_item_id uuid;
CREATE INDEX risk_origin_retro_idx ON thunderdome.risk (origin_retro_id) WHERE origin_retro_id IS NOT NULL;
CREATE INDEX risk_origin_storyboard_idx ON thunderdome.risk (origin_storyboard_id)
    WHERE origin_storyboard_id IS NOT NULL;

-- +goose Down
DROP INDEX thunderdome.risk_origin_storyboard_idx;
DROP INDEX thunderdome.risk_origin_retro_idx;
ALTER TABLE thunderdome.risk
    DROP COLUMN origin_item_id,
    DROP COLUMN origin_storyboard_id,
    DROP COLUMN origin_retro_id;
