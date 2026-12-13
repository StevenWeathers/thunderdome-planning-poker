-- +goose Up
-- +goose StatementBegin

-- An organization's OpenID Connect identity provider. The client secret is sealed with config.aes_hashkey. version
-- changes with every change, so a passed test login (tested_version) and cached discovery are of one configuration,
-- and SSO can't be on without a test of the configuration it uses.
CREATE TABLE thunderdome.org_sso_config (
    organization_id uuid PRIMARY KEY REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    issuer_url text NOT NULL,
    client_id text NOT NULL,
    client_secret text NOT NULL,
    secret_version smallint NOT NULL,
    version integer NOT NULL DEFAULT 1,
    tested_version integer,
    tested_date timestamp with time zone,
    enabled boolean NOT NULL DEFAULT false,
    enforced boolean NOT NULL DEFAULT false,
    break_glass_user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    updated_date timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT org_sso_config_enabled_tested CHECK (NOT enabled OR tested_version = version),
    CONSTRAINT org_sso_config_enforced_enabled CHECK (NOT enforced OR enabled)
);

-- Email domains an organization claims. A domain routes logins and provisions accounts only once its DNS proves
-- control, and a verified domain belongs to one organization. failing_since is set while its record is missing.
CREATE TABLE thunderdome.org_sso_domain (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    domain character varying(253) NOT NULL,
    verification_token text NOT NULL,
    verified_date timestamp with time zone,
    last_checked_date timestamp with time zone,
    failing_since timestamp with time zone,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    UNIQUE (organization_id, domain)
);
CREATE UNIQUE INDEX org_sso_domain_verified_idx ON thunderdome.org_sso_domain (domain) WHERE verified_date IS NOT NULL;

-- Sign ins started at an identity provider, used once. Only a hash of the state is kept.
CREATE TABLE thunderdome.org_sso_flow (
    state_hash text PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    purpose character varying(16) NOT NULL CHECK (purpose IN ('login', 'link', 'link_login', 'test')),
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    config_version integer NOT NULL,
    nonce text NOT NULL,
    code_verifier text NOT NULL,
    expire_date timestamp with time zone NOT NULL
);
CREATE INDEX org_sso_flow_expire_idx ON thunderdome.org_sso_flow (expire_date);

-- SSO sign ins waiting for their owner to prove they receive the email the identity provider didn't verify. The
-- emailed token and the cookie of the browser that signed in are both needed, only their hashes are kept. mailbox is
-- the address the link went to: the asserted email, or the account's own when linking an identity of another email.
CREATE TABLE thunderdome.org_sso_pending (
    token_hash text PRIMARY KEY,
    browser_hash text NOT NULL,
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    purpose character varying(16) NOT NULL CHECK (purpose IN ('login', 'link', 'link_login')),
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    issuer text NOT NULL,
    sub text NOT NULL,
    email character varying(320) NOT NULL,
    mailbox character varying(320) NOT NULL,
    name character varying(64) NOT NULL,
    config_version integer NOT NULL,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    expire_date timestamp with time zone NOT NULL
);
CREATE INDEX org_sso_pending_expire_idx ON thunderdome.org_sso_pending (expire_date);

-- Passes for accounts whose password was right but whose organization requires its SSO: they can only start linking
-- the account to that SSO, once, after the two-factor passcode when the account has one. Only a hash is kept.
CREATE TABLE thunderdome.org_sso_link_pass (
    token_hash text PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    mfa_pending boolean NOT NULL,
    expire_date timestamp with time zone NOT NULL
);
CREATE INDEX org_sso_link_pass_user_idx ON thunderdome.org_sso_link_pass (user_id);

CREATE TABLE thunderdome.org_sso_audit (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    event character varying(64) NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_date timestamp with time zone NOT NULL DEFAULT now()
);
CREATE INDEX org_sso_audit_org_idx ON thunderdome.org_sso_audit (organization_id, created_date DESC);

-- Identities are only unique per issuer: an organization's identities keep the one that vouched for them, so a
-- different identity provider can't sign in as them
ALTER TABLE thunderdome.auth_identity ADD COLUMN issuer text;

-- The organization whose SSO a session, or an API key made with one, came through. Ending the organization's SSO,
-- or its membership, ends them.
ALTER TABLE thunderdome.user_session ADD COLUMN sso_organization_id uuid
    REFERENCES thunderdome.organization(id) ON DELETE CASCADE;
CREATE INDEX user_session_sso_org_idx ON thunderdome.user_session (sso_organization_id)
    WHERE sso_organization_id IS NOT NULL;
ALTER TABLE thunderdome.api_key ADD COLUMN sso_organization_id uuid
    REFERENCES thunderdome.organization(id) ON DELETE CASCADE;
CREATE INDEX api_key_sso_org_idx ON thunderdome.api_key (sso_organization_id)
    WHERE sso_organization_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.api_key DROP COLUMN IF EXISTS sso_organization_id;
ALTER TABLE thunderdome.user_session DROP COLUMN IF EXISTS sso_organization_id;
ALTER TABLE thunderdome.auth_identity DROP COLUMN IF EXISTS issuer;
DELETE FROM thunderdome.auth_identity WHERE provider LIKE 'org:%';
DROP TABLE IF EXISTS thunderdome.org_sso_audit;
DROP TABLE IF EXISTS thunderdome.org_sso_link_pass;
DROP TABLE IF EXISTS thunderdome.org_sso_pending;
DROP TABLE IF EXISTS thunderdome.org_sso_flow;
DROP TABLE IF EXISTS thunderdome.org_sso_domain;
DROP TABLE IF EXISTS thunderdome.org_sso_config;

-- +goose StatementEnd
