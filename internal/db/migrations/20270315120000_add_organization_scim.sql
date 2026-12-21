-- +goose Up
-- +goose StatementBegin

-- An organization's SCIM provisioning, on while it has a row. Only a hash of the identity provider's token is kept.
-- applied_date is when an admin approved the first sync, until then what the provider sends is only previewed.
CREATE TABLE thunderdome.org_scim_config (
    organization_id uuid PRIMARY KEY REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    token_created_date timestamp with time zone NOT NULL DEFAULT now(),
    last_used_date timestamp with time zone,
    applied_date timestamp with time zone,
    reporting_role_id uuid REFERENCES thunderdome.organization_role(id) ON DELETE SET NULL
);

-- The users the identity provider sent, as it describes them, and what was done with each. It is kept when
-- provisioning is turned off, so that accounts made for it are still known.
CREATE TABLE thunderdome.org_scim_user (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    user_name text NOT NULL,
    external_id text NOT NULL DEFAULT '',
    email text NOT NULL DEFAULT '',
    display_name text NOT NULL DEFAULT '',
    given_name text NOT NULL DEFAULT '',
    family_name text NOT NULL DEFAULT '',
    title text NOT NULL DEFAULT '',
    department text NOT NULL DEFAULT '',
    manager_id text NOT NULL DEFAULT '',
    active boolean NOT NULL DEFAULT true,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    updated_date timestamp with time zone NOT NULL DEFAULT now(),
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    invited_date timestamp with time zone,
    invited_email text NOT NULL DEFAULT '',
    disabled boolean NOT NULL DEFAULT false,
    deprovisioned_date timestamp with time zone,
    held boolean NOT NULL DEFAULT false,
    deleted_date timestamp with time zone,
    remove_after timestamp with time zone,
    removed_date timestamp with time zone,
    synced_department_id uuid REFERENCES thunderdome.organization_department(id) ON DELETE SET NULL,
    issue text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX org_scim_user_name_idx ON thunderdome.org_scim_user (organization_id, lower(user_name));
CREATE UNIQUE INDEX org_scim_user_account_idx ON thunderdome.org_scim_user (organization_id, user_id)
    WHERE user_id IS NOT NULL;

CREATE TABLE thunderdome.org_scim_audit (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    email text NOT NULL DEFAULT '',
    event text NOT NULL,
    detail text NOT NULL DEFAULT '',
    created_date timestamp with time zone NOT NULL DEFAULT now()
);
CREATE INDEX org_scim_audit_organization_idx ON thunderdome.org_scim_audit (organization_id, created_date DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.org_scim_audit;
DROP TABLE thunderdome.org_scim_user;
DROP TABLE thunderdome.org_scim_config;
-- +goose StatementEnd
