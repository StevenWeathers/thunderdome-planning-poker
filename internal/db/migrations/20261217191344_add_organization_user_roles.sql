-- +goose Up
-- The roles each member of an organization holds. One of them is primary, and is shown beside their name.

-- lets an assignment require that its role belongs to the same organization as the member
CREATE UNIQUE INDEX IF NOT EXISTS organization_role_organization_id_uidx
    ON thunderdome.organization_role (organization_id, id);

CREATE TABLE IF NOT EXISTS thunderdome.organization_user_role (
    organization_id UUID NOT NULL,
    user_id UUID NOT NULL,
    role_id UUID NOT NULL,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (organization_id, user_id, role_id),
    FOREIGN KEY (organization_id, user_id)
        REFERENCES thunderdome.organization_user(organization_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, role_id)
        REFERENCES thunderdome.organization_role(organization_id, id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_user_role_primary_uidx
    ON thunderdome.organization_user_role (organization_id, user_id) WHERE is_primary;

CREATE INDEX IF NOT EXISTS organization_user_role_role_idx
    ON thunderdome.organization_user_role (role_id);

-- +goose Down
DROP TABLE IF EXISTS thunderdome.organization_user_role;
DROP INDEX IF EXISTS thunderdome.organization_role_organization_id_uidx;
