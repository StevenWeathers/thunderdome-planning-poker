-- +goose Up
-- what an organization praises, carried by its shoutouts
CREATE TABLE IF NOT EXISTS thunderdome.company_value (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    -- set when removed, which keeps it on the shoutouts that carry it
    removed_date TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS company_value_name_idx
    ON thunderdome.company_value (organization_id, lower(name)) WHERE removed_date IS NULL;

CREATE TABLE IF NOT EXISTS thunderdome.shoutout_value (
    shoutout_id UUID NOT NULL REFERENCES thunderdome.shoutout(id) ON DELETE CASCADE,
    value_id UUID NOT NULL REFERENCES thunderdome.company_value(id) ON DELETE CASCADE,
    PRIMARY KEY (shoutout_id, value_id)
);
CREATE INDEX IF NOT EXISTS shoutout_value_value_idx ON thunderdome.shoutout_value (value_id);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.shoutout_value;
DROP TABLE IF EXISTS thunderdome.company_value;
